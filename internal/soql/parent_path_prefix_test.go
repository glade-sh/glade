package soql

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A prefixed field of the parent is not the field of that name on the object
// itself. Both can stand in one select list, and each has its own value.
func TestPrefixedParentFieldIsNotTheFieldOfTheObject(t *testing.T) {
	org := storage.NewOrgState()
	org.Namespace = "pkg"
	org.Objects["Account"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Account",
		Fields: map[string]storage.Field{
			"Id":           {APIName: "Id", Type: storage.FieldID},
			"ParentId":     {APIName: "ParentId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
			"pkg__Size__c": {APIName: "pkg__Size__c", Type: storage.FieldString},
		},
		Relations: []storage.Relationship{{Field: "ParentId", ParentObjects: []string{"Account"}, ParentRelationship: "Parent"}},
	}}
	account := org.Objects["Account"]
	account.SetRecords(map[storage.ID]storage.Record{
		"001000000000001": {ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{"pkg__Size__c": storage.StringValue("large")}},
		"001000000000002": {ID: "001000000000002", Object: "Account", Fields: map[string]storage.Value{
			"pkg__Size__c": storage.StringValue("small"), "ParentId": storage.IDValue("001000000000001")}},
	})
	org.Objects["Account"] = account
	for _, path := range []string{"Parent.pkg__Size__c", "Parent.Size__c"} {
		query, err := Parse("SELECT Id, pkg__Size__c, " + path + " FROM Account WHERE Parent.pkg__Size__c = 'large'")
		if err != nil {
			t.Fatal(err)
		}
		if err := ValidateReferences(org, org.Objects["Account"].Definition, query); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		result, err := Execute(org, query)
		if err != nil || len(result.Records) != 1 {
			t.Fatalf("%s: %d rows, %v", path, len(result.Records), err)
		}
	}
	definition := org.Objects["Account"].Definition
	if name, ok := storage.ResolveQueryFieldName(&storage.OrgState{Namespace: "pkg"}, definition, "Parent.pkg__Size__c"); ok {
		t.Errorf("the path to the parent reads %s of the object", name)
	}
	// v0.5.4, measured in a project with a namespace, inline and with
	// Database.query: on a custom object "No such column", on a standard object
	// an unknown package field that reads null, never the object's own.
	if name, ok := storage.ResolveQueryFieldName(&storage.OrgState{Namespace: "pkg"}, definition, "other__Size__c"); ok {
		t.Errorf("a plain name under another prefix reads %s of the object", name)
	}
}
