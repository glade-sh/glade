package soql

import (
	"reflect"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// childRelationshipOrg holds the parents and every standard object the
// generated table lists as a child of one of them.
func childRelationshipOrg(parents ...string) (storage.OrgState, []string) {
	org := storage.NewOrgState()
	var names []string
	for _, parent := range parents {
		storage.EnsureStandardObject(&org, parent)
	}
	for _, edge := range storage.StandardChildRelationships() {
		if slices.ContainsFunc(edge.Parents, func(parent string) bool { return slices.Contains(parents, parent) }) {
			storage.EnsureStandardObject(&org, edge.Child)
			if !slices.Contains(names, edge.Name) {
				names = append(names, edge.Name)
			}
		}
	}
	org.Objects["Invoice__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Invoice__c", Label: "Invoice", PluralLabel: "Invoices",
		Fields:    map[string]storage.Field{"Account__c": {APIName: "Account__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}}},
		Relations: []storage.Relationship{{Field: "Account__c", ParentObjects: []string{"Account"}, ParentRelationship: "Account__r", ChildRelationship: "Invoices__r"}},
	}}
	return org, names
}

// Resolving a child relationship reads only the catalog entries that can name
// it. It has to find what reading every entry finds.
func TestChildRelationshipFilterMatchesFullCatalog(t *testing.T) {
	org, names := childRelationshipOrg("Account", "Case")
	if len(org.Objects) < 150 || len(names) < 150 {
		t.Fatalf("%d objects and %d names, want at least 150 of each", len(org.Objects), len(names))
	}
	queries := []string{"Contacts", "contacts", "Contacts__r", "Opportunities", "Invoices__r", "invoices", "Cases", "ActivityHistories", "Histories", "NoSuchChildren", ""}
	for i := 0; i < len(names); i += len(names) / 40 {
		queries = append(queries, names[i])
	}
	found := 0
	everything := func(storage.ObjectDefinition) bool { return true }
	for _, parent := range []string{"Account", "Case"} {
		definition := org.Objects[parent].Definition
		for _, query := range queries {
			child, relation, ok := loadedChildRelationship(org, definition, query)
			wantChild, wantRelation, want := loadedChildRelationshipAmong(org, definition, query, everything)
			if ok != want || child != wantChild || !reflect.DeepEqual(relation, wantRelation) {
				t.Errorf("%s.%s = %s %+v %v, a full read finds %s %+v %v", parent, query, child, relation, ok, wantChild, wantRelation, want)
			}
			if ok {
				found++
			}
		}
	}
	if found < 30 {
		t.Errorf("only %d of the queried names resolved", found)
	}
}

func BenchmarkLoadedChildRelationship(b *testing.B) {
	org, _ := childRelationshipOrg("Account", "Contact", "Case", "User")
	definition := org.Objects["Account"].Definition
	for b.Loop() {
		loadedChildRelationship(org, definition, "Contacts")
	}
}
