package storage

import (
	"strings"
	"testing"
)

// Every catalog type spelled like a custom object's feed keeps its name.
func TestStandardFeedTypeNamesMatchCatalog(t *testing.T) {
	found := 0
	for _, stub := range standardSObjectStubPackIndex {
		if strings.HasSuffix(strings.ToLower(stub.Name), "__feed") {
			found++
			if got := NamespaceTokenName("nsx", stub.Name); got != stub.Name {
				t.Errorf("%s became %s", stub.Name, got)
			}
		}
	}
	if found == 0 {
		t.Fatal("the catalog has no __Feed type")
	}
	if got := NamespaceTokenName("nsx", "X__Feed"); got != "nsx__X__Feed" {
		t.Errorf("custom feed became %s", got)
	}
}
