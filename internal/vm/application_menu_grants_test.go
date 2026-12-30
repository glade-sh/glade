package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestAppMenuRevokedAssignment(t *testing.T) {
	org := stripInaccessibleTestOrg()
	reader := stripInaccessibleTestUser()
	const app storage.ID = "02u000000000001"
	const perm storage.ID = "0PS000000000001"
	const row storage.ID = "0DS000000000001"
	storage.EnsureStandardObject(&org, "AppMenuItem")
	org.Metadata.ApplicationMenuGrants = map[storage.ID][]storage.ID{app: {perm}}
	menu := org.Objects["AppMenuItem"]
	menu.SetRecords(map[storage.ID]storage.Record{row: {ID: row, Object: "AppMenuItem", Fields: map[string]storage.Value{"Type": storage.StringValue("TabSet"), "ApplicationId": storage.IDValue(app)}}})
	org.Objects["AppMenuItem"] = menu
	assignment := map[string]storage.Value{"AssigneeId": storage.IDValue(storage.ID(reader.Fields["Id"].Text)), "PermissionSetId": storage.IDValue(perm)}
	org.Objects["PermissionSetAssignment"] = storage.ObjectState{Records: map[storage.ID]storage.Record{"subject": {Fields: assignment}}}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	machine.testContext.RunAsDepth = 1
	machine.testContext.CurrentUser = reader
	for want := 1; want >= 0; want-- {
		assignment["IsRevoked"] = storage.BooleanValue(want == 0)
		if got := len(machine.CurrentUserPermissionSetIDs()); got != want {
			t.Fatalf("active grants = %d, want %d", got, want)
		}
		program, err := CompileAnonymousWithOptions(fmt.Sprintf(`System.assertEquals(%d,[SELECT Id FROM AppMenuItem WHERE Type='TabSet' WITH SYSTEM_MODE].size()); System.assertEquals(%d,[SELECT COUNT() FROM AppMenuItem WHERE Type='TabSet' WITH SYSTEM_MODE]);`, want, want), CompileOptions{APIVersion: "62.0"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
	}
}

// A mute takes the app and the tab away from its own group only: a set that another
// assignment gives directly still shows them.
// NATIVE apextest/testdata/conformance/muted_setup_access/org.tsv user_MsShut istest 49.0, 50.0, 67.0
func TestAppMenuAndTabsFollowTheMute(t *testing.T) {
	const app, set, mute, group storage.ID = "02u000000000001", "0PS000000000001", "0QM000000000001", "0PG000000000001"
	for _, test := range []struct {
		name          string
		muted, direct bool
		want          int
	}{{"group", false, false, 1}, {"muted", true, false, 0}, {"muted, and assigned directly", true, true, 1}} {
		t.Run(test.name, func(t *testing.T) {
			org := stripInaccessibleTestOrg()
			reader := stripInaccessibleTestUser()
			put := func(object string, id storage.ID, fields map[string]storage.Value) {
				storage.EnsureStandardObject(&org, object)
				state := org.Objects[object]
				state.PutRecord(id, storage.Record{ID: id, Object: object, Fields: fields})
				org.Objects[object] = state
			}
			org.Metadata.ApplicationMenuGrants = map[storage.ID][]storage.ID{storage.IDIdentityKey(app): {storage.IDIdentityKey(set), storage.IDIdentityKey(mute)}}
			put("AppMenuItem", "0DS000000000001", map[string]storage.Value{"Type": storage.StringValue("TabSet"), "ApplicationId": storage.IDValue(app)})
			put("PermissionSet", set, map[string]storage.Value{"Name": storage.StringValue("Member")})
			put("PermissionSetGroup", group, map[string]storage.Value{"DeveloperName": storage.StringValue("Group")})
			put("PermissionSetGroupComponent", "0PM000000000001", map[string]storage.Value{"PermissionSetGroupId": storage.IDValue(group), "PermissionSetId": storage.IDValue(set)})
			if test.muted {
				put("MutingPermissionSet", mute, map[string]storage.Value{"DeveloperName": storage.StringValue("Mute")})
				put("PermissionSetGroupComponent", "0PM000000000002", map[string]storage.Value{"PermissionSetGroupId": storage.IDValue(group), "PermissionSetId": storage.IDValue(mute)})
			}
			for id, parent := range map[storage.ID]storage.ID{"01r000000000001": set, "01r000000000002": mute} {
				put("PermissionSetTabSetting", id, map[string]storage.Value{"ParentId": storage.IDValue(parent), "Name": storage.StringValue("MsTab"), "Visibility": storage.StringValue("DefaultOn")})
			}
			user := storage.IDValue(storage.ID(reader.Fields["Id"].Text))
			put("PermissionSetAssignment", "0Pa000000000001", map[string]storage.Value{"AssigneeId": user, "PermissionSetGroupId": storage.IDValue(group)})
			if test.direct {
				put("PermissionSetAssignment", "0Pa000000000002", map[string]storage.Value{"AssigneeId": user, "PermissionSetId": storage.IDValue(set)})
			}
			machine := New(nil)
			machine.SetOrg(&org)
			machine.EnableTestContext()
			machine.testContext.RunAsDepth = 1
			machine.testContext.CurrentUser = reader
			program, err := CompileAnonymousWithOptions(fmt.Sprintf(`System.assertEquals(%d,[SELECT Id FROM AppMenuItem WHERE Type='TabSet' WITH SYSTEM_MODE].size());`, test.want), CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Error(err)
			}
			if tabs := visibleTabs(&org, machine.assignedPermissionSources(machine.currentUserID())); len(tabs) != test.want {
				t.Errorf("tabs %v, want %d", tabs, test.want)
			}
		})
	}
}
