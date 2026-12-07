package vm

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// ensureAsyncObjects leaves the same org as applying freshly built definitions
// one by one, for an empty org and for one that already holds a partial object.
func TestEnsureAsyncObjectsMatchesFreshDefinitions(t *testing.T) {
	orgs := map[string]func() *storage.OrgState{
		"empty": func() *storage.OrgState { return &storage.OrgState{} },
		"partial": func() *storage.OrgState {
			return &storage.OrgState{Objects: map[string]storage.ObjectState{
				"AsyncApexJob": {Definition: storage.ObjectDefinition{APIName: "AsyncApexJob", Fields: map[string]storage.Field{
					"Id": {APIName: "Id", Type: storage.FieldID},
				}}},
				"Profile": {Definition: storage.ObjectDefinition{APIName: "Profile"}},
			}}
		},
	}
	for name, build := range orgs {
		t.Run(name, func(t *testing.T) {
			want := build()
			for _, definition := range asyncObjectDefinitions() {
				ensureObject(want, definition)
			}
			got := build()
			machine := New(nil)
			machine.Org = got
			machine.ensureAsyncObjects()
			if !reflect.DeepEqual(got.Objects, want.Objects) {
				t.Fatalf("ensureAsyncObjects objects differ from fresh definitions")
			}
			machine.ensureAsyncObjects()
			if !reflect.DeepEqual(got.Objects, want.Objects) {
				t.Fatalf("second ensureAsyncObjects changed the org")
			}
		})
	}
}

// The shared definitions are read-only: an org never holds their maps.
func TestEnsureAsyncObjectsDoesNotShareTemplateMaps(t *testing.T) {
	org := &storage.OrgState{}
	machine := New(nil)
	machine.Org = org
	machine.ensureAsyncObjects()
	for _, definition := range asyncObjectDefinitionTemplates() {
		object := org.Objects[definition.APIName]
		object.Definition.Fields["Probe__c"] = storage.Field{APIName: "Probe__c", Type: storage.FieldString}
	}
	for _, definition := range asyncObjectDefinitionTemplates() {
		if _, shared := definition.Fields["Probe__c"]; shared {
			t.Fatalf("%s template shares its field map with an org", definition.APIName)
		}
	}
	if !reflect.DeepEqual(asyncObjectDefinitionTemplates(), asyncObjectDefinitions()) {
		t.Fatal("shared async object definitions differ from fresh ones")
	}
}

// Every test context calls ensureAsyncObjects. On a complete org it must not
// rebuild the definitions.
func TestEnsureAsyncObjectsCompleteOrgDoesNotAllocate(t *testing.T) {
	org := &storage.OrgState{}
	machine := New(nil)
	machine.Org = org
	machine.ensureAsyncObjects()
	if allocs := testing.AllocsPerRun(100, machine.ensureAsyncObjects); allocs != 0 {
		t.Fatalf("ensureAsyncObjects on a complete org allocated %.0f times, want 0", allocs)
	}
}
