package vm

import (
	"fmt"
	"testing"
)

// madeTypeMachine has statics that hold collections made with another type
// than the one they are held as.
func madeTypeMachine(t testing.TB) (*VM, *PerfRecorder) {
	t.Helper()
	machine, recorder := staticInsertMachine(t)
	class := Class{Name: "ViewStore", StaticFields: map[string]Field{
		"Rows":   {Name: "Rows", Type: "List<Object>", Static: true, Access: "public"},
		"ByName": {Name: "ByName", Type: "Map<String,Object>", Static: true, Access: "public"},
		"ByRow":  {Name: "ByRow", Type: "Map<Integer,Object>", Static: true, Access: "public"},
		"Groups": {Name: "Groups", Type: "Map<String,Map<String,Object>>", Static: true, Access: "public", Value: typedMap("Map<String,Map<String,Object>>")},
	}}
	if err := machine.RegisterClass(class); err != nil {
		t.Fatal(err)
	}
	runStaticInsert(t, machine, `
ViewStore.Rows = new List<List<Account>>();
ViewStore.ByName = new Map<String,List<Account>>();
ViewStore.ByRow = new Map<Integer,List<Account>>();
ViewStore.Groups.put('first', new Map<String,List<Account>>());
ViewStore.Groups.get('first').put('seed', new List<Account>{ new Account(Name = 'seed') });
ViewStore.Rows.add(new List<Account>{ new Account(Name = 'first row') });
`)
	fields := machine.Classes["ViewStore"].StaticFields
	for name, value := range map[string]Value{
		"Rows": fields["Rows"].Value, "ByName": fields["ByName"].Value, "ByRow": fields["ByRow"].Value,
		"Groups.first": fields["Groups"].Value.Coll.GetMap()[mapKey(String("first"))],
	} {
		if value.Runtime == "" || value.Runtime == value.Type {
			t.Fatalf("%s is held as %q and notes no other made type (%q)", name, value.Type, value.Runtime)
		}
	}
	return machine, recorder
}

// A collection that is held as a wider type notes the type it was made with.
// Its content is as ordinary as before, so an insertion still indexes only the
// value it stores.
func TestStaticInsertIntoCollectionHeldAsWiderTypeIndexesOnlyTheInsertedValue(t *testing.T) {
	for name, statement := range map[string]string{
		"list add":    "ViewStore.Rows.add(value);",
		"list addAll": "ViewStore.Rows.addAll(new List<List<Account>>{ value });",
		"string key":  "ViewStore.ByName.put('k' + i, value);",
		"integer key": "ViewStore.ByRow.put(i, value);",
		"nested map":  "ViewStore.Groups.get('first').put('k' + i, value);",
	} {
		t.Run(name, func(t *testing.T) {
			visits := func(insertions int) uint64 {
				machine, recorder := madeTypeMachine(t)
				before := recorder.Snapshot().StaticAlias.RefScanVisits
				runStaticInsert(t, machine, fmt.Sprintf(`
for (Integer i = 0; i < %d; i++) {
    List<Account> value = new List<Account>{ new Account(Name = 'r' + i) };
    %s
}`, insertions, statement))
				assertStaticRefsMatchFresh(t, machine)
				return recorder.Snapshot().StaticAlias.RefScanVisits - before
			}
			few, many := visits(100), visits(400)
			if many > 6*few {
				t.Errorf("100 insertions visited %d references, 400 visited %d", few, many)
			}
		})
	}
}

// A write through any holder reaches the others, whatever type they name.
func TestStaticInsertIntoCollectionHeldAsWiderTypeKeepsAliases(t *testing.T) {
	machine, _ := madeTypeMachine(t)
	runStaticInsert(t, machine, `
Map<String,List<Account>> made = new Map<String,List<Account>>();
ViewStore.Groups.put('held', made);
List<Account> one = new List<Account>{ new Account(Name = 'one') };
for (Integer i = 0; i < 20; i++) {
    ViewStore.Groups.get('held').put('g' + i, new List<Account>{ new Account(Name = 'g' + i) });
}
ViewStore.Groups.get('held').put('one', one);
one.add(new Account(Name = 'two'));
System.assertEquals(21, made.size());
System.assertEquals(2, made.get('one').size());
System.assertEquals(2, ((List<Account>) ViewStore.Groups.get('held').get('one')).size());

// The same map under a second key, and the same list under a second one.
ViewStore.Groups.put('again', made);
made.put('two', one);
one.add(new Account(Name = 'three'));
System.assertEquals(22, ViewStore.Groups.get('again').size());
System.assertEquals(3, ((List<Account>) ViewStore.Groups.get('again').get('two')).size());
System.assertEquals(3, ((List<Account>) ViewStore.Groups.get('held').get('one')).size());
made.remove('one');
one.add(new Account(Name = 'four'));
System.assertEquals(false, ViewStore.Groups.get('held').containsKey('one'));
System.assertEquals(4, ((List<Account>) ViewStore.Groups.get('held').get('two')).size());
ViewStore.ByName.put('one', one);
one[0].Name = 'renamed';
System.assertEquals('renamed', ((List<Account>) ViewStore.ByName.get('one'))[0].Name);
`)
	assertStaticRefsMatchFresh(t, machine)
}

// A platform map answers from its source. Its writes keep the whole scan.
func TestStaticInsertDeltaLeavesPlatformCollectionsOut(t *testing.T) {
	machine, _ := madeTypeMachine(t)
	held := machine.Classes["ViewStore"].StaticFields["ByName"].Value
	if machine.insertedIndexDelta(held) == nil {
		t.Fatal("no delta for a map made with another type")
	}
	for _, runtime := range []string{"sobjectfieldmap:account", copiedSObjectFieldMapRuntime, fieldSetMapRuntime, globalDescribeMapType, "pagereference-headers", "sobject-populated-fields:account", "List<Account>"} {
		held.Runtime = runtime
		if machine.insertedIndexDelta(held) != nil {
			t.Errorf("delta for a map with the source %q", runtime)
		}
	}
}

// The path from a static registry over its record to the map in a field is
// learned once. It stays learned when the registry or the map in the field is
// held as a wider type: a put must not walk the other fields again.
func TestMapPutPathStaysLearnedForMapsHeldAsWiderType(t *testing.T) {
	for name, made := range map[string]struct{ registry, items string }{
		"registry": {registry: "Map<String,IndexedMapSpecialFactory>"},
		"items":    {items: "Map<String,IndexedMapNode>"},
		"both":     {registry: "Map<String,IndexedMapSpecialFactory>", items: "Map<String,IndexedMapNode>"},
	} {
		t.Run(name, func(t *testing.T) {
			const puts = 8
			machine, factory := mapPutStaticIndexFixture(t, 128, false, false)
			mapPutStaticIndexAddSecondFactory(machine, false)
			items := factory.Fields["Items"]
			items.Runtime = made.items
			factory.Fields["Items"] = items
			class := machine.Classes["IndexedMapRegistry"]
			delete(class.StaticFields, "Factory")
			registry := class.StaticFields["Registry"]
			registry.Value.Runtime = made.registry
			class.StaticFields["Registry"] = registry
			machine.Classes["IndexedMapRegistry"] = class
			machine.staticValueRefs, machine.staticValueRefFields = machine.collectStaticValueRefs()
			recorder := NewPerfRecorder()
			machine.SetPerfRecorder(recorder)
			for i := range puts {
				mapPutStaticIndexPut(t, machine, String(fmt.Sprintf("entry_%d", i)), mapPutStaticIndexNode("value"))
			}
			location := staticFieldRef{ClassName: "IndexedMapRegistry", FieldName: "Registry"}
			hint := machine.staticAliasChildHints[machine.staticAliasChildHintKey(snapshotAlias(machine.Globals["this"].Fields["Items"]), location)]
			// Any other hint walks the record of the registry again on each put.
			if hint.Kind != staticAliasChildHintMapValueMapField {
				t.Errorf("registry retained %q hint, want the learned path to the map", hint.Kind)
			}
			if hits := recorder.Snapshot().StaticAlias.ChildHintHits; hits < puts-1 {
				t.Errorf("cached path hits = %d, want at least %d", hits, puts-1)
			}
			held := machine.Classes["IndexedMapRegistry"].StaticFields["Registry"].Value
			retained := held.Coll.GetMap()[mapKey(String("factory"))].Fields["Items"]
			if held.Runtime != made.registry || retained.Runtime != made.items {
				t.Errorf("made types after the puts = %q and %q, want %q and %q", held.Runtime, retained.Runtime, made.registry, made.items)
			}
			if len(retained.Coll.GetMapOrder()) != puts || len(retained.Coll.GetMap()) != puts {
				t.Errorf("registry retained %d ordered keys and %d entries, want %d", len(retained.Coll.GetMapOrder()), len(retained.Coll.GetMap()), puts)
			}
			assertStaticRefsMatchFresh(t, machine)
		})
	}
}
