package vm

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSyntheticRecordAccessMatchesFullPermissionScan(t *testing.T) {
	org := recordAccessPlatformSeed().Clone()
	var profile storage.ID
	for id, row := range org.Objects["Profile"].Records {
		if row.Fields["Name"].String == "Minimum Access - Salesforce" {
			profile = id
			break
		}
	}
	if profile == "" {
		t.Fatal("missing restricted profile")
	}
	actor := org.Objects["User"].Records[storage.ID(storage.DefaultUserID)].Clone()
	actor.ID = "005000000000091"
	actor.Fields["ProfileId"] = storage.IDValue(profile)
	org.Objects["User"].Records[actor.ID] = actor
	const target storage.ID = "001000000000091"
	org.Objects["Account"].Records[target] = storage.Record{
		ID: target, Object: "Account", System: storage.SystemFields{OwnerID: actor.ID},
	}
	query := "select RecordId, HasReadAccess from UserRecordAccess where UserId='" + string(actor.ID) + "'"
	fields := []string{"RecordId", "HasReadAccess"}
	newMachine := func() *VM {
		clone := org.Clone()
		machine := New(nil)
		machine.SetOrg(&clone)
		machine.EnableTestContext()
		return machine
	}
	wantMachine, gotMachine := newMachine(), newMachine()
	if indexSyntheticGrantParents(&org) == nil {
		t.Fatal("expected index for platform seed")
	}
	for _, principal := range []storage.Record{actor, org.Objects["User"].Records[storage.ID(storage.DefaultUserID)]} {
		for _, machine := range []*VM{wantMachine, gotMachine} {
			machine.SetCurrentUser(principal)
			machine.testContext.CurrentUser = machine.executionUser
		}
		for _, read := range []bool{false, true} {
			for _, machine := range []*VM{wantMachine, gotMachine} {
				const grant storage.ID = "110000000000091"
				machine.Org.Objects["ObjectPermissions"].Records[grant] = storage.Record{
					ID: grant, Object: "ObjectPermissions",
					Fields: map[string]storage.Value{
						"ParentId": storage.IDValue(profile), "SobjectType": storage.StringValue("Account"),
						"PermissionsRead": storage.BooleanValue(read),
					},
				}
			}
			want := wantMachine.buildSyntheticUserRecordAccess(read, query, fields, nil, nil)
			got := gotMachine.orgWithSyntheticUserRecordAccess(read, query, fields, nil)
			wantRows := want.Objects["UserRecordAccess"].Records
			if len(wantRows) == 0 || !reflect.DeepEqual(wantRows, got.Objects["UserRecordAccess"].Records) {
				t.Fatalf("synthetic rows differ from full permission scan with read=%t", read)
			}
			if gotMachine.syntheticGrantParents != nil {
				t.Fatal("permission row index retained after synthetic query")
			}
		}
	}
}

func TestSyntheticGrantParentsKeepsAmbiguousCandidates(t *testing.T) {
	org := storage.NewOrgState()
	rows := map[storage.ID]storage.Record{
		"a": {Fields: map[string]storage.Value{
			"ParentId": storage.StringValue("parent"), "sobjecttype": storage.StringValue("Account"),
			"SOBJECTTYPE": storage.StringValue("Contact"),
		}},
		"b": {Fields: map[string]storage.Value{
			"ParentId": storage.IDValue("parent"), "SObjectType": storage.StringValue("Account"),
		}},
	}
	org.Objects["ObjectPermissions"] = storage.ObjectState{Records: rows}
	index := indexSyntheticGrantParents(&org)
	if index == nil || !index.mayMatch("account", "parent") || !index.mayMatch("CONTACT", "parent") ||
		index.mayMatch("Contact", "another") || !index.mayMatch("ns__Thing__c", "parent") {
		t.Fatal("incorrect permission candidates for mixed spellings")
	}
	rows["a"].Fields["SOBJECTTYPE"] = storage.StringValue("Key")
	if indexSyntheticGrantParents(&org) != nil {
		t.Fatal("Unicode object type must retain folded scan")
	}
	delete(rows, "a")
	rows["b"].Fields["PARENTID"] = storage.IDValue("other")
	delete(rows["b"].Fields, "ParentId")
	if indexSyntheticGrantParents(&org) != nil {
		t.Fatal("folded parent key must retain full scan")
	}
}
