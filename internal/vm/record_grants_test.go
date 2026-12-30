package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A detail is hidden only when every grant on its master is known to give the
// user nothing. Rows of the grants that are followed are in
// TestGrantedMasterDetailMatchesNative of internal/apextest.
func TestRecordGrantsNotFollowed(t *testing.T) {
	user := junctionMatrixUsers["U1"]
	const group, inner = storage.ID("00G000000000001"), storage.ID("00G000000000002")
	value := storage.StringValue
	groups := func(machine *VM, kinds map[storage.ID]string, members map[storage.ID]storage.ID) {
		state := storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Group"}, Records: map[storage.ID]storage.Record{}}
		for id, kind := range kinds {
			state.Records[id] = storage.Record{ID: id, Object: "Group", Fields: map[string]storage.Value{"Type": value(kind), "DeveloperName": value("G" + string(id[14:]))}}
		}
		machine.Org.Objects["Group"] = state
		rows := storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "GroupMember"}, Records: map[storage.ID]storage.Record{}}
		for in, of := range members {
			id := "011" + in[3:]
			rows.Records[id] = storage.Record{ID: id, Object: "GroupMember", Fields: map[string]storage.Value{"GroupId": storage.IDValue(in), "UserOrGroupId": storage.IDValue(of)}}
		}
		machine.Org.Objects["GroupMember"] = rows
	}
	share := func(machine *VM, recipient storage.ID, level string) {
		shares := machine.Org.Objects["SecondParent__Share"]
		shares.Records["a13000000009999"] = storage.Record{ID: "a13000000009999", Object: "SecondParent__Share", Fields: map[string]storage.Value{
			"ParentId": storage.IDValue("a12000000000001"), "UserOrGroupId": storage.IDValue(recipient), "AccessLevel": value(level)}}
		machine.Org.Objects["SecondParent__Share"] = shares
	}
	owner := func(machine *VM, id storage.ID) {
		state := machine.Org.Objects["SecondParent__c"]
		record := state.Records["a12000000000001"]
		record.System.OwnerID = id
		state.Records["a12000000000001"] = record
		machine.Org.Objects["SecondParent__c"] = state
	}
	external := func(machine *VM, userType string) {
		machine.Org.Objects["User"].Records[storage.ID(user)].Fields["UserType"] = value(userType)
	}
	ownerRule := func(machine *VM) {
		state := machine.Org.Objects["SecondParent__c"]
		state.Definition.OwnerSharingRules = []storage.OwnerSharingRule{{Name: "R", SourceGroup: "G1", TargetGroup: "G2", AccessLevel: "Read"}}
		machine.Org.Objects["SecondParent__c"] = state
		machine.Org.Metadata.SharingRules = []storage.SharingRuleTarget{{Object: "SecondParent__c", Owner: true, Kind: "group", Name: "G2"}}
	}
	roles := recordGrantRoles
	rule := func(kind, name string) func(*VM) {
		return func(machine *VM) {
			machine.Org.Metadata.SharingRules = []storage.SharingRuleTarget{{Object: "SecondParent__c", Kind: kind, Name: name}}
		}
	}
	tests := []struct {
		name            string
		set             func(*VM)
		read, write, ok bool
	}{
		{"no grant", func(*VM) {}, false, false, true},
		{"group, Read", func(m *VM) {
			groups(m, map[storage.ID]string{group: "Regular"}, map[storage.ID]storage.ID{group: storage.ID(user)})
			share(m, group, "Read")
		}, true, false, true},
		{"group, Edit", func(m *VM) {
			groups(m, map[storage.ID]string{group: "Regular"}, map[storage.ID]storage.ID{group: storage.ID(user)})
			share(m, group, "Edit")
		}, true, true, true},
		{"group of another user", func(m *VM) {
			groups(m, map[storage.ID]string{group: "Regular"}, map[storage.ID]storage.ID{group: storage.ID(junctionMatrixUsers["U2"])})
			share(m, group, "Edit")
		}, false, false, true},
		{"group in a group", func(m *VM) {
			groups(m, map[storage.ID]string{group: "Regular", inner: "Regular"}, map[storage.ID]storage.ID{group: inner, inner: storage.ID(user)})
			share(m, group, "Read")
		}, true, false, true},
		{"groups in a circle", func(m *VM) {
			groups(m, map[storage.ID]string{group: "Regular", inner: "Regular"}, map[storage.ID]storage.ID{group: inner, inner: group})
			share(m, group, "Read")
		}, false, false, true},
		{"group that is not followed", func(m *VM) {
			groups(m, map[storage.ID]string{group: "RoleAndSubordinates"}, nil)
			share(m, group, "Read")
		}, false, false, false},
		{"group that does not exist", func(m *VM) { share(m, group, "Read") }, false, false, false},
		{"queue of the user", func(m *VM) {
			groups(m, map[storage.ID]string{group: "Queue"}, map[storage.ID]storage.ID{group: storage.ID(user)})
			owner(m, group)
		}, true, true, true},
		{"queue of others", func(m *VM) {
			groups(m, map[storage.ID]string{group: "Queue"}, nil)
			owner(m, group)
		}, false, false, true},
		{"rule for internal users", rule("allInternalUsers", ""), false, false, false},
		{"rule for a role, user without one", rule("role", "Sales"), false, false, true},
		{"rule for customers", rule("allCustomerPortalUsers", ""), false, false, true},
		{"rule that cannot be read", rule("", ""), false, false, false},
		{"rule for a group of others", func(m *VM) {
			groups(m, map[storage.ID]string{group: "Regular"}, nil)
			rule("group", "G1")(m)
		}, false, false, true},
		{"rule for a group of the user", func(m *VM) {
			groups(m, map[storage.ID]string{group: "Regular"}, map[storage.ID]storage.ID{group: storage.ID(user)})
			rule("group", "G1")(m)
		}, false, false, false},
		{"loaded owner rule", func(m *VM) {
			ownerRule(m)
			groups(m, map[storage.ID]string{group: "Regular"}, map[storage.ID]storage.ID{group: storage.ID(junctionMatrixUsers["U2"])})
		}, false, false, true},
		{"loaded owner rule, group in the source group", func(m *VM) {
			ownerRule(m)
			groups(m, map[storage.ID]string{group: "Regular", inner: "Regular"}, map[storage.ID]storage.ID{group: inner, inner: storage.ID(junctionMatrixUsers["U2"])})
		}, false, false, false},
		{"loaded owner rule, member below the user", func(m *VM) {
			ownerRule(m)
			roles(m)
			groups(m, map[storage.ID]string{group: "Regular"}, map[storage.ID]storage.ID{group: storage.ID(junctionMatrixUsers["U2"])})
		}, false, false, false},
		{"rule for customers, customer", func(m *VM) {
			external(m, "PowerCustomerSuccess")
			rule("allCustomerPortalUsers", "")(m)
		}, false, false, false},
		{"rule for internal users, customer", func(m *VM) {
			external(m, "PowerCustomerSuccess")
			rule("allInternalUsers", "")(m)
		}, false, false, true},
		{"sharing set that cannot be read, customer", func(m *VM) {
			external(m, "CspLitePortal")
			m.Org.Metadata.SharingSets = []storage.SharingSetMapping{{}}
		}, false, false, false},
		{"sharing set, internal user", func(m *VM) { m.Org.Metadata.SharingSets = []storage.SharingSetMapping{{}} }, false, false, true},
		{"no sharing model", func(m *VM) {
			state := m.Org.Objects["SecondParent__c"]
			state.Definition.SharingModel = ""
			m.Org.Objects["SecondParent__c"] = state
		}, false, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			machine := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
			widgets := machine.Org.Objects["Widget__c"]
			for _, name := range []string{"First__c", "Second__c"} {
				field := widgets.Definition.Fields[name]
				field.WriteRequiresMasterRead = false
				widgets.Definition.Fields[name] = field
			}
			tc.set(machine)
			detail := widgets.Records["a00000000000001"]
			check := func(route string) {
				t.Helper()
				read, write, ok := machine.controlledDetailAccess("Widget__c", detail, user)
				if read != tc.read || write != tc.write || ok != tc.ok {
					t.Errorf("%s: read %v, write %v, applies %v; want %v, %v, %v", route, read, write, ok, tc.read, tc.write, tc.ok)
				}
			}
			check("single")
			defer machine.beginRecordAccessPass()()
			check("pass")
			check("pass, again")
		})
	}
}

// recordGrantRoles puts the role of U1 above that of U2.
func recordGrantRoles(machine *VM) {
	const above, below = "00E000000000001", "00E000000000002"
	machine.Org.Objects["UserRole"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "UserRole"}, Records: map[storage.ID]storage.Record{
		above: {ID: above, Object: "UserRole", Fields: map[string]storage.Value{}},
		below: {ID: below, Object: "UserRole", Fields: map[string]storage.Value{"ParentRoleId": storage.IDValue(above)}},
	}}
	for actor, role := range map[string]storage.ID{"U1": above, "U2": below} {
		machine.Org.Objects["User"].Records[storage.ID(junctionMatrixUsers[actor])].Fields["UserRoleId"] = storage.IDValue(role)
	}
}

// A private Account opens to the owner of a record in it, to the queue that
// owns it, to the roles above its owner and to a group that a Case is shared
// with (sharing_grants/org.tsv JgTAccounts). A sharing rule on the record may
// open it as well: not followed.
func TestRecordGrantsAccountChildren(t *testing.T) {
	user, other := storage.ID(junctionMatrixUsers["U1"]), storage.ID(junctionMatrixUsers["U2"])
	const account, child, group = storage.ID("001000000000001"), storage.ID("500000000000001"), storage.ID("00G000000000001")
	object := func(name string, records ...storage.Record) storage.ObjectState {
		state := storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name}, Records: map[storage.ID]storage.Record{}}
		for _, record := range records {
			record.Object = name
			state.Records[record.ID] = record
		}
		return state
	}
	caseOf := func(m *VM, owner storage.ID) {
		m.Org.Objects["Case"] = object("Case", storage.Record{ID: child, System: storage.SystemFields{OwnerID: owner}, Fields: map[string]storage.Value{"AccountId": storage.IDValue(account)}})
	}
	groupOf := func(m *VM, kind string, member storage.ID) {
		m.Org.Objects["Group"] = object("Group", storage.Record{ID: group, Fields: map[string]storage.Value{"Type": storage.StringValue(kind), "DeveloperName": storage.StringValue("G1")}})
		m.Org.Objects["GroupMember"] = object("GroupMember", storage.Record{ID: "011000000000001", Fields: map[string]storage.Value{"GroupId": storage.IDValue(group), "UserOrGroupId": storage.IDValue(member)}})
	}
	share := func(m *VM, recipient storage.ID) {
		m.Org.Objects["CaseShare"] = object("CaseShare", storage.Record{ID: "500000000000901", Fields: map[string]storage.Value{
			"CaseId": storage.IDValue(child), "UserOrGroupId": storage.IDValue(recipient), "CaseAccessLevel": storage.StringValue("Read"), "RowCause": storage.StringValue("Manual")}})
	}
	tests := []struct {
		name     string
		set      func(*VM)
		read, ok bool
	}{
		{"no child", func(*VM) {}, false, true},
		{"Case of the user", func(m *VM) { caseOf(m, user) }, true, true},
		{"Case of another user", func(m *VM) { caseOf(m, other) }, false, true},
		{"Case of the user's queue", func(m *VM) { groupOf(m, "Queue", user); caseOf(m, group) }, true, true},
		{"Case of another queue", func(m *VM) { groupOf(m, "Queue", other); caseOf(m, group) }, false, true},
		{"Case shared with the user's group", func(m *VM) { groupOf(m, "Regular", user); caseOf(m, other); share(m, group) }, true, true},
		{"Case shared with another group", func(m *VM) { groupOf(m, "Regular", other); caseOf(m, other); share(m, group) }, false, true},
		{"Case of a user below", func(m *VM) { recordGrantRoles(m); caseOf(m, other) }, true, true},
		{"rule on Case", func(m *VM) {
			caseOf(m, other)
			m.Org.Metadata.SharingRules = []storage.SharingRuleTarget{{Object: "Case", Kind: "allInternalUsers"}}
		}, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			machine := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
			record := storage.Record{ID: account, Object: "Account", System: storage.SystemFields{OwnerID: "005000000000999"}}
			state := object("Account", record)
			state.Definition.SharingModel = "Private"
			machine.Org.Objects["Account"] = state
			tc.set(machine)
			for _, route := range []string{"single", "pass"} {
				if route == "pass" {
					defer machine.beginRecordAccessPass()()
				}
				read, write, ok := machine.masterAccess("Account", record, string(user), 1)
				if read != tc.read || write || ok != tc.ok {
					t.Errorf("%s: read %v, write %v, applies %v; want %v, false, %v", route, read, write, ok, tc.read, tc.ok)
				}
				if hidden := machine.lookupParentHidden("Account", record, string(user)); hidden != (tc.ok && !tc.read) {
					t.Errorf("%s: hidden %v beside read %v, applies %v", route, hidden, read, ok)
				}
			}
		})
	}
}
