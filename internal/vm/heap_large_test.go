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
	defer vm.SetHeapBoundForTest("fast", false, 0)()
	for _, line := range heapBoundProjectRun(index, "HeapLargeTest") {
		if !strings.HasSuffix(line, " pass") {
			t.Error(line)
		}
	}
	skipped, _, _ := vm.HeapBoundCountsForTest()
	if exact := vm.HeapBoundExactForTest(); skipped < 5000 || exact > skipped/50 {
		t.Errorf("%d statement checks skipped, %d left to the exact path", skipped, exact)
	}
}
