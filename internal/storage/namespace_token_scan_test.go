package storage

import (
	"strings"
	"testing"
)

// hasNamespaceToken is defined by the first and last "__" of a name. The
// single forward scan must agree with that definition on every short name.
func TestHasNamespaceTokenMatchesFirstAndLastSeparator(t *testing.T) {
	reference := func(name string) bool {
		idx := strings.Index(name, "__")
		suffix := strings.LastIndex(name, "__")
		return idx > 0 && idx < suffix
	}
	alphabet := []byte{'a', '_', 'c'}
	var walk func(prefix []byte, depth int)
	walk = func(prefix []byte, depth int) {
		name := string(prefix)
		if got, want := hasNamespaceToken(name), reference(name); got != want {
			t.Fatalf("hasNamespaceToken(%q) = %t, want %t", name, got, want)
		}
		if depth == 0 {
			return
		}
		for _, c := range alphabet {
			walk(append(prefix, c), depth-1)
		}
	}
	walk(nil, 9)
	for _, name := range []string{"ns__Field__c", "Field__c", "__Field__c", "ns__Obj__r", "a___c", "Name", "ns__Location__Latitude__s"} {
		if got, want := hasNamespaceToken(name), reference(name); got != want {
			t.Fatalf("hasNamespaceToken(%q) = %t, want %t", name, got, want)
		}
	}
}
