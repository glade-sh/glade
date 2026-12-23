package vm

import "testing"

// Strict mode opens a section around nearly every native call. Its record is
// used again, so a call costs no allocation, and a closed record keeps no
// value alive.
func TestHeapSectionReuse(t *testing.T) {
	machine := New(nil)
	machine.SetLimitMode(LimitModeStrict)
	receiver, args := List(Int(1)), []Value{String("a"), String("b")}
	call := func() { machine.closeHeapSection(machine.heapOpaqueCall("add", receiver, true, args)) }
	call()
	if allocs := testing.AllocsPerRun(100, call); allocs != 0 {
		t.Errorf("a watched native call allocates %.0f times", allocs)
	}

	// A callback inside native code opens its own sections and gives the outer
	// ones back.
	outer := machine.heapOpaqueCall("add", receiver, true, args)
	leave := machine.enterHeapCallback()
	inner := machine.heapOpaqueCall("put", Map(), true, args[:1])
	if inner == outer {
		t.Fatal("a callback took over the record of an open section")
	}
	machine.closeHeapSection(inner)
	leave()
	if open := machine.heapCheck.sections; len(open) != 1 || open[0] != outer || len(outer.values) != 3 {
		t.Fatalf("after the callback: %d open sections, outer watches %d values", len(open), len(outer.values))
	}
	machine.closeHeapSection(outer)

	if n := len(machine.heapCheck.closed); n != 2 {
		t.Errorf("%d closed records, want 2", n)
	}
	for _, section := range machine.heapCheck.closed {
		if section.values != nil || section.receiver.Kind != "" || section.named || section.getter || section.called || section.dispatched {
			t.Errorf("a closed record keeps %+v", section)
		}
		for _, held := range [][]Value{section.owned, section.wrote} {
			for _, value := range held[:cap(held)] {
				if value.Kind != "" {
					t.Errorf("a closed record keeps a %s", value.Kind)
				}
			}
		}
	}
}
