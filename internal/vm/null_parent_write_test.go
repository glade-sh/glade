package vm

import (
	"slices"
	"strings"
	"testing"
)

// A write to a field of a parent that the record does not have throws an
// exception that a catch sees: for a parent that the query did not ask for the
// one of an unqueried field, for every other record a NullPointerException.
//
// NATIVE internal/apextest/testdata/conformance/record_cycle_clones/org.tsv CycT.writeThroughNullParent, CycT.writeThroughNullGrandParent istest 50.0, 62.0, 67.0, 68.0
func TestWriteThroughAParentThatIsNotThere(t *testing.T) {
	const (
		null      = "System.NullPointerException Attempt to de-reference a null object"
		unqueried = "System.SObjectException SObject row was retrieved via SOQL without querying the requested field: Account.Parent"
		stored    = "Account p = new Account(Name = 'p'); insert p; insert new Account(Name = 'one', ParentId = PARENT); Account a = [SELECT FIELDS FROM Account WHERE Name = 'one']; "
	)
	query := func(parent, fields string) string {
		return strings.NewReplacer("PARENT", parent, "FIELDS", fields).Replace(stored)
	}
	for _, tc := range []struct{ name, record, want string }{
		{"a new record", "Account a = new Account(Name = 'one'); ", null},
		{"only the Id of the parent", "Account a = new Account(Name = 'one', ParentId = '001000000000001AAA'); ", null},
		{"a parent set to null", "Account none; Account a = new Account(Name = 'one', Parent = none); ", null},
		{"after an insert", "Account a = new Account(Name = 'one'); insert a; ", null},
		{"queried without the parent, which is empty", query("null", "Id, Name"), unqueried},
		{"queried without the parent, which is set", query("p.Id", "Id, Name"), unqueried},
		{"queried with ParentId", query("p.Id", "Id, Name, ParentId"), unqueried},
		// No row asks for a write after an update. A read of such a record throws
		// this too, ParAfterT.afterAccountSave of parent_of_unqueried_record.
		{"queried without the parent, then updated", query("p.Id", "Id, Name") + "update a; ", unqueried},
		{"queried with Parent.Name, which is empty", query("null", "Id, Parent.Name"), null},
		{"queried with Parent.Name", query("p.Id", "Id, Parent.Name"), "x"},
		{"a parent that is there", "Account a = new Account(Name = 'two', Parent = new Account(Name = 'one')); ", "x"},
	} {
		for _, api := range []string{"50.0", "62.0", "67.0"} {
			debug := runAnonymousAt(t, api, tc.record+"String said; try { a.Parent.Name = 'x'; said = a.Parent.Name; } catch (Exception e) { said = e.getTypeName() + ' ' + e.getMessage(); } System.debug(said);")
			if !slices.Contains(debug, tc.want) {
				t.Errorf("%s, API %s: got %q, want %q", tc.name, api, debug, tc.want)
			}
		}
	}
	for _, tc := range []struct{ name, record, want string }{
		{"a new parent without one", "Account a = new Account(Name = 'two', Parent = new Account(Name = 'one')); ", null},
		{"queried with Parent.Name", query("p.Id", "Id, Parent.Name"), unqueried},
		{"queried with Parent.Parent.Name, which is empty", query("p.Id", "Id, Parent.Parent.Name"), null},
	} {
		debug := runAnonymousAt(t, "67.0", tc.record+"String said = 'nothing'; try { a.Parent.Parent.Name = 'x'; } catch (Exception e) { said = e.getTypeName() + ' ' + e.getMessage(); } System.debug(said);")
		if !slices.Contains(debug, tc.want) {
			t.Errorf("the parent's parent, %s: got %q, want %q", tc.name, debug, tc.want)
		}
	}
}
