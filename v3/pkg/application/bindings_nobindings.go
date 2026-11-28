//go:build nobindings

package application

import (
	"fmt"
	"net/http"
	"reflect"
)

// internalServiceInterfaces are the interfaces whose methods
// internalServiceMethods names: what a service may implement without having
// anything to bind.
var internalServiceInterfaces = []reflect.Type{
	reflect.TypeFor[ServiceName](),
	reflect.TypeFor[ServiceStartup](),
	reflect.TypeFor[ServiceShutdown](),
	reflect.TypeFor[http.Handler](),
}

// bindMethods binds nothing: an application built with the nobindings tag
// calls no Go methods from the frontend, and leaving method lookup out lets
// the linker drop the exported methods the program never calls. A service
// that still has methods to bind is refused rather than left silently
// unreachable. It is counted without looking methods up, by subtracting the
// internal service interfaces it implements from its method count.
func bindMethods(namedValue reflect.Value, packagePath, typeName string) ([]*BoundMethod, error) {
	ptrType := namedValue.Type()
	bindable := ptrType.NumMethod()
	for _, internal := range internalServiceInterfaces {
		if ptrType.Implements(internal) {
			bindable--
		}
	}
	if bindable > 0 {
		return nil, fmt.Errorf("%s.%s has %d methods to bind, but the application was built with the nobindings tag", packagePath, typeName, bindable)
	}
	return nil, nil
}
