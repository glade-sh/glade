package vm

import (
	"reflect"
	"testing"
)

// The scalar-only shortcut in collectAdditionalStaticFieldValueRefsInFieldWithChildHints
// walks only the collection itself. For a List or Set of scalars that must leave
// the same index and count the same visits as the full walk, whether or not the
// collection is already indexed in the field.
func TestStaticScalarCollectionWalkMatchesFullWalk(t *testing.T) {
	location := staticFieldRef{ClassName: "Helper", FieldName: "log"}
	other := staticFieldRef{ClassName: "Helper", FieldName: "other"}
	children := []Value{Int(1), String("a"), Null, Decimal(2.5), Bool(true), Int(1)}
	for _, value := range []Value{List(children...), Set(children...)} {
		for _, known := range []staticFieldRef{{}, location, other} {
			fresh := func() staticRefIdx {
				index := staticRefIdx{refs: map[uint64]bool{}, fields: map[uint64]staticFieldRefSet{}}
				if known != (staticFieldRef{}) {
					index.add(value.Ref, known)
				}
				return index
			}
			full, short := fresh(), fresh()
			var fullVisits, shortVisits uint64
			collectAdditionalStaticFieldValueRefsWithVisits(value, &full, location, map[uint64]bool{}, true, &fullVisits, nil)
			scalars, ok := scalarOnlyCollectionChildren(value)
			if !ok || scalars != len(value.Coll.GetList())+len(value.Coll.GetSet()) {
				t.Fatalf("%s: scalarOnlyCollectionChildren = %d %v", value.Kind, scalars, ok)
			}
			root := value
			root.SetList(nil)
			root.SetSet(nil)
			shortVisits = uint64(scalars)
			collectAdditionalStaticFieldValueRefsWithVisits(root, &short, location, map[uint64]bool{}, true, &shortVisits, nil)
			if !reflect.DeepEqual(full, short) || fullVisits != shortVisits {
				t.Fatalf("%s known=%v: full %#v (%d visits), shortcut %#v (%d visits)", value.Kind, known, full, fullVisits, short, shortVisits)
			}
		}
	}
	for _, child := range []Value{List(Int(1)), Set(Int(1)), Map(), Object("Account"), {Kind: ValueInt, Int: 1, Ref: 9}} {
		if _, ok := scalarOnlyCollectionChildren(List(Int(1), child)); ok {
			t.Fatalf("child %s with ref %d counted as scalar", child.Kind, child.Ref)
		}
	}
	if _, ok := scalarOnlyCollectionChildren(Map()); ok {
		t.Fatal("a Map is not a scalar-only List or Set")
	}
}

// Propagating a scalar append can replace a different backing at a second
// static field. Reindex that field even when the original field needs no scan.
func TestStaticListScalarAppendIndexesDetachedAlias(t *testing.T) {
	machine := New(nil)
	child := Object("Child")
	current := List(child)
	current.Type = "List<Object>"
	detached := current
	detached.SetList([]Value{Int(1)})
	class := Class{Name: "Buffers", StaticFields: map[string]Field{
		"primary": {Name: "primary", Type: current.Type, Value: current, Static: true},
		"other":   {Name: "other", Type: current.Type, Value: detached, Static: true},
	}}
	machine.Classes[class.Name] = class
	machine.buildStaticValueRefs()
	location := staticFieldRef{ClassName: class.Name, FieldName: "other"}
	if machine.staticValueRefFields[child.Ref].contains(location) {
		t.Fatal("detached alias already indexes the child")
	}

	updated := current
	updated.SetList(append(updated.Coll.GetList(), Int(2)))
	insertion := scalarInsertionWriteback{before: insertionBackingOf(current), after: insertionBackingOf(updated)}
	machine.writeStaticFieldAfterInsertion(class.Name, "primary", class, class.StaticFields["primary"], updated, &insertion)
	if insertion.staticListField.FieldName != "primary" {
		t.Fatal("scalar append did not establish the indexed field")
	}
	machine.propagateCollectionMutationFromSnapshotWithStaticIndexDelta(snapshotAlias(current), updated, nil, &insertion)
	if !machine.staticValueRefFields[child.Ref].contains(location) {
		t.Fatal("scalar append failed to index the child gained by the detached alias")
	}
}
