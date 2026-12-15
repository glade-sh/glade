package dwgo

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

// Growing an accumulator copies the whole list on every step. The copies
// become garbage at once, so the budget must follow live memory, not the sum.
func TestAccumulatorGrowthWithinLiveMemoryBudget(t *testing.T) {
	for _, n := range []int{2000, 5000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			source := fmt.Sprintf("%%dw 2.0\noutput application/json\n---\nsizeOf(((1 to %d) map (i) -> [i]) reduce ((item, acc) -> acc ++ item))", n)
			result, err := Execute(t.Context(), dataweave.Request{Source: source, APIVersion: "68.0"})
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(string(result.Data)); got != fmt.Sprint(n) {
				t.Fatalf("output = %s, want %d", got, n)
			}
		})
	}
}

func TestAllocationBudgetRechecksLiveMemory(t *testing.T) {
	measured := 0
	e := evaluator{ctx: t.Context(), allocated: evalMaxAllocation - 1, liveHeap: func() int {
		measured++
		return 1 << 20
	}}
	if err := e.allocate(1000, evalValueBytes); err != nil {
		t.Fatalf("allocation with free live memory failed: %v", err)
	}
	if measured != 1 || e.allocated != 1<<20+1000*evalValueBytes {
		t.Fatalf("measured %d times, budget used %d", measured, e.allocated)
	}

	full := evaluator{ctx: t.Context(), allocated: evalMaxAllocation - 1, liveHeap: func() int { return evalMaxAllocation }}
	if err := full.allocate(1, evalValueBytes); err == nil || !strings.Contains(err.Error(), "allocation limit") {
		t.Fatalf("allocation past live memory ceiling: %v", err)
	}
}
