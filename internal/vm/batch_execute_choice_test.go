package vm

import "testing"

// The rows of a chunk choose the execute method only where captured rows give the
// rule (NATIVE batch_two_execute_methods/org.tsv). In every other case
// batchExecuteChoices returns nil, and the overload is resolved as before.
func TestBatchRowsLeaveUncapturedCasesToTheOverload(t *testing.T) {
	context := Param{Name: "context", Type: "Database.BatchableContext"}
	for _, tc := range []struct {
		name, scope, row string
		static, chosen   bool
	}{
		{name: "records", scope: "List<SObject>", row: "Account", chosen: true},
		{name: "rows of AggregateResult", scope: "List<SObject>", row: "AggregateResult"},
		{name: "a static execute", scope: "List<SObject>", row: "Account", static: true},
		{name: "a scope that is no List", scope: "Iterable<SObject>", row: "Account"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := New(nil)
			org := testDataOrg()
			machine.SetOrg(&org)
			if err := machine.RegisterClass(Class{Name: "WorkBatch", Interfaces: []string{"Database.Batchable<SObject>"}, Methods: map[string]Method{
				"execute": {Name: "WorkBatch.execute", ClassName: "WorkBatch", ReturnType: "void", IsStatic: tc.static, Params: []Param{context, {Name: "scope", Type: tc.scope}}},
			}}); err != nil {
				t.Fatal(err)
			}
			if got := len(machine.batchableConcreteMethodsByName("WorkBatch", "execute")); got != 1 {
				t.Fatalf("the class has %d execute methods, want 1", got)
			}
			choices := machine.batchExecuteChoices("WorkBatch", "SObject", [][]Value{{Object(tc.row)}})
			if chosen := choices != nil; chosen != tc.chosen {
				t.Fatalf("the rows chose: %t, want %t (%v)", chosen, tc.chosen, choices)
			}
		})
	}
}

// Of two execute methods that fit a chunk equally well the rows choose none. The
// first of them must not win because it stands first.
func TestBatchRowsChooseNoneOfTwoEqualExecutes(t *testing.T) {
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	method := Method{Name: "WorkBatch.execute", ClassName: "WorkBatch"}
	for _, tc := range []struct {
		name     string
		elements []string
		chosen   bool
	}{
		{"two lists of the very type", []string{"Account", "Account"}, false},
		{"two lists of SObject", []string{"SObject", "SObject"}, false},
		{"one closer than the other", []string{"SObject", "Account"}, true},
		{"two equal ones and a closer one after them", []string{"SObject", "SObject", "Account"}, true},
	} {
		methods := []Method{method, method, method}[:len(tc.elements)]
		if _, chosen := machine.batchExecuteChoice(methods, tc.elements, "SObject", "Account"); chosen != tc.chosen {
			t.Errorf("%s: chosen %t, want %t", tc.name, chosen, tc.chosen)
		}
	}
}
