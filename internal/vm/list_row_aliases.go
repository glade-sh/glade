package vm

// A list of distinct scalar lists needs at most one slot refreshed after an
// in-place row write. Hold one index across consecutive scalar writes.
// Structural writes discard it alongside the other list-slot indexes.
type listRowAliases struct {
	ref       uint64
	rows      []Value
	positions map[uint64]int
}

// publishScalarRow handles a scope with one candidate list, held directly or
// in an instance field. Other reachable containers need the general alias walk.
func (vm *VM) publishScalarRow(updated Value, cached *listRowAliases) *listRowAliases {
	var outer Value
	for name, root := range vm.Globals {
		if vm.rowWriteSkipsBranch(root, updated.Ref) {
			continue
		}
		if root.Kind == ValueObject && name == "this" && !root.fieldsShared {
			for _, field := range root.Fields {
				if vm.rowWriteSkipsBranch(field, updated.Ref) {
					continue
				}
				if outer.Kind == ValueList || field.Kind != ValueList || field.Ref == updated.Ref {
					return nil
				}
				outer = field
			}
			continue
		}
		if outer.Kind == ValueList || root.Kind != ValueList || root.Ref == updated.Ref {
			return nil
		}
		outer = root
	}
	if outer.Ref == 0 || len(outer.Coll.GetList()) == 0 || outer.Coll.GetList()[0].Kind != ValueList {
		return nil
	}
	if cached == nil || cached.ref != outer.Ref || !sameSliceBacking(cached.rows, outer.Coll.GetList()) {
		cached = &listRowAliases{ref: outer.Ref, rows: outer.Coll.GetList(), positions: make(map[uint64]int, len(outer.Coll.GetList()))}
		for i := range outer.Coll.GetList() {
			row := &outer.Coll.GetList()[i]
			if row.Kind != ValueList || row.Ref == 0 || row.Ref == outer.Ref {
				return nil
			}
			if _, ok := scalarOnlyCollectionChildren(*row); !ok {
				return nil
			}
			if _, dup := cached.positions[row.Ref]; dup {
				return nil
			}
			cached.positions[row.Ref] = i
		}
	}
	i, found := cached.positions[updated.Ref]
	if !found {
		// Every other branch was ruled out above.
		return cached
	}
	if outer.Coll.GetList()[i].Ref != updated.Ref || !sameSliceBacking(outer.Coll.GetList()[i].Coll.GetList(), updated.Coll.GetList()) {
		return nil
	}
	outer.Coll.GetList()[i] = updated
	return cached
}

// Small scalar-only locals often accompany the row buffer. Inspect their
// actual slots rather than assuming a declared collection type excludes refs.
func (vm *VM) rowWriteSkipsBranch(value Value, ref uint64) bool {
	if vm.valueCannotContainAliasRef(value, ref, ValueList) {
		return true
	}
	if value.Kind == ValueList && value.Ref != ref && len(value.Coll.GetList()) <= 8 {
		_, scalar := scalarOnlyCollectionChildren(value)
		return scalar
	}
	return false
}
