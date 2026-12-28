package vm

import "testing"

func recordCopiesVM(t *testing.T) *VM {
	t.Helper()
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	return machine
}

func accountWithRef(ref uint64, name string) Value {
	account := Object("Account")
	account.Ref = ref
	account.Fields["Name"] = String(name)
	return account
}

// Every level holds the level below twice, so that 2^60 ways lead to the
// record. Reading a container once per way never ends.
func TestSaveReadsSharedContainersOnce(t *testing.T) {
	// Only the slow comparison walks every path through this graph.
	previous := recordPathVerify
	recordPathVerify = false
	defer func() { recordPathVerify = previous }()
	machine := recordCopiesVM(t)
	account := accountWithRef(42, "Acme")
	level := List(account)
	for range 60 {
		level = List(level, level)
	}
	machine.Globals["levels"] = level
	for _, values := range []Value{List(account), List(account, accountWithRef(43, "Other"))} {
		records, _, err := machine.recordsFromValue(values)
		if err != nil {
			t.Fatal(err)
		}
		if name, _ := records[0].GetField("Name"); name.String != "Acme" {
			t.Fatalf("Name = %q", name.String)
		}
	}
}

// The copy that differs sits behind each kind of container and behind an
// object that refers to itself.
func TestSaveFindsCopiesWithOwnFields(t *testing.T) {
	inMap := func(value Value) Value {
		out := Map()
		out.Coll.GetMap()["string:a"], out.Coll.GetMapKeys()["string:a"] = value, String("a")
		return out
	}
	asKey := func(value Value) Value {
		out := Map()
		out.Coll.GetMap()["string:a"], out.Coll.GetMapKeys()["string:a"] = String("a"), value
		return out
	}
	inSet := func(value Value) Value {
		out := Set()
		out.SetSet(append(out.Coll.GetSet(), value))
		return out
	}
	inObject := func(value Value) Value {
		out := Object("Holder")
		out.Ref = 7
		out.Fields["self"], out.Fields["record"] = out, value
		return out
	}
	for name, wrap := range map[string]func(Value) Value{
		"variable": func(value Value) Value { return value }, "list": func(value Value) Value { return List(value) },
		"map": inMap, "key": asKey, "set": inSet, "object": inObject,
	} {
		for _, inScope := range []bool{false, true} {
			for _, peers := range []int{0, 1} {
				machine := recordCopiesVM(t)
				record := accountWithRef(42, "Acme")
				other := accountWithRef(42, "Acme")
				other.Fields["Site"] = String("North")
				machine.Globals["record"] = record
				if inScope {
					machine.scopeStack = []map[string]Value{{"holder": wrap(other)}}
				} else {
					machine.Globals["holder"] = wrap(other)
				}
				values := List(record)
				for range peers {
					values.SetList(append(values.Coll.GetList(), accountWithRef(43, "Peer")))
				}
				if machine.recordsShareFields(values.Coll.GetList()) {
					t.Fatalf("%s: the other copy was not found", name)
				}
				records, _, err := machine.recordsFromValue(values)
				if err != nil {
					t.Fatal(err)
				}
				if site, ok := records[0].GetField("Site"); !ok || site.String != "North" {
					t.Fatalf("%s: Site = %#v, %v", name, site, ok)
				}
			}
		}
	}
}

func TestRecordsShareFields(t *testing.T) {
	machine := recordCopiesVM(t)
	record, peer := accountWithRef(42, "Acme"), accountWithRef(43, "Peer")
	nested := accountWithRef(42, "Acme")
	record.Fields["Nested"] = List(record)
	machine.Globals["record"], machine.Globals["list"] = record, List(record, peer)
	if !machine.recordsShareFields([]Value{record}) || !machine.recordsShareFields([]Value{record, peer}) {
		t.Fatal("copies with one field map were kept apart")
	}
	if machine.recordsShareFields([]Value{record, nested}) {
		t.Fatal("two copies in one list count as one")
	}
	bare := Value{Kind: ValueObject, Type: "Account", Ref: 44}
	if machine.recordsShareFields([]Value{bare}) {
		t.Fatal("a record without a field map cannot be compared")
	}
	if len(machine.recordCopies.seen)+len(machine.recordCopies.fields) != 0 {
		t.Fatal("the search keeps containers alive")
	}
}
