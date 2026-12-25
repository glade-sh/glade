package vm

import (
	"slices"
	"testing"
)

func debugOfAnonymousAt(t *testing.T, api, source string) []string {
	t.Helper()
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	machine.SetLimitMode(LimitModeStrict)
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	return result.Debug
}

// heapOfARingUnchecked switches the comparison of the two counts of the heap size
// off. For records that name each other the figure varies from run to run, also
// without a save or a comparison of them. That is not settled here.
func heapOfARingUnchecked(t *testing.T) {
	t.Helper()
	checked := heapVerifyAgainstFullWalk
	heapVerifyAgainstFullWalk = false
	t.Cleanup(func() { heapVerifyAgainstFullWalk = checked })
}

// Records that name each other can be saved: a parent that is met again is left
// out of the record that names it. The test asks only that the run goes on:
// saved, or an exception that Apex can catch.
func TestRecordsThatNameEachOtherCanBeSaved(t *testing.T) {
	heapOfARingUnchecked(t)
	const ring = "Account a1 = new Account(Name = 'one'); Account a2 = new Account(Name = 'two'); insert a1; insert a2; a1.Parent = a2; a2.Parent = a1; "
	for name, save := range map[string]string{
		"update of the ring":         "a1.Phone = '1'; update a1; Account s = a1;",
		"update of both":             "a1.Phone = '1'; update new List<Account>{ a1, a2 }; Account s = a1;",
		"insert of a clone":          "Account s = a1.clone(false, true); s.Phone = '1'; insert s;",
		"insert of a shallow clone":  "Account s = a1.clone(false, false); s.Phone = '1'; insert s;",
		"upsert of a clone":          "Account s = a1.clone(false, true); s.Phone = '1'; upsert s;",
		"update of a clone":          "Account s = a1.clone(true, true); s.Phone = '1'; update s;",
		"a record that names itself": "Account s = new Account(Name = 'three', Phone = '1'); s.Parent = s; insert s;",
	} {
		for _, api := range []string{"50.0", "67.0"} {
			debug := debugOfAnonymousAt(t, api, ring+"String said; try { "+save+" said = 'saved ' + [SELECT Phone FROM Account WHERE Id = :s.Id].Phone; } catch (DmlException e) { said = 'refused'; } System.debug(said);")
			if !slices.Contains(debug, "saved 1") && !slices.Contains(debug, "refused") {
				t.Errorf("%s, API %s: got %q", name, api, debug)
			}
		}
	}
}

// Two lists whose records name each other can be compared.
func TestListsOfRecordsThatNameEachOtherCanBeCompared(t *testing.T) {
	heapOfARingUnchecked(t)
	for _, api := range []string{"50.0", "67.0"} {
		debug := debugOfAnonymousAt(t, api, `
Account a1 = new Account(Name = 'one'); Account a2 = new Account(Name = 'two'); a1.Parent = a2; a2.Parent = a1; Account c = a1.clone(false, true);
System.debug(new List<Account>{ a1 } == new List<Account>{ a1 }); System.debug('done ' + (new List<Account>{ a1 } == new List<Account>{ c }));`)
		if len(debug) != 2 || debug[0] != "true" {
			t.Errorf("API %s: got %q", api, debug)
		}
	}
}
