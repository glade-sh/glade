package vm

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// heapReadOperatorsClass is a class with a static Set, a static List and
// three helpers: one that only builds a String, one that writes a list it is
// given and one that writes a static.
func heapReadOperatorsClass(tb testing.TB) *VM {
	tb.Helper()
	m := New(nil)
	m.SetLimitMode(LimitModeStrict)
	err := m.RegisterClass(Class{
		Name: "ReadOperators", APIVersion: "67.0",
		StaticFields: map[string]Field{
			"allowed": {Name: "allowed", Static: true, Type: "Set<String>", Value: Set(String("a0"), String("a2"), String("a4"), String("a6"))},
			"seen":    {Name: "seen", Static: true, Type: "List<String>", Value: List()},
		},
		Methods: map[string]Method{
			"label": {IsStatic: true, ReturnType: "String", APIVersion: "67.0",
				Params:  []Param{{Name: "key", Type: "String"}},
				Program: compileHeapSelector(tb, `return 'L' + key;`)},
			"track": {IsStatic: true, ReturnType: "String", APIVersion: "67.0",
				Params:  []Param{{Name: "sink", Type: "List<String>"}, {Name: "key", Type: "String"}},
				Program: compileHeapSelector(tb, `sink.add(key); return key;`)},
			"remember": {IsStatic: true, ReturnType: "String", APIVersion: "67.0",
				Params:  []Param{{Name: "key", Type: "String"}},
				Program: compileHeapSelector(tb, `seen.add(key); return key;`)},
		},
	})
	if err != nil {
		tb.Fatal(err)
	}
	return m
}

// heapReadOperatorScripts loop over a map the body writes, so the frame keeps
// an account, and read it through scalar casts, ternaries, membership tests,
// static collection reads, parent record reads and Apex helper calls.
var heapReadOperatorScripts = map[string]struct {
	body string
	// readOnly scripts write nothing the caller holds outside the map.
	readOnly bool
}{
	"casts and ternary": {readOnly: true, body: `
    Object boxed = key;
    Object boxedIndex = i;
    String typed = (String) boxed;
    Integer n = (Integer) boxedIndex;
    String pick = byKey.containsKey(typed) ? byKey.get(typed) : typed;
    if (n >= 0) { byKey.put(typed, pick + n); }`},
	"membership reads": {readOnly: true, body: `
    if (odd.contains(key) || byKey.containsKey(key)) { hits++; }
    if (allowed.contains(key) && allowed.size() > 0 && !allowed.isEmpty()) { byKey.put(key, key + i); }`},
	"parent record read": {readOnly: true, body: `
    SObject parent = holder.getSObject('Account');
    if (parent != null) { byKey.put(key, (String) parent.get('Name') + i); }`},
	"pure helper call": {readOnly: true, body: `
    String text = label(key);
    byKey.put(key, text + i);`},
	"helper writes argument": {body: `
    String text = track(sink, key);
    byKey.put(key, text + sink.size());`},
	"helper writes static": {body: `
    String text = remember(key);
    byKey.put(key, text + seen.size());`},
}

// heapReadOperatorsPrelude pads the frame with scalar locals so a walk of
// the frame costs more than the loop body's own reads.
var heapReadOperatorsPrelude = heapReadOperatorsPadding(48) + `Map<String, String> byKey = new Map<String, String>();
List<String> sink = new List<String>();
Integer hits = 0;
Set<String> odd = new Set<String>{ 'a1', 'a3' };
Contact holder = new Contact(LastName = 'h');
holder.putSObject('Account', new Account(Name = 'p'));
for (Integer i = 0; i < 160; i++) {
    String key = 'a' + Math.mod(i, 7);
`

func heapReadOperatorsPadding(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "Integer pad%d = %d;\n", i, i)
	}
	return b.String()
}

const heapReadOperatorsTail = `
}
System.debug(byKey.size() + ' ' + sink.size() + ' ' + seen.size() + ' ' + hits + ' ' + Limits.getHeapSize());
`

func runHeapReadOperators(t *testing.T, body string, plansOff bool, cap int) (strictHeapDiffOutcome, int, int) {
	t.Helper()
	m := heapReadOperatorsClass(t)
	program := compileHeapSelector(t, heapReadOperatorsPrelude+body+heapReadOperatorsTail)
	defer SetHeapStatementPlansOffForTest(plansOff)()
	previous := heapVerifyAgainstFullWalk
	heapVerifyAgainstFullWalk = true
	defer func() { heapVerifyAgainstFullWalk = previous }()
	m.heapVerified = -1 << 40
	if cap > 0 {
		caps := defaultLimitCaps()
		caps.HeapSize = cap
		m.SetLimitCaps(caps)
	}
	result, err := m.ExecuteInClass(program, "ReadOperators")
	out := strictHeapDiffOutcome{debug: result.Debug, limits: result.Limits, violations: m.limitViolations, heap: m.limits.HeapSize}
	if err != nil {
		out.err = err.Error()
		var rt *RuntimeError
		if errors.As(err, &rt) {
			out.errType, out.stack = rt.Type, rt.Stack
		}
	}
	return out, m.work.instructions, m.heapCheck.framed
}

// Every strict outcome of a loop that reads through casts, ternaries,
// membership tests, static reads, parent reads and helper calls equals the
// run that walks the heap after each statement, uncapped and capped one byte
// below the final heap. The priced run also compares each priced check with
// a full walk. A loop that only reads keeps its frame's account: it walks at
// most eight frame locals per statement, not the whole frame once per read.
func TestStrictHeapReadOperatorsKeepAccount(t *testing.T) {
	for name, script := range heapReadOperatorScripts {
		t.Run(name, func(t *testing.T) {
			base, _, _ := runHeapReadOperators(t, script.body, true, 0)
			if base.err != "" {
				t.Fatal(base.err)
			}
			for _, cap := range []int{0, base.heap - 1} {
				want, steps, _ := runHeapReadOperators(t, script.body, true, cap)
				got, end, frames := runHeapReadOperators(t, script.body, false, cap)
				if !reflect.DeepEqual(got, want) || end != steps {
					t.Fatalf("cap %d: got %+v after %d statements, want %+v after %d", cap, got, end, want, steps)
				}
				if cap == 0 {
					t.Logf("%d frame walks for %d statements", frames, steps)
				}
				if cap == 0 && script.readOnly && frames > 8*steps {
					t.Fatalf("%d frame walks for %d statements that only read", frames, steps)
				}
			}
		})
	}
}
