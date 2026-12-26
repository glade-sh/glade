package vm

import (
	"reflect"
	"testing"
)

// Within a frozen generation the calls of a namespaced project share the entries
// and keys of their projection. What a program does to its map stays with it.
func TestGlobalDescribeProjectionSharesOnlyImmutableKeys(t *testing.T) {
	base, template := describeSharePrimedBaseFor(t, true)
	machine := describeShareClone(base, template)

	first := machine.globalDescribeMapValue()
	second := machine.globalDescribeMapValue()
	if !isGlobalDescribeMap(first) || len(first.Coll.GetMap()) == 0 {
		t.Fatalf("projection shape: runtime=%q size=%d", first.Runtime, len(first.Coll.GetMap()))
	}
	if !sameMapBacking(first.Coll.GetMapKeys(), second.Coll.GetMapKeys()) {
		t.Fatal("separate calls rebuilt immutable projection keys")
	}
	if sameMapBacking(first.Coll.GetMap(), machine.schemaGlobalDescribe().Coll.GetMap()) {
		t.Fatal("projection shares the raw describe storage")
	}
	view, err := machine.coerceAssignable("Map<String,Schema.SObjectType>", second)
	if err != nil {
		t.Fatal(err)
	}
	if view.Ref == second.Ref {
		t.Fatal("typed describe exposed the cached projection storage")
	}
	if len(view.Coll.GetMap()) != len(second.Coll.GetMap()) {
		t.Fatalf("typed view size %d, want %d", len(view.Coll.GetMap()), len(second.Coll.GetMap()))
	}

	neighbor := describeShareClone(base, template)
	before := globalDescribeMapDigest(first.Coll.GetMap())
	unchanged := func(after string, values map[string]Value) {
		t.Helper()
		for name, value := range values {
			if !reflect.DeepEqual(globalDescribeMapDigest(value.Coll.GetMap()), before) {
				t.Errorf("%s reached the map of %s", after, name)
			}
		}
	}

	// A holder that is written to detaches its own copy.
	written := view
	machine.prepareSharedMapMutation(&written)
	delete(written.Coll.GetMap(), mapKey(String("account")))
	if len(written.Coll.GetMap()) != len(view.Coll.GetMap())-1 {
		t.Fatal("the writer does not see its own write")
	}
	unchanged("a write to one holder", map[string]Value{"the first call": first, "the second call": second, "the typed view": view, "the next call": machine.globalDescribeMapValue(), "another VM": neighbor.globalDescribeMapValue()})

	// Apex cannot write to a global describe. The raw map below it can be
	// written, and only this VM's later calls see that.
	if _, _, err := machine.callValueMember("", machine.schemaGlobalDescribe(), "put", []Value{String("private"), sObjectTypeToken("Account")}, &Result{}); err != nil {
		t.Fatal(err)
	}
	if next := machine.globalDescribeMapValue(); len(next.Coll.GetMap()) != len(first.Coll.GetMap())+1 || len(next.Coll.GetMapKeys()) != len(next.Coll.GetMap()) {
		t.Errorf("after a raw write: %d entries and %d keys, want %d", len(next.Coll.GetMap()), len(next.Coll.GetMapKeys()), len(first.Coll.GetMap())+1)
	}
	unchanged("a raw write", map[string]Value{"the first call": first, "the second call": second, "another VM": neighbor.globalDescribeMapValue(), "a new VM": describeShareClone(base, template).globalDescribeMapValue()})
}
