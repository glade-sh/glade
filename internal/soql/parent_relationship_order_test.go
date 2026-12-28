package soql

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Lookups that match one relationship name come in the order of their names.
// No captured row shows which one Salesforce takes.
func TestParentRelationshipsComeInOneOrder(t *testing.T) {
	definition := storage.ObjectDefinition{APIName: "Trip__c", Fields: map[string]storage.Field{}}
	for name, target := range map[string]string{"c__Host__c": "Contact", "a__Host__c": "Account", "d__Host__c": "User", "b__Host__c": "Lead", "Guest__c": "Contact"} {
		definition.Fields[name] = storage.Field{APIName: name, Type: storage.FieldReference, ReferenceTo: []string{target}}
	}
	want := []string{"a__Host__c", "b__Host__c", "c__Host__c", "d__Host__c"}
	for range 500 {
		got := matchingParentRelations(&storage.OrgState{}, definition, "Host__r")
		if len(got) != len(want) {
			t.Fatalf("%d relationships, want %d", len(got), len(want))
		}
		for i := range want {
			if got[i].Field != want[i] {
				t.Fatalf("relationship %d is %s, want %s", i, got[i].Field, want[i])
			}
		}
	}
}

func TestReferenceFieldInAnotherCaseHasOneAnswer(t *testing.T) {
	definition := storage.ObjectDefinition{APIName: "Trip__c", Fields: map[string]storage.Field{}}
	for _, name := range []string{"host__C", "Host__c", "hOST__c"} {
		definition.Fields[name] = storage.Field{APIName: name, Type: storage.FieldReference, ReferenceTo: []string{"Contact"}}
	}
	for range 500 {
		if field, ok := fieldDefinitionsForReferenceField(definition, "HOST__c"); !ok || field.APIName != "Host__c" {
			t.Fatalf("HOST__c = %q, %v", field.APIName, ok)
		}
	}
}
