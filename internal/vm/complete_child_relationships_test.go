package vm

import (
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// uncoveredShapes are orgs the generated child relationship filter does not
// answer for.
func uncoveredShapes() map[string]storage.OrgState {
	namespaced := shapedLazyOrg([]string{"MultiCurrency"})
	namespaced.Namespace = "pkg"
	unknown := shapedLazyOrg([]string{"PersonAccounts"})
	unknown.Features = append(slices.Clone(unknown.Features), "SomethingNew")
	return map[string]storage.OrgState{"namespace": namespaced, "unknown feature": unknown}
}

// Reading a field that is not set on a record asks for a child relationship of
// that name. The test methods of one run ask the same org, so none of them has
// to install every standard object to learn that there is none.
func TestUnsetFieldsKeepUncoveredOrgsLazy(t *testing.T) {
	for name, org := range uncoveredShapes() {
		t.Run(name, func(t *testing.T) {
			base, template := describeSharePrimedBaseWithOrg(t, org)
			for i := range 3 {
				machine := describeShareClone(base, template)
				for _, field := range []string{"Nonsense__r", "Status__c", "NoSuchField", "Phone"} {
					if got, ok := machine.jsonSObjectChildRelationshipType("Account", field); ok {
						t.Fatalf("Account.%s = %s, want no child relationship", field, got)
					}
				}
				if !machine.Org.LazyStandardSpreadEnabled() {
					t.Fatalf("clone %d installed every standard object", i)
				}
			}
		})
	}
}

// The relationships of a run's complete org are those that a test method finds
// after it installed every standard object itself.
func TestSharedChildRelationshipsMatchACompleteOrg(t *testing.T) {
	for name, org := range uncoveredShapes() {
		t.Run(name, func(t *testing.T) {
			base, template := describeSharePrimedBaseWithOrg(t, org)
			machine := describeShareClone(base, template)
			complete := template.CloneRuntimeOrg()
			storage.MaterializeStandardObjectSpread(&complete)
			completeVM := New(nil)
			completeVM.SetOrg(&complete)
			var parents []string
			for parent := range complete.Objects {
				parents = append(parents, parent)
			}
			sort.Strings(parents)
			real, misses := 0, 0
			for _, parent := range parents {
				index := completeVM.buildJSONSObjectChildRelationshipTypeIndex(parent)
				keys := []string{"nonsense__r", "name", "id", strings.ToLower(parent) + "s"}
				for alias := range index {
					keys = append(keys, alias, alias+"x", "pkg__"+alias)
				}
				for _, key := range keys {
					_, want := index[key]
					if lacks := machine.completeSpreadLacks(parent, key); lacks == want {
						t.Fatalf("%s.%s: the shared answer is lacks=%v, a complete org has it: %v", parent, key, lacks, want)
					}
					if want {
						real++
					} else {
						misses++
					}
				}
			}
			if real < 1000 || misses < 1000 {
				t.Fatalf("checked %d relationships and %d misses", real, misses)
			}
			if !machine.Org.LazyStandardSpreadEnabled() {
				t.Error("asking installed every standard object")
			}
			// A name that exists still takes the way it took.
			for _, key := range []string{"contacts", "cases", "notes", "opportunities"} {
				want, wantOK := completeVM.jsonSObjectChildRelationshipType("Account", key)
				got, ok := describeShareClone(base, template).jsonSObjectChildRelationshipType("Account", key)
				if got != want || ok != wantOK {
					t.Errorf("Account.%s = %q %v, want %q %v", key, got, ok, want, wantOK)
				}
			}
		})
	}
}

// An org whose schema changed after the run began has no shared answer.
func TestChangedSchemaHasNoSharedChildRelationships(t *testing.T) {
	org := uncoveredShapes()["namespace"]
	base, template := describeSharePrimedBaseWithOrg(t, org)
	machine := describeShareClone(base, template)
	if !machine.completeSpreadLacks("Account", "nonsense__r") {
		t.Fatal("setup: the frozen org should answer")
	}
	machine.Org.ClearRuntimeSchemaStamp()
	if machine.completeSpreadLacks("Account", "nonsense__r") {
		t.Error("a changed org took the run's answer")
	}
}
