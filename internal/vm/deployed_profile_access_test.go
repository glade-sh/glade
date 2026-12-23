package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The deployed-profile rule is captured in tests of a project without a
// namespace. A request outside a test keeps the answer of Glade 0.4.3, where
// the stock rows it held won over the file and the other rows came from it.
func TestDeployedProfileAccessOutsideTestsKeepsStockRows(t *testing.T) {
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	var profileID storage.ID
	for id, row := range org.Objects["Profile"].Records {
		if row.Fields["Name"].String == "Marketing User" {
			profileID = id
		}
	}
	machine := New(nil)
	machine.SetOrg(&org)
	actor := Object("User")
	actor.Fields["Id"] = String("005000000000091")
	actor.Fields["ProfileId"] = String(string(profileID))
	machine.executionUser = actor
	set := storage.ID(machine.profileOwnedPermissionSetID(string(profileID)))
	storage.DeployProfileObjectPermission(&org, "Marketing User", set, "Account", [6]bool{true})
	storage.DeployProfileObjectPermission(&org, "Marketing User", set, "Contact", [6]bool{})
	storage.DeployProfileObjectPermission(&org, "Marketing User", set, "Product2", [6]bool{true, true})
	storage.DeployProfileObjectPermission(&org, "Marketing User", set, "Lead", [6]bool{})
	check := func(caller string, want map[string]string) {
		t.Helper()
		for object, flags := range want {
			got := ""
			for _, method := range []string{"isAccessible", "isCreateable", "isUpdateable", "isDeletable"} {
				got += map[bool]string{true: "1", false: "0"}[machine.currentUserObjectPermission(object, method)]
			}
			if got != flags {
				t.Errorf("%s: %s = %s, want %s", caller, object, got, flags)
			}
		}
	}
	check("request", map[string]string{"Account": "1111", "Contact": "1111", "Product2": "1100", "Lead": "0000"})
	machine.testContext = &TestContext{CurrentUser: actor}
	machine.currentMethod.APIVersion = "62.0"
	check("test", map[string]string{"Account": "1000", "Contact": "0000", "Product2": "1100", "Lead": "0000"})
	machine.testContext = nil
	machine.currentMethod.APIVersion = ""

	// A row written since is no longer the file's: it counts for every caller.
	state, _ := storage.EnsureMutableObjectRecords(&org, "ObjectPermissions")
	for id, row := range state.Records {
		if row.Fields["ParentId"].ID == set && row.Fields["SobjectType"].String == "Account" {
			row = row.Clone()
			row.Fields["PermissionsEdit"] = storage.BooleanValue(true)
			state.PutRecord(id, row)
		}
	}
	org.Objects["ObjectPermissions"] = *state
	check("request after an update", map[string]string{"Account": "1010"})
}
