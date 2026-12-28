package vm

import "maps"

// A List<Object> can hold itself, also through another collection. What walks
// into one has to end.

// membersEqual compares two members of left and right with equal. Collections
// that are compared already, further out, have nothing new to say: the other
// members decide.
func (vm *VM) membersEqual(left, right, leftMember, rightMember Value, equal func() (bool, error)) (bool, error) {
	if !mutableCollectionKind(leftMember.Kind) || !mutableCollectionKind(rightMember.Kind) || left.Ref == 0 || right.Ref == 0 {
		return equal()
	}
	outer, inner := [2]uint64{left.Ref, right.Ref}, [2]uint64{leftMember.Ref, rightMember.Ref}
	if inner == outer || vm.comparing[inner] {
		return true, nil
	}
	if !vm.comparing[outer] {
		if vm.comparing == nil {
			vm.comparing = make(map[[2]uint64]bool)
		}
		vm.comparing[outer] = true
		defer delete(vm.comparing, outer)
	}
	return equal()
}

// containsValueWithin is containsValue for a Set that was reached through the
// pairs of seen.
func containsValueWithin(values []Value, needle Value, seen map[[2]uint64]bool) bool {
	for _, value := range values {
		if equalWithin(value, needle, seen) {
			return true
		}
	}
	return false
}

// equalWithin compares two members of a Set. A comparison that fails says
// nothing about the next member, so its pairs do not go into seen.
func equalWithin(left, right Value, seen map[[2]uint64]bool) bool {
	if seen == nil || !mutableCollectionKind(left.Kind) || !mutableCollectionKind(right.Kind) {
		return collectionMemberEqual(left, right, nil)
	}
	return left.equal(right, maps.Clone(seen))
}

// holdsItself reports a collection that is a member of itself, directly or
// through its members.
func holdsItself(value Value) bool {
	return collectionReaches(value, nil)
}

func collectionReaches(value Value, within []uint64) bool {
	if value.Kind != ValueList && value.Kind != ValueSet {
		return false
	}
	for _, ref := range within {
		if ref == value.Ref {
			return true
		}
	}
	if value.Ref != 0 {
		within = append(within, value.Ref)
	}
	for _, member := range collectionMembers(value) {
		if collectionReaches(member, within) {
			return true
		}
	}
	return false
}
