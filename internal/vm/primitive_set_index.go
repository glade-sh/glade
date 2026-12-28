package vm

import (
	"maps"
	"strings"
)

// The slice headers are an append ownership token. A shorter surviving
// snapshot must copy before appending, even if it shares spare capacity.
// Membership follows the ordered element slice; map iteration is never exposed.
type primitiveSetState struct {
	items     []Value
	hashes    []setInsertionHash
	element   string
	positions map[string]int
	// trackedKeys indexes the tracked insertion hashes (numeric and SObject
	// elements) by key, in insertion order, while trackedReady holds; untracked
	// counts the entries without a tracked hash, which every lookup must compare.
	trackedKeys  map[string][]int
	untracked    int
	trackedReady bool
}

// trackedIndexMinSize is the Set size from which a tracked-hash lookup builds
// the key index instead of scanning.
const trackedIndexMinSize = 32

func clonePrimitiveSetState(state *primitiveSetState) *primitiveSetState {
	if state == nil {
		return nil
	}
	cloned := *state
	cloned.positions = maps.Clone(state.positions)
	// A clone gets new slices, so a copied tracked-key index would never match
	// them; it rebuilds on first use instead.
	cloned.trackedKeys, cloned.untracked, cloned.trackedReady = nil, 0, false
	// Copying the token and map also isolates nil/empty Sets, whose matching
	// headers alone cannot establish exclusive ownership. Keep absent/stale
	// headers intact to preserve structural alias snapshots.
	return &cloned
}

func bindPrimitiveSetCloneState(original Value, cloned *Value) {
	// Only a valid primitive index can follow a copied payload. Rebinding an
	// absent or stale token would change structural snapshot contents.
	if original.Kind == ValueSet && original.Coll.getPrimitive().matches(original) && primitiveSetElement(original) != "" {
		cloned.Coll.getPrimitive().items = cloned.Coll.GetSet()
		cloned.Coll.getPrimitive().hashes = cloned.Coll.getHashes()
	}
}

func (state *primitiveSetState) matches(set Value) bool {
	return state != nil && sameSliceBacking(state.items, set.Coll.GetSet()) && sameSliceBacking(state.hashes, set.Coll.getHashes())
}

func primitiveSetElement(set Value) string {
	element, ok := collectionElementType(set.Type)
	if !ok || collectionBase(set.Type) != "Set" {
		return ""
	}
	switch {
	case strings.EqualFold(element, "String"):
		return "String"
	case strings.EqualFold(element, "Id"):
		return "Id"
	}
	return ""
}

func primitiveSetKey(element string, value Value) (string, bool) {
	if value.Kind == ValueNull {
		return "null", true
	}
	if element == "String" && value.Kind == ValueString && !strings.EqualFold(value.Type, "Id") {
		return "string:" + value.Text, true
	}
	if element == "Id" {
		if text, ok := typedIDValueText(value); ok {
			return "id:" + canonicalIDMapKey(text), true
		}
	}
	return "", false
}

func preparePrimitiveSetState(set Value, state *primitiveSetState, element string) bool {
	if state.positions != nil && state.element == element {
		return true
	}
	positions := make(map[string]int, len(set.Coll.GetSet()))
	for i, value := range set.Coll.GetSet() {
		key, ok := primitiveSetKey(element, value)
		if !ok || set.setInsertionHashAt(i).tracked {
			return false
		}
		if _, exists := positions[key]; !exists {
			positions[key] = i
		}
	}
	state.element, state.positions = element, positions
	return true
}

func primitiveSetIndex(set Value, needle Value) (int, bool) {
	element := primitiveSetElement(set)
	if element == "" {
		return -1, false
	}
	key, ok := primitiveSetKey(element, needle)
	if !ok {
		return -1, false
	}
	state := set.Coll.getPrimitive()
	if !state.matches(set) || !preparePrimitiveSetState(set, state, element) {
		return -1, false
	}
	if index, exists := state.positions[key]; exists {
		return index, true
	}
	return -1, true
}

func appendPrimitiveSetEntry(object *Coll, set Value, value Value, hash setInsertionHash) (Value, bool) {
	element := primitiveSetElement(set)
	key, ok := primitiveSetKey(element, value)
	if element == "" || !ok || hash.tracked {
		return set, false
	}
	state := set.Coll.getPrimitive()
	owned := state.matches(set)
	if !owned {
		state = &primitiveSetState{items: set.Coll.GetSet(), hashes: set.Coll.getHashes()}
	}
	if !preparePrimitiveSetState(set, state, element) {
		return set, false
	}
	values, hashes := set.Coll.GetSet(), set.Coll.getHashes()
	if !owned {
		values = make([]Value, len(set.Coll.GetSet()), max(4, 2*(len(set.Coll.GetSet())+1)))
		copy(values, set.Coll.GetSet())
		hashes = make([]setInsertionHash, len(values), cap(values))
		copy(hashes, set.Coll.getHashes())
	}
	values = append(values, value)
	// History can be absent on an untracked producer. Materialize its old slots
	// before appending so history and elements always have corresponding indices.
	if len(hashes) < len(values)-1 {
		known := hashes
		hashes = make([]setInsertionHash, len(values)-1, cap(values))
		copy(hashes, known)
	}
	hashes = append(hashes, hash)
	if _, exists := state.positions[key]; !exists {
		state.positions[key] = len(values) - 1
	}
	state.items, state.hashes = values, hashes
	if state.trackedReady {
		state.untracked++
	}
	set.setSetPartsOf(object, values, hashes, state)
	return set, true
}

// prepareTrackedIndex builds the tracked-hash key index of a Set whose state
// matches it.
func prepareTrackedIndex(set Value, state *primitiveSetState) {
	if state.trackedReady {
		return
	}
	state.trackedKeys = make(map[string][]int)
	state.untracked = 0
	for i := range set.Coll.GetSet() {
		hash := set.setInsertionHashAt(i)
		if !hash.tracked || strings.HasPrefix(hash.key, digestKeyPrefix) {
			// A digest needs the scan as well.
			state.untracked++
			continue
		}
		state.trackedKeys[hash.key] = append(state.trackedKeys[hash.key], i)
	}
	state.trackedReady = true
}

// trackedSetCandidates returns, in order, the indices a tracked-hash lookup
// must compare: the entries whose tracked hash has the same key. ok is false
// when the Set has untracked entries (they must be compared too), when its
// state is not current, or when it is too small to index.
func trackedSetCandidates(set Value, hash setInsertionHash) ([]int, bool) {
	if !hash.tracked || len(set.Coll.GetSet()) < trackedIndexMinSize {
		return nil, false
	}
	state := set.Coll.getPrimitive()
	if !state.matches(set) {
		return nil, false
	}
	prepareTrackedIndex(set, state)
	if state.untracked != 0 {
		return nil, false
	}
	return state.trackedKeys[hash.key], true
}
