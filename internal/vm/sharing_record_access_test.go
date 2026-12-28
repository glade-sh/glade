package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE user_record_access_detail/org.tsv:3 and sharing_grants/org.tsv:19.
// The read required on the second master can come from a group.
func TestSharingJunctionGroupInsert(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, bound := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bound=%v", api, bound), func(t *testing.T) {
				defer SetBoundTier(bound)()
				m := junctionMatrixMachine(t, api, "p2_read", "U1")
				const group storage.ID = "00G000000000001"
				groups := storage.NewObjectState(storage.ObjectDefinition{APIName: "Group"})
				groups.PutRecord(group, storage.Record{Object: "Group", ID: group, Fields: map[string]storage.Value{"Type": storage.StringValue("Regular")}})
				m.Org.Objects["Group"] = groups
				members := storage.NewObjectState(storage.ObjectDefinition{APIName: "GroupMember"})
				const id storage.ID = "011000000000001"
				members.PutRecord(id, storage.Record{Object: "GroupMember", ID: id, Fields: map[string]storage.Value{"GroupId": storage.IDValue(group), "UserOrGroupId": storage.IDValue(storage.ID(m.currentUserID()))}})
				m.Org.Objects["GroupMember"] = members
				for _, share := range m.Org.Objects["SecondParent__Share"].Records {
					share.Fields["UserOrGroupId"] = storage.IDValue(group)
				}
				if err := runJunctionMatrixApex(t, m, api, `
 System.assertEquals(1,[SELECT COUNT() FROM Widget__c WITH USER_MODE]);
 insert as user new Widget__c(Name='group',First__c='a11000000000001',Second__c='a12000000000001');
 System.assertEquals(2,[SELECT COUNT() FROM Widget__c WITH USER_MODE]);
 `); err != nil {
					t.Fatal(err)
				}
				members.DeleteRecord(id)
				if err := runJunctionMatrixApex(t, m, api, `
 System.assertEquals(0,[SELECT COUNT() FROM Widget__c WITH USER_MODE]);
 Database.SaveResult r=Database.insert(new Widget__c(Name='revoked',First__c='a11000000000001',Second__c='a12000000000001'),false,AccessLevel.USER_MODE);
 System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY',String.valueOf(r.getErrors()[0].getStatusCode()));
 `); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// A nested runAs restores its caller's snapshot. The stored user can have
// changed in the meantime (w24-moment/org-w1.tsv:344).
func TestSharingRoleChanges(t *testing.T) {
	m := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
	recordGrantRoles(m)
	user := m.currentUserID()
	stored := m.Org.Objects["User"].Records[storage.ID(user)]
	const object = "SecondParent__c"
	state := m.Org.Objects[object]
	state.Definition.Metadata = map[string]string{"gladeHierarchyAccess": "true"}
	m.Org.Objects[object] = state
	parent := state.Records["a12000000000001"]
	const top, other = "00E000000000001", "00E000000000003"
	for _, tc := range []struct {
		snapshot, role string
		visible        bool
	}{
		{other, top, true}, {top, other, false}, {top, "", false},
	} {
		m.testContext.CurrentUser.Fields["UserRoleId"] = String(tc.snapshot)
		stored.Fields["UserRoleId"] = storage.IDValue(storage.ID(tc.role))
		end := m.beginRecordAccessPass()
		if m.userModeRecordVisible(object, parent, user) != tc.visible {
			t.Errorf("visible after role change = %v, want %v", !tc.visible, tc.visible)
		}
		if got := m.insertReferenceDenied(storage.Record{Object: "Widget__c", Fields: map[string]storage.Value{"First__c": storage.IDValue("a11000000000001"), "Second__c": storage.IDValue(parent.ID)}}, user, true); got == tc.visible {
			t.Errorf("insert denied after role change = %v, want %v", got, !tc.visible)
		}
		end()
	}
}

// A pass reads one private record per owner. Every other owner belongs to
// the source group. Measure the whole read decision, including the index.
func BenchmarkSharingOwners(b *testing.B) {
	for _, n := range []int{1, 100, 2000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			m := junctionMatrixMachine(b, "62.0", "no_shares", "U1")
			const object = "SecondParent__c"
			const source, target storage.ID = "00G000000000001", "00G000000000002"
			groups := storage.NewObjectState(storage.ObjectDefinition{APIName: "Group"})
			for id, name := range map[storage.ID]string{source: "Owners", target: "Readers"} {
				groups.PutRecord(id, storage.Record{ID: id, Object: "Group", Fields: map[string]storage.Value{"Type": storage.StringValue("Regular"), "DeveloperName": storage.StringValue(name)}})
			}
			m.Org.Objects["Group"] = groups
			members := storage.NewObjectState(storage.ObjectDefinition{APIName: "GroupMember"})
			add := func(i int, group, who storage.ID) {
				id := storage.ID(fmt.Sprintf("011%012d", i+1))
				members.PutRecord(id, storage.Record{ID: id, Object: "GroupMember", Fields: map[string]storage.Value{"GroupId": storage.IDValue(group), "UserOrGroupId": storage.IDValue(who)}})
			}
			reader := m.currentUserID()
			add(n, target, storage.ID(reader))
			records := make([]storage.Record, n)
			for i := range n {
				owner := storage.ID(fmt.Sprintf("005%012d", 1000+i))
				m.Org.Objects["User"].Records[owner] = storage.Record{Object: "User", ID: owner}
				if i%2 == 0 {
					add(i, source, owner)
				}
				id := storage.ID(fmt.Sprintf("a12%012d", 1000+i))
				records[i] = storage.Record{Object: object, ID: id, System: storage.SystemFields{OwnerID: owner}}
				m.Org.Objects[object].Records[id] = records[i]
			}
			m.Org.Objects["GroupMember"] = members
			m.Org.Metadata.SharingRules = []storage.SharingRuleTarget{{Object: object, Owner: true, Kind: "group", Name: "Readers", FromKind: "group", FromName: "Owners", Level: "Read"}}
			b.ReportAllocs()
			for b.Loop() {
				end := m.beginRecordAccessPass()
				for i, row := range records {
					if m.userModeRecordVisible(object, row, reader) != (i%2 == 0) {
						b.Fatalf("wrong read for owner %d", i)
					}
				}
				if scans := m.recordAccess.groupMemberScans; scans != 1 {
					b.Fatalf("GroupMember scans = %d", scans)
				}
				end()
			}
			b.ReportMetric(1, "scans/op")
		})
	}
}

// Access to an Account is also access to its controlled Contacts. Reading
// both spellings of a lookup must not search the table for every Contact.
func TestSharingControlledContactAccessPass(t *testing.T) {
	m := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
	user := m.currentUserID()
	accounts := storage.NewObjectState(storage.ObjectDefinition{APIName: "Account", SharingModel: "Private"})
	contacts := storage.NewObjectState(storage.ObjectDefinition{APIName: "Contact", SharingModel: "ControlledByParent"})
	teams := storage.NewObjectState(storage.ObjectDefinition{APIName: "AccountTeamMember"})
	shares := storage.NewObjectState(storage.ObjectDefinition{APIName: "AccountShare"})
	other := storage.ID(junctionMatrixUsers["U2"])
	const count = 100
	for i := range count {
		id := storage.ID(fmt.Sprintf("001%012d", i))
		full := storage.ID(storage.ID18(string(id)))
		owner := other
		switch i % 4 {
		case 0:
			owner = storage.ID(user)
		case 1:
			teams.PutRecord(id, storage.Record{Object: "AccountTeamMember", ID: id, Fields: map[string]storage.Value{"AccountId": storage.IDValue(id), "UserId": storage.IDValue(storage.ID(user)), "AccountAccessLevel": storage.StringValue("Read")}})
		case 2:
			shares.PutRecord(id, storage.Record{Object: "AccountShare", ID: id, Fields: map[string]storage.Value{"AccountId": storage.IDValue(id), "UserOrGroupId": storage.IDValue(storage.ID(user)), "RowCause": storage.StringValue("Manual"), "AccountAccessLevel": storage.StringValue("Read")}})
		}
		accounts.PutRecord(full, storage.Record{Object: "Account", ID: full, System: storage.SystemFields{OwnerID: owner}})
		cid := storage.ID(fmt.Sprintf("003%012d", i))
		contacts.PutRecord(cid, storage.Record{Object: "Contact", ID: cid, Fields: map[string]storage.Value{
			"AccountId": storage.IDValue(id), "LastName": storage.StringValue("Match"),
		}, System: storage.SystemFields{OwnerID: other}})
	}
	m.Org.Objects["Account"] = accounts
	m.Org.Objects["Contact"] = contacts
	m.Org.Objects["AccountShare"] = shares
	m.Org.Objects["AccountTeamMember"] = teams
	check := func(granted bool) {
		t.Helper()
		defer m.beginRecordAccessPass()()
		before := storage.RecordIdentityScanCount()
		for i := range count {
			contact := contacts.Records[storage.ID(fmt.Sprintf("003%012d", i))]
			want := i%4 == 0 || granted && (i%4 == 1 || i%4 == 2)
			if m.userModeRecordVisible("Contact", contact, user) != want {
				t.Fatalf("contact %d: want read %v", i, want)
			}
		}
		if n := storage.RecordIdentityScanCount() - before; n > 1 {
			t.Errorf("fallback table scans for %d Contacts = %d", count, n)
		}
	}
	duplicates := func(want int) {
		t.Helper()
		rule := storage.DuplicateRule{Name: "Exact", Object: "Contact", Active: true, SecurityOption: "EnforceSharingRules",
			MatchRules: []storage.MatchingRule{{Object: "Contact", Name: "Exact", Status: "Active",
				Items: []storage.MatchingRuleItem{{Field: "LastName", Method: "Exact", BlankBehavior: "NullNotAllowed"}}}}}
		candidate := storage.Record{Object: "Contact", Fields: map[string]storage.Value{"LastName": storage.StringValue("Match")}}
		before := storage.RecordIdentityScanCount()
		result, ok := m.findDuplicateMatches(rule, candidate, nil, nil, &dml.DuplicateMatchScan{}, func(string, string) bool { return true })
		if !ok || len(result.Matches) != 1 || len(result.Matches[0].Records) != want {
			t.Fatalf("expected %d visible duplicate Contacts", want)
		}
		if n := storage.RecordIdentityScanCount() - before; n > 1 {
			t.Errorf("fallback table scans for %d duplicate candidates = %d", count, n)
		}
	}
	check(true)
	duplicates(75)
	shares.SetRecords(nil)
	teams.SetRecords(nil)
	m.Org.Objects["AccountShare"] = shares
	m.Org.Objects["AccountTeamMember"] = teams
	check(false)
	duplicates(25)
}

// The synthetic owner of a setting or metadata record has no effect on
// sharing. Check the same decision with a full reference and a query row.
func TestSharingExemptRecords(t *testing.T) {
	m := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
	for _, definition := range []storage.ObjectDefinition{
		{APIName: "Options__c", Metadata: map[string]string{"customSettingsType": "List"}},
		{APIName: "Defaults__c", Metadata: map[string]string{"customSettingsType": "Hierarchy"}},
		{APIName: "Options__mdt"},
		{APIName: "User"},
	} {
		t.Run(definition.APIName, func(t *testing.T) {
			defer m.beginRecordAccessPass()()
			if definition.APIName != "User" {
				m.Org.Objects[definition.APIName] = storage.NewObjectState(definition)
			}
			row := storage.Record{ID: "a00000000000001", Object: definition.APIName, System: storage.SystemFields{OwnerID: storage.ID(junctionMatrixUsers["U2"])}}
			if !m.userModeRecordVisible(row.Object, row, m.currentUserID()) {
				t.Error("creator hid a query row")
			}
			if read, _, _ := m.masterAccess(row.Object, row, m.currentUserID(), 0); !read {
				t.Error("creator hid a reference")
			}
		})
	}
}
