package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE internal/apextest/testdata/conformance/cascade_delete_lookups/org.tsv:10-13 CasRows.contacts istest 50.0, 62.0, 67.0, 68.0
func TestAccountCascadeClearsAndRestoresContactLookups(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Contact")
	engine := NewEngine(&org)
	insert := func(object string, fields map[string]storage.Value) storage.ID {
		t.Helper()
		result := engine.Insert([]storage.Record{{Object: object, Fields: fields}})[0]
		if !result.Success {
			t.Fatal(result.Error)
		}
		return result.ID
	}
	account := insert("Account", map[string]storage.Value{"Name": storage.StringValue("owner")})
	contact := func(name string, manager storage.ID) storage.ID {
		fields := map[string]storage.Value{"AccountId": storage.IDValue(account), "LastName": storage.StringValue(name)}
		if manager != "" {
			fields["ReportsToId"] = storage.IDValue(manager)
		}
		return insert("Contact", fields)
	}
	first := contact("first", "")
	second := contact("second", "")
	if result := engine.Update([]storage.Record{{Object: "Contact", ID: first, Fields: map[string]storage.Value{"ReportsToId": storage.IDValue(second)}}})[0]; !result.Success {
		t.Fatal(result.Error)
	}
	third := contact("third", first)
	outside := insert("Contact", map[string]storage.Value{"LastName": storage.StringValue("outside"), "ReportsToId": storage.IDValue(first)})
	check := func(deleted bool) {
		t.Helper()
		if other := org.Objects["Contact"].Records[outside]; other.System.IsDeleted || other.Fields["ReportsToId"].ID != first {
			t.Fatal("changed a contact outside the cascade")
		}
		for id, manager := range map[storage.ID]storage.ID{first: second, second: "", third: first} {
			row := org.Objects["Contact"].Records[id]
			if row.System.IsDeleted != deleted || row.Fields["AccountId"].ID != account {
				t.Fatal("cascade changed the owning account or left the wrong delete state")
			}
			if deleted {
				manager = ""
			}
			if row.Fields["ReportsToId"].ID != manager {
				t.Errorf("wrong ReportsToId on %s, deleted=%t", row.Fields["LastName"].String, deleted)
			}
		}
	}
	input := []storage.Record{{Object: "Account", ID: account}}
	check(false)
	if result := engine.Delete(input)[0]; !result.Success {
		t.Fatal(result.Error)
	}
	check(true)
	if result := engine.Undelete(input)[0]; !result.Success {
		t.Fatal(result.Error)
	}
	check(false)
}

// An optional self lookup between siblings follows their shared master.
func TestCascadeRestoresSiblingLookupByRelationship(t *testing.T) {
	org := testOrg()
	org.Objects["Part__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "Part__c", KeyPrefix: "a09",
		Fields: map[string]storage.Field{
			"Container__c": {APIName: "Container__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
			"Next__c":      {APIName: "Next__c", Type: storage.FieldReference, ReferenceTo: []string{"Part__c"}},
		},
		Relations: []storage.Relationship{
			{Field: "Container__c", ParentObjects: []string{"Account"}, CascadeDelete: true},
			{Field: "Next__c", ParentObjects: []string{"Part__c"}},
		},
	}, Records: map[storage.ID]storage.Record{}}
	e := NewEngine(&org)
	insert := func(object string, fields map[string]storage.Value) storage.ID {
		t.Helper()
		result := e.Insert([]storage.Record{{Object: object, Fields: fields}})[0]
		if !result.Success {
			t.Fatal(result.Error)
		}
		return result.ID
	}
	parent := insert("Account", map[string]storage.Value{"Name": storage.StringValue("owner")})
	first := insert("Part__c", map[string]storage.Value{"Container__c": storage.IDValue(parent)})
	second := insert("Part__c", map[string]storage.Value{"Container__c": storage.IDValue(parent), "Next__c": storage.IDValue(first)})
	outside := insert("Part__c", map[string]storage.Value{"Next__c": storage.IDValue(first)})
	input := []storage.Record{{Object: "Account", ID: parent}}
	if result := e.Delete(input)[0]; !result.Success {
		t.Fatal(result.Error)
	}
	parts := org.Objects["Part__c"].Records
	if !parts[second].System.IsDeleted || parts[second].Fields["Next__c"].ID != "" {
		t.Error("lookup to a sibling survived the cascade")
	}
	if parts[outside].System.IsDeleted || parts[outside].Fields["Next__c"].ID != first {
		t.Error("changed a record outside the cascade")
	}
	if result := e.Undelete(input)[0]; !result.Success {
		t.Fatal(result.Error)
	}
	if row := org.Objects["Part__c"].Records[second]; row.System.IsDeleted || row.Fields["Next__c"].ID != first {
		t.Error("undelete did not restore the sibling lookup")
	}
}

// NATIVE opportunity_partner/org.tsv:18-22 and cascade_delete_lookups/org.tsv:10-13.
func TestSiblingLookupLeavesManagedLinksToTheirOwner(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		create, update, want bool
	}{
		{"managed", false, false, false},
		{"assigned at creation", true, false, true},
		{"assigned on update", false, true, true},
		{"editable", true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			relation := storage.Relationship{Field: "Link__c", ParentObjects: []string{"Part__c"}}
			def := storage.ObjectDefinition{APIName: "Part__c", Fields: map[string]storage.Field{
				relation.Field: {APIName: relation.Field, Type: storage.FieldReference, Createable: storage.BoolFlag(tc.create), Updateable: storage.BoolFlag(tc.update)},
			}}
			if got := siblingLookup(def, relation); got != tc.want {
				t.Fatalf("implicit sibling lookup = %t, want %t", got, tc.want)
			}
		})
	}
}
