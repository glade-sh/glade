package vm_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The conformance tests compare a sample of the heap checks and let the bound
// decide the rest, as a normal run does. Every outcome stays that of a run
// that measures at each statement.
func TestSampledHeapComparisonKeepsOutcomes(t *testing.T) {
	index := heapBoundIndex(t)
	want := heapBoundBaseline(t, index)
	defer vm.SetHeapBoundForTest("fast", false, 0)()
	defer vm.SetHeapFullWalkVerification(true, true)()
	got := heapBoundProjectRun(index)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("sampled outcomes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	fixture := heapBoundFixture(t)
	for name, source := range heapBoundPrograms(t) {
		for _, cap := range []int{45000, 900000} {
			source := "HeapHolder.unit = 300; " + source
			sampled := heapBoundRun(t, fixture, source, cap)
			restore := vm.SetHeapFullWalkVerification(true, false)
			compared := heapBoundRun(t, fixture, source, cap)
			restore()
			if sampled != compared {
				t.Errorf("%s under %d: %s, want %s", name, cap, sampled, compared)
			}
		}
	}
}

func TestSampledHeapComparisonStaysLinear(t *testing.T) {
	if os.Getenv("GLADE_VM_HEAP_VERIFY_ALL") == "1" {
		t.Skip("every check is compared")
	}
	defer vm.SetHeapBoundForTest("fast", false, 0)()
	run := func(rows int, sampled bool) (compared int) {
		defer vm.SetHeapFullWalkVerification(true, sampled)()
		machine := vm.New(nil)
		machine.SetTraceEnabled(false)
		machine.SetLimitMode(vm.LimitModeStrict)
		program, err := vm.CompileAnonymousWithOptions(fmt.Sprintf(`
List<Integer> kept = new List<Integer>();
for (Integer i = 0; i < %d; i++) {
	Integer next = i * 2;
	kept.add(next);
}
System.assertEquals(%d, kept.size());`, rows, rows), vm.CompileOptions{APIVersion: "67.0"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
		return machine.HeapComparedForTest()
	}
	const rows = 2000
	all, sample := run(rows, false), run(rows, true)
	if all < 2*rows {
		t.Fatalf("%d checks were compared without sampling, want at least %d", all, 2*rows)
	}
	if sample < 512 || sample > 512+all/32 {
		t.Fatalf("%d of %d checks were compared, want the first 512 and one in 64 of the rest", sample, all)
	}
}
