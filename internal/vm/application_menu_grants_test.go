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
		if got := len(machine.CurrentUserActivePermissionSetIDs()); got != want {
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
