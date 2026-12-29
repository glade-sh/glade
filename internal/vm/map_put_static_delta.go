package vm

import "strings"

// staticAliasIndexDelta describes one completed Map.put. Only the map identity
// and these inserted key/value subtrees can add references during its backing
// field writeback. It is local to this operation and never retained by the VM.
type staticAliasIndexDelta struct {
	root                   Value
	children               []Value
	parentRef              uint64
	fieldName              string
	childrenScanned        bool
	backReferences         bool
	childRefs              map[uint64]bool
	parentContainment      *mapPutParentContainmentCache
	parentContainmentEpoch uint64
	parentContainmentStage uint8
	parentUntrackedBacking bool
	// inserted marks a delta from insertionIndexDelta: it has no parent field,
	// and slot names the inserted element inside root when slotOK is set.
	inserted, slotOK bool
	slot             staticAliasChildHint
}

// insertionIndexDelta describes one completed insertion that is not a put
// through a backing field: into a static collection, into one that statics
// also reach, and into any List or Set. Only the inserted values can add
// references to the static index. The elements already there were indexed when
// they were inserted, so the cost follows the insertion, not the collection.
//
// It returns nil when no static reaches the collection, which costs a lookup.
func (vm *VM) insertionIndexDelta(root Value, slot staticAliasChildHint, item Value) *staticAliasIndexDelta {
	delta := vm.insertedIndexDelta(root)
	if delta != nil {
		delta.children, delta.slot, delta.slotOK = []Value{item}, slot, true
	}
	return delta
}

// entryIndexDelta is insertionIndexDelta for a map entry. The slot names the
// value, so a key that carries references of its own leaves it out.
func (vm *VM) entryIndexDelta(root Value, encodedKey string, key, item Value) *staticAliasIndexDelta {
	delta := vm.insertionIndexDelta(root, staticAliasChildHint{Kind: staticAliasChildHintMapValue, Key: encodedKey}, item)
	if delta != nil && !staticRefWalkSkipsValue(&key) {
		delta.children, delta.slotOK = append(delta.children, key), false
	}
	return delta
}

// insertedIndexDelta starts such a delta; the caller names the elements. A
// collection held as a wider type is as ordinary as any other. One that reads
// a platform source is not, and gets none.
func (vm *VM) insertedIndexDelta(root Value) *staticAliasIndexDelta {
	if root.Ref == 0 || vm.staticValueRefs == nil || vm.staticValueRefFields == nil ||
		!mutableCollectionKind(root.Kind) || root.Runtime != "" && !notesMadeType(root) || len(root.Fields) != 0 {
		return nil
	}
	if index := vm.staticRefIndex(); !index.known(root.Ref) {
		return nil
	}
	return &staticAliasIndexDelta{root: root, inserted: true}
}

// indexInsertedStaticRefs indexes an insertion into the collection a static
// field holds directly. Like the scan of the whole collection it replaces, it
// stops at references the field already has, and gives every new reference a
// hint to the one slot that holds it. A reference the field already had now
// sits in two slots, so its hint has to go: a write through it must find both.
func (vm *VM) indexInsertedStaticRefs(delta *staticAliasIndexDelta, location staticFieldRef) {
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		return
	}
	location = vm.canonicalStaticFieldLocation(location)
	vm.ensureStaticValueRefsOwned()
	index := vm.staticRefIndex()
	index.add(delta.root.Ref, location)
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	visits := uint64(1)
	var walk func(value Value)
	walk = func(value Value) {
		visits++
		if value.Ref != 0 {
			if seen[value.Ref] {
				return
			}
			seen[value.Ref] = true
			if index.known(value.Ref) && index.locations(value.Ref).contains(location) {
				visits += vm.forgetStaticOccurrenceHints(value, location)
				return
			}
			index.add(value.Ref, location)
			if delta.slotOK {
				vm.rememberStaticAliasChildHintEntry(staticAliasChildHintKey{Ref: value.Ref, Kind: value.Kind, Location: location}, delta.slot)
			}
		}
		aliasChildren(value, walk)
	}
	for i := range delta.children {
		walk(delta.children[i])
	}
	if vm.perfRecorder != nil {
		vm.perfRecorder.recordStaticAliasRefScanVisits(visits)
	}
}

// staticOccurrenceHintBudget bounds the walk below a reference that gained a
// second slot. Past it, dropping every hint of the field is cheaper.
const staticOccurrenceHintBudget = 256

func (vm *VM) forgetStaticOccurrenceHints(value Value, location staticFieldRef) uint64 {
	if len(vm.staticAliasChildHints) == 0 {
		return 0
	}
	seen := make(map[uint64]bool)
	var visits uint64
	var walk func(value Value)
	walk = func(value Value) {
		if visits > staticOccurrenceHintBudget || value.Ref != 0 && seen[value.Ref] {
			return
		}
		visits++
		if value.Ref != 0 {
			seen[value.Ref] = true
			vm.forgetStaticAliasChildHintForRef(value.Ref, location)
		}
		aliasChildren(value, walk)
	}
	walk(value)
	if visits > staticOccurrenceHintBudget {
		vm.forgetStaticAliasChildHintsInField(location)
	}
	return visits
}

// aliasChildren calls visit for every value that could carry a reference
// directly below an object or a collection.
func aliasChildren(value Value, visit func(Value)) {
	each := func(child Value) {
		if !staticRefWalkSkipsValue(&child) {
			visit(child)
		}
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			each(child)
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			each(child)
		}
		for _, child := range value.Coll.GetMapKeys() {
			each(child)
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			each(child)
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			each(child)
		}
	}
}

func (vm *VM) scanStaticAliasIndexDeltaChildren(delta *staticAliasIndexDelta) {
	if delta.childrenScanned {
		return
	}
	delta.childRefs = make(map[uint64]bool)
	seen := make(map[mapPutProofBacking]bool)
	var visits uint64
	for _, child := range delta.children {
		walkMapPutProofValues(child, seen, func(value Value) bool {
			visits++
			if mapPutUntrackedBacking(value) {
				delta.parentUntrackedBacking = true
			}
			if value.Ref != 0 {
				delta.childRefs[value.Ref] = true
			}
			if value.Ref == delta.root.Ref && value.Kind == delta.root.Kind {
				delta.backReferences = true
			}
			return false
		})
	}
	delta.childrenScanned = true
	if vm.perfRecorder != nil {
		vm.perfRecorder.recordStaticAliasRefScanVisits(visits)
	}
}

func staticAliasIndexDeltaMatchesMap(value Value, delta *staticAliasIndexDelta) bool {
	return delta != nil && delta.root.Ref != 0 && value.Kind == ValueMap && delta.root.Kind == ValueMap &&
		len(value.Fields) == 0 && value.Runtime == delta.root.Runtime &&
		value.Ref == delta.root.Ref && sameMapBacking(value.Coll.GetMap(), delta.root.Coll.GetMap()) && sameMapBacking(value.Coll.GetMapKeys(), delta.root.Coll.GetMapKeys())
}

// Only a direct Apex backing field has a writeback whose complete mutation is
// known here. Other stores keep their original accessor/coercion behavior.
func (vm *VM) storeMapPutReceiverWithStaticIndexDelta(receiverName string, receiver Value, key, item Value) (*staticAliasIndexDelta, error) {
	fallback := func() (*staticAliasIndexDelta, error) { return nil, vm.storeReceiver(receiverName, receiver) }
	parts := strings.Split(receiverName, ".")
	if len(parts) != 2 || parts[0] != "this" || parts[1] == "" || receiver.Kind != ValueMap || receiver.Ref == 0 || receiver.Runtime != "" || len(receiver.Fields) != 0 ||
		vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		return fallback()
	}
	root, ok := vm.Globals["this"]
	if !ok || root.Kind != ValueObject || root.Ref == 0 || vm.isSObjectLikeType(root.Type) {
		return fallback()
	}
	class, loaded := vm.lookupClass(root.Type)
	if !loaded || class.PlatformType {
		return fallback()
	}
	field, owner, known := vm.lookupReceiverField(root.Type, parts[1])
	if !known || field.Setter != nil || field.Getter != nil && !vm.isCurrentGetter(field.Getter) {
		return fallback()
	}
	if declared := vm.resolveTypeNameInClass(owner, field.Type); !strings.EqualFold(declared, receiver.Type) {
		return fallback()
	}
	name := field.Name
	if name == "" {
		name = parts[1]
	}
	stored, found := root.Fields[name]
	delta := &staticAliasIndexDelta{root: receiver, children: []Value{key, item}, parentRef: root.Ref, fieldName: name}
	if !found || !staticAliasIndexDeltaMatchesMap(stored, delta) {
		return fallback()
	}
	vm.prepareMapPutParentContainment(delta)
	if err := vm.assignPathWithStaticIndexDelta(root, []string{parts[1]}, receiver, delta); err != nil {
		return nil, err
	}
	// Coercion can fall back inside assignment. The operation's final map
	// propagation must also fall back if that store changed the backing value.
	storedRoot := vm.Globals["this"]
	if stored, exists := storedRoot.Fields[name]; !exists || !staticAliasIndexDeltaMatchesMap(stored, delta) {
		return nil, nil
	}
	return delta, nil
}

// A map already indexed at this location has no newly reachable ancestors.
// Fully visit each inserted subtree, including children of known references;
// their contents may have changed since their identity was first indexed.
func (vm *VM) rememberStaticIndexDeltaInField(delta *staticAliasIndexDelta, location staticFieldRef) bool {
	if delta == nil || delta.root.Kind != ValueMap && !delta.inserted || delta.root.Ref == 0 || vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		return false
	}
	location = vm.canonicalStaticFieldLocation(location)
	if staticIndex := vm.staticRefIndex(); !staticIndex.known(delta.root.Ref) || !staticIndex.locations(delta.root.Ref).contains(location) {
		return false
	}
	vm.ensureStaticValueRefsOwned()
	index := vm.staticRefIndex()
	vm.scanStaticAliasIndexDeltaChildren(delta)
	// Register the map identity without marking it visited. If an inserted
	// subtree links back to this map, that entire reachable graph must still
	// be scanned: known identities may have gained unindexed descendants.
	index.add(delta.root.Ref, location)
	if vm.perfRecorder != nil {
		vm.perfRecorder.recordStaticAliasRefScanVisits(1)
	}
	for ref := range delta.childRefs {
		index.add(ref, location)
	}
	vm.invalidateStaticHintsForDelta(location, delta, delta.childRefs)
	return true
}

func (vm *VM) propagateAliasSnapshotToCacheEntryWithIndexDelta(location staticFieldRef, previous aliasSnapshot, updated Value, delta *staticAliasIndexDelta) bool {
	if delta == nil {
		return vm.propagateAliasSnapshotToCacheEntry(location, previous, updated)
	}
	old, ok := vm.cacheAliasRoot(location)
	if !ok {
		return false
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	replaced, changed := replaceCacheAliasSnapshot(old, previous, updated, seen)
	aliasRefSetPool.Put(seenPtr)
	if !changed {
		vm.forgetStaticValueRefInField(previous.ref, location)
		return true
	}
	vm.storeCacheAliasRoot(location, replaced)
	if vm.rememberStaticIndexDeltaInField(delta, location) {
		return true
	}
	if old.Ref == previous.ref && old.Kind == previous.kind {
		vm.rememberAdditionalStaticValueRefsInField(old, replaced, location)
	} else {
		vm.rememberStaticAliasUpdateRefs(previous, updated, location)
	}
	return true
}
