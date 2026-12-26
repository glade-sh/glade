package vm

// A JSON or XML writer mutates a fixed set of fields without calling Apex.
// Temporarily release those edges, then retain the final values, including any
// partial output left by a writer error. An older string returned to Apex
// keeps its own reference while the writer replaces its output span.
func (vm *VM) repriceWriterFields(owner Value, names ...string) func() {
	account := vm.heapAccount
	for _, name := range names {
		if _, present := owner.Fields[name]; present {
			vm.heapFieldChange(owner, name, Value{})
		}
	}
	// The public writer API keeps the stacks private. If another root holds
	// a mutable stack, frame, or namespace map, its edges can change in place.
	for _, name := range names {
		stack := owner.Fields[name]
		if stack.Kind != ValueList {
			continue
		}
		if account.tracks(stack) {
			return vm.suspendHeapAccount()
		}
		for _, item := range stack.Coll.GetList() {
			if (item.Kind == ValueObject || item.Kind == ValueMap) && account.tracks(item) {
				return vm.suspendHeapAccount()
			}
		}
	}
	return func() {
		if vm.heapAccount != account {
			return
		}
		for _, name := range names {
			if value, present := owner.Fields[name]; present {
				size := heapSlotSize
				if !owner.classInstance {
					size += len(name)
				}
				vm.heapChange(owner, size, Value{}, value)
			}
		}
	}
}
