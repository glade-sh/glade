package vm

import (
	"context"
	"reflect"
	"testing"
)

func BenchmarkMethodFrameScalar(b *testing.B) {
	program, err := CompileAnonymous("return value;")
	if err != nil {
		b.Fatal(err)
	}
	method := Method{
		Name: "identity", IsStatic: true, ReturnType: "Integer",
		Params: []Param{{Name: "value", Type: "Integer"}}, Program: program,
	}
	machine := New(nil)
	args := []Value{Int(42)}
	var result Result
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		value, err := machine.callMethodWithReceiver(method, Null, args, &result)
		if err != nil || value.Kind != ValueInt || value.Int != 42 {
			b.Fatalf("identity(42) = %v, %v; want Integer 42", value, err)
		}
	}
}

func TestMethodFrameScopeEquivalence(t *testing.T) {
	const identity = "Integer identity(Integer x) { return x; }"
	program, err := CompileAnonymous(`
Integer captured = 7;
` + identity + `
Integer descend(Integer n) {
	if (n == 0) return captured;
	Integer child = descend(n - 1);
	return child + identity(n);
}
void mutate(List<Integer> values) {
	List<Integer> alias = values;
	alias.add(identity(11));
}
Integer find(String selection) {
	return Database.query('SELECT Id FROM Account WHERE Name = :SELECTION').size();
}
Integer findClosed() {
	if (true) { String departed = 'Slot account'; }
	identity(99);
	return Database.query('SELECT Id FROM Account WHERE Name = :departed').size();
}
void fail(Integer x) {
	try {
		identity(x);
		throw new DmlException('scope check');
	} finally {
		captured = identity(13);
	}
}
insert new Account(Name = 'Slot account');
System.assertEquals(17, descend(4));
System.assertEquals(1, find('Slot account'));
System.assertEquals(1, findClosed());
List<Integer> values = new List<Integer>();
mutate(values);
System.assertEquals(11, values[0]);
try {
	fail(27);
	System.assert(false);
} catch (DmlException e) {
	System.assertEquals('scope check', e.getMessage());
	System.assert(e.getStackTraceString().contains('anon.fail'));
}
System.assertEquals(13, captured);
System.assertEquals(23, identity(23));
`)
	if err != nil {
		t.Fatal(err)
	}
	type observation struct {
		work    WorkCounts
		methods map[string]MethodWork
		limits  Limits
		budget  int
	}
	run := func(ctx context.Context) observation {
		t.Helper()
		machine := New(nil)
		org := testDataOrg()
		machine.SetOrg(&org)
		machine.SetContext(ctx)
		machine.SetTraceEnabled(false)
		machine.SetWorkTracking(true)
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
		methods := map[string]MethodWork{}
		for _, work := range machine.MethodWork() {
			methods[work.Method] = work
		}
		limits := machine.limits
		limits.CPUTimeMS = 0 // Wall time can differ between equivalent executions.
		return observation{machine.WorkCounts(), methods, limits, machine.cpuBudgetUsed}
	}
	want := run(context.TODO())
	if got := run(context.Background()); !reflect.DeepEqual(got, want) {
		t.Fatalf("slot and map frame accounting differ: got %+v, want %+v", got, want)
	}

	// Verify that the two contexts exercise different frame paths. Measure
	// the same local method without the rest of the fixture's DML and queries.
	probe, err := CompileAnonymous(identity + `
System.assertEquals(23, identity(23));
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.SetTraceEnabled(false)
	machine.SetWorkTracking(true)
	allocations := func(ctx context.Context) float64 {
		machine.SetContext(ctx)
		return testing.AllocsPerRun(100, func() {
			if _, err := machine.Execute(probe); err != nil {
				t.Fatal(err)
			}
		})
	}
	reused := allocations(context.Background())
	fresh := allocations(context.TODO())
	if reused >= fresh {
		t.Fatalf("identity with frame reuse allocated %.0f objects per execution, want fewer than fresh frames (%.0f)", reused, fresh)
	}
}
