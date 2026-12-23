package vm

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

// A renderer-style loop: String reads on a local and a static, a stored list
// element in arithmetic, and static helper calls inside expressions. None of
// these write a value, so the static snapshot must survive them.
func staticStringReadVM(tb testing.TB, iterations int) (*VM, ir.Program) {
	tb.Helper()
	m := New(nil)
	m.SetLimitMode(LimitModeStrict)
	table := make([]Value, 256)
	for i := range table {
		table[i] = Int(int64(i * 7))
	}
	err := m.RegisterClass(Class{
		Name: "AccountSelector", APIVersion: "67.0",
		StaticFields: map[string]Field{
			"table": {Name: "table", Static: true, Type: "List<Integer>", Value: List(table...)},
			"hex":   {Name: "hex", Static: true, Type: "String", Value: String("0123456789ABCDEF")},
		},
		Methods: map[string]Method{
			"digit": {IsStatic: true, ReturnType: "Integer", APIVersion: "67.0",
				Params: []Param{{Name: "s", Type: "String"}},
				Program: compileHeapSelector(tb, `
if (String.isBlank(s) || s.length() != 1) { return -1; }
return hex.indexOf(s);
`)},
		},
	})
	if err != nil {
		tb.Fatal(err)
	}
	return m, compileHeapSelector(tb, fmt.Sprintf(`
String text = 'A1B2C3D4E5F6';
Integer sum = 0;
for (Integer i = 0; i < %d; i++) {
    Integer at = Math.mod(i, 12);
    String ch = text.substring(at, at + 1);
    Integer d = digit(ch);
    Integer t = table[d] + table[Math.mod(i, 256)];
    sum = sum + t + digit(hex.substring(d, d + 1));
}
System.assert(sum > 0);
`, iterations))
}

func TestStrictHeapStaticStringReadsMatchFullWalkAndKeepSnapshot(t *testing.T) {
	run := func(plansOff bool) (strictHeapDiffOutcome, int) {
		m, program := staticStringReadVM(t, 400)
		out := runHeapSelector(t, m, program, plansOff, 0)
		return out, m.heapCheck.walked
	}
	want, _ := run(true)
	if want.err != "" {
		t.Fatal(want.err)
	}
	got, walks := run(false)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	// Each iteration runs ~6 statements; before the snapshot survived these
	// reads, nearly every one re-walked the static list.
	if walks > 800 {
		t.Fatalf("%d heap walks for 400 iterations: static snapshot dropped by read-only statements", walks)
	}
}
