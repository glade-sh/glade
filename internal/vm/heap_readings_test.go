package vm_test

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A reading visits a heap that holds records itself, because the exact account
// keeps other sizes for them. The statement checks of a loop that reads on
// every pass then have to stay with the bound: an exact check would visit the
// same heap a second time. TestHeapBoundInTests compares every reading of these
// methods with the bound on and off.
func TestHeapReadingsOverRecordsKeepTheBound(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	index := heapBoundIndex(t)
	defer vm.SetHeapBoundForTest("fast", false, 0)()
	lines := heapBoundProjectRun(index, "HeapReadingsTest")
	if len(lines) != 5 {
		t.Fatalf("ran %d methods, want 5: %s", len(lines), lines)
	}
	for _, line := range lines {
		if !strings.Contains(line, "readings ") {
			t.Error(line)
		}
	}
	skipped, measured, _ := vm.HeapBoundCountsForTest()
	exact := vm.HeapBoundExactForTest()
	if skipped < 1000 || exact > int64(20*len(lines)) || measured > int64(5*len(lines)) {
		t.Errorf("%d methods: %d statement checks skipped, %d exact, live heap measured %d times", len(lines), skipped, exact, measured)
	}
}

// Fields, rights, copies, records and a rollback change between two readings.
// Each reading is walked again without any kept size, and both have to agree.
func TestHeapReadingsKeepNoStaleSize(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(true, false)()
	index := heapBoundIndex(t)
	lines := heapBoundProjectRun(index, "HeapKeptReadingsTest")
	if len(lines) != 10 {
		t.Fatalf("ran %d methods, want 10: %s", len(lines), lines)
	}
	for _, line := range lines {
		if !strings.Contains(line, "readings (") {
			t.Error(line)
		}
		t.Log(line)
	}
}
