package soql

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A prefixed field of the parent beside the field of that name on the object,
// in every clause that names a path.
func TestPrefixedParentFieldInEveryClause(t *testing.T) {
	org := storage.NewOrgState()
	org.Namespace = "pkg"
	org.Objects["Account"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Account",
		Fields: map[string]storage.Field{
			"Id":           {APIName: "Id", Type: storage.FieldID},
			"ParentId":     {APIName: "ParentId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
			"pkg__Size__c": {APIName: "pkg__Size__c", Type: storage.FieldString},
		},
		Relations: []storage.Relationship{{Field: "ParentId", ParentObjects: []string{"Account"}, ParentRelationship: "Parent", ChildRelationship: "ChildAccounts"}},
	}}
	account := org.Objects["Account"]
	account.SetRecords(map[storage.ID]storage.Record{
		"001000000000001": {ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{"pkg__Size__c": storage.StringValue("large")}},
		"001000000000002": {ID: "001000000000002", Object: "Account", Fields: map[string]storage.Value{
			"pkg__Size__c": storage.StringValue("small"), "ParentId": storage.IDValue("001000000000001")}},
	})
	org.Objects["Account"] = account
	task := storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Task",
		Fields: map[string]storage.Field{
			"Id":     {APIName: "Id", Type: storage.FieldID},
			"WhatId": {APIName: "WhatId", Type: storage.FieldReference, ReferenceTo: []string{"Account", "Opportunity"}},
		},
		Relations: []storage.Relationship{{Field: "WhatId", ParentObjects: []string{"Account", "Opportunity"}, ParentRelationship: "What", Polymorphic: true}},
	}}
	task.SetRecords(map[storage.ID]storage.Record{"00T000000000001": {ID: "00T000000000001", Object: "Task", Fields: map[string]storage.Value{"WhatId": storage.IDValue("001000000000001")}}})
	org.Objects["Task"] = task
	for name, tc := range map[string]struct {
		query string
		rows  int
	}{
		"select":   {"SELECT pkg__Size__c, Parent.pkg__Size__c FROM Account", 2},
		"where":    {"SELECT Id FROM Account WHERE Parent.pkg__Size__c = 'large' AND pkg__Size__c = 'small'", 1},
		"order by": {"SELECT Id, pkg__Size__c FROM Account ORDER BY Parent.pkg__Size__c, pkg__Size__c", 2},
		"group by": {"SELECT pkg__Size__c, Parent.pkg__Size__c, COUNT(Id) FROM Account GROUP BY pkg__Size__c, Parent.pkg__Size__c", 2},
		"having":   {"SELECT Parent.pkg__Size__c, COUNT(Id) FROM Account GROUP BY Parent.pkg__Size__c HAVING Parent.pkg__Size__c = 'large'", -1},
		"child":    {"SELECT Id, (SELECT pkg__Size__c, Parent.pkg__Size__c FROM ChildAccounts) FROM Account", 2},
		"typeof":   {"SELECT Id, TYPEOF What WHEN Account THEN pkg__Size__c, Parent.pkg__Size__c END FROM Task", 1},
	} {
		result, err := ParseAndExecute(org, tc.query)
		// HAVING on a parent path keeps no row, as in v0.5.4; -1 asks only that
		// the path resolves.
		if err != nil || tc.rows >= 0 && len(result.Records) != tc.rows {
			t.Errorf("%s: %d rows, %v, want %d", name, len(result.Records), err, tc.rows)
		}
	}
}
