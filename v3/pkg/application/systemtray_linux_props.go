//go:build linux && !android && !server

package application

import (
	"errors"
	"reflect"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

// dbusProperties implements org.freedesktop.DBus.Properties for the tray's
// objects, with the semantics of godbus's prop.Properties. It exists because
// prop.Export registers the object with conn.Export, which enumerates the
// object's methods with reflect.Type.Method; any such call keeps every
// exported method of every type the program reaches, so the linker can no
// longer drop the ones nothing calls. exportProperties registers the three
// methods through a method table instead.
//
// The property declarations are prop.Map values, as prop.Export takes. A
// Prop's Callback is not supported, since its prop.Change refers to a
// prop.Properties; exportProperties rejects one.
type dbusProperties struct {
	m    prop.Map
	mut  sync.RWMutex
	conn *dbus.Conn
	path dbus.ObjectPath
}

func exportProperties(conn *dbus.Conn, path dbus.ObjectPath, props prop.Map) (*dbusProperties, error) {
	p := &dbusProperties{conn: conn, path: path}
	p.m = make(prop.Map, len(props))
	for iface, ps := range props {
		p.m[iface] = make(map[string]*prop.Prop, len(ps))
		for name, pr := range ps {
			if pr.Callback != nil {
				return nil, errors.New("dbus property " + iface + "." + name + ": Callback is not supported")
			}
			c := *pr
			// Hold each value behind a pointer, as prop.Properties does,
			// so dbus.Store can write a received value into it.
			v := reflect.New(reflect.TypeOf(pr.Value))
			v.Elem().Set(reflect.ValueOf(pr.Value))
			c.Value = v.Interface()
			p.m[iface][name] = &c
		}
	}
	err := conn.ExportMethodTable(map[string]any{
		"Get":    p.Get,
		"GetAll": p.GetAll,
		"Set":    p.Set,
	}, path, "org.freedesktop.DBus.Properties")
	if err != nil {
		return nil, err
	}
	return p, nil
}

// exportIntrospectable exports org.freedesktop.DBus.Introspectable for node at
// the path its Name gives, through a method table for the reason
// dbusProperties gives.
func exportIntrospectable(conn *dbus.Conn, node *introspect.Node) error {
	return conn.ExportMethodTable(map[string]any{
		"Introspect": introspect.NewIntrospectable(node).Introspect,
	}, dbus.ObjectPath(node.Name), "org.freedesktop.DBus.Introspectable")
}

// Get implements org.freedesktop.DBus.Properties.Get.
func (p *dbusProperties) Get(iface, property string) (dbus.Variant, *dbus.Error) {
	p.mut.RLock()
	defer p.mut.RUnlock()
	m, ok := p.m[iface]
	if !ok {
		return dbus.Variant{}, prop.ErrIfaceNotFound
	}
	pr, ok := m[property]
	if !ok {
		return dbus.Variant{}, prop.ErrPropNotFound
	}
	return dbus.MakeVariant(reflect.ValueOf(pr.Value).Elem().Interface()), nil
}

// GetAll implements org.freedesktop.DBus.Properties.GetAll.
func (p *dbusProperties) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	p.mut.RLock()
	defer p.mut.RUnlock()
	m, ok := p.m[iface]
	if !ok {
		return nil, prop.ErrIfaceNotFound
	}
	rm := make(map[string]dbus.Variant, len(m))
	for k, v := range m {
		rm[k] = dbus.MakeVariant(reflect.ValueOf(v.Value).Elem().Interface())
	}
	return rm, nil
}

// Set implements org.freedesktop.DBus.Properties.Set.
func (p *dbusProperties) Set(iface, property string, newv dbus.Variant) *dbus.Error {
	p.mut.Lock()
	defer p.mut.Unlock()
	m, ok := p.m[iface]
	if !ok {
		return prop.ErrIfaceNotFound
	}
	pr, ok := m[property]
	if !ok {
		return prop.ErrPropNotFound
	}
	if !pr.Writable {
		return prop.ErrReadOnly
	}
	if newv.Signature() != dbus.SignatureOf(pr.Value) {
		return prop.ErrInvalidArg
	}
	if err := p.set(iface, property, newv.Value()); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// SetMust sets the value of the given property and panics if the interface or
// the property name are invalid.
func (p *dbusProperties) SetMust(iface, property string, v any) {
	p.mut.Lock()
	defer p.mut.Unlock()
	if err := p.set(iface, property, v); err != nil {
		panic(err)
	}
}

// set stores v in the property and emits PropertiesChanged as its Emit says.
// p.mut must be held for writing.
func (p *dbusProperties) set(iface, property string, v any) error {
	pr := p.m[iface][property]
	if err := dbus.Store([]any{v}, pr.Value); err != nil {
		return err
	}
	switch pr.Emit {
	case prop.EmitInvalidates:
		return p.conn.Emit(p.path, "org.freedesktop.DBus.Properties.PropertiesChanged",
			iface, map[string]dbus.Variant{}, []string{property})
	case prop.EmitTrue:
		return p.conn.Emit(p.path, "org.freedesktop.DBus.Properties.PropertiesChanged",
			iface, map[string]dbus.Variant{property: dbus.MakeVariant(pr.Value)},
			[]string{})
	default:
		return nil
	}
}
