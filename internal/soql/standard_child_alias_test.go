package soql

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A name with a custom suffix can stand for a standard relationship. The walk
// over all objects that finds it serves the check and the query behind it.
func TestStandardChildAliasSharesTheChildOfTheQuery(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Contact")
	cache := NewExecutionCache()
	var none *ExecutionCache
	for _, name := range []string{"Contacts__r", "Contacts", "Pieces__r"} {
		want := name == "Contacts__r"
		if got := none.StandardChildAlias(org, "Account", name); got != want {
			t.Errorf("without a cache %s is an alias: %t, want %t", name, got, want)
		}
		for range 2 {
			if got := cache.StandardChildAlias(org, "account", name); got != want {
				t.Errorf("%s is an alias: %t, want %t", name, got, want)
			}
		}
	}
	if len(cache.childRelationships) != 1 {
		t.Errorf("%d kept children, want only the one the org has", len(cache.childRelationships))
	}
	parent := org.Objects["Account"].Definition
	child, relation, ok := childRelationshipCached(org, parent, "Contacts__r", &childRelationshipQueryCache{execution: cache})
	wantChild, wantRelation, wantOK := childRelationship(org, parent, "Contacts__r")
	if child != wantChild || relation.Field != wantRelation.Field || ok != wantOK || len(cache.childRelationships) != 1 {
		t.Errorf("the query reads %s.%s %t from %d kept children, want %s.%s %t from one", child, relation.Field, ok, len(cache.childRelationships), wantChild, wantRelation.Field, wantOK)
	}
}
