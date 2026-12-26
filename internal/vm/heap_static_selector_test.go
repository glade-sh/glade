package vm

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

func compileHeapSelector(tb testing.TB, source string) ir.Program {
	tb.Helper()
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		tb.Fatal(err)
	}
	return program
}

// The selector reads the same Accounts through a static list and index. Seed
// both before timing, as in a test whose data setup has already run.
func staticHeapSelector(tb testing.TB, records, batches int) (*VM, ir.Program) {
	tb.Helper()
	m := New(nil)
	m.SetLimitMode(LimitModeStrict)
	rows := make([]Value, records)
	for i := range rows {
		row := Object("Account")
		row.Fields["Name"] = String(fmt.Sprintf("Account %d", i))
		row.Fields["Industry"] = String("Finance")
		rows[i] = row
	}
	err := m.RegisterClass(Class{
		Name: "AccountSelector", APIVersion: "67.0",
		StaticFields: map[string]Field{
			"accounts": {Name: "accounts", Static: true, Type: "List<Account>", Value: List(rows...)},
			"byIndex":  {Name: "byIndex", Static: true, Type: "Map<Integer, Account>", Value: Map()},
		},
		Methods: map[string]Method{
			"matches": {IsStatic: true, ReturnType: "Boolean", APIVersion: "67.0",
				Params: []Param{{Name: "key", Type: "Integer"}, {Name: "expected", Type: "String"}},
				Program: compileHeapSelector(tb, `
Account indexed = byIndex.get(key);
return indexed.Name == expected;
`)},
		},
	})
	if err != nil {
		tb.Fatal(err)
	}
	// Registration clones each field's defaults. Build the index from the
	// live list so both statics actually point to the same record objects.
	class, _ := m.classEntryRaw("AccountSelector")
	field := class.StaticFields["byIndex"]
	index := field.Value
	for i, row := range class.StaticFields["accounts"].Value.Coll.GetList() {
		key := Int(int64(i))
		encoded := mapKey(key)
		index.Coll.GetMap()[encoded], index.Coll.GetMapKeys()[encoded] = row, key
		index.SetMapOrder(append(index.Coll.GetMapOrder(), encoded))
	}
	m.writeStaticFieldValue("AccountSelector", "byIndex", class, field, index)
	return m, compileHeapSelector(tb, fmt.Sprintf(`
Integer found = 0;
for (Integer batch = 0; batch < %d; batch++) {
    for (Integer offset = 0; offset < 16; offset++) {
        Integer key = batch * 16 + offset;
        Account row = accounts[key];
        if (matches(key, row.Name)) { found++; }
    }
}
System.assertEquals(%d, found);
`, batches, 16*batches))
}

func runHeapSelector(t *testing.T, m *VM, program ir.Program, plansOff bool, cap int) strictHeapDiffOutcome {
	t.Helper()
	defer SetHeapStatementPlansOffForTest(plansOff)()
	previous := heapVerifyAgainstFullWalk
	heapVerifyAgainstFullWalk = true
	defer func() { heapVerifyAgainstFullWalk = previous }()
	// Compare every statement, including runs past the usual verification budget.
	m.heapVerified = -1 << 40
	if cap > 0 {
		caps := defaultLimitCaps()
		caps.HeapSize = cap
		m.SetLimitCaps(caps)
	}
	result, err := m.ExecuteInClass(program, "AccountSelector")
	out := strictHeapDiffOutcome{debug: result.Debug, limits: result.Limits, violations: m.limitViolations, heap: m.limits.HeapSize}
	if err != nil {
		out.err = err.Error()
		var rt *RuntimeError
		if errors.As(err, &rt) {
			out.errType, out.stack = rt.Type, rt.Stack
		}
	}
	return out
}

func TestStrictHeapStaticSelectorMatchesFullWalk(t *testing.T) {
	run := func(plansOff bool, cap int) (strictHeapDiffOutcome, int, int) {
		m, program := staticHeapSelector(t, 2048, 2)
		out := runHeapSelector(t, m, program, plansOff, cap)
		return out, m.work.instructions, m.heapCheck.walked
	}
	base, _, _ := run(true, 0)
	if base.err != "" {
		t.Fatal(base.err)
	}
	for _, cap := range []int{0, base.heap + heapIntegerSize} {
		want, steps, _ := run(true, cap)
		got, end, walks := run(false, cap)
		if !reflect.DeepEqual(got, want) || end != steps {
			t.Fatalf("cap %d: got %+v after %d statements, want %+v after %d", cap, got, end, want, steps)
		}
		if cap == 0 && walks > 8 {
			t.Fatalf("%d full walks for %d statements with unchanged statics", walks, steps)
		}
		if cap > 0 && (want.err == "" || len(want.violations) == 0) {
			t.Fatalf("cap %d missed the heap limit", cap)
		}
	}
}

// A test class commonly calls a selector in a different class by its full name.
func TestStrictHeapClassQualifiedSelector(t *testing.T) {
	program := compileHeapSelector(t, `
Integer found = 0;
for (Integer i = 0; i < 32; i++) {
    if (AccountSelector.matches(i, 'Account ' + i)) found++;
}
System.assertEquals(32, found);
`)
	m, _ := staticHeapSelector(t, 2048, 2)
	previous := heapVerifyAgainstFullWalk
	heapVerifyAgainstFullWalk = true
	defer func() { heapVerifyAgainstFullWalk = previous }()
	if _, err := m.Execute(program); err != nil {
		t.Fatal(err)
	}
	if m.heapVerified == 0 || m.heapVerified > heapVerifyFullBudget {
		t.Fatalf("expected every check to be verified, got %d", m.heapVerified)
	}
	if walks := m.heapCheck.walked; walks > 8 {
		t.Fatalf("%d full walks for 32 class-qualified selector calls", walks)
	}
}

func TestStrictHeapStaticSelectorAliasWrites(t *testing.T) {
	rewrite := compileHeapSelector(t, `
Account row = byIndex.get(key);
row.Name = 'A longer account name after rewriting the indexed record';
if (key == 1) { throw new IllegalArgumentException('changed'); }
return true;
`)
	const source = `
Integer key = 0;
Account row = accounts[key];
Integer beforeSize = Limits.getHeapSize();
if (rewrite(key)) { System.assertEquals('A longer account name after rewriting the indexed record', row.Name); }
Integer afterSize = Limits.getHeapSize();
System.assert(afterSize > beforeSize);
Boolean caught = false;
try { rewrite(1); } catch (IllegalArgumentException e) { caught = true; }
System.assert(caught);
List<Account> exposed = accounts;
exposed.add(new Account(Name = 'late'));
System.assertEquals(33, accounts.size());
accounts = new List<Account>();
System.assertEquals(0, accounts.size());
System.debug(beforeSize + ' ' + afterSize + ' ' + Limits.getHeapSize());
`
	run := func(program ir.Program, plansOff bool) strictHeapDiffOutcome {
		m, _ := staticHeapSelector(t, 32, 1)
		err := m.RegisterMethod(Method{Name: "AccountSelector.rewrite", ClassName: "AccountSelector", IsStatic: true,
			Params: []Param{{Name: "key", Type: "Integer"}}, ReturnType: "Boolean", APIVersion: "67.0", Program: rewrite})
		if err != nil {
			t.Fatal(err)
		}
		return runHeapSelector(t, m, program, plansOff, 0)
	}
	for _, callee := range []string{"rewrite", "AccountSelector.rewrite"} {
		program := compileHeapSelector(t, strings.ReplaceAll(source, "rewrite(", callee+"("))
		want := run(program, true)
		if want.err != "" || len(want.debug) != 1 {
			t.Fatalf("%s full walk: %+v", callee, want)
		}
		if got := run(program, false); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: got %+v, want %+v", callee, got, want)
		}
	}
}

func TestStrictHeapStaticWalkOverlappingViews(t *testing.T) {
	text := String(strings.Repeat("s", heapSharedStringMin))
	list := List(String("head"), text)
	m := New(nil)
	m.SetLimitMode(LimitModeStrict)
	err := m.RegisterClass(Class{Name: "Holder", StaticFields: map[string]Field{
		"items": {Name: "items", Static: true, Type: "List<String>", Value: list},
	}})
	if err != nil {
		t.Fatal(err)
	}
	class, _ := m.classEntryRaw("Holder")
	list = class.StaticFields["items"].Value
	text = list.Coll.GetList()[1]
	m.heapCheck.staticActive = true
	m.Globals["disjoint"] = Object("Account")
	check := func(fullWalk bool) {
		t.Helper()
		before := m.heapCheck.walked
		if got, want := m.heapSizeAndArm(), m.currentHeapSizeFullWalk(); got != want {
			t.Fatalf("heap %d, want full walk %d", got, want)
		}
		if walked := m.heapCheck.walked > before; walked != fullWalk {
			t.Fatalf("full walk %v, want %v", walked, fullWalk)
		}
	}
	check(true)
	m.Globals["alias"], m.Globals["text"] = list, text
	check(false)
	stale := list
	stale.SetList(list.Coll.GetList()[:1])
	m.Globals["alias"] = stale
	check(true) // The local claims the shorter view before the static.
	m.heapCheck.statics = nil
	delete(m.Globals, "text")
	check(true)
	// The statics are captured apart from the locals. The local's shorter
	// view of the same list then conflicts with the snapshot on every check.
	if m.heapCheck.statics == nil {
		t.Fatal("did not capture the static graph")
	}
	check(true)
}

func BenchmarkStrictHeapStaticSelector(b *testing.B) {
	previous := heapVerifyAgainstFullWalk
	heapVerifyAgainstFullWalk = false
	b.Cleanup(func() { heapVerifyAgainstFullWalk = previous })
	// Load shared runtime metadata before timing the first size.
	warm, program := staticHeapSelector(b, 16, 1)
	if _, err := warm.ExecuteInClass(program, "AccountSelector"); err != nil {
		b.Fatal(err)
	}
	for _, records := range []int{256, 1024, 2048} {
		b.Run(fmt.Sprintf("records=%d", records), func(b *testing.B) {
			m, program := staticHeapSelector(b, records, records/16)
			m.SetTraceEnabled(false)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				m.ResetLimits()
				if _, err := m.ExecuteInClass(program, "AccountSelector"); err != nil {
					b.Fatal(err)
				}
			}
			b.StopTimer()
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*m.work.instructions), "ns/statement")
			b.ReportMetric(float64(m.heapCheck.walked)/float64(b.N), "walks/op")
		})
	}
}
