package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func hydrationVM(namespace string, lookups int) *VM {
	definition := storage.ObjectDefinition{APIName: "Visit__c", Fields: map[string]storage.Field{}}
	for i := range lookups {
		field := fmt.Sprintf("Site%d__c", i)
		definition.Fields[field] = storage.Field{APIName: field, Type: storage.FieldReference, ReferenceTo: []string{"Account"}}
		definition.Relations = append(definition.Relations, storage.Relationship{Field: field, ParentObjects: []string{"Account"}, ParentRelationship: fmt.Sprintf("Site%d__r", i)})
	}
	org := testDataOrg()
	org.Namespace = namespace
	org.Objects["Visit__c"] = storage.ObjectState{Definition: definition}
	machine := New(nil)
	machine.SetOrg(&org)
	return machine
}

// Most rows hold no parent. Such a row must not cost a list of spellings for
// each lookup of its object.
func TestRowWithoutParentsListsNoSpellings(t *testing.T) {
	const lookups = 60
	machine := hydrationVM("", lookups)
	row := Object("Visit__c")
	row.Fields["Name"] = String("one")
	machine.hydrateParentLookupFieldsWithStoredValues(row, false)
	if allocations := testing.AllocsPerRun(50, func() { machine.hydrateParentLookupFieldsWithStoredValues(row, false) }); allocations > lookups/2 {
		t.Fatalf("a row without parents allocates %.0f times for %d lookups", allocations, lookups)
	}
	if len(row.Fields) != 1 {
		t.Fatalf("fields = %v", row.Fields)
	}
}

func TestParentGivesItsLookupOnlyUnderOneSpelling(t *testing.T) {
	const id = "001000000000001AAA"
	parent := Object("Account")
	parent.Fields["Id"] = platformScalar("Id", id)
	for name, want := range map[string]struct {
		parents []string
		filled  bool
	}{
		"one":        {[]string{"Site1__r"}, true},
		"two":        {[]string{"Site1__r", "ns__Site1__r"}, false},
		"other name": {[]string{"ns__Site1__r"}, false},
	} {
		machine := hydrationVM("ns", 3)
		row := Object("Visit__c")
		for _, name := range want.parents {
			row.Fields[name] = parent
		}
		machine.hydrateParentLookupFieldsWithStoredValues(row, false)
		lookup, filled := row.Fields["Site1__c"]
		if filled != want.filled || filled && lookup.Fields["value"].Text != id {
			t.Errorf("%s: Site1__c = %#v, %v", name, lookup, filled)
		}
	}
}
