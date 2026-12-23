package vm

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// recordAccessTestRows returns the rows of a synthetic org in the order of
// their Ids.
func recordAccessTestRows(org storage.OrgState) []storage.Record {
	var keys []string
	for id := range org.Objects["UserRecordAccess"].Records {
		keys = append(keys, string(id))
	}
	slices.Sort(keys)
	var rows []storage.Record
	for _, key := range keys {
		row := org.Objects["UserRecordAccess"].Records[storage.ID(key)]
		rows = append(rows, row)
	}
	return rows
}

func recordAccessTestVM(t *testing.T) (*VM, storage.ID) {
	t.Helper()
	org := recordAccessPlatformSeed().Clone()
	var profile storage.ID
	for id, row := range org.Objects["Profile"].Records {
		if row.Fields["Name"].String == "Standard User" {
			profile = id
		}
	}
	const reader storage.ID = "005000000000091"
	user := org.Objects["User"].Records[storage.ID(storage.DefaultUserID)].Clone()
	user.ID = reader
	user.Fields["ProfileId"] = storage.IDValue(profile)
	org.Objects["User"].Records[reader] = user
	for object, ids := range map[string][]storage.ID{
		"Account": {"001000000000091", "001000000000092AAA", "00100000000009a"},
		"Case":    {"500000000000091", "500000000000092"},
	} {
		storage.EnsureStandardObject(&org, object)
		state := org.Objects[object]
		state.Definition.SharingModel = "Private"
		for i, id := range ids {
			owner := storage.ID(storage.DefaultUserID)
			if i%2 == 0 {
				owner = reader
			}
			state.PutRecord(id, storage.Record{ID: id, Object: object, System: storage.SystemFields{OwnerID: owner, IsDeleted: i == 2}})
		}
		org.Objects[object] = state
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	machine.SetCurrentUser(org.Objects["User"].Records[storage.ID(storage.DefaultUserID)])
	machine.testContext.CurrentUser = machine.executionUser
	return machine, reader
}

// A filter that names records must give the rows the whole org would have given
// for them, in the same order, for the running and for a named user.
func TestUserRecordAccessRowsOfNamedRecords(t *testing.T) {
	machine, reader := recordAccessTestVM(t)
	fields := []string{"RecordId", "HasReadAccess", "MaxAccessLevel"}
	for _, tc := range []struct {
		filter string
		want   []storage.ID // Rows of one user; nil when the filter names no records.
	}{
		{"RecordId = '001000000000091'", []storage.ID{"001000000000091"}},
		{"RecordId = '001000000000091AAA'", []storage.ID{"001000000000091"}},
		{"RecordId = '001000000000092'", []storage.ID{"001000000000092AAA"}},
		{"RecordId IN ('500000000000092', '00100000000009A', '001000000000091', '001000000000091')",
			[]storage.ID{"001000000000091", "00100000000009a", "500000000000092"}},
		{"RecordId = '001000000000091' AND HasReadAccess = true", []storage.ID{"001000000000091"}},
		{"(RecordId = '001000000000091' OR RecordId = '500000000000091')", []storage.ID{"001000000000091", "500000000000091"}},
		{"RecordId = '001000000000777'", []storage.ID{}},
		{"RecordId IN ('500000000000092', '001000000000092')", []storage.ID{"001000000000092AAA", "500000000000092"}},
		{"HasReadAccess = true", nil},
		{"(RecordId = '001000000000091' OR HasReadAccess = true)", nil},
	} {
		for _, user := range []storage.ID{storage.ID(storage.DefaultUserID), reader} {
			text := "SELECT RecordId, HasReadAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = '" + string(user) + "' AND " + tc.filter
			query, err := soql.Parse(text)
			if err != nil {
				t.Fatal(err)
			}
			all := recordAccessTestRows(machine.orgWithSyntheticUserRecordAccess(false, text, fields, nil))
			got := recordAccessTestRows(machine.orgWithSyntheticUserRecordAccess(false, text, fields, query.Where))
			if tc.want == nil {
				if len(all) == 0 || !reflect.DeepEqual(got, all) {
					t.Errorf("%s: %d rows, want all %d", tc.filter, len(got), len(all))
				}
				continue
			}
			var want []storage.Record
			users := map[storage.ID]bool{}
			for _, row := range all {
				users[row.Fields["UserId"].ID] = true
				if slices.Contains(tc.want, row.Fields["RecordId"].ID) {
					want = append(want, row)
				}
			}
			if len(all) <= len(want) || len(want) < len(tc.want) || !reflect.DeepEqual(got, want) {
				t.Errorf("%s for %s: rows %v, want %v", tc.filter, user, got, want)
			}
			if !users[user] {
				t.Errorf("%s: no rows of user %s", tc.filter, user)
			}
		}
	}
}

// Every filter form reaches the same rows from Apex.
func TestUserRecordAccessNamedRecordForms(t *testing.T) {
	runUserRecordAccessIdentityProbe(t, `
		List<Account> targets = new List<Account>();
		for (Integer i = 0; i < 20; i++) targets.add(new Account(Name = 'T' + i));
		insert targets;
		Id me = UserInfo.getUserId();
		Id one = targets[3].Id;
		String short15 = String.valueOf(one).left(15);
		List<Id> ids = new List<Id>();
		for (Account a : targets) ids.add(a.Id);
		Set<Id> idSet = new Set<Id>(ids);
		Map<String, Object> binds = new Map<String, Object>{'me' => me, 'one' => one, 'ids' => ids};
		System.assertEquals(one, [SELECT RecordId FROM UserRecordAccess WHERE UserId = :me AND RecordId = :one].RecordId);
		System.assertEquals(one, [SELECT RecordId FROM UserRecordAccess WHERE RecordId = :short15 AND UserId = :me].RecordId);
		List<UserRecordAccess> all20 = [SELECT RecordId, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :ids];
		System.assertEquals(20, all20.size());
		System.assertEquals(all20, [SELECT RecordId, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :idSet]);
		System.assertEquals(20, Database.query('SELECT RecordId FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :ids').size());
		System.assertEquals(1, Database.query('SELECT RecordId FROM UserRecordAccess WHERE UserId = \'' + me + '\' AND RecordId = \'' + one + '\'').size());
		System.assertEquals(20, Database.queryWithBinds('SELECT RecordId FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :ids', binds, AccessLevel.USER_MODE).size());
		System.assertEquals(1, Database.queryWithBinds('SELECT RecordId FROM UserRecordAccess WHERE UserId = :me AND RecordId = :one', binds, AccessLevel.USER_MODE).size());
		List<Id> none = new List<Id>();
		System.assertEquals(0, [SELECT RecordId FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :none].size());
	`)
}

// The query must not compute access for records its filter does not name.
func TestUserRecordAccessLeavesOtherRecordsAlone(t *testing.T) {
	machine, _ := recordAccessTestVM(t)
	query, err := soql.Parse("SELECT RecordId FROM UserRecordAccess WHERE RecordId = '001000000000091'")
	if err != nil {
		t.Fatal(err)
	}
	rows := recordAccessTestRows(machine.orgWithSyntheticUserRecordAccess(false, "", nil, query.Where))
	if len(rows) != 1 || !strings.HasPrefix(string(rows[0].Fields["RecordId"].ID), "001000000000091") {
		t.Fatalf("rows = %v, want the named record only", rows)
	}
}

// A whole query must end the same, rows and order or error, whether rows were
// computed for every record or only for the records its filter names.
func TestUserRecordAccessQueryMatchesWholeOrgRows(t *testing.T) {
	machine, reader := recordAccessTestVM(t)
	machine.Org.Namespace = "ns"
	many := "'001000000000091', '001000000000092', '00100000000009a', '500000000000091'"
	for i := range 250 {
		many += fmt.Sprintf(", '001000000001%03d'", i)
	}
	four := "RecordId IN ('500000000000091', '00100000000009a', '001000000000091', '001000000000092AAA')"
	for _, tail := range []string{
		"AND " + four,
		"AND " + four + " ORDER BY RecordId DESC LIMIT 2",
		"AND " + four + " ORDER BY MaxAccessLevel, RecordId LIMIT 2 OFFSET 1",
		"AND " + four + " AND HasEditAccess = true",
		"AND " + four + " AND RecordId = '001000000000091AAA'",
		"AND (RecordId = '001000000000091' OR RecordId = '500000000000091')",
		"AND (RecordId = '001000000000091' OR HasReadAccess = true)",
		"AND RecordId IN (" + many + ")",
		"AND RecordId IN ('001000000000091', '001000000000091', '001000000000091AAA')",
		"AND RecordId IN ('001000000000091', null)",
		"AND RecordId IN ('001000000000091', 'bad')",
		"AND RecordId = null",
		"AND RecordId = '001000000000777'",
		"AND RecordId != '001000000000091'",
		"AND (NOT RecordId = '001000000000091')",
		"AND RecordId NOT IN ('001000000000091')",
		"AND RecordId IN (SELECT Id FROM Account)",
		"AND RecordId = '00100000000009a' AND Id = '0UR000000000001'",
		"AND RecordId = '00100000000009a' AND ns__Id = '0UR000000000001'",
	} {
		for _, user := range []storage.ID{storage.ID(storage.DefaultUserID), reader} {
			text := "SELECT RecordId, HasReadAccess, HasEditAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = '" + string(user) + "' " + tail
			query, err := soql.Parse(text)
			if err != nil {
				continue // Neither path is reached.
			}
			run := func(where *soql.Condition) (string, int) {
				org := machine.orgWithSyntheticUserRecordAccess(false, text, query.Fields, where)
				result, err := soql.Execute(org, query)
				if err != nil {
					return "error: " + err.Error(), 0
				}
				var out strings.Builder
				for _, row := range result.Records {
					fmt.Fprintln(&out, row.ID, row.Fields)
				}
				return out.String(), len(result.Records)
			}
			want, rows := run(nil)
			got, _ := run(query.Where)
			if got != want {
				t.Errorf("%s:\ngot  %s\nwant %s", tail, got, want)
			}
			if tail == "AND "+four && user != reader && rows != 4 {
				t.Errorf("%s: %d rows, want 4 (%s)", tail, rows, want)
			}
		}
	}
}

// The row Id numbers a row among all rows. Queries see it, also after FOR VIEW
// and FOR REFERENCE, so computing fewer rows must not renumber them.
func TestUserRecordAccessRowIDQueries(t *testing.T) {
	for _, clause := range []string{"FOR VIEW", "FOR REFERENCE"} {
		t.Run(clause, func(t *testing.T) {
			runUserRecordAccessIdentityProbe(t, `
				List<Account> targets = new List<Account>{ new Account(Name = 'A'), new Account(Name = 'B') };
				insert targets;
				Id me = UserInfo.getUserId();
				Id second = targets[1].Id;
				UserRecordAccess seen = [SELECT RecordId FROM UserRecordAccess WHERE UserId = :me AND RecordId = :second `+clause+`];
				System.assertEquals(0, [SELECT Id FROM RecentlyViewed WHERE Id = '0UR000000000001'].size());
				System.assertEquals(1, [SELECT Id FROM RecentlyViewed WHERE Id = '0UR000000000002'].size());
			`)
		})
	}
	runUserRecordAccessIdentityProbe(t, `
		List<Account> targets = new List<Account>{ new Account(Name = 'A'), new Account(Name = 'B') };
		insert targets;
		Id me = UserInfo.getUserId();
		Id second = targets[1].Id;
		Map<String, Object> binds = new Map<String, Object>{ 'me' => me, 'second' => second };
		String head = 'SELECT RecordId FROM UserRecordAccess r WHERE UserId = :me AND RecordId = :second AND ';
		for (String key : new List<String>{ '0UR000000000001', '0UR000000000002' }) {
			Integer expected = key.endsWith('2') ? 1 : 0;
			binds.put('key', key);
			Integer before = Limits.getQueryRows();
			System.assertEquals(expected, [SELECT RecordId FROM UserRecordAccess r WHERE UserId = :me AND RecordId = :second AND r.Id = :key].size());
			System.assertEquals(expected, Database.query(head + 'r.Id = :key', AccessLevel.USER_MODE).size());
			System.assertEquals(expected, Database.queryWithBinds(head + 'Id = :key', binds, AccessLevel.USER_MODE).size());
			System.assertEquals(before + 3 * expected, Limits.getQueryRows());
		}

		List<Id> ids = new List<Id>{ second, null, second };
		binds.put('ids', ids);
		String listed = 'SELECT RecordId FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :ids';
		List<String> seen = new List<String>();
		for (Integer i = 0; i < 3; i++) {
			Integer before = Limits.getQueryRows();
			String outcome;
			try {
				List<UserRecordAccess> rows;
				if (i == 0) rows = [SELECT RecordId FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :ids WITH USER_MODE];
				if (i == 1) rows = Database.query(listed, AccessLevel.USER_MODE);
				if (i == 2) rows = Database.queryWithBinds(listed, binds, AccessLevel.USER_MODE);
				outcome = 'rows ' + rows.size();
			} catch (Exception e) {
				outcome = e.getTypeName() + ': ' + e.getMessage();
			}
			seen.add(outcome + ' / ' + (Limits.getQueryRows() - before));
		}
		System.assertEquals(seen[0], seen[1]);
		System.assertEquals(seen[0], seen[2]);
	`)
}
