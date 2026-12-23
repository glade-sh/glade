package vm

import "testing"

// The rule reads declared types, so a loosely typed collection is still
// searched and a write through one alias reaches the other.
func TestLooselyTypedCollectionsKeepAliases(t *testing.T) {
	machine := New(nil)
	program, err := CompileAnonymous(`
List<Object> loose = new List<Object>();
List<String> names = new List<String>{ 'a' };
loose.add(names);
names.add('b');
System.assertEquals(2, ((List<String>) loose[0]).size());
((List<String>) loose[0]).add('c');
System.assertEquals(3, names.size());

Map<String, List<Integer>> typed = new Map<String, List<Integer>>();
List<Integer> numbers = new List<Integer>();
typed.put('n', numbers);
numbers.add(1);
typed.get('n').add(2);
System.assertEquals(2, numbers.size());
System.assertEquals(2, typed.get('n').size());

List<Map<String, Integer>> rows = new List<Map<String, Integer>>{ new Map<String, Integer>() };
Map<String, Integer> row = rows[0];
row.put('x', 1);
System.assertEquals(1, rows[0].size());
Object hidden = numbers;
List<Object> wrapper = new List<Object>{ hidden };
numbers.add(3);
System.assertEquals(3, ((List<Integer>) wrapper[0]).size());
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
