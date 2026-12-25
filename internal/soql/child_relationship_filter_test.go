package soql

import (
	"reflect"
	"runtime"
	"slices"
	"strings"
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
			wantChild, wantRelation, want := loadedChildRelationshipAmong(org, definition, query, "", everything)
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

// In an org with a frozen schema the search looks at the objects that may have
// a relationship of the name, and finds what a full search finds.
func TestChildRelationshipWordsMatchFullSearch(t *testing.T) {
	defer storage.SetNameVerification(false)()
	org, names := childRelationshipOrg("Account", "Case")
	for name, relation := range map[string]string{"ns__Visit__c": "ns__Visits", "Plan__c": "ns__Plans__r", "Tour__c": "Two__Part__r", "Rest__c": "R", "Place__c": "Plätze", "Loop__c": "Loops__r__r", "Inner__c": ""} {
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name, Label: strings.TrimSuffix(name, "__c"),
			Fields:    map[string]storage.Field{"Account__c": {APIName: "Account__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}}},
			Relations: []storage.Relationship{{Field: "Account__c", ParentObjects: []string{"Account"}, ParentRelationship: "Account__r", ChildRelationship: relation}},
		}}
	}
	inner := org.Objects["Inner__c"]
	inner.Definition.PluralLabel = "_Internals" // names the relationship that declares no name
	org.Objects["Inner__c"] = inner
	storage.KeepOrgDefinitionNames(&org)
	defer runtime.KeepAlive(&org)
	queries := []string{"Contacts", "contacts__r", "Visits", "Visits__r", "visits__R", "ns__Visits__r", "ns__visits", "Plans", "Plans__r", "ns__Plans__r", "other__Plans__r",
		"Part__r", "Two__Part__r", "Two__Part", "R", "r", "ns__r", "R__r", "Plätze", "PLÄTZE", "Places", "Rests", "Tours", "Invoices", "ns__Invoices__r", "ns", "", "__r", "NoSuchChildren",
		"ns___Internals", "_Internals", "_Internals__r", "Loops__r", "Loops__r__r", "ns__Loops__r"}
	for i := 0; i < len(names); i += len(names) / 60 {
		queries = append(queries, names[i], strings.ToUpper(names[i]), names[i]+"__r")
	}
	definition, found := org.Objects["Account"].Definition, 0
	org.Namespace = "ns"
	if child, _, _ := loadedChildRelationship(org, definition, "ns___Internals"); child != "Inner__c" {
		t.Errorf("ns___Internals = %q, want Inner__c", child)
	}
	for _, namespace := range []string{"", "ns", "r"} {
		org.Namespace = namespace
		for _, query := range queries {
			child, relation, ok := loadedChildRelationship(org, definition, query)
			wantChild, wantRelation, want := loadedChildRelationshipAmong(org, definition, query, "", standardChildrenNaming(namespace, query, ""))
			if ok != want || child != wantChild || !reflect.DeepEqual(relation, wantRelation) {
				t.Errorf("namespace %q: %s = %s %+v %v, a full search finds %s %+v %v", namespace, query, child, relation, ok, wantChild, wantRelation, want)
			}
			if ok {
				found++
			}
		}
	}
	if found < 100 {
		t.Errorf("only %d of the names resolved", found)
	}
	looked := 0
	for _, object := range org.Objects {
		if mayNameChild(&object.Definition, queriedChildWord("", "Contacts")) {
			looked++
		}
	}
	if looked == 0 || looked > len(org.Objects)/10 {
		t.Errorf("the search for Contacts looks at %d of %d objects", looked, len(org.Objects))
	}
}

func BenchmarkLoadedChildRelationshipFrozenSchema(b *testing.B) {
	org, _ := childRelationshipOrg("Account", "Contact", "Case", "User")
	storage.KeepOrgDefinitionNames(&org)
	defer runtime.KeepAlive(&org)
	definition := org.Objects["Account"].Definition
	for b.Loop() {
		loadedChildRelationship(org, definition, "Contacts")
	}
}

func BenchmarkLoadedChildRelationship(b *testing.B) {
	org, _ := childRelationshipOrg("Account", "Contact", "Case", "User")
	definition := org.Objects["Account"].Definition
	for b.Loop() {
		loadedChildRelationship(org, definition, "Contacts")
	}
}
