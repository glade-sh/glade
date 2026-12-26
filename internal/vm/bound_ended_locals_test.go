package vm_test

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A run that ends with an error shows the heap of the last frame. The locals of
// a block that had ended by then do not count, however the block was left: by a
// return, or by the exception that a finally block let pass.
func TestFinalHeapWithoutTheLocalsOfEndedBlocks(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	defer vm.SetHeapBoundForTest("fast", false, 0)()
	fixture := heapBoundFixture(t)
	for _, program := range []string{
		"HeapEnded.finallyAfterThrow();", "HeapEnded.finallyAfterCatch();",
		"Id value = HeapEnded.catchReturns();", "Id value = HeapEnded.blockReturns();",
		"Id value = HeapEnded.returnThroughFinally();", "Id value = HeapEnded.returnsLast();",
		"HeapEnded.endsWithCatch(); Id value = 'bad';", "HeapEnded.endsWithBlock(1); Id value = 'bad';",
		"HeapEnded.endsWithSwitch(1); Id value = 'bad';", "HeapEnded.endsWithLoop(); Id value = 'bad';",
		"HeapEnded.endsWithCatch(); throw new IllegalArgumentException('stop');",
		"Integer value = 1 / (HeapEnded.countRows() - HeapEnded.countRows());",
		"String kept = HeapHolder.big(9); Id value = HeapEnded.blockReturns();",
		"String kept = HeapHolder.big(9); HeapEnded.finallyAfterThrow();",
	} {
		run := func(bound bool) string {
			defer vm.SetBoundTier(bound)()
			return heapBoundRun(t, fixture, program, 900000)
		}
		want, got := run(false), run(true)
		if strings.HasPrefix(want, `err=""`) {
			t.Errorf("%s ends without an error: %s", program, want)
		}
		if got != want {
			t.Errorf("%s\ninterpreter %s\nbound       %s", program, want, got)
		}
	}
}
