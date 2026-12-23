package vm

import "testing"

// The bound decides what a member call may have written from the receiver it
// is dispatched on. These cases pin which calls are priced again, and that no
// earlier judgement of the same section hides a later dispatch.
func TestHeapBoundMemberCallPricing(t *testing.T) {
	request := Value{Kind: ValueObject, Type: "HttpRequest", Ref: 7, Fields: map[string]Value{"body": String("seven b")}}
	record := Value{Kind: ValueObject, Type: "Account", Ref: 8, Fields: map[string]Value{}}
	list := Value{Kind: ValueList, Ref: 9}
	date := Value{Kind: ValueObject, Type: "Date", Fields: map[string]Value{"value": String("2026-01-01")}}
	text := Value{Kind: ValueString, Text: "a"}

	machine := func(sections ...*heapOpaqueSection) *VM {
		vm := New(nil)
		vm.limitMode = LimitModeStrict
		vm.hb.seed()
		vm.heapCheck.sections = sections
		return vm
	}
	price := approxValueSize(request)

	// With no section open the call gets one of its own.
	vm := machine()
	end := vm.heapBoundMemberCall(request, "setBody", []Value{text})
	if end == nil {
		t.Fatal("a platform call that can write its receiver opened no section")
	}
	end()
	if !vm.hb.valid || vm.hb.bytes != price {
		t.Errorf("after the call: valid %v bytes %d, want the receiver's %d bytes charged", vm.hb.valid, vm.hb.bytes, price)
	}

	settled := []struct {
		name     string
		receiver Value
		method   string
		args     []Value
	}{
		{"list write the hooks report", list, "add", []Value{record}},
		{"method spelling", list, "ADDALL", []Value{list}},
		{"read of an immutable value", date, "addDays", []Value{Int(1)}},
		{"record write the hooks report", record, "put", []Value{text, record}},
		{"string method", text, "split", []Value{text}},
	}
	for _, c := range settled {
		section := heapOpaqueSection{reach: true, call: true, name: "x." + c.method, values: c.args}
		vm := machine(&section)
		if end := vm.heapBoundMemberCall(c.receiver, c.method, c.args); end != nil {
			t.Errorf("%s: opened a section of its own", c.name)
		}
		vm.heapBoundSection(&section, true)
		if !section.dispatched || !vm.hb.valid || vm.hb.bytes != 0 {
			t.Errorf("%s: dispatched %v valid %v bytes %d, want nothing charged", c.name, section.dispatched, vm.hb.valid, vm.hb.bytes)
		}
	}

	// A retry dispatches the same call again on another value. The first,
	// harmless dispatch must not cover the second.
	section := heapOpaqueSection{reach: true, call: true, name: "alias.equals"}
	vm = machine(&section)
	vm.heapBoundMemberCall(date, "equals", nil)
	vm.heapBoundMemberCall(request, "setBody", []Value{text})
	vm.heapBoundSection(&section, true)
	if vm.hb.bytes != price {
		t.Errorf("second dispatch charged %d bytes, want %d", vm.hb.bytes, price)
	}

	// A platform call can dispatch other members while it runs. That does not
	// settle what it writes to its own arguments.
	section = heapOpaqueSection{reach: true, call: true, name: "Messaging.sendEmail", values: []Value{request}}
	vm = machine(&section)
	vm.heapBoundMemberCall(date, "equals", nil)
	vm.heapBoundSection(&section, true)
	if section.dispatched || vm.hb.bytes != price {
		t.Errorf("inner dispatch: dispatched %v, charged %d bytes, want the argument's %d", section.dispatched, vm.hb.bytes, price)
	}

	// A list handed to a platform call is charged with what it holds.
	section = heapOpaqueSection{reach: true, call: true, name: "request.attach"}
	vm = machine(&section)
	vm.heapBoundMemberCall(request, "attach", []Value{list})
	vm.heapBoundSection(&section, true)
	if want := price + approxValueSizeSeen(list, newHeapVisitSet()); !vm.hb.valid || vm.hb.bytes != want {
		t.Errorf("list argument: valid %v, charged %d bytes, want %d", vm.hb.valid, vm.hb.bytes, want)
	}

	// The DML engine reports what it writes, as a statement and as a method.
	for _, section := range []heapOpaqueSection{
		{reports: true},
		{reach: true, call: true, name: "Database.update", values: []Value{list, Bool(false)}},
	} {
		vm = machine(&section)
		vm.heapBoundSection(&section, false)
		vm.heapBoundSection(&section, true)
		if !vm.hb.valid || vm.hb.bytes != 0 {
			t.Errorf("DML %q: valid %v bytes %d, want nothing charged", section.name, vm.hb.valid, vm.hb.bytes)
		}
	}

	// Apex that runs while a path is resolved is not a write of the call. If
	// no receiver turned up by the end, the arguments are charged.
	section = heapOpaqueSection{path: true, call: true, name: "Outer.Inner.find", values: []Value{request}}
	vm = machine(&section)
	vm.heapBoundSection(&section, false)
	if !vm.hb.valid || vm.hb.bytes != 0 {
		t.Errorf("path under way: valid %v bytes %d, want nothing charged", vm.hb.valid, vm.hb.bytes)
	}
	vm.heapBoundSection(&section, true)
	if !vm.hb.valid || vm.hb.bytes != price {
		t.Errorf("path without a receiver: valid %v bytes %d, want the argument's %d", vm.hb.valid, vm.hb.bytes, price)
	}

	// A section with no known reach ends the run whatever it holds.
	section = heapOpaqueSection{}
	vm = machine(&section)
	vm.heapBoundSection(&section, true)
	if vm.hb.valid {
		t.Error("an opaque section did not end the bound's run")
	}
}
