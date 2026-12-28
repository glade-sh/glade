package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestOwnerRuleGroupMemberScans(t *testing.T) {
	m := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
	const source, inner, target storage.ID = "00G000000000001", "00G000000000002", "00G000000000003"
	reader := junctionMatrixUsers["U1"]
	groups := storage.NewObjectState(storage.ObjectDefinition{APIName: "Group"})
	for id, name := range map[storage.ID]string{source: "Owners", inner: "Nested", target: "Readers"} {
		groups.PutRecord(id, storage.Record{ID: id, Object: "Group", Fields: map[string]storage.Value{"DeveloperName": storage.StringValue(name), "Type": storage.StringValue("Regular")}})
	}
	m.Org.Objects["Group"] = groups
	members := storage.NewObjectState(storage.ObjectDefinition{APIName: "GroupMember"})
	add := func(n int, group, who storage.ID) {
		id := storage.ID(fmt.Sprintf("011%012d", n))
		members.PutRecord(id, storage.Record{ID: id, Object: "GroupMember", Fields: map[string]storage.Value{"GroupId": storage.IDValue(group), "UserOrGroupId": storage.IDValue(who)}})
	}
	add(1, target, storage.ID(reader))
	add(2, source, inner)
	add(3, inner, source)
	owner := func(i int) storage.ID { return storage.ID(fmt.Sprintf("005%012d", 1000+i)) }
	for i := 0; i < 100; i += 2 {
		add(i+10, inner, owner(i))
	}
	m.Org.Objects["GroupMember"] = members
	const object = "SecondParent__c"
	m.Org.Metadata.SharingRules = []storage.SharingRuleTarget{{Object: object, Owner: true, Kind: "group", Name: "Readers", FromKind: "group", FromName: "Owners", Level: "Read"}}
	check := func(enabled, first bool) {
		t.Helper()
		defer m.beginRecordAccessPass()()
		grants := m.recordGrantsOf(object, reader)
		for i := range 100 {
			answer := m.ownerRuleLevel(grants, owner(i))
			want := enabled && i%2 == 0 && (i != 0 || first)
			if !answer.known || (answer.level == recordRead) != want {
				t.Fatalf("owner %d: %+v, want read %v", i, answer, want)
			}
		}
		if n := m.recordAccess.groupMemberScans; n != 1 {
			t.Errorf("scanned GroupMember %d times, want 1", n)
		}
	}
	check(true, true)
	members.DeleteRecord("011000000000010")
	check(true, false)
	g := groups.Records[source]
	g.System.IsDeleted = true
	groups.PutRecord(source, g)
	// No live source leaves membership unknown.
	func() {
		defer m.beginRecordAccessPass()()
		if m.ownerRuleLevel(m.recordGrantsOf(object, reader), owner(2)).known {
			t.Error("deleted group still resolves")
		}
	}()
	g.System.IsDeleted = false
	groups.PutRecord(source, g)
	// A manager in the source is unknown until the hierarchy changes.
	recordGrantRoles(m)
	add(5, inner, storage.ID(junctionMatrixUsers["U2"]))
	checkRole := func(known bool) {
		t.Helper()
		defer m.beginRecordAccessPass()()
		answer := m.ownerRuleLevel(m.recordGrantsOf(object, reader), storage.ID(reader))
		if answer.known != known || answer.level != recordNone {
			t.Errorf("manager: %+v, want known %v", answer, known)
		}
	}
	checkRole(false)
	users := m.Org.Objects["User"]
	member := users.Records[storage.ID(junctionMatrixUsers["U2"])]
	users.PutRecord(member.ID, storage.Record{ID: member.ID, Object: "User"})
	checkRole(true)
	users.PutRecord(member.ID, member)
	checkRole(false)
	roles := m.Org.Objects["UserRole"]
	roles.DeleteRecord("00E000000000002")
	checkRole(true)
	members.DeleteRecord("011000000000001")
	check(false, false)
}
