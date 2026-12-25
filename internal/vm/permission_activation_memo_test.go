package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func init() { verifyActivationAbsent = true }

// A kept answer that a permission row lacks the activation flag does not
// outlive a write of the row: through the store, or into its map in place
// under the exact or another spelling.
func TestPermissionActivationAnswerFollowsRowWrites(t *testing.T) {
	const set = storage.ID("0PS000000000001AAA")
	const group = storage.ID("0PG000000000001AAA")
	org := storage.NewOrgState()
	table := func(name string, id storage.ID, fields map[string]storage.Value) {
		state := storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name}}
		state.SetRecords(map[storage.ID]storage.Record{id: {ID: id, Object: name, Fields: fields}})
		org.Objects[name] = state
	}
	table("PermissionSet", set, map[string]storage.Value{"Name": storage.StringValue("a"), "Label": storage.StringValue("a")})
	table("PermissionSetGroup", group, map[string]storage.Value{"DeveloperName": storage.StringValue("g")})
	machine := &VM{Org: &org}
	bySet := storage.Record{Fields: map[string]storage.Value{"PermissionSetId": storage.IDValue(set)}}
	byGroup := storage.Record{Fields: map[string]storage.Value{"PermissionSetId": storage.IDValue(set), "PermissionSetGroupId": storage.IDValue(group)}}
	check := func(step string, assignment storage.Record, want bool) {
		t.Helper()
		for range 2 {
			if got := machine.permissionAssignmentRequiresActivation(assignment); got != want {
				t.Fatalf("%s: %v, want %v", step, got, want)
			}
		}
		if got := storage.PermissionAssignmentRequiresActivation(&org, assignment); got != want {
			t.Fatalf("%s: storage answers %v, want %v", step, got, want)
		}
	}
	// The content check notes a row written in place when the counter is asked. The
	// answer is right all the same: the flag adds a field, and the number of
	// fields is part of the key.
	checkNoted := func(step string, assignment storage.Record, want bool) {
		t.Helper()
		if faults := storage.RecordsTokenFaultsIn(func() { check(step, assignment, want) }); len(faults) != 1 {
			t.Fatalf("%s: the content check noted %q, want the row written in place", step, faults)
		}
	}
	check("no flag", bySet, false)
	check("no flag on the group", byGroup, false)
	if len(machine.activationAbsent) != 2 {
		t.Fatalf("kept %d answers, want 2", len(machine.activationAbsent))
	}
	row := org.Objects["PermissionSet"].Records[set]
	row.Fields[storage.ActivationRequiredField] = storage.BooleanValue(true)
	check("exact spelling written in place", bySet, true)
	check("the group does not follow its set", byGroup, false)
	row.Fields[storage.ActivationRequiredField] = storage.BooleanValue(false)
	check("cleared in place", bySet, false)
	delete(row.Fields, storage.ActivationRequiredField)
	check("removed in place", bySet, false)
	row.Fields["hasactivationrequired"] = storage.BooleanValue(true)
	checkNoted("another spelling written in place", bySet, true)
	row.Fields["hasactivationrequired"] = storage.StringValue("true")
	checkNoted("text is not the flag", bySet, false)

	groups := org.Objects["PermissionSetGroup"]
	groups.PutRecord(group, storage.Record{ID: group, Object: "PermissionSetGroup", Fields: map[string]storage.Value{"HASACTIVATIONREQUIRED": storage.BooleanValue(true)}})
	org.Objects["PermissionSetGroup"] = groups
	check("the group row replaced by one of the same size", byGroup, true)
	groups.PutRecord(group, storage.Record{ID: group, Object: "PermissionSetGroup", Fields: map[string]storage.Value{"DeveloperName": storage.StringValue("g")}})
	org.Objects["PermissionSetGroup"] = groups
	check("and replaced back", byGroup, false)
	groups.DeleteRecord(group)
	org.Objects["PermissionSetGroup"] = groups
	check("the group row deleted", byGroup, false)
}
