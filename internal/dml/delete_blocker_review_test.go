package dml

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// blockerOrg is a parent with two cascade details. A__c restricts the delete of
// Z__c, and W__c links to the parent through two restricted lookups.
func blockerOrg() storage.OrgState {
	org := storage.NewOrgState()
	object := func(name, label, prefix string, lookups map[string]string, relations ...storage.Relationship) {
		fields := map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}
		for field, target := range lookups {
			fields[field] = storage.Field{APIName: field, Type: storage.FieldReference, ReferenceTo: []string{target}}
		}
		org.Objects[name] = storage.ObjectState{
			Definition: storage.ObjectDefinition{APIName: name, PluralLabel: label, KeyPrefix: prefix, Fields: fields, Relations: relations},
			Records:    map[storage.ID]storage.Record{},
		}
	}
	lookup := func(field, parent string, cascade bool) storage.Relationship {
		return storage.Relationship{Field: field, ParentObjects: []string{parent}, CascadeDelete: cascade, RestrictedDelete: !cascade}
	}
	object("P__c", "Ps", "a00", nil)
	object("A__c", "As", "a01", map[string]string{"P__c": "P__c", "Z__c": "Z__c"}, lookup("P__c", "P__c", true), lookup("Z__c", "Z__c", false))
	object("Z__c", "Zs", "a02", map[string]string{"P__c": "P__c"}, lookup("P__c", "P__c", true))
	object("W__c", "Ws", "a03", map[string]string{"One__c": "P__c", "Two__c": "P__c"}, lookup("One__c", "P__c", false), lookup("Two__c", "P__c", false))
	return org
}

func TestRestrictedDeleteNamesEachBlockerOnce(t *testing.T) {
	for _, tc := range []struct {
		name            string
		readable, early bool
		parent          bool
		cascade         bool
		want            string
	}{
		{"detail deleted earlier", true, false, true, true, "associated with the following as.: child\n"},
		{"two fields of one record", true, false, true, false, "associated with the following ws.: child\n"},
		{"caller cannot read the blocker", false, false, true, false, "W__c records reference it"},
		{"caller cannot read the parent", true, false, false, false, "W__c records reference it"},
		{"Apex before API 50", true, true, true, false, "W__c records reference it"},
	} {
		org := blockerOrg()
		engine := NewEngine(&org)
		engine.BlockerReadable = func(object string, _ storage.Record) bool { return tc.readable && (tc.parent || object != "P__c") }
		insert := func(object string, fields map[string]storage.Value) storage.ID {
			fields["Name"] = storage.StringValue("child")
			result := engine.Insert([]storage.Record{{Object: object, Fields: fields}})[0]
			if !result.Success {
				t.Fatal(result)
			}
			return result.ID
		}
		parent := insert("P__c", map[string]storage.Value{})
		if tc.cascade {
			z := insert("Z__c", map[string]storage.Value{"P__c": storage.IDValue(parent)})
			insert("A__c", map[string]storage.Value{"P__c": storage.IDValue(parent), "Z__c": storage.IDValue(z)})
		} else {
			insert("W__c", map[string]storage.Value{"One__c": storage.IDValue(parent), "Two__c": storage.IDValue(parent)})
		}
		engine.EarlierRefusalsOnly = tc.early
		result := engine.Delete([]storage.Record{{Object: "P__c", ID: parent}})[0]
		if result.Success || !strings.Contains(result.Error, tc.want) {
			t.Errorf("%s: %+v", tc.name, result)
		}
	}
}
