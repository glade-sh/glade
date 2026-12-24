package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A user whose role is above the role of a master's owner edits the master,
// and through it the detail, when the master grants access that way.
//
// NATIVE user-record-access-detail internal/apextest/testdata/conformance/user_record_access_detail/org.tsv OaAboveTest istest 50.0,62.0,67.0,68.0
func TestControlledDetailRoleHierarchy(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		machine := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
		const above, below = "00E000000000001", "00E000000000002"
		machine.Org.Objects["UserRole"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "UserRole"}, Records: map[storage.ID]storage.Record{
			above: {ID: above, Object: "UserRole", Fields: map[string]storage.Value{}},
			below: {ID: below, Object: "UserRole", Fields: map[string]storage.Value{"ParentRoleId": storage.IDValue(above)}},
		}}
		users := machine.Org.Objects["User"]
		for actor, role := range map[string]storage.ID{"U1": above, "U2": below} {
			id := storage.ID(junctionMatrixUsers[actor])
			record := users.Records[id]
			record.Fields["UserRoleId"] = storage.IDValue(role)
			users.Records[id] = record
		}
		machine.Org.Objects["User"] = users
		if enabled {
			state := machine.Org.Objects["SecondParent__c"]
			state.Definition.Metadata = map[string]string{"gladeHierarchyAccess": "true"}
			machine.Org.Objects["SecondParent__c"] = state
		}
		detail := machine.Org.Objects["Widget__c"].Records["a00000000000001"]
		read, write, ok := machine.controlledDetailAccess("Widget__c", detail, junctionMatrixUsers["U1"])
		// Without the project's word the earlier answer stands: Salesforce
		// lets a custom object turn the hierarchy off.
		if ok != enabled || read != enabled || write != enabled {
			t.Errorf("hierarchy access %v: read %v, write %v, applies %v", enabled, read, write, ok)
		}
	}
}

// An external user follows the external model of the master, whatever the
// internal model gives, and a pass over many records gives the same answers.
//
// NATIVE portal-detail-access internal/apextest/testdata/conformance/portal_detail_access/declared/org.tsv XeCcBTest,XePcBTest,XeGuBTest istest 50.0,62.0,67.0,68.0
func TestControlledDetailExternalUser(t *testing.T) {
	tests := []struct {
		userType, internal, external string
		read, write, ok              bool
	}{
		{"Standard", "ReadWrite", "Private", true, true, true},
		{"CspLitePortal", "ReadWrite", "Private", false, false, true},
		{"PowerCustomerSuccess", "ReadWrite", "Private", false, false, true},
		{"PowerPartner", "ReadWrite", "Private", false, false, true},
		{"PowerPartner", "ReadWrite", "", false, false, true},
		{"CspLitePortal", "ReadWrite", "Read", true, false, true},
		{"CspLitePortal", "ReadWrite", "ReadWrite", true, true, true},
		{"CspLitePortal", "Read", "Private", false, false, true},
		{"Guest", "ReadWrite", "ReadWrite", false, false, true},
		// No row for this user type: the answer stays that of 0.5.0.
		{"CustomerSuccess", "ReadWrite", "ReadWrite", false, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.userType+"/"+tc.internal+"/"+tc.external, func(t *testing.T) {
			machine := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
			widgets := machine.Org.Objects["Widget__c"]
			for _, name := range []string{"First__c", "Second__c"} {
				field := widgets.Definition.Fields[name]
				field.WriteRequiresMasterRead = false
				widgets.Definition.Fields[name] = field
			}
			// U1 owns the first master and has no share of the second.
			master := machine.Org.Objects["SecondParent__c"]
			master.Definition.SharingModel, master.Definition.ExternalSharingModel = tc.internal, tc.external
			machine.Org.Objects["SecondParent__c"] = master
			users := machine.Org.Objects["User"]
			users.Records[storage.ID(junctionMatrixUsers["U1"])].Fields["UserType"] = storage.StringValue(tc.userType)
			detail := widgets.Records["a00000000000001"]
			check := func(route string) {
				t.Helper()
				read, write, ok := machine.controlledDetailAccess("Widget__c", detail, junctionMatrixUsers["U1"])
				if read != tc.read || write != tc.write || ok != tc.ok {
					t.Errorf("%s: read %v, write %v, applies %v; want %v, %v, %v", route, read, write, ok, tc.read, tc.write, tc.ok)
				}
			}
			check("single")
			end := machine.beginRecordAccessPass()
			check("pass")
			check("pass, again")
			end()
			if machine.recordAccess != nil {
				t.Error("the pass outlives its statement")
			}
		})
	}
}

// Shares written between two statements count in the next one.
func TestRecordAccessPassEndsWithItsStatement(t *testing.T) {
	machine := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
	detail := machine.Org.Objects["Widget__c"].Records["a00000000000001"]
	readable := func() bool {
		defer machine.beginRecordAccessPass()()
		read, _, _ := machine.controlledDetailAccess("Widget__c", detail, junctionMatrixUsers["U1"])
		return read
	}
	if readable() {
		t.Fatal("detail of a private master is readable without a share")
	}
	shares := machine.Org.Objects["SecondParent__Share"]
	shares.Records["a13000000009999"] = storage.Record{ID: "a13000000009999", Object: "SecondParent__Share", Fields: map[string]storage.Value{
		"ParentId": storage.IDValue("a12000000000001"), "UserOrGroupId": storage.IDValue(storage.ID(junctionMatrixUsers["U1"])), "AccessLevel": storage.StringValue("Read")}}
	machine.Org.Objects["SecondParent__Share"] = shares
	if !readable() {
		t.Fatal("a new share does not count in the next statement")
	}
}
