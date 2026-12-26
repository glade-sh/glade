package vm

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func init() {
	// Release lanes require full walks even when the caller times ordinary tests with verification disabled.
	heapVerifyAgainstFullWalk = os.Getenv("GLADE_VM_HEAP_VERIFY_ALL") == "1" || os.Getenv("GLADE_VM_HEAP_NO_VERIFY") == ""
}

func TestStrictHeapSetRemoveWithLiveIterator(t *testing.T) {
	defer SetHeapFullWalkVerification(true, false)()
	var machine *VM
	out := runStrictHeapCase(t, `
Set<String> pair = new Set<String>{'alpha', 'beta'};
Iterator<String> it = pair.iterator();
String selected = it.next();
pair.remove(selected);
System.assertEquals(1, pair.size());
`, 0, func(_ *testing.T, m *VM) { machine = m }, false)
	if out.err != "" {
		t.Fatal(out.err)
	}
	if out.heap != out.fullWalk {
		t.Fatalf("incremental heap size %d != full walk %d", out.heap, out.fullWalk)
	}
	// Both paths to the source Set must see the removal, whichever root the walk visits first.
	if held := machine.Globals["it"].Fields["__collection"]; len(held.Coll.GetSet()) != 1 {
		t.Fatalf("iterator retains %d source Set elements after removal, want 1", len(held.Coll.GetSet()))
	}
}

func TestStrictHeapMapPutWithLiveKeySet(t *testing.T) {
	defer SetHeapFullWalkVerification(true, false)()
	const seed = `Map<String,Integer> records = new Map<String,Integer>{'first' => 1};`
	const view = `Map<String,Object> envelope = new Map<String,Object>{'keys' => records.keySet()};`
	const put = `records.put('second', 2);`

	// Both programs finish with the same two keys in the map and its live view.
	want := runStrictHeapCase(t, seed+put+view, 0, nil, true)
	if want.err != "" {
		t.Fatal(want.err)
	}
	got := runStrictHeapCase(t, seed+view+put, 0, nil, false)
	if got.err != "" {
		t.Fatal(got.err)
	}
	if got.heap != want.fullWalk {
		t.Fatalf("heap with retained key set = %d, full walk with fresh view = %d", got.heap, want.fullWalk)
	}
}

// Static scalars are summed once and only rewritten fields change that sum:
// the strict per-statement check must track every static write route.
func TestStrictHeapTracksStaticWritesAcrossStatements(t *testing.T) {
	machine := New(nil)
	machine.SetLimitMode(LimitModeStrict)
	statics := map[string]Field{
		"label": {Name: "label", Static: true, Type: "String", Value: String("a")},
		"count": {Name: "count", Static: true, Type: "Integer", Value: Int(1)},
		"items": {Name: "items", Static: true, Type: "List<Integer>", Value: List()},
	}
	if err := machine.RegisterClass(Class{Name: "HeapStaticHolder", StaticFields: statics}); err != nil {
		t.Fatal(err)
	}
	source := `
HeapStaticHolder.label = 'abcdefghij';
HeapStaticHolder.count = 5;
HeapStaticHolder.items.add(1);
HeapStaticHolder.items.add(2);
HeapStaticHolder.label += 'klmnopqrst';
Integer before = Limits.getHeapSize();
HeapStaticHolder.label = 'z';
Integer after = Limits.getHeapSize();
// The replacement frees 19 string bytes. Holding the first reading adds
// one 8-byte Integer. A heap read itself retains no storage.
System.assert(before - after == 11, 'before ' + before + ' after ' + after);
`
	program, err := CompileAnonymous(source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	if got, want := machine.currentHeapSize(), machine.currentHeapSizeFullWalk(); got != want {
		t.Fatalf("heap %d != full walk %d", got, want)
	}
}

// The strict check must still stop on the statement that passes a local cap
// when the growth is a static container, with scalar statics cached.
func TestStrictHeapLocalCapStillStopsOnStaticGrowth(t *testing.T) {
	machine := New(nil)
	machine.SetLimitMode(LimitModeStrict)
	caps := defaultLimitCaps()
	caps.HeapSize = 2000
	machine.SetLimitCaps(caps)
	statics := map[string]Field{
		"label": {Name: "label", Static: true, Type: "String", Value: String(strings.Repeat("s", 100))},
		"items": {Name: "items", Static: true, Type: "List<String>", Value: List()},
	}
	if err := machine.RegisterClass(Class{Name: "HeapCapHolder", StaticFields: statics}); err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous(`for (Integer i = 0; i < 100; i++) { HeapCapHolder.items.add('0123456789012345678901234567890123456789'); }`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = machine.Execute(program)
	if err == nil || !strings.Contains(err.Error(), "Too many heapSize") {
		t.Fatalf("err = %v, want heap LimitException", err)
	}
}

// An incorrect price can be transient. Even a single bad statement count
// after a long prefix of correct counts must be detected by the verifier.
func TestHeapVerifierDetectsTransientMismatchAfter512Checks(t *testing.T) {
	machine := New(nil)
	total := machine.currentHeapSizeFullWalk()
	for range 512 {
		machine.verifyHeapSize(total)
	}
	defer func() {
		if got := recover(); got != fmt.Sprintf("incremental heap size %d != full walk %d", total+1, total) {
			t.Fatalf("mismatch on check 513: %v", got)
		}
	}()
	machine.verifyHeapSize(total + 1)
	machine.verifyHeapSize(total)
}

func TestHeapVerifierReleaseChecksEverySample(t *testing.T) {
	if os.Getenv("GLADE_VM_HEAP_VERIFY_ALL") == "1" && !heapVerifyAgainstFullWalk {
		t.Fatal("release VM started with full walks disabled")
	}
	for _, verifyAll := range []string{"", "1"} {
		t.Run("verify-all="+verifyAll, func(t *testing.T) {
			t.Setenv("GLADE_VM_HEAP_VERIFY_ALL", verifyAll)
			t.Cleanup(SampleHeapVerificationForTest())
			machine := New(nil)
			total := machine.currentHeapSizeFullWalk()
			machine.heapVerified = heapVerifyFullBudget
			defer func() {
				var want any
				if verifyAll == "1" {
					want = fmt.Sprintf("incremental heap size %d != full walk %d", total+1, total)
				}
				if got := recover(); got != want {
					t.Fatalf("mismatch beyond sampling budget: got panic %v, want %v", got, want)
				}
			}()
			machine.verifyHeapSize(total + 1)
		})
	}
}
