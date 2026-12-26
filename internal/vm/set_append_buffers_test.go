package vm

import (
	"fmt"
	"runtime"
	"testing"
)

func TestSetAppendEntryAllocatesOneBufferPerSlice(t *testing.T) {
	for _, size := range []int{16, 64, 1024, 4096} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			original := Set()
			original.SetSet(make([]Value, size, size+8))
			original.setHashes(make([]setInsertionHash, size, size+8))
			for i := range original.Coll.GetSet() {
				original.Coll.GetSet()[i] = Int(int64(i))
				original.Coll.getHashes()[i] = setInsertionHash{key: fmt.Sprint(i), tracked: true}
			}
			var got Value
			allocs := testing.AllocsPerRun(20, func() {
				got = appendSetEntry(original, Int(999), setInsertionHash{key: "new", tracked: true})
			})
			t.Logf("size=%d allocations=%.0f", size, allocs)
			// Contract: the copy of a set has its own small header, the Coll, which
			// holds both buffers. That is one object more than when the header lay in
			// every Value, for about a third fewer bytes: see the budget below.
			if allocs > 3 {
				t.Errorf("append allocated %.0f buffers; want at most one element buffer, one history buffer and their Coll", allocs)
			}
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			for i := 0; i < 20; i++ {
				got = appendSetEntry(original, Int(999), setInsertionHash{key: "new", tracked: true})
			}
			runtime.ReadMemStats(&after)
			bytes := (after.TotalAlloc - before.TotalAlloc) / 20
			// A member costs one Value of 192 bytes and one history entry of 24. The
			// figure is fixed: a larger Value has to fit into it. Allow allocator page
			// rounding for two final-length buffers.
			const bytesPerMember = 216
			budget := uint64(size+1)*bytesPerMember + 2*8192
			t.Logf("size=%d bytes/append=%d budget=%d", size, bytes, budget)
			if bytes > budget {
				t.Errorf("append allocated %d bytes; want <=%d for two final-length buffers", bytes, budget)
			}
			if got.Ref != original.Ref || len(got.Coll.GetSet()) != size+1 || got.Coll.GetSet()[size].Int != 999 || got.setInsertionHashAt(size).key != "new" {
				t.Fatal("append changed identity or lost the new element/history")
			}
			// Both old buffers have spare capacity. Neither may be reused: a
			// failed store or a sibling snapshot must retain its old contents.
			got.Coll.GetSet()[0] = Int(-1)
			got.Coll.getHashes()[0] = setInsertionHash{key: "changed", tracked: true}
			if original.Coll.GetSet()[0].Int != 0 || original.setInsertionHashAt(0).key != "0" || len(original.Coll.GetSet()) != size {
				t.Fatal("append mutated the previous snapshot")
			}
		})
	}
}

// This compatibility adapter is another caller of the shared append helper;
// its Map-like put operation is local runtime plumbing, not native Set Apex.
func TestSetAppendDisabledTriggersPutRoutePreservesSnapshot(t *testing.T) {
	machine := New(nil)
	previous := Set(String("existing"))
	machine.Globals["disabledTriggers"] = previous
	got, handled, err := machine.callSetValueMember("disabledTriggers", previous, "put", []Value{String("new"), Int(1)}, &Result{})
	if err != nil || !handled || got.Int != 0 {
		t.Fatalf("put: %v %v %v", got, handled, err)
	}
	updated := machine.Globals["disabledTriggers"]
	if len(updated.Coll.GetSet()) != 2 || len(previous.Coll.GetSet()) != 1 || updated.Coll.GetSet()[1].Text != "new" {
		t.Fatal("put lost the appended value or changed its previous snapshot")
	}
}

// The VM also accepts iterator objects in addAll. API 62 rejects a custom
// Iterable argument, so this is a local compatibility route, not native credit.
func TestSetAppendAddAllIteratorCompatibilityRoutePreservesSnapshot(t *testing.T) {
	machine := New(nil)
	previous := Set(Int(1))
	machine.Globals["values"] = previous
	iterator := machine.newCollectionIterator(List(Int(2), Int(3)))
	got, handled, err := machine.callSetValueMember("values", previous, "addAll", []Value{iterator}, &Result{})
	if err != nil || !handled || !got.Bool {
		t.Fatalf("iterator addAll: %v %v %v", got, handled, err)
	}
	updated := machine.Globals["values"]
	if len(updated.Coll.GetSet()) != 3 || len(previous.Coll.GetSet()) != 1 || updated.Coll.GetSet()[2].Int != 3 {
		t.Fatal("iterator addAll lost an element or changed its previous snapshot")
	}
}

func TestSetAppendEntryEmptyAndUntrackedHistoryRoutes(t *testing.T) {
	for _, original := range []Value{Set(), Set(Int(7))} {
		got := appendSetEntry(original, Int(9), setInsertionHash{key: "new", tracked: true})
		if len(got.Coll.GetSet()) != len(original.Coll.GetSet())+1 || len(got.Coll.getHashes()) != len(got.Coll.GetSet()) ||
			got.Ref != original.Ref || got.setInsertionHashAt(len(original.Coll.GetSet())).key != "new" {
			t.Fatal("append lost a value, identity or insertion history")
		}
		if len(original.Coll.GetSet()) != 0 && (got.Coll.GetSet()[0].Int != 7 || got.setInsertionHashAt(0).tracked) {
			t.Fatal("append changed a legacy element or fabricated its insertion hash")
		}
		if original.Coll.getHashes() != nil {
			t.Fatal("append changed the previous untracked history")
		}
	}
}

func BenchmarkSetAppendEntryBuffers(b *testing.B) {
	for _, size := range []int{64, 1024} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			original := Set()
			original.SetSet(make([]Value, size))
			original.setHashes(make([]setInsertionHash, size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				got := appendSetEntry(original, Int(1), setInsertionHash{key: "1", tracked: true})
				if len(got.Coll.GetSet()) != size+1 || got.setInsertionHashAt(size).key != "1" {
					b.Fatal("append lost the new element/history")
				}
			}
		})
	}
}
