package vm_test

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// In each of these programs a helper takes something out of a collection that
// the running statement holds, and has the heap counted afresh. If the
// statement then puts the older, larger value back, the bound lies below the
// exact figure. A list is one object, so what the helper removed has to stay
// removed, and the bound has to stay above.
func TestHeapBoundAfterAHelperTookSomethingAway(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	programs := heapBoundProgramsIn(t, "put_back")
	if len(programs) < 24 {
		t.Fatalf("%d programs", len(programs))
	}
	for name, source := range programs {
		restore := vm.SetHeapBoundForTest("", false, 0)
		want := heapBoundRun(t, fixture, source, 5000000)
		restore()
		// Clearing the live list can leave the sort without its next pair.
		// NATIVE sort_that_changes_the_list/org.tsv:222-229 (32 and 33 items).
		prefix := `err="" `
		if name == "sort" {
			prefix = `err="System.UnexpectedException: Index 1 out of bounds for length 0" `
		}
		if !strings.HasPrefix(want, prefix) {
			t.Errorf("%s: %s, want %s", name, want, prefix)
		}
		restore = vm.SetHeapBoundForTest("fast", false, 0)
		if got := heapBoundRun(t, fixture, source, 5000000); got != want {
			t.Errorf("%s: fast %s, exact %s", name, got, want)
		}
		restore()
		for _, variant := range heapBoundVerifyVariants {
			restore := vm.SetHeapBoundForTest("verify", variant.untrack, variant.every)
			heapBoundRun(t, fixture, source, 5000000)
			_, _, violations := vm.HeapBoundCountsForTest()
			restore()
			if len(violations) != 0 {
				t.Errorf("%s, %s: %.300s", name, variant.name, violations[0])
			}
		}
	}
}
