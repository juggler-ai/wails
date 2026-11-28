//go:build nobindings

package application

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

type lifecycleOnlyService struct{}

func (*lifecycleOnlyService) ServiceName() string { return "lifecycle" }

func (*lifecycleOnlyService) ServiceStartup(context.Context, ServiceOptions) error { return nil }

func (*lifecycleOnlyService) ServiceShutdown() error { return nil }

func (*lifecycleOnlyService) ServeHTTP(http.ResponseWriter, *http.Request) {}

type bindableService struct{}

func (*bindableService) ServiceStartup(context.Context, ServiceOptions) error { return nil }

func (*bindableService) Greet(name string) string { return "Hello " + name }

func TestNoBindingsAcceptsLifecycleOnlyService(t *testing.T) {
	methods, err := getMethods(&lifecycleOnlyService{})
	if err != nil {
		t.Fatalf("getMethods() error = %v", err)
	}
	if len(methods) != 0 {
		t.Fatalf("getMethods() bound %d methods, want none", len(methods))
	}
}

func TestNoBindingsRefusesServiceWithMethodsToBind(t *testing.T) {
	_, err := getMethods(&bindableService{})
	if err == nil {
		t.Fatal("getMethods() accepted a service with a method to bind")
	}
	if !strings.Contains(err.Error(), "bindableService has 1 methods to bind") {
		t.Fatalf("getMethods() error = %v, want it to count the one bindable method", err)
	}
}

// skipWithoutMethodBindings skips a test that binds service methods, which an
// application built with the nobindings tag refuses to do.
func skipWithoutMethodBindings(t *testing.T) {
	t.Helper()
	t.Skip("binds service methods, which the nobindings tag leaves out")
}
