package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestInactiveActivityAssignments(t *testing.T) {
	for _, state := range []string{"expired", "revoked"} {
		t.Run(state, func(t *testing.T) {
			machine := objectDenialRouteVM(t, "67.0")
			org := machine.Org
			sets := org.Objects["PermissionSet"]
			sets.Definition.Metadata = map[string]string{storage.ProjectPermissionFiles: "true"}
			org.Objects["PermissionSet"] = sets
			user := storage.ID(machine.currentUserID())
			generator := storage.NewRuntimeIDGeneratorForOrg(org)
			put := func(object string, fields map[string]storage.Value) storage.ID {
				t.Helper()
				storage.EnsureStandardObject(org, object)
				rows := org.Objects[object]
				if rows.Records == nil {
					rows.SetRecords(make(map[storage.ID]storage.Record))
				}
				id, err := generator.NextUnoccupied(object, rows.Records)
				if err != nil {
					t.Fatal(err)
				}
				rows.PutRecord(id, storage.Record{Object: object, ID: id, Fields: fields})
				org.Objects[object] = rows
				return id
			}
			set := put("PermissionSet", map[string]storage.Value{
				"PermissionsEditTask":  storage.BooleanValue(true),
				"PermissionsEditEvent": storage.BooleanValue(true),
			})
			fields := map[string]storage.Value{"AssigneeId": storage.IDValue(user), "PermissionSetId": storage.IDValue(set)}
			if state == "expired" {
				fields["ExpirationDate"] = storage.DateTimeValue("2000-01-01T00:00:00Z")
			} else {
				fields["IsRevoked"] = storage.BooleanValue(true)
			}
			put("PermissionSetAssignment", fields)
			program, err := CompileAnonymous(`
System.assertEquals(false, Task.SObjectType.getDescribe().isCreateable(), 'Task');
System.assertEquals(false, Event.SObjectType.getDescribe().isCreateable(), 'Event');
`)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
