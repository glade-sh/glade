package vm

import (
	"fmt"
	"testing"
)

// The state of a job keeps for each field the type under which that field sees
// a collection, whichever field is copied first.
func TestDetachedCopyKeepsTheTypeOfEachHolder(t *testing.T) {
	machine := New(nil)
	list := List(Int(1))
	list.Type, list.Runtime = "List<Integer>", "List<Integer>"
	machine.ownConstructed(&list)
	fields := map[string]Value{}
	want := map[string]string{}
	for i := range 8 {
		held := list
		held.Static = "List<Integer>"
		if i%2 == 1 {
			held.Type, held.Static = "List<Long>", "List<Long>"
		}
		name := fmt.Sprintf("f%d", i)
		fields[name], want[name] = held, held.Type+" "+held.Static+" "+held.Runtime
	}
	job := Value{Kind: ValueObject, Type: "Job", Ref: newValueRef(), Fields: fields}
	for range 50 {
		copied := cloneValueDetachedPreserveRefs(job)
		ref := copied.Fields["f0"].Ref
		if ref == list.Ref {
			t.Fatal("the copy holds the original list")
		}
		for name, field := range copied.Fields {
			if got := field.Type + " " + field.Static + " " + field.Runtime; got != want[name] {
				t.Fatalf("%s is seen as %q, want %q", name, got, want[name])
			}
			if field.Ref != ref || len(field.Coll.GetList()) != 1 {
				t.Fatalf("%s holds another list", name)
			}
		}
	}
}
