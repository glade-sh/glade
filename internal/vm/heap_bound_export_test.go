package vm

import "testing"

// HeapBoundSkipsForTest reports that statement checks can be skipped, so the
// exact path has nothing to count. It is false while heap figures are compared
// with a full walk, which is how these tests run unless
// GLADE_VM_HEAP_NO_VERIFY is set.
func HeapBoundSkipsForTest() bool {
	return heapBoundMode == heapBoundFast && !heapVerifyAgainstFullWalk
}

// SkipHeapChecksForTest runs something the way a test run does: the bound skips
// statement checks. Comparing the bound with every exact check is not enough,
// because the exact account is then alive and takes some of the writes.
func SkipHeapChecksForTest(run func()) {
	defer SetHeapFullWalkVerification(false, false)()
	defer SetHeapBoundForTest("fast", false, 0)()
	run()
}

// keepExactHeapChecks is for a test that looks inside the exact path. It turns
// the bound off where it would skip a check. A run that compares figures skips
// none and is left alone, so the bound stays compared.
func keepExactHeapChecks(t testing.TB) {
	if HeapBoundSkipsForTest() {
		t.Cleanup(SetHeapBoundForTest("", false, 0))
	}
}

// SetHeapBoundForTest switches the heap bound for one test, clears its
// counters and keeps them until restore. mode is "", "fast" or "verify".
// untrack and every are the GLADE_HEAP_BOUND_VERIFY switches. It is not safe to
// toggle while a VM runs.
func SetHeapBoundForTest(mode string, untrack bool, every int) (restore func()) {
	previous, previousUntrack, previousEvery := heapBoundMode, heapBoundVerifyUntrack, heapBoundVerifyEvery
	previousStats := heapBoundStatsOn
	heapBoundMode, heapBoundStatsOn = heapBoundOff, true
	switch mode {
	case "fast":
		heapBoundMode = heapBoundFast
	case "verify":
		heapBoundMode = heapBoundVerify
	}
	heapBoundVerifyUntrack, heapBoundVerifyEvery = untrack, every
	heapBoundStats.clear()
	return func() {
		heapBoundMode, heapBoundVerifyUntrack, heapBoundVerifyEvery = previous, previousUntrack, previousEvery
		heapBoundStatsOn = previousStats
	}
}

// HeapBoundCountsForTest reports the statement checks the bound skipped, how
// often it had the live heap measured, and each statement where it was below
// the exact total.
func HeapBoundCountsForTest() (skipped, measured int64, violations []string) {
	s := &heapBoundStats
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.skipped.Load(), s.measured.Load(), append([]string(nil), s.first...)
}

// HeapStaticListsForTest reports how often the list of static fields was built
// from every class of the project.
func HeapStaticListsForTest() int {
	s := &heapBoundStats
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.events["statics-listed"]
}

// HeapBoundSettledForTest reports how often the exact figure of the last
// statement was worked out after its check had been skipped.
func HeapBoundSettledForTest() int64 { return heapBoundStats.settled.Load() }

// HeapBoundExactForTest reports the statement checks left to the exact path.
func HeapBoundExactForTest() int64 { return heapBoundStats.idle.Load() }

func (s *heapBoundCounters) clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.skipped.Store(0)
	s.measured.Store(0)
	s.idle.Store(0)
	s.settled.Store(0)
	s.violations, s.events, s.first = 0, nil, nil
}
