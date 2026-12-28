package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// One private Account per owner. Every other owner is in the source.
func standardOwnerAccounts(t testing.TB, n int, ruled bool) (*VM, []storage.Record) {
	t.Helper()
	m := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
	accounts := storage.NewObjectState(storage.ObjectDefinition{APIName: "Account", SharingModel: "Private"})
	groups := storage.NewObjectState(storage.ObjectDefinition{APIName: "Group"})
	members := storage.NewObjectState(storage.ObjectDefinition{APIName: "GroupMember"})
	const source, target storage.ID = "00G000000000001", "00G000000000002"
	for id, name := range map[storage.ID]string{source: "Owners", target: "Readers"} {
		groups.PutRecord(id, storage.Record{ID: id, Object: "Group", Fields: map[string]storage.Value{"Type": storage.StringValue("Regular"), "DeveloperName": storage.StringValue(name)}})
	}
	add := func(i int, group, who storage.ID) {
		id := storage.ID(fmt.Sprintf("011%012d", i+1))
		members.PutRecord(id, storage.Record{ID: id, Object: "GroupMember", Fields: map[string]storage.Value{"GroupId": storage.IDValue(group), "UserOrGroupId": storage.IDValue(who)}})
	}
	add(n, target, storage.ID(m.currentUserID()))
	rows := make([]storage.Record, n)
	for i := range n {
		owner := storage.ID(fmt.Sprintf("005%012d", 1000+i))
		m.Org.Objects["User"].Records[owner] = storage.Record{Object: "User", ID: owner}
		if i%2 == 0 {
			add(i, source, owner)
		}
		id := storage.ID(fmt.Sprintf("001%012d", 1000+i))
		rows[i] = storage.Record{Object: "Account", ID: id, System: storage.SystemFields{OwnerID: owner}}
		accounts.PutRecord(id, rows[i])
	}
	m.Org.Objects["Account"], m.Org.Objects["Group"], m.Org.Objects["GroupMember"] = accounts, groups, members
	if ruled {
		m.Org.Metadata.SharingRules = []storage.SharingRuleTarget{{Object: "Account", Owner: true, Kind: "group", Name: "Readers", FromKind: "group", FromName: "Owners", Level: "Read"}}
	}
	return m, rows
}

func BenchmarkStandardSharingOwners(b *testing.B) {
	for _, ruled := range []bool{false, true} {
		for _, n := range []int{1, 100, 2000} {
			b.Run(fmt.Sprintf("rule=%t/%d", ruled, n), func(b *testing.B) {
				m, rows := standardOwnerAccounts(b, n, ruled)
				reader := m.currentUserID()
				var scans, visible int
				b.ReportAllocs()
				for b.Loop() {
					end := m.beginRecordAccessPass()
					visible = 0
					for _, row := range rows {
						if m.userModeRecordVisible("Account", row, reader) {
							visible++
						}
					}
					scans = m.recordAccess.groupMemberScans
					end()
				}
				b.ReportMetric(float64(scans), "scans/op")
				b.ReportMetric(float64(visible), "visible/op")
			})
		}
	}
}

func TestStandardSharingOwners(t *testing.T) {
	m, rows := standardOwnerAccounts(t, 2000, true)
	reader := m.currentUserID()
	for _, ruled := range []bool{true, false} {
		if !ruled {
			m.Org.Metadata.SharingRules = nil
		}
		end := m.beginRecordAccessPass()
		for i, row := range rows {
			if m.userModeRecordVisible("Account", row, reader) != (ruled && i%2 == 0) {
				t.Fatalf("rule %v, wrong read for owner %d", ruled, i)
			}
		}
		if scans := m.recordAccess.groupMemberScans; scans > 1 || (scans == 1) != ruled {
			t.Errorf("rule %v: %d GroupMember scans", ruled, scans)
		}
		end()
	}
}

// An Account rule only opens the children named by its settings. Changing
// the source group between statements must change both grants at once.
func TestStandardOwnerRuleChildPass(t *testing.T) {
	m, parents := standardOwnerAccounts(t, 100, true)
	user := m.currentUserID()
	rule := m.Org.Metadata.SharingRules[0]
	m.Org.Metadata.SharingRules[0].Level = "Edit"
	rule.Object = "Case.AccountId"
	m.Org.Metadata.SharingRules = append(m.Org.Metadata.SharingRules, rule)
	for _, object := range []string{"Case", "Opportunity"} {
		state := storage.NewObjectState(storage.ObjectDefinition{APIName: object, SharingModel: "Private"})
		for i, parent := range parents {
			id := storage.ID(fmt.Sprintf("%s%012d", storage.StandardKeyPrefix(object), 1000+i))
			state.PutRecord(id, storage.Record{Object: object, ID: id, System: storage.SystemFields{OwnerID: storage.ID(junctionMatrixUsers["U2"])}, Fields: map[string]storage.Value{"AccountId": storage.IDValue(storage.ID(storage.ID18(string(parent.ID))))}})
		}
		m.Org.Objects[object] = state
	}
	for _, active := range []bool{true, false} {
		if !active {
			members := m.Org.Objects["GroupMember"]
			for id, row := range members.Records {
				if row.Fields["GroupId"].ID == "00G000000000001" {
					members.DeleteRecord(id)
				}
			}
			m.Org.Objects["GroupMember"] = members
		}
		end := m.beginRecordAccessPass()
		for i, parent := range parents {
			allowed := active && i%2 == 0
			if m.currentUserCanWriteRecord("Account", parent, user, "update") != allowed {
				t.Fatalf("wrong Account edit at %d active=%t", i, active)
			}
			for _, object := range []string{"Case", "Opportunity"} {
				row := m.Org.Objects[object].Records[storage.ID(fmt.Sprintf("%s%012d", storage.StandardKeyPrefix(object), 1000+i))]
				projected := row
				projected.Fields = nil
				if m.userModeRecordVisible(object, projected, user) != (allowed && object == "Case") || m.currentUserCanWriteRecord(object, row, user, "update") {
					t.Fatalf("wrong %s access at %d active=%t", object, i, active)
				}
			}
		}
		if m.recordAccess.groupMemberScans != 1 {
			t.Errorf("GroupMember scans = %d", m.recordAccess.groupMemberScans)
		}
		end()
	}
}

func TestStandardOwnerRuleAnonymousWindow(t *testing.T) {
	for _, bound := range []bool{true, false} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer SetBoundTier(bound)()
			m, rows := standardOwnerAccounts(t, 3, true)
			state := m.Org.Objects["Account"]
			state.Definition.KeyPrefix = "001"
			state.Definition.Fields = map[string]storage.Field{"Id": {APIName: "Id", Type: storage.FieldID}}
			m.Org.Objects["Account"] = state
			if err := runJunctionMatrixApex(t, m, "63.0", `
 System.assertEquals(2,[SELECT COUNT() FROM Account WITH USER_MODE]);
 Account second = [SELECT Id FROM Account WITH USER_MODE ORDER BY Id LIMIT 1 OFFSET 1];
 System.assertEquals((Id)'`+string(rows[2].ID)+`', second.Id);
 `); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// NATIVE owner_rules_more/org.tsv:138-145,178-185. A queue can be named
// as the source. Public groups cannot contain a queue.
func TestStandardOwnerRuleQueueSource(t *testing.T) {
	m, rows := standardOwnerAccounts(t, 1, true)
	m.Org.Metadata.SharingRules[0].Object = "Case"
	const queue storage.ID = "00G000000000003"
	m.Org.Objects["Group"].Records[queue] = storage.Record{ID: queue, Object: "Group", Fields: map[string]storage.Value{"Type": storage.StringValue("Queue"), "DeveloperName": storage.StringValue("Support")}}
	member := func(id, group, target storage.ID) {
		m.Org.Objects["GroupMember"].Records[id] = storage.Record{ID: id, Object: "GroupMember", Fields: map[string]storage.Value{"GroupId": storage.IDValue(group), "UserOrGroupId": storage.IDValue(target)}}
	}
	member("011000000000003", queue, rows[0].System.OwnerID)
	cases := storage.NewObjectState(storage.ObjectDefinition{APIName: "Case", SharingModel: "Private"})
	row := storage.Record{Object: "Case", ID: "500000000000001", System: storage.SystemFields{OwnerID: queue}}
	cases.PutRecord(row.ID, row)
	m.Org.Objects["Case"] = cases
	for _, stage := range []string{"outside", "invalid membership", "named", "different queue"} {
		switch stage {
		case "invalid membership":
			member("011000000000004", "00G000000000001", queue)
		case "named":
			direct := m.Org.Metadata.SharingRules[0]
			direct.FromKind, direct.FromName = "queue", "Support"
			m.Org.Metadata.SharingRules = append(m.Org.Metadata.SharingRules, direct)
		case "different queue":
			m.Org.Metadata.SharingRules[1].FromName = "Elsewhere"
		}
		end := m.beginRecordAccessPass()
		if m.userModeRecordVisible("Case", row, m.currentUserID()) != (stage == "named") || m.currentUserCanWriteRecord("Case", row, m.currentUserID(), "update") {
			t.Fatalf("wrong queue access at %s", stage)
		}
		if m.recordAccess.groupMemberScans != 1 {
			t.Fatalf("GroupMember scans = %d", m.recordAccess.groupMemberScans)
		}
		end()
	}
}

func TestStandardOwnerRuleShareQuery(t *testing.T) {
	for _, bound := range []bool{true, false} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer SetBoundTier(bound)()
			m, _ := standardOwnerAccounts(t, 3, true)
			storage.EnsureStandardObject(m.Org, "Account")
			storage.EnsureStandardObject(m.Org, "AccountShare")
			if err := runJunctionMatrixApex(t, m, "63.0", `
 System.assertEquals(3, [SELECT COUNT() FROM AccountShare WHERE RowCause = 'Owner' WITH SYSTEM_MODE]);
 System.assertEquals(2, [SELECT COUNT() FROM Account WHERE Id IN (SELECT AccountId FROM AccountShare WHERE RowCause = 'Rule') WITH SYSTEM_MODE]);
 List<Account> accts = [SELECT Id, (SELECT Id FROM Shares WHERE RowCause = 'Rule') FROM Account WITH SYSTEM_MODE ORDER BY Id];
 System.assertEquals(1, accts[0].Shares.size());
 System.assertEquals(0, accts[1].Shares.size());
 System.assertEquals(1, accts[2].Shares.size());
 `); err != nil {
				t.Fatal(err)
			}
			if len(m.Org.Objects["AccountShare"].Records) != 0 {
				t.Fatal("share query wrote records")
			}
		})
	}
}

// A portal role can leave a second target unresolved. That does not
// cancel a known group grant or prove that the user may edit.
func TestStandardOwnerRuleExternalRead(t *testing.T) {
	m, rows := standardOwnerAccounts(t, 2, true)
	reader := m.currentUserID()
	user := m.Org.Objects["User"].Records[storage.ID(reader)]
	user.Fields["UserType"] = storage.StringValue("PowerCustomerSuccess")
	user.Fields["UserRoleId"] = storage.IDValue("00E000000000001")
	m.Org.Metadata.SharingRules = append(m.Org.Metadata.SharingRules, storage.SharingRuleTarget{
		Object: "Account", Owner: true, FromKind: "group", FromName: "Owners",
		Kind: "roleAndSubordinates", Name: "Other", Level: "Edit",
	})
	defer m.beginRecordAccessPass()()
	for i, row := range rows {
		read, write, known := m.recordRights("Account", row, reader, recordAccessRequest{edit: true})
		if read != (i == 0) || write || known {
			t.Fatalf("row %d: read=%v edit=%v known=%v", i, read, write, known)
		}
		if m.userModeRecordVisible("Account", row, reader) != (i == 0) || m.currentUserCanWriteRecord("Account", row, reader, "update") {
			t.Fatalf("query and update disagree with the known grant for row %d", i)
		}
	}
}

// NATIVE owner_rules_more/org.tsv:106-137,186-249. An owner change is a
// separate decision. A reader taking ownership cannot also edit a field.
func TestPrivateOwnerChangeGrants(t *testing.T) {
	m, rows := standardOwnerAccounts(t, 2, true)
	reader := m.currentUserID()
	own := storage.Record{Object: "Account", System: storage.SystemFields{OwnerID: storage.ID(reader)}}
	for _, level := range []string{"Read", "Edit"} {
		m.Org.Metadata.SharingRules[0].Level = level
		end := m.beginRecordAccessPass()
		for i, row := range rows {
			change := own
			change.ID = row.ID
			edit := m.currentUserCanWriteRecord(row.Object, row, reader, "update")
			if edit != (level == "Edit" && i == 0) {
				t.Fatalf("%s row %d edit=%t", level, i, edit)
			}
			if m.ownerChangeAllowed(row, change, reader, "USER_MODE", edit) {
				t.Fatalf("%s row %d user transfer", level, i)
			}
			if m.ownerChangeAllowed(row, change, reader, "SYSTEM_MODE", edit) != (i == 0) {
				t.Fatalf("%s row %d system transfer", level, i)
			}
			change.Fields = map[string]storage.Value{"Name": storage.StringValue("Moved")}
			if m.ownerChangeAllowed(row, change, reader, "SYSTEM_MODE", edit) != edit {
				t.Fatalf("%s transfer with field change", level)
			}
			change.Fields = nil
			change.System.OwnerID = row.System.OwnerID
			if m.ownerChangeAllowed(row, change, reader, "USER_MODE", edit) != edit {
				t.Fatalf("%s unchanged owner", level)
			}
		}
		end()
	}
}

// An Edit share is direct, live, and specific to one parent and recipient.
func TestPrivateManualEditScope(t *testing.T) {
	m, rows := standardOwnerAccounts(t, 2, false)
	reader := m.currentUserID()
	shares := storage.NewObjectState(storage.ObjectDefinition{APIName: "AccountShare"})
	share := storage.Record{Object: "AccountShare", ID: "00r000000000001", Fields: map[string]storage.Value{
		"AccountId": storage.IDValue(rows[0].ID), "UserOrGroupId": storage.IDValue(storage.ID(reader)),
		"RowCause": storage.StringValue("Manual"), "AccountAccessLevel": storage.StringValue("Edit"),
	}}
	for _, stage := range []string{"initial", "different recipient", "read", "rule", "deleted", "restored"} {
		share.System.IsDeleted = stage == "deleted"
		share.Fields["UserOrGroupId"] = storage.IDValue(storage.ID(reader))
		share.Fields["RowCause"] = storage.StringValue("Manual")
		share.Fields["AccountAccessLevel"] = storage.StringValue("Edit")
		switch stage {
		case "different recipient":
			share.Fields["UserOrGroupId"] = storage.IDValue(rows[1].System.OwnerID)
		case "read":
			share.Fields["AccountAccessLevel"] = storage.StringValue("Read")
		case "rule":
			share.Fields["RowCause"] = storage.StringValue("Rule")
		}
		shares.PutRecord(share.ID, share.Clone())
		m.Org.Objects["AccountShare"] = shares
		end := m.beginRecordAccessPass()
		for i, row := range rows {
			want := i == 0 && (stage == "initial" || stage == "restored")
			if m.currentUserCanWriteRecord(row.Object, row, reader, "update") != want {
				t.Fatalf("%s row %d want edit=%t", stage, i, want)
			}
			if m.currentUserCanWriteRecord(row.Object, row, reader, "transfer") {
				t.Fatalf("%s row %d transfer", stage, i)
			}
		}
		end()
	}
}

// NATIVE owner_rules_more/org.tsv:130-137 covers manual Edit. An Apex
// sharing reason keeps its earlier behavior.
func TestCustomManualOwnerChangeScope(t *testing.T) {
	m := junctionMatrixMachine(t, "62.0", "both_edit", "U1")
	reader := m.currentUserID()
	row := m.Org.Objects["SecondParent__c"].Records["a12000000000001"]
	change := storage.Record{Object: row.Object, ID: row.ID, System: storage.SystemFields{OwnerID: storage.ID(reader)}}
	for _, cause := range []string{"Manual", "Assignment__c", ""} {
		for _, share := range m.Org.Objects["SecondParent__Share"].Records {
			if cause == "" {
				delete(share.Fields, "RowCause")
			} else {
				share.Fields["RowCause"] = storage.StringValue(cause)
			}
		}
		end := m.beginRecordAccessPass()
		edit := m.currentUserCanWriteRecord(row.Object, row, reader, "update")
		if !edit || m.ownerChangeAllowed(row, change, reader, "USER_MODE", edit) != (cause == "Assignment__c") {
			t.Fatalf("unexpected ownership decision for %q", cause)
		}
		end()
	}
}

// A share to a role and a queue containing a public group need no owner rule.
func TestPrivateCaseIndirectReads(t *testing.T) {
	m, parents := standardOwnerAccounts(t, 1, false)
	recordGrantRoles(m)
	reader := m.currentUserID()
	role := m.currentUserRoleID(reader)
	group := m.publicGroupNamed("Readers")
	const queue, target storage.ID = "00Gqueue", "00Grole"
	groups := m.Org.Objects["Group"]
	groups.PutRecord(queue, storage.Record{ID: queue, Object: "Group", Fields: map[string]storage.Value{"Type": storage.StringValue("Queue")}})
	groups.PutRecord(target, storage.Record{ID: target, Object: "Group", Fields: map[string]storage.Value{
		"Type": storage.StringValue("Role"), "RelatedId": storage.IDValue(role),
	}})
	m.Org.Objects["Group"] = groups
	members := m.Org.Objects["GroupMember"]
	members.PutRecord("nested", storage.Record{ID: "nested", Object: "GroupMember", Fields: map[string]storage.Value{
		"GroupId": storage.IDValue(queue), "UserOrGroupId": storage.IDValue(group),
	}})
	m.Org.Objects["GroupMember"] = members
	cases := storage.NewObjectState(storage.ObjectDefinition{APIName: "Case", SharingModel: "Private"})
	for _, id := range []storage.ID{"shared", "queued", "hidden"} {
		owner := parents[0].System.OwnerID
		if id == "queued" {
			owner = queue
		}
		cases.PutRecord(id, storage.Record{Object: "Case", ID: id, System: storage.SystemFields{OwnerID: owner}})
	}
	m.Org.Objects["Case"] = cases
	shares := storage.NewObjectState(storage.ObjectDefinition{APIName: "CaseShare"})
	shares.PutRecord("share", storage.Record{Object: "CaseShare", ID: "share", Fields: map[string]storage.Value{
		"CaseId": storage.IDValue("shared"), "UserOrGroupId": storage.IDValue(target),
		"CaseAccessLevel": storage.StringValue("Read"), "RowCause": storage.StringValue("Manual"),
	}})
	m.Org.Objects["CaseShare"] = shares
	defer m.beginRecordAccessPass()()
	for id, row := range cases.Records {
		if m.userModeRecordVisible("Case", row, reader) != (id != "hidden") {
			t.Errorf("wrong visibility for %s Case", id)
		}
	}
}
