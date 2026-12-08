package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func TestUserModeTypeofDeniedBranchOrderRepeats(t *testing.T) {
	const profileID = "00e000000000701"
	org := storage.NewOrgState()
	org.Objects["Profile"] = storage.ObjectState{Records: map[storage.ID]storage.Record{
		profileID: {ID: profileID, Object: "Profile", Fields: map[string]storage.Value{"Name": storage.StringValue("TYPEOF permission probe")}},
	}}
	objectPermissions := make(map[storage.ID]storage.Record)
	fieldPermissions := make(map[storage.ID]storage.Record)
	for i, object := range []string{"Account", "Opportunity"} {
		org.Objects[object] = storage.ObjectState{Definition: storage.ObjectDefinition{
			APIName: object,
			Fields: map[string]storage.Field{
				"Restricted__c": {APIName: "Restricted__c", Type: storage.FieldString},
			},
		}}
		objectPermissions[storage.ID(fmt.Sprintf("110%012d", i+1))] = storage.Record{Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(profileID), "SObjectType": storage.StringValue(object), "PermissionsRead": storage.BooleanValue(true),
		}}
		fieldPermissions[storage.ID(fmt.Sprintf("0FP%012d", i+1))] = storage.Record{Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(profileID), "SObjectType": storage.StringValue(object),
			"Field": storage.StringValue(object + ".Restricted__c"), "PermissionsRead": storage.BooleanValue(false),
		}}
	}
	org.Objects["ObjectPermissions"] = storage.ObjectState{Records: objectPermissions}
	org.Objects["FieldPermissions"] = storage.ObjectState{Records: fieldPermissions}

	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	machine.testContext.RunAsDepth = 1
	user := Object("User")
	user.Fields["Id"] = String("005000000000701")
	user.Fields["ProfileId"] = String(profileID)
	machine.testContext.CurrentUser = user
	machine.currentMethod.APIVersion = "67.0"

	// The native one-branch denial is covered by user_mode_inaccessible_shapes.
	// For multiple denied branches adopt the source order of the select list.
	for _, order := range [][2]string{{"Opportunity", "Account"}, {"Account", "Opportunity"}} {
		query, err := soql.Parse(fmt.Sprintf(
			"SELECT Id, TYPEOF What WHEN %s THEN Restricted__c WHEN %s THEN Restricted__c END FROM Task WITH USER_MODE",
			order[0], order[1],
		))
		if err != nil {
			t.Fatal(err)
		}
		want := soql.MissingColumnMessage("Restricted__c", order[0])
		for round := range 32 {
			err, covered := machine.userModeAccessScanError(query, "Task", false)
			thrown, ok := err.(*apexThrowError)
			if !covered || !ok {
				t.Fatalf("repeat %d: no TYPEOF denial from access scan: %v", round+1, err)
			}
			if got := thrown.value.Fields["message"]; got.Kind != ValueString || got.Text != want {
				t.Fatalf("repeat %d: denial %q, want %q", round+1, got.Text, want)
			}
		}
	}
}
