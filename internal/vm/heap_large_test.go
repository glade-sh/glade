package vm_test

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Passing the heap limit Salesforce reports throws nothing: that happens at
// about 50 MiB. In between, strict mode only notes the figure of the last
// statement above the limit, and a test run does not report it. Its loops may
// not measure the heap on every pass there either.
func TestStrictHeapTestsSkipAboveReportedLimit(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	index := heapBoundIndex(t)
	for _, bound := range []bool{false, true} {
		restoreTier, restoreBound := vm.SetBoundTier(bound), vm.SetHeapBoundForTest("fast", false, 0)
		for _, line := range heapBoundProjectRun(index, "HeapLargeTest") {
			if !strings.HasSuffix(line, " pass") {
				t.Error(line)
			}
		}
		skipped, _, _ := vm.HeapBoundCountsForTest()
		// A bound body has no check after a statement that cannot grow the heap.
		if exact := vm.HeapBoundExactForTest(); skipped < 5000 && !bound || exact > skipped/50 {
			t.Errorf("bound %t: %d statement checks skipped, %d left to the exact path", bound, skipped, exact)
		}
		restoreBound()
		restoreTier()
	}
}
