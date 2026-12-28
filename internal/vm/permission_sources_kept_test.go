package vm

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// withoutPermissionSourceChecks is for tests that count allocations: checking a
// kept answer allocates.
func withoutPermissionSourceChecks() (restore func()) {
	previous := verifyPermissionSources
	verifyPermissionSources = false
	return func() { verifyPermissionSources = previous }
}

const (
	keptUser  = "005000000000001AAA"
	keptOther = "005000000000002AAA"
)

func keptSourcesMachine() *VM {
	org := storage.NewOrgState()
	machine := New(nil)
	machine.SetOrg(&org)
	machine.executionUser = Object("User")
	machine.executionUser.Fields["Id"] = String(keptUser)
	machine.executionUser.Fields["ProfileId"] = String("00e000000000001AAA")
	for _, set := range []string{"0PS000000000001AAA", "0PS000000000002AAA", "0PS000000000003AAA"} {
		keptPut(machine, "PermissionSet", set, nil)
	}
	keptPut(machine, "PermissionSetAssignment", "0Pa000000000001AAA", keptAssignment(keptUser, "0PS000000000001AAA", ""))
	return machine
}

func keptPut(machine *VM, object, id string, fields map[string]storage.Value) {
	state := machine.Org.Objects[object]
	state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: object, Fields: fields})
	machine.Org.Objects[object] = state
}

func keptAssignment(user, set, group string) map[string]storage.Value {
	fields := map[string]storage.Value{"AssigneeId": storage.IDValue(storage.ID(user)), "PermissionSetId": storage.IDValue(storage.ID(set))}
	if group != "" {
		fields["PermissionSetGroupId"] = storage.IDValue(storage.ID(group))
	}
	return fields
}

func keptSets(machine *VM, user string) string {
	var sets []string
	for _, source := range machine.assignedPermissionSources(user, false) {
		text := strings.TrimSuffix(strings.TrimPrefix(source.ID, "0PS00000000000"), "AAA")
		if len(source.Mutes) != 0 {
			text += "-muted"
		}
		sets = append(sets, text)
	}
	slices.Sort(sets)
	return strings.Join(sets, " ")
}

func TestPermissionSetsOfAUserAreReadOnce(t *testing.T) {
	machine := keptSourcesMachine()
	first := machine.assignedPermissionSources(keptUser, false)
	again := machine.assignedPermissionSources(keptUser, false)
	if len(first) != 1 || len(again) != 1 || &first[0] != &again[0] {
		t.Fatalf("the rows were read again: %v, %v", first, again)
	}
	if grown := append(first, permissionGrantSource{ID: "x"}); len(grown) != 2 || keptSets(machine, keptUser) != "1" {
		t.Fatal("a caller changed the kept answer")
	}
}

// NATIVE activity_assignment_expiry/org.tsv:3-5 istest 62.0,67.0,68.0.
// The same set can reach the user by two assignments with different dates.
func TestAssignedPermissionFollowsClock(t *testing.T) {
	machine := keptSourcesMachine()
	keptPut(machine, "Profile", stringField(machine.executionUser, "ProfileId"), map[string]storage.Value{
		"Name": storage.StringValue("Minimum Access - Salesforce"),
	})
	const set, group = "0PS000000000001AAA", "0PG000000000001AAA"
	const permission = "PermissionsEditTask"
	keptPut(machine, "PermissionSet", set, map[string]storage.Value{permission: storage.BooleanValue(true)})
	direct := keptAssignment(keptUser, set, "")
	direct["ExpirationDate"] = storage.DateTimeValue("2030-01-02T00:00:00Z")
	keptPut(machine, "PermissionSetAssignment", "0Pa000000000001AAA", direct)
	keptPut(machine, "PermissionSetGroup", group, nil)
	keptPut(machine, "PermissionSetGroupComponent", "0PC000000000001AAA", map[string]storage.Value{
		"PermissionSetGroupId": storage.IDValue(group), "PermissionSetId": storage.IDValue(set),
	})
	grouped := keptAssignment(keptUser, "", group)
	grouped["ExpirationDate"] = storage.DateTimeValue("2030-01-04T00:00:00Z")
	keptPut(machine, "PermissionSetAssignment", "0Pa000000000002AAA", grouped)
	check := func(day int, want bool) {
		t.Helper()
		machine.fakeNow = time.Date(2030, 1, day, 12, 0, 0, 0, time.UTC)
		if got := machine.currentUserHasAnyPermission(permission); got != want {
			t.Errorf("day %d: permission %t, want %t", day, got, want)
		}
	}
	check(5, true) // A project without permission files keeps its old lookup.
	sets := machine.Org.Objects["PermissionSet"]
	sets.Definition.Metadata = map[string]string{storage.ProjectPermissionFiles: "true"}
	machine.Org.Objects["PermissionSet"] = sets
	check(1, true)
	check(3, true)
	check(5, false)
	check(1, true)
}

func TestKeptPermissionSetsFollowTheRows(t *testing.T) {
	machine := keptSourcesMachine()
	check := func(step, want string) {
		t.Helper()
		for range 2 {
			if got := keptSets(machine, keptUser); got != want {
				t.Fatalf("%s: sets %q, want %q", step, got, want)
			}
		}
		key := machine.describeSObjectCacheKey("Account").PermissionSets
		if sets := strings.Fields(want); len(sets) != 0 && !strings.Contains(key, "0ps00000000000"+strings.TrimSuffix(sets[0], "-muted")+"aaa") || len(sets) == 0 && key != "" {
			t.Fatalf("%s: the describe key holds %q", step, key)
		}
	}
	check("one assignment", "1")
	keptPut(machine, "PermissionSetAssignment", "0Pa000000000002AAA", keptAssignment(keptUser, "0PS000000000002AAA", ""))
	check("a second one", "1 2")
	keptPut(machine, "PermissionSetAssignment", "0Pa000000000002AAA", keptAssignment(keptOther, "0PS000000000002AAA", ""))
	check("moved to another user", "1")
	if got := keptSets(machine, keptOther); got != "2" {
		t.Fatalf("the other user has %q", got)
	}
	check("asked for again", "1")

	const group = "0PG000000000001AAA"
	keptPut(machine, "PermissionSetGroup", group, nil)
	keptPut(machine, "PermissionSetAssignment", "0Pa000000000001AAA", keptAssignment(keptUser, "", group))
	check("a group without members", "")
	keptPut(machine, "PermissionSetGroupComponent", "0PC000000000001AAA", map[string]storage.Value{
		"PermissionSetGroupId": storage.IDValue(group), "PermissionSetId": storage.IDValue("0PS000000000003AAA"),
	})
	check("a member", "3")
	keptPut(machine, "PermissionSetGroupComponent", "0PC000000000002AAA", map[string]storage.Value{
		"PermissionSetGroupId": storage.IDValue(group), "PermissionSetId": storage.IDValue("0QM000000000001AAA"),
	})
	keptPut(machine, "MutingPermissionSet", "0QM000000000001AAA", nil)
	check("the group is muted", "3-muted")
	keptPut(machine, "PermissionSetGroup", group, map[string]storage.Value{storage.ActivationRequiredField: storage.BooleanValue(true)})
	check("the group waits for an activation", "")
	keptPut(machine, "PermissionSetAssignment", "0Pa000000000001AAA", keptAssignment(keptUser, "0PS000000000001AAA", ""))
	check("a plain assignment again", "1")
	keptPut(machine, "PermissionSet", "0PS000000000001AAA", map[string]storage.Value{storage.ActivationRequiredField: storage.BooleanValue(true)})
	check("the set waits for an activation", "")
	keptPut(machine, "SessionPermSetActivation", "0Pj000000000001AAA", map[string]storage.Value{
		"UserId": storage.IDValue(keptUser), "PermissionSetId": storage.IDValue("0PS000000000001AAA"),
	})
	check("a session activates the set", "1")
	machine.currentAsyncKind = "Queueable"
	check("a job runs in no session", "")
	machine.currentAsyncKind = ""
	machine.futureBodyDepth++
	check("nor does the body of a future", "")
	machine.futureBodyDepth--
	check("the session again", "1")
	keptPut(machine, "SessionPermSetActivation", "0Pj000000000001AAA", map[string]storage.Value{
		"UserId": storage.IDValue(keptOther), "PermissionSetId": storage.IDValue("0PS000000000001AAA"),
	})
	check("the session of another user", "")
	keptPut(machine, "PermissionSet", "0PS000000000001AAA", nil)
	state := machine.Org.Objects["PermissionSetAssignment"]
	state.DeleteRecord("0Pa000000000001AAA")
	machine.Org.Objects["PermissionSetAssignment"] = state
	check("no assignment", "")
}

// An assignment a test makes for its own user is in force only in a runAs block
// entered afterwards (permset_in_test). The kept answer belongs to one block.
func TestKeptPermissionSetsBelongToTheRunAsBlock(t *testing.T) {
	machine := keptSourcesMachine()
	machine.EnableTestContext()
	machine.testContext.CurrentUser = machine.executionUser
	check := func(step, want string) {
		t.Helper()
		for range 2 {
			if got := keptSets(machine, keptUser); got != want {
				t.Fatalf("%s: sets %q, want %q", step, got, want)
			}
		}
	}
	enter := func() func() {
		leave := machine.beginRunAsPermissionFrame(keptUser)
		machine.testContext.RunAsDepth++
		return func() {
			machine.testContext.RunAsDepth--
			leave()
		}
	}
	check("before", "1")
	assignment := storage.Record{ID: "0Pa000000000003AAA", Object: "PermissionSetAssignment", TestAssigned: true, Fields: keptAssignment(keptUser, "0PS000000000003AAA", "")}
	state := machine.Org.Objects["PermissionSetAssignment"]
	state.PutRecord(assignment.ID, assignment)
	machine.Org.Objects["PermissionSetAssignment"] = state
	check("made by the test", "1")
	leave := enter()
	check("in a block entered afterwards", "1 3")
	leave()
	check("after the block", "1")
	machine.permAssignAll = true
	check("in a job of the test", "1 3")
	machine.permAssignAll = false
	check("after the job", "1")
	machine.testContext.CurrentUser = Object("User")
	machine.testContext.CurrentUser.Fields["Id"] = String(keptOther)
	check("asked by another user", "1 3")
}
