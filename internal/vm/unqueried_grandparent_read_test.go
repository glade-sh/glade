package vm

import (
	"slices"
	"strings"
	"testing"
)

// A queried parent knows its own parent only if the query asked for it, also
// when it has none.
//
// NATIVE internal/apextest/testdata/conformance/write_through_missing_parent/org.tsv MisT.queriedParentNameParentSet, MisT.queriedParentParentNameParentSet istest 50.0, 62.0, 67.0, 68.0
func TestAnUnqueriedParentOfAQueriedParentThrows(t *testing.T) {
	const unqueried = "System.SObjectException SObject row was retrieved via SOQL without querying the requested field: Account.Parent"
	for _, tc := range []struct{ name, grandparent, fields, want string }{
		{"not asked for, empty", "null", "Id, Parent.Name", unqueried},
		{"not asked for, set", "g.Id", "Id, Parent.Name", unqueried},
		{"asked for, empty", "null", "Id, Parent.Parent.Name", "read null"},
		{"asked for, set", "g.Id", "Id, Parent.Parent.Name", "read g"},
	} {
		for _, api := range []string{"50.0", "62.0", "67.0"} {
			debug := runAnonymousAt(t, api, strings.NewReplacer("GRAND", tc.grandparent, "FIELDS", tc.fields).Replace(`
Account g = new Account(Name = 'g'); insert g; Account p = new Account(Name = 'p', ParentId = GRAND); insert p; insert new Account(Name = 'one', ParentId = p.Id);
Account a = [SELECT FIELDS FROM Account WHERE Name = 'one'];
String said; try { said = 'read ' + a.Parent.Parent.Name; } catch (Exception e) { said = e.getTypeName() + ' ' + e.getMessage(); }
System.debug(said);`))
			if !slices.Contains(debug, tc.want) {
				t.Errorf("%s, API %s: got %q, want %q", tc.name, api, debug, tc.want)
			}
		}
	}
}
