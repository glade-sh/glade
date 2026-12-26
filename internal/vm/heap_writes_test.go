package vm_test

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Native code writes into Apex values between two statements: the Id of an
// inserted record, the entries of a map assigned to another type. The bound
// charges what was written. If it started over instead, every such statement
// would price again whatever the statics hold, which a project fills with
// caches and describe results. TestHeapBoundInTests compares the same class
// with the exact figures.
func TestHeapBoundKeepsItsRunAcrossNativeWrites(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	index := heapBoundIndex(t)
	defer vm.SetHeapBoundForTest("fast", false, 0)()
	lines := heapBoundProjectRun(index, "HeapWritesTest")
	for _, line := range lines {
		if !strings.HasSuffix(line, " pass") {
			t.Error(line)
		}
	}
	skipped, measured, _ := vm.HeapBoundCountsForTest()
	if skipped < 1000 || measured > int64(5*len(lines)) {
		t.Errorf("%d methods: %d statement checks skipped, live heap measured %d times", len(lines), skipped, measured)
	}
}

// The statement check prices the scalars of every static field, from a list
// over all classes of the project. A write to one field must not have that list
// built again.
func TestHeapStaticFieldsAreListedOnce(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	index := heapBoundIndex(t)
	for _, bound := range []bool{false, true} {
		restoreTier, restoreBound := vm.SetBoundTier(bound), vm.SetHeapBoundForTest("fast", false, 0)
		lines := heapBoundProjectRun(index, "HeapStaticFieldsTest")
		for _, line := range lines {
			if !strings.HasSuffix(line, " pass") {
				t.Error(line)
			}
		}
		skipped, _, _ := vm.HeapBoundCountsForTest()
		// A bound body has no check after a statement that cannot grow the heap.
		if lists := vm.HeapStaticListsForTest(); skipped < 1000 && !bound || lists > 3*len(lines) {
			t.Errorf("bound %t, %d methods: %d statement checks skipped, static fields listed %d times", bound, len(lines), skipped, lists)
		}
		restoreBound()
		restoreTier()
	}
}
