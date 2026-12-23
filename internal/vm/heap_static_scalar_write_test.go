package vm

import (
	"reflect"
	"testing"
)

func TestStrictHeapRetainsStaticContainersAcrossScalarWrites(t *testing.T) {
	const source = `
for (Integer i = 0; i < 64; i++) {
    count = i;
    label = 'row ' + i;
}
System.assertEquals(63, count);
System.assertEquals('row 63', label);
System.debug(accounts.size() + ' ' + Limits.getHeapSize());
`
	program := compileHeapSelector(t, source)
	run := func(plansOff bool, cap int) (strictHeapDiffOutcome, int, int) {
		m, _ := staticHeapSelector(t, 256, 1)
		class, _ := m.classEntryRaw("AccountSelector")
		class.StaticFields["count"] = Field{Name: "count", Type: "Integer", Static: true, Value: Int(0)}
		class.StaticFields["label"] = Field{Name: "label", Type: "String", Static: true, Value: String("")}
		out := runHeapSelector(t, m, program, plansOff, cap)
		return out, m.work.instructions, m.heapCheck.walked
	}
	base, _, _ := run(true, 0)
	if base.err != "" {
		t.Fatal(base.err)
	}
	for _, cap := range []int{0, base.heap - heapIntegerSize} {
		want, steps, _ := run(true, cap)
		got, end, walks := run(false, cap)
		if !reflect.DeepEqual(got, want) || end != steps {
			t.Fatalf("cap %d: got %+v after %d statements, want %+v after %d", cap, got, end, want, steps)
		}
		if cap == 0 && walks > 8 {
			t.Fatalf("%d full walks for %d statements with unchanged static containers", walks, steps)
		}
	}
}
