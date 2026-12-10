package vm

import (
	"fmt"
	"strings"
	"testing"
)

// A substring shares its backing with the string it was cut from. Both are
// values of their own, so the walk must count both whichever it meets first:
// the same roots must never read 1,024 on one run and 4,096 on the next.
func TestStrictHeapLongStringPrefixIsDeterministic(t *testing.T) {
	const source = `String big = 'x'.repeat(4096);
String head = big.substring(0, 1024);
String extra = 'y'.repeat(600);`
	for _, plansOff := range []bool{false, true} {
		var first strictHeapOutcome
		for run := 0; run < 128; run++ {
			out := runStrictHeapCase(t, source, 4500, nil, plansOff)
			if !strings.Contains(out.err, "heap") {
				t.Fatalf("plansOff=%t run %d: err = %q, want the heap limit", plansOff, run, out.err)
			}
			if run == 0 {
				first = out
				continue
			}
			if out.err != first.err || out.heap != first.heap || out.fullWalk != first.fullWalk {
				t.Fatalf("plansOff=%t run %d: %q heap %d walk %d, first run %q heap %d walk %d",
					plansOff, run, out.err, out.heap, out.fullWalk, first.err, first.heap, first.fullWalk)
			}
		}
	}
	t.Run("initialized samples", func(t *testing.T) {
		program, err := CompileAnonymousWithOptions(source+`
Integer first = 0, second = 0;
first = Limits.getHeapSize();
second = Limits.getHeapSize();
System.assertEquals(0, second - first, 'overwriting a heap sample adds no bytes');
`, CompileOptions{APIVersion: "62.0"})
		if err != nil {
			t.Fatal(err)
		}
		machine := New(nil)
		machine.SetLimitMode(LimitModeStrict)
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
	})

	big := strings.Repeat("x", 4096)
	roots := map[string]Value{"big": String(big), "head": String(big[:1024]), "again": String(big), "l": List(String(big[:1024]), String(big))}
	const want = 4096 + 1024 + heapHandleSize + 2*heapSlotSize
	for run := 0; run < 128; run++ {
		machine := New(nil)
		machine.Globals = roots
		if got := machine.currentHeapSize(); got != want {
			t.Fatalf("run %d: heap = %d, want %d", run, got, want)
		}
		if got := machine.currentHeapSizeFullWalk(); got != want {
			t.Fatalf("run %d: full walk = %d, want %d", run, got, want)
		}
		// An explicit sample shares its own visitation state across roots.
		if got, ok := machine.limitValue("getHeapSize"); !ok || got.Kind != ValueInt || got.Int != want {
			t.Fatalf("run %d: getHeapSize() = %v, want %d", run, got, want)
		}
	}
}

const retainedLongStringSource = `String keep = 'k'.repeat(%d);
List<Integer> items = new List<Integer>();
for (Integer i = 0; i < 2500; i++) { items.add(i); }`

func registerHeapLongStatic(t *testing.T, machine *VM) {
	t.Helper()
	statics := map[string]Field{
		"text": {Name: "text", Static: true, Type: "String", Value: String(strings.Repeat("s", 2048))},
	}
	if err := machine.RegisterClass(Class{Name: "HeapLongHolder", StaticFields: statics}); err != nil {
		t.Fatal(err)
	}
}

// A live long string must not turn every later check into a full walk: only
// a statement that moves a long string needs one.
func TestStrictHeapLongStringKeepsIncrementalPricing(t *testing.T) {
	short := runStrictHeapCase(t, fmt.Sprintf(retainedLongStringSource, 16), 0, nil, false)
	for _, tc := range []struct {
		name   string
		source string
		setup  func(*testing.T, *VM)
		extra  int
	}{
		{"local", fmt.Sprintf(retainedLongStringSource, 1024), nil, 1024 - 16},
		{"static", fmt.Sprintf(retainedLongStringSource, 16), registerHeapLongStatic, 2048},
		{"shared", `String keep = 'k'.repeat(16);
String big = 'b'.repeat(4096);
List<String> held = new List<String>{ big };
String same = big;
List<Integer> items = new List<Integer>();
for (Integer i = 0; i < 2500; i++) { items.add(i); }`, nil, 4096 + heapHandleSize + heapSlotSize},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := runStrictHeapCase(t, tc.source, 0, tc.setup, false)
			off := runStrictHeapCase(t, tc.source, 0, tc.setup, true)
			if out.err != "" || off.err != "" {
				t.Fatalf("errors %q, %q", out.err, off.err)
			}
			// The last statement check includes the for loop's slot. The full
			// walk runs after Execute returns and releases that frame.
			if out.heap != out.fullWalk+heapSlotSize || out.heap != off.heap || out.fullWalk != off.fullWalk {
				t.Fatalf("last check %d, after return %d, plans off %d and %d", out.heap, out.fullWalk, off.heap, off.fullWalk)
			}
			if out.heap != short.heap+tc.extra {
				t.Fatalf("heap %d, want %d", out.heap, short.heap+tc.extra)
			}
			if out.priced < short.priced-8 {
				t.Fatalf("priced %d checks from the cache, want about %d as without the long string", out.priced, short.priced)
			}
		})
	}
}

// BenchmarkStrictHeapRetainedLongString appends 2,500 short values while a
// 1 KB string stays live.
func BenchmarkStrictHeapRetainedLongString(b *testing.B) {
	heapVerifyAgainstFullWalk = false
	program, err := CompileAnonymous(fmt.Sprintf(retainedLongStringSource, 1024))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		machine := New(nil)
		machine.SetLimitMode(LimitModeStrict)
		if _, err := machine.Execute(program); err != nil {
			b.Fatal(err)
		}
	}
}

// The native fixtures have no long string and same-backing prefix pair.
// Compare identical Apex values with and without Go backing-storage sharing.
func TestHeapSampleLongStringPrefixMatchesCopiedPrefix(t *testing.T) {
	big := strings.Repeat("x", 4096)
	prefix := big[:1024]
	sample := func(head string) int64 {
		t.Helper()
		machine := New(nil)
		machine.Globals["big"] = String(big)
		machine.Globals["head"] = String(head)
		got, ok := machine.limitValue("getHeapSize")
		if !ok || got.Kind != ValueInt {
			t.Fatalf("getHeapSize() = %v, want an Integer", got)
		}
		return got.Int
	}
	if shared, copied := sample(prefix), sample(strings.Clone(prefix)); shared != copied {
		t.Fatalf("getHeapSize() = %d with a shared prefix, %d with a copied prefix", shared, copied)
	}
}
