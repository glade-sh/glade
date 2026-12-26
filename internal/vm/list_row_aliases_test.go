package vm

import "testing"

func TestIndexedRowWriteRefreshesDuplicateAfterReplacement(t *testing.T) {
	machine := New(nil)
	row := List(Int(0))
	row.Type = "List<Integer>"
	other := List(Int(1))
	other.Type = row.Type
	outer := List(row, other)
	outer.Type = "List<List<Integer>>"
	owner := Object("Buffer")
	owner.Fields["rows"] = outer
	machine.Globals["this"] = owner
	machine.VarTypes["this"] = owner.Type

	write := func(value int64) {
		t.Helper()
		if _, _, err := machine.callListValueMember("", row, "set", []Value{Int(0), Int(value)}, &Result{}); err != nil {
			t.Fatal(err)
		}
	}
	write(2)
	if machine.rowAliases == nil {
		t.Fatal("expected an index for distinct rows")
	}
	// A second slot now holds a stale view with the first row's identity.
	// Its detached backing needs the normal alias walk on the next write.
	detached := row
	detached.SetList([]Value{Int(3)})
	machine.setListElement(outer, 1, detached)
	write(4)
	if outer.Coll.GetList()[0].Coll.GetList()[0].Int != 4 || outer.Coll.GetList()[1].Coll.GetList()[0].Int != 4 || !sameSliceBacking(outer.Coll.GetList()[1].Coll.GetList(), row.Coll.GetList()) {
		t.Fatal("duplicate row did not acquire the updated backing")
	}
}
