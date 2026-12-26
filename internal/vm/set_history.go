package vm

import "strings"

// A missing/untracked tag preserves the baseline of producers without VM
// insertion context (plain Set and JSON collection producers).
type setInsertionHash struct {
	key     string
	tracked bool
}

func (value Value) setInsertionHashAt(index int) setInsertionHash {
	return insertionHashAt(value.Coll.getHashes(), index)
}

func insertionHashAt(hashes []setInsertionHash, index int) setInsertionHash {
	if index < len(hashes) {
		return hashes[index]
	}
	return setInsertionHash{}
}

func cloneSetInsertionHashes(value Value) []setInsertionHash {
	if value.Coll.getHashes() == nil {
		return nil
	}
	out := make([]setInsertionHash, len(value.Coll.GetSet()))
	copy(out, value.Coll.getHashes())
	return out
}

func (vm *VM) captureSetInsertionHash(value Value) (setInsertionHash, error) {
	if value.Kind == ValueInt || value.Kind == ValueDecimal {
		return setInsertionHash{key: mapKey(value), tracked: true}, nil
	}
	if value.Kind == ValueObject && sObjectValueType(value.Type) && !vm.userClassShadowsSObjectType(value.Type) {
		// Set<SObject> hashes like Map<SObject>: a member mutated after add is missed.
		return setInsertionHash{key: mapKey(value), tracked: true}, nil
	}
	key, handled, err := vm.apexObjectHashMapKeyChecked(value)
	if err != nil {
		return setInsertionHash{}, err
	}
	// Custom equality may span types, so history stores only the numeric hash,
	// leaving same-hash comparisons to the existing Apex equality path.
	prefix := string(ValueObject) + ":" + value.Type + ":hash:"
	if !handled || !strings.HasPrefix(key, prefix) {
		return setInsertionHash{}, nil
	}
	return setInsertionHash{key: strings.TrimPrefix(key, prefix), tracked: true}, nil
}

// Concrete typed Set literals and add capture identity history. Map.keySet
// keeps captureSetInsertionHash's baseline.
func (vm *VM) captureTypedSetInsertionHash(setType string, value Value) (setInsertionHash, error) {
	element, typed := collectionElementType(vm.resolveAssignableTargetType(setType))
	if value.Kind == ValueObject && collectionBase(setType) == "Set" && typed {
		// Resolve short nested names and namespace-qualified runtime spellings
		// to the same class for both literal and add identity-hash capture.
		if !strings.EqualFold(element, value.Type) {
			if class, ok := vm.lookupClass(vm.resolveRuntimeTypeName(element)); ok {
				element = runtimeClassName(class)
			}
		}
		if vm.sameSetClassIdentity(element, value.Type) && vm.setEqualsOnlyIdentity(value) {
			key, handled, err := vm.apexObjectHashMapKeyChecked(value)
			if err != nil {
				return setInsertionHash{}, err
			}
			if handled && strings.HasPrefix(key, string(ValueObject)+":"+value.Type+":ref:") {
				return setInsertionHash{key: key, tracked: true}, nil
			}
		}
	}
	return vm.captureSetInsertionHash(value)
}

// Resolve aliases only within the existing concrete typed Set identity guard.
// Equal local, nested and namespace-qualified class names keep the same hash
// history; subclasses and unrelated classes remain separate identities.
func (vm *VM) sameSetClassIdentity(left, right string) bool {
	if strings.EqualFold(left, right) {
		return true
	}
	leftName, leftOK := vm.resolveClassName(left)
	rightName, rightOK := vm.resolveClassName(right)
	if !leftOK || !rightOK {
		return false
	}
	leftClass, leftOK := vm.lookupClass(leftName)
	rightClass, rightOK := vm.lookupClass(rightName)
	return leftOK && rightOK && strings.EqualFold(runtimeClassName(leftClass), runtimeClassName(rightClass))
}

// Plain bulk/copy shapes retain distinct equals-only identities in the
// native API 50.0, 58.0, 62.0, 67.0 and 68.0 observations.
func (vm *VM) captureBulkSetInsertionHash(setType string, value Value) (setInsertionHash, error) {
	if vm.currentMethod.Namespace == "" && (vm.Org == nil || vm.Org.Namespace == "") {
		return vm.captureTypedSetInsertionHash(setType, value)
	}
	return vm.captureSetInsertionHash(value)
}

func (vm *VM) setEqualsOnlyIdentity(value Value) bool {
	hash, hasHash, hashAmbiguous := vm.resolveInstanceMethodForArgs(value.Type, "hashCode", nil)
	if hashAmbiguous || (hasHash && !strings.EqualFold(hash.ClassName, "Object")) {
		return false
	}
	equals, hasEquals, equalsAmbiguous := vm.resolveInstanceMethodForArgs(value.Type, "equals", []Value{value})
	return hasEquals && !equalsAmbiguous && vm.sameSetClassIdentity(equals.ClassName, value.Type) &&
		!equals.IsStatic && strings.EqualFold(equals.ReturnType, "Boolean") &&
		len(equals.Params) == 1 && strings.EqualFold(equals.Params[0].Type, "Object")
}

func (vm *VM) setIndexOfValueWithHash(set Value, needle Value, hash setInsertionHash, result *Result) (int, error) {
	if !hash.tracked {
		if index, ok := primitiveSetIndex(set, needle); ok {
			return index, nil
		}
	} else if candidates, ok := trackedSetCandidates(set, hash); ok {
		// Every entry is tracked, so the scan below compares exactly the
		// entries with this key, in this order. An equals() can change the set.
		members := set.Coll.GetSet()
		for _, index := range candidates {
			equal, err := vm.equalsUserSetKey(members[index], needle, result)
			if err != nil {
				return -1, err
			}
			if equal {
				return index, nil
			}
		}
		return -1, nil
	}
	for index, value := range set.Coll.GetSet() {
		stored := set.setInsertionHashAt(index)
		if stored.tracked && (!hash.tracked || stored.key != hash.key) {
			// Untracked inputs retain the baseline equality scan
			// against the new literal/add identity history. Numeric/custom
			// hash history keeps its existing bucket restriction.
			identityPrefix := string(ValueObject) + ":" + value.Type + ":ref:"
			if hash.tracked || !strings.HasPrefix(stored.key, identityPrefix) {
				continue
			}
		}
		equal, err := vm.equalsUserSetKey(value, needle, result)
		if err != nil {
			return -1, err
		}
		if equal {
			return index, nil
		}
	}
	return -1, nil
}

func (vm *VM) setIndexOfValue(set Value, needle Value, result *Result) (int, error) {
	if index, ok := primitiveSetIndex(set, needle); ok {
		return index, nil
	}
	for index := range set.Coll.GetSet() {
		if set.setInsertionHashAt(index).tracked {
			hash, err := vm.captureTypedSetInsertionHash(set.Type, needle)
			if err != nil {
				return -1, err
			}
			return vm.setIndexOfValueWithHash(set, needle, hash, result)
		}
	}
	for i, value := range set.Coll.GetSet() {
		if value.Kind == ValueInt || value.Kind == ValueDecimal || needle.Kind == ValueInt || needle.Kind == ValueDecimal {
			if setPrimitiveValuesEqual(value, needle) {
				return i, nil
			}
			continue
		}
		equal, err := vm.equalsUserSetKey(value, needle, result)
		if err != nil {
			return -1, err
		}
		if equal {
			return i, nil
		}
	}
	return -1, nil
}

// Set numeric keys preserve the boxed numeric type and Decimal scale.
func setPrimitiveValuesEqual(left, right Value) bool {
	if left.Kind == ValueInt || left.Kind == ValueDecimal || right.Kind == ValueInt || right.Kind == ValueDecimal {
		return mapKey(left) == mapKey(right)
	}
	return left.Equal(right)
}

func (vm *VM) setContainsValue(set Value, needle Value, result *Result) (bool, error) {
	index, err := vm.setIndexOfValue(set, needle, result)
	return index >= 0, err
}

// Insertion callers capture once after coercion and reuse that hash for the
// duplicate decision. Append ownership protects surviving prefixes: a Set
// whose state token matches appends in place, any other view copies both
// slices before mutation.
func appendSetEntry(set Value, value Value, hash setInsertionHash) Value {
	return appendSetEntryTo(nil, set, value, hash)
}

func appendSetEntryTo(object *Coll, set Value, value Value, hash setInsertionHash) Value {
	if updated, ok := appendPrimitiveSetEntry(object, set, value, hash); ok {
		return updated
	}
	// The copy has the final length; later owned appends grow by append. The
	// state object moves to the new slices, so the previous view stops owning
	// them: it keeps its contents and copies before its own next append.
	// Unlike the String/Id path, the copy gets no spare capacity, so the next
	// owned append copies once more. That keeps a diverging view at exactly
	// two final-length buffers (TestSetAppendEntryAllocatesOneBufferPerSlice);
	// a run of owned appends is still amortized by append's own growth.
	state := set.Coll.getPrimitive()
	values, hashes := set.Coll.GetSet(), set.Coll.getHashes()
	if !state.matches(set) {
		values = make([]Value, len(set.Coll.GetSet()), len(set.Coll.GetSet())+1)
		copy(values, set.Coll.GetSet())
		hashes = make([]setInsertionHash, len(values), len(values)+1)
		copy(hashes, set.Coll.getHashes())
		if state == nil {
			state = &primitiveSetState{}
		}
		state.trackedKeys, state.untracked, state.trackedReady = nil, 0, false
	} else if len(hashes) < len(values) {
		hashes = make([]setInsertionHash, len(values), cap(values))
		copy(hashes, set.Coll.getHashes())
	}
	values = append(values, value)
	hashes = append(hashes, hash)
	// The primitive String/Id positions do not follow this append.
	state.element, state.positions = "", nil
	if state.trackedReady {
		if hash.tracked {
			state.trackedKeys[hash.key] = append(state.trackedKeys[hash.key], len(values)-1)
		} else {
			state.untracked++
		}
	}
	state.items, state.hashes = values, hashes
	set.setSetPartsOf(object, values, hashes, state)
	return set
}

func removeSetEntry(set Value, index int) Value {
	values := make([]Value, 0, len(set.Coll.GetSet())-1)
	hashes := make([]setInsertionHash, 0, len(set.Coll.GetSet())-1)
	for i, value := range set.Coll.GetSet() {
		if i != index {
			values = append(values, value)
			hashes = append(hashes, set.setInsertionHashAt(i))
		}
	}
	set.setSetParts(values, hashes, &primitiveSetState{items: values, hashes: hashes})
	return set
}

func (vm *VM) constructTrackedSet(typeName string, values []Value, literal bool, result *Result) (Value, error) {
	set := Set()
	set.Type = typeName
	for _, value := range values {
		item, err := vm.coerceCollectionElement(typeName, value)
		if err != nil {
			return Null, err
		}
		var hash setInsertionHash
		if literal {
			hash, err = vm.captureTypedSetInsertionHash(typeName, item)
		} else {
			hash, err = vm.captureBulkSetInsertionHash(typeName, item)
		}
		if err != nil {
			return Null, err
		}
		index, err := vm.setIndexOfValueWithHash(set, item, hash, result)
		if err != nil {
			return Null, err
		}
		if index < 0 {
			set = appendSetEntry(set, item, hash)
		}
	}
	return set, nil
}

// Coerce every member in order, retaining the first matching value and its
// original insertion hash. Large sets of plain strings use exact text keys.
// Once a value needs the wider transport equality rules, scan the full prefix
// for it and every subsequent value.
func coerceSetEntries(value Value, elementType string, coerce func(string, Value) (Value, error)) (Value, error) {
	out := make([]Value, 0, len(value.Coll.GetSet()))
	hashes := make([]setInsertionHash, 0, len(value.Coll.GetSet()))
	var texts map[string]struct{}
	if len(value.Coll.GetSet()) >= 32 && strings.EqualFold(elementType, "String") {
		texts = make(map[string]struct{}, len(value.Coll.GetSet()))
	}
	for index, item := range value.Coll.GetSet() {
		coerced, err := coerce(elementType, item)
		if err != nil {
			return Null, err
		}
		hash := value.setInsertionHashAt(index)
		if texts != nil && coerced.Kind == ValueString && !strings.EqualFold(coerced.Type, "Id") && !hash.tracked {
			if _, found := texts[coerced.Text]; found {
				continue
			}
			texts[coerced.Text] = struct{}{}
		} else {
			texts = nil
			if setTransportContains(out, hashes, coerced, hash) {
				continue
			}
		}
		out = append(out, coerced)
		hashes = append(hashes, hash)
	}
	if sameMembers(value.Coll.GetSet(), out) {
		return value, nil // Nothing was converted: the holders keep one content.
	}
	value.setSetParts(out, hashes, &primitiveSetState{items: out, hashes: hashes})
	return value, nil
}

func sameMembers(before, after []Value) bool {
	if len(before) != len(after) {
		return false
	}
	for i := range before {
		if !valueSameHeaderAndBacking(before[i], after[i]) {
			return false
		}
	}
	return true
}

// Coercion transports history by surviving index without invoking callbacks or
// replacing insertion history with the elements' current hashes.
var setTransportContains = func(values []Value, hashes []setInsertionHash, needle Value, hash setInsertionHash) bool {
	for i, value := range values {
		if hashes[i].tracked && hash.tracked && hashes[i].key != hash.key {
			continue
		}
		if setPrimitiveValuesEqual(value, needle) {
			return true
		}
	}
	return false
}

func sameSetInsertionHistory(left, right Value) bool {
	if len(left.Coll.GetSet()) != len(right.Coll.GetSet()) {
		return false
	}
	for index := range left.Coll.GetSet() {
		if left.setInsertionHashAt(index) != right.setInsertionHashAt(index) {
			return false
		}
	}
	return true
}
