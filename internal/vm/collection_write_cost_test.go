package vm

import "testing"

// Reuse the key and reserve the list slots. Count the complete dispatch,
// including alias maintenance, without charging for a growing backing.
func TestCollectionWriteAllocations(t *testing.T) {
	machine := New(nil)
	m, l, a := Map(), List(), List()
	m.Type, m.Runtime = "Map<String,Object>", "Map<String,List<Integer>>"
	l.Type, l.Runtime = "List<Object>", "List<List<Integer>>"
	a.Type = "List<Integer>"
	const count = 32
	l.SetList(make([]Value, 0, count))
	var result Result
	for _, method := range []string{"put", "add"} {
		args := []Value{String("x"), a}
		allocs := testing.AllocsPerRun(10, func() {
			l.SetList(l.Coll.GetList()[:0])
			for range count {
				var err error
				if method == "put" {
					_, _, err = machine.callMapValueMember("", m, method, args, &result)
				} else {
					_, _, err = machine.callListValueMember("", l, method, args[1:], &result)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
		})
		t.Logf("%s %.3f allocations/write", method, allocs/count)
		// Allow fixed loop overhead, but no extra allocation on every slot.
		if method == "put" && allocs >= 5*count || method == "add" && allocs >= 2*count {
			t.Errorf("extra allocation on each %s", method)
		}
	}
}
