package apextest

import "testing"

// x instanceof Iterable, Iterable<String>, Iterable<Account> and
// Iterable<Object> on a class that is not Iterable, two that are, an
// Iterator-only class, and Object values holding a List, a Set, a Map, a
// String and null; in anonymous Apex and in a named test.
func TestInstanceofIterableErasureNativeConformance(t *testing.T) {
	compareRouteRows(t, "instanceof_iterable_erasure", []string{"60.0", "62.0", "64.0", "66.0", "68.0"})
}
