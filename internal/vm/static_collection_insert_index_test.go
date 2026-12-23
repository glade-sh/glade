package vm

import (
	"fmt"
	"testing"
)

func staticInsertMachine(t testing.TB) (*VM, *PerfRecorder) {
	t.Helper()
	machine := New(nil)
	class := Class{Name: "StaticStore", StaticFields: map[string]Field{
		"Rows":   {Name: "Rows", Type: "List<Account>", Static: true, Access: "public", Value: typedList("List<Account>")},
		"Unique": {Name: "Unique", Type: "Set<Account>", Static: true, Access: "public", Value: Value{Kind: ValueSet, Type: "Set<Account>", Ref: newValueRef()}},
		"ByName": {Name: "ByName", Type: "Map<String,Account>", Static: true, Access: "public", Value: typedMap("Map<String,Account>")},
		"ByRow":  {Name: "ByRow", Type: "Map<Integer,Account>", Static: true, Access: "public", Value: typedMap("Map<Integer,Account>")},
		"Groups": {Name: "Groups", Type: "Map<String,List<Account>>", Static: true, Access: "public", Value: typedMap("Map<String,List<Account>>")},
	}}
	if err := machine.RegisterClass(class); err != nil {
		t.Fatal(err)
	}
	recorder := NewPerfRecorder()
	machine.SetPerfRecorder(recorder)
	return machine, recorder
}

func runStaticInsert(t testing.TB, machine *VM, source string) {
	t.Helper()
	program, err := CompileAnonymous(source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// One insertion into a static collection can add references only through the
// value it stores. Scanning the elements that were already there made a
// growing registry quadratic. Four times the insertions may cost about four
// times the visits; a scan of the whole collection costs sixteen.
func TestStaticCollectionInsertIndexesOnlyTheInsertedValue(t *testing.T) {
	for name, statement := range map[string]string{
		"list add":          "StaticStore.Rows.add(row);",
		"list add at index": "StaticStore.Rows.add(0, row);",
		"list addAll":       "StaticStore.Rows.addAll(new List<Account>{ row });",
		"set add":           "StaticStore.Unique.add(row);",
		"string key":        "StaticStore.ByName.put('k' + i, row);",
		"integer key":       "StaticStore.ByRow.put(i, row);",
		"new list value":    "StaticStore.Groups.put('g' + i, new List<Account>{ row });",
		"nested list":       "StaticStore.Groups.get('first').add(row);",
	} {
		t.Run(name, func(t *testing.T) {
			visits := func(insertions int) uint64 {
				machine, recorder := staticInsertMachine(t)
				// The first statement builds the index before the loop.
				runStaticInsert(t, machine, fmt.Sprintf(`
StaticStore.Groups.put('first', new List<Account>{ new Account(Name = 'seed') });
StaticStore.Groups.get('first').add(new Account(Name = 'second'));
StaticStore.Rows.add(new Account(Name = 'first row'));
for (Integer i = 0; i < %d; i++) {
    Account row = new Account(Name = 'r' + i);
    %s
}`, insertions, statement))
				assertStaticRefsMatchFresh(t, machine)
				return recorder.Snapshot().StaticAlias.RefScanVisits
			}
			few, many := visits(100), visits(400)
			if many > 6*few {
				t.Errorf("100 insertions visited %d references, 400 visited %d", few, many)
			}
		})
	}
}

// The index exists so that a write through any alias reaches the static. The
// aliases here are made before, by and after the insertions.
func TestStaticCollectionInsertKeepsAliases(t *testing.T) {
	machine, _ := staticInsertMachine(t)
	runStaticInsert(t, machine, `
List<Account> held = new List<Account>();
for (Integer i = 0; i < 20; i++) {
    StaticStore.Groups.put('g' + i, new List<Account>{ new Account(Name = 'g' + i) });
}
StaticStore.Groups.put('held', held);
held.add(new Account(Name = 'one'));
List<Account> viaStatic = StaticStore.Groups.get('held');
viaStatic.add(new Account(Name = 'two'));
System.assertEquals(2, held.size());
System.assertEquals(2, StaticStore.Groups.get('held').size());

// The same list under a second key is one list.
StaticStore.Groups.put('again', held);
held.add(new Account(Name = 'three'));
System.assertEquals(3, StaticStore.Groups.get('held').size());
System.assertEquals(3, StaticStore.Groups.get('again').size());
StaticStore.Groups.get('again').add(new Account(Name = 'four'));
System.assertEquals(4, held.size());
System.assertEquals(4, viaStatic.size());

// Removing and replacing elements shifts the slots the index remembers.
StaticStore.Rows.addAll(held);
StaticStore.Rows.add(0, new Account(Name = 'zero'));
StaticStore.Rows.remove(1);
Account moved = StaticStore.Rows[1];
moved.Name = 'moved';
System.assertEquals('moved', held[1].Name);
StaticStore.Rows.set(1, new Account(Name = 'other'));
System.assertEquals('moved', held[1].Name);
StaticStore.ByName.put('row', moved);
moved.Name = 'moved again';
System.assertEquals('moved again', StaticStore.ByName.get('row').Name);
System.assertEquals('moved again', StaticStore.Groups.get('g0').size() == 1 ? held[1].Name : '');
`)
}
