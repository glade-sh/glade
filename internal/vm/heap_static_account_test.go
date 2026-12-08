package vm

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

// staticHeapHelpers adds helpers that run ordinary statements against large
// statics: local collections, native string calls and nested Apex calls.
// Every 64th call also writes a static record, a static list and a static map.
func staticHeapHelpers(tb testing.TB, records int) (*VM, ir.Program) {
	tb.Helper()
	m, _ := staticHeapSelector(tb, records, 1)
	register := func(name, source string, params ...Param) {
		err := m.RegisterMethod(Method{Name: "AccountSelector." + name, ClassName: "AccountSelector", IsStatic: true,
			Params: params, ReturnType: "Boolean", APIVersion: "67.0", Program: compileHeapSelector(tb, source)})
		if err != nil {
			tb.Fatal(err)
		}
	}
	register("score", `
List<Integer> parts = new List<Integer>();
for (Integer i = 0; i < 4; i++) { parts.add(i * key); }
String label = String.valueOf(key) + '-' + expected.toUpperCase();
Map<String, Integer> counts = new Map<String, Integer>{ label => parts.size() };
if (Math.mod(key, 64) == 0) { touch(key); }
return counts.get(label) == 4 && matches(key, expected);
`, Param{Name: "key", Type: "Integer"}, Param{Name: "expected", Type: "String"})
	register("touch", `
accounts[key].Industry = 'Technology ' + key;
List<Account> extra = new List<Account>{ new Account(Name = 'extra ' + key) };
extra.addAll(accounts);
accounts.addAll(new List<Account>{ new Account(Name = 'late ' + key) });
byIndex.put(-1 - key, extra[0]);
return extra.size() > 1;
`, Param{Name: "key", Type: "Integer"})
	return m, compileHeapSelector(tb, fmt.Sprintf(`
Integer found = 0;
for (Integer key = 0; key < %d; key++) {
    Account row = accounts[key];
    if (score(key, row.Name)) { found++; }
}
System.assertEquals(%d, found);
System.debug(accounts.size() + ' ' + byIndex.size() + ' ' + Limits.getHeapSize());
`, records, records))
}

// Helper calls keep the static snapshot; only the writes in touch drop it.
func TestStrictHeapStaticSnapshotSurvivesHelperCalls(t *testing.T) {
	const records = 512
	run := func(plansOff bool, cap int) (strictHeapDiffOutcome, int, int) {
		m, program := staticHeapHelpers(t, records)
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
		if cap > 0 && (want.err == "" || len(want.violations) == 0) {
			t.Fatalf("cap %d missed the heap limit", cap)
		}
		// 8 static writes, each re-walked by the next checks in its frame.
		if cap == 0 && walks > steps/20 {
			t.Fatalf("%d full walks for %d statements; static writes happen every 64 calls", walks, steps)
		}
	}
}

func BenchmarkStrictHeapStaticHelpers(b *testing.B) {
	defer SetHeapFullWalkVerification(false, false)()
	for _, records := range []int{512, 2048} {
		b.Run(fmt.Sprintf("records=%d", records), func(b *testing.B) {
			m, program := staticHeapHelpers(b, records)
			m.SetTraceEnabled(false)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				b.StopTimer()
				m, program = staticHeapHelpers(b, records)
				m.SetTraceEnabled(false)
				b.StartTimer()
				if _, err := m.ExecuteInClass(program, "AccountSelector"); err != nil {
					b.Fatal(err)
				}
			}
			b.StopTimer()
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*m.work.instructions), "ns/statement")
			b.ReportMetric(float64(m.heapCheck.walked), "walks/op")
		})
	}
}
