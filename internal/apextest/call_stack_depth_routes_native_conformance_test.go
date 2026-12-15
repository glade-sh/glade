package apextest

import (
	"path/filepath"
	"testing"
)

// Recursion by static method, instance method, constructor chain, interface
// dispatch, inner class and trigger re-entry, in anonymous Apex and in named
// tests. Every captured row is compared. The boundary and the fault
// text come from the rows only.
func TestCallStackDepthRoutesNativeConformance(t *testing.T) {
	apis := []string{"62.0", "67.0"}
	// The running user has no grant on the probe object's fields: the named
	// tests run, anonymous Apex does not compile.
	t.Run("ungranted", func(t *testing.T) {
		compareRouteRows(t, "call_stack_depth_routes", []string{"62.0", "63.0", "64.0", "65.0", "66.0", "67.0"})
	})
	// The same trigger and constructor classes with a permission set that
	// grants the fields to the running user.
	t.Run("granted", func(t *testing.T) {
		compareRouteRows(t, "call_stack_depth_granted_routes", apis, func(root string) {
			writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [CapDepthProbeR2]\n")
		})
	})
}
