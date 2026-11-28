//go:build !nobindings

package application

import "testing"

// skipWithoutMethodBindings skips a test that binds service methods when the
// application is built with the nobindings tag; this build binds them.
func skipWithoutMethodBindings(*testing.T) {}
