package vm

import (
	"fmt"
	"testing"
)

func growingSharedCollectionsSource(rows int, perRow string) string {
	return fmt.Sprintf(`
List<Account> rows = new List<Account>();
Map<Integer, Account> byNumber = new Map<Integer, Account>();
Integer heap = 0;
for (Integer i = 0; i < %[1]d; i++) {
    Account row = new Account(Name = 'row' + i);
    rows.add(row);
    byNumber.put(i, row);
    %[2]s
}
System.assertEquals(%[1]d, rows.size());
System.assertEquals(%[1]d, byNumber.size());
System.assert(Limits.getHeapSize() > 0);
`, rows, perRow)
}

// Explicit samples interleaved with writes to two owners must not start a
// fresh strict walk per row as the retained graph grows.
func TestStrictHeapGrowingSharedCollectionWalks(t *testing.T) {
	walks := func(rows int) int {
		t.Helper()
		program, err := CompileAnonymous(growingSharedCollectionsSource(rows, "heap = Limits.getHeapSize();"))
		if err != nil {
			t.Fatal(err)
		}
		machine := New(nil)
		machine.EnableTestContext()
		machine.SetLimitMode(LimitModeStrict)
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
		return machine.HeapChecksWalkedForTest()
	}
	small, large := walks(64), walks(128)
	if large > small {
		t.Fatalf("64 rows took %d strict walks, 128 rows took %d", small, large)
	}
}

// The same record is reachable from two growing collections. Sampling it on
// every append exercises getHeapSize as well as strict statement checks. The
// final-sample case measures enforcement when the loop itself never asks for
// the heap. Run both revisions with GLADE_VM_HEAP_NO_VERIFY=1 so timings
// exclude the test-only oracle walk. The benchmark also builds on v0.3.19.
func BenchmarkHeapGrowingSharedCollections(b *testing.B) {
	for _, sample := range []struct{ name, perRow string }{
		{"final-sample", ""},
		{"sample-each-row", "heap = Limits.getHeapSize();"},
	} {
		program, err := CompileAnonymous(growingSharedCollectionsSource(1024, sample.perRow))
		if err != nil {
			b.Fatal(err)
		}
		for _, mode := range []LimitMode{LimitModePermissive, LimitModeStrict} {
			b.Run(sample.name+"/"+string(mode), func(b *testing.B) {
				b.ReportAllocs()
				var walked int
				for b.Loop() {
					machine := New(nil)
					machine.EnableTestContext()
					machine.SetLimitMode(mode)
					if _, err := machine.Execute(program); err != nil {
						b.Fatal(err)
					}
					walked += machine.HeapChecksWalkedForTest()
				}
				b.ReportMetric(float64(walked)/float64(b.N), "strict-walks/op")
			})
		}
	}
}
