package vm

import (
	"slices"
	"testing"
)

// A query gives its one row where a record names its parent, in the
// constructor and in an assignment.
//
// NATIVE internal/apextest/testdata/conformance/insert_with_whole_parent/org.tsv WprTV62.insertQueriedParent istest 68.0
func TestAQueryGivesTheParentOfARecord(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"constructor", "Account a = new Account(Name = 'one', Parent = [SELECT Id, Name FROM Account WHERE Name = 'p']);", "read p"},
		{"assignment", "Account a = new Account(Name = 'one'); a.Parent = [SELECT Id, Name FROM Account WHERE Name = 'p'];", "read p"},
		{"constructor, no row", "Account a = new Account(Name = 'one', Parent = [SELECT Id, Name FROM Account WHERE Name = 'none']);", "System.QueryException List has no rows for assignment to SObject"},
	} {
		for _, api := range []string{"50.0", "62.0", "67.0"} {
			debug := runAnonymousAt(t, api, "insert new Account(Name = 'p'); String said; try { "+tc.source+` said = 'read ' + a.Parent.Name; } catch (Exception e) { said = e.getTypeName() + ' ' + e.getMessage(); }
System.debug(said);`)
			if !slices.Contains(debug, tc.want) {
				t.Errorf("%s, API %s: got %q, want %q", tc.name, api, debug, tc.want)
			}
		}
	}
}
