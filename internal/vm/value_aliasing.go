package vm

import (
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

type sObjectFieldAliasLookupKey struct {
	Namespace string
	FieldName string
}

type mapKeyAliasKindCacheKey struct {
	MapType  string
	Kind     ValueKind
	TypeName string
}

type sObjectFieldAliasLookupCache struct {
	mu      sync.RWMutex
	entries map[sObjectFieldAliasLookupKey][]string
}

var mapKeyAliasKindCache sync.Map

// Keep backing entries small enough for inline map storage. Full Values cause
// an allocation for every visited identity even when the map itself is reused.
type aliasRuntimeBacking struct {
	kind               ValueKind
	fieldsOrMap        map[string]Value
	mapKeys            map[string]Value
	mapOrder           []string
	items              []Value
	setInsertionHashes []setInsertionHash
}

func aliasBackingOf(value Value) aliasRuntimeBacking {
	backing := aliasRuntimeBacking{kind: value.Kind}
	switch value.Kind {
	case ValueObject:
		backing.fieldsOrMap = value.Fields
	case ValueMap:
		backing.fieldsOrMap = value.Coll.GetMap()
		backing.mapKeys = value.Coll.GetMapKeys()
		backing.mapOrder = value.Coll.GetMapOrder()
	case ValueList:
		backing.items = value.Coll.GetList()
	case ValueSet:
		backing.items = value.Coll.GetSet()
		backing.setInsertionHashes = value.Coll.getHashes()
	}
	return backing
}

func (backing aliasRuntimeBacking) matches(value Value) bool {
	// The enclosing index already established the identity. This is the comparison
	// of sameMethodReturnAliasBatchBacking, including nil/empty distinctions and set history.
	if value.Ref == 0 || backing.kind != value.Kind {
		return false
	}
	switch value.Kind {
	case ValueObject:
		return sameMapBacking(backing.fieldsOrMap, value.Fields)
	case ValueMap:
		return sameMapBacking(backing.fieldsOrMap, value.Coll.GetMap()) &&
			sameMapBacking(backing.mapKeys, value.Coll.GetMapKeys()) &&
			sameSliceBacking(backing.mapOrder, value.Coll.GetMapOrder())
	case ValueList:
		return sameSliceBacking(backing.items, value.Coll.GetList())
	case ValueSet:
		if !sameSliceBacking(backing.items, value.Coll.GetSet()) {
			return false
		}
		for index := range backing.items {
			var hash setInsertionHash
			if index < len(backing.setInsertionHashes) {
				hash = backing.setInsertionHashes[index]
			}
			if hash != value.setInsertionHashAt(index) {
				return false
			}
		}
		return true
	default:
		return true
	}
}

var aliasRefBackingMapPool = sync.Pool{New: func() any { m := make(map[uint64]aliasRuntimeBacking, 16); return &m }}
var aliasReceiverBackingMapPool = sync.Pool{New: func() any { m := make(map[uint64]aliasRuntimeBacking, 16); return &m }}

// Object, List, Set, and Map verdicts use separate maps so each hot lookup
// hashes only the exact type string, without boxing a composite key.
var declaredAliasKindCaches [4]sync.Map

// The verdict is schema-dependent, but independent of record contents. Keep
// exact spellings as keys so hot walks need no normalization or type parsing.
type sObjectAliasTypeVerdict struct {
	record, collection               bool
	mapFree, setFree                 bool
	mapContentsFree, setContentsFree bool
}

func (vm *VM) sObjectAliasType(typeName string) sObjectAliasTypeVerdict {
	if vm == nil {
		return sObjectAliasTypeVerdict{}
	}
	if vm.sObjectAliasTypeOrg != vm.Org {
		vm.sObjectAliasTypes = nil
		vm.sObjectAliasTypeOrg = vm.Org
	}
	if verdict, ok := vm.sObjectAliasTypes[typeName]; ok {
		return verdict
	}
	name := strings.TrimSpace(typeName)
	if rest, ok := stripLeadingSystemNamespace(name); ok {
		name = rest
	}
	verdict := sObjectAliasTypeVerdict{}
	switch {
	case strings.EqualFold(name, "SObject") || vm.isSObjectType(name):
		verdict.record, verdict.mapFree, verdict.setFree = true, true, true
	case strings.HasSuffix(name, "[]"):
		element := vm.sObjectAliasType(strings.TrimSuffix(name, "[]"))
		verdict.collection = true
		verdict.mapFree, verdict.setFree = element.mapFree, element.setFree
		verdict.mapContentsFree, verdict.setContentsFree = element.mapFree, element.setFree
	default:
		base := collectionBase(name)
		if base == "List" || base == "Set" {
			if elementType, ok := collectionElementType(name); ok {
				element := vm.sObjectAliasType(elementType)
				verdict.collection = true
				verdict.mapContentsFree, verdict.setContentsFree = element.mapFree, element.setFree
				verdict.mapFree, verdict.setFree = element.mapFree, base != "Set" && element.setFree
			}
		} else if isMapType(name) {
			if keyType, valueType, ok := mapTypeArgs(name); ok {
				key, value := vm.sObjectAliasType(keyType), vm.sObjectAliasType(valueType)
				verdict.collection = true
				verdict.mapContentsFree = key.mapFree && value.mapFree
				verdict.setContentsFree = key.setFree && value.setFree
				verdict.setFree = verdict.setContentsFree
			}
		} else if name != "" && scalarTypeCannotContainCollectionAlias(name) {
			verdict.mapFree, verdict.setFree = true, true
		}
	}
	if vm.sObjectAliasTypes == nil {
		vm.sObjectAliasTypes = make(map[string]sObjectAliasTypeVerdict)
	}
	vm.sObjectAliasTypes[typeName] = verdict
	return verdict
}

func (vm *VM) sObjectCollectionContentsCannotContain(value Value, kind ValueKind) bool {
	sawType := false
	for _, name := range [...]string{value.Type, value.Static, value.Runtime} {
		if strings.TrimSpace(name) == "" {
			continue
		}
		sawType = true
		verdict := vm.sObjectAliasType(name)
		if !verdict.collection || kind == ValueMap && !verdict.mapContentsFree || kind == ValueSet && !verdict.setContentsFree {
			return false
		}
	}
	return sawType
}

// Scalar writes are the ordinary put/assignment path: no type lookup, map
// allocation, or field scan. Unknown Lists are conservative even when empty,
// since they may acquire a Map/Set through another alias after publication.
func (vm *VM) registerSObjectAliasField(record Value, name string, value Value) {
	switch value.Kind {
	case ValueMap, ValueSet, ValueObject, ValueList:
	default:
		return
	}
	if vm == nil || record.Kind != ValueObject || record.Ref == 0 || isInternalSObjectField(name) || !vm.sObjectAliasType(record.Type).record {
		return
	}
	exception := false
	switch value.Kind {
	case ValueMap, ValueSet:
		exception = true
	case ValueObject:
		verdict := vm.sObjectAliasType(value.Type)
		exception = !verdict.record && (!verdict.mapFree || !verdict.setFree) || vm.sObjectCollectionAliasRefs[value.Ref]
	case ValueList:
		exception = !vm.sObjectCollectionContentsCannotContain(value, ValueMap) || !vm.sObjectCollectionContentsCannotContain(value, ValueSet)
	}
	if exception {
		if vm.sObjectCollectionAliasRefs == nil {
			vm.sObjectCollectionAliasRefs = make(map[uint64]bool)
		}
		if !vm.sObjectCollectionAliasRefs[record.Ref] {
			vm.sObjectCollectionAliasRefs[record.Ref] = true
			// Previously cached misses may have relied on an empty registry.
			vm.advanceAliasContainmentMutation()
		}
	}
}

// Constructors and clones can allocate a whole graph without passing every
// field through a setter. Register new record identities, including descendants.
func (vm *VM) registerSObjectAliasRecord(value Value) {
	if vm == nil || !mutableCollectionKind(value.Kind) && value.Kind != ValueObject {
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	vm.registerSObjectAliasRecordSeen(value, seen)
}

func (vm *VM) registerSObjectAliasRecordSeen(value Value, seen map[uint64]bool) {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return
		}
		seen[value.Ref] = true
	}
	switch value.Kind {
	case ValueObject:
		for name, child := range value.Fields {
			if isInternalSObjectField(name) {
				continue
			}
			vm.registerSObjectAliasField(value, name, child)
			vm.registerSObjectAliasRecordSeen(child, seen)
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			vm.registerSObjectAliasRecordSeen(child, seen)
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			vm.registerSObjectAliasRecordSeen(child, seen)
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			vm.registerSObjectAliasRecordSeen(child, seen)
		}
		for _, child := range value.Coll.GetMapKeys() {
			vm.registerSObjectAliasRecordSeen(child, seen)
		}
	}
}

func (vm *VM) valueCannotContainAliasRef(value Value, ref uint64, kind ValueKind) bool {
	if value.Ref == ref && value.Kind == kind {
		return false
	}
	if vm != nil && (kind == ValueMap || kind == ValueSet) {
		if value.Kind == ValueObject && value.Ref != 0 && vm.sObjectAliasType(value.Type).record {
			if vm.sObjectCollectionAliasRefs[value.Ref] {
				return false
			}
			if len(vm.sObjectCollectionAliasRefs) == 0 {
				return true
			}
			// A related record can become exceptional after its parent was
			// published; deep clones can also have fresh unregistered refs.
			// In a VM with exceptions, only scalar-only records are leaf proofs.
			for name, child := range value.Fields {
				if isInternalSObjectField(name) {
					continue
				}
				switch child.Kind {
				case ValueObject, ValueList, ValueMap, ValueSet:
					return false
				}
			}
			return true
		}
		if mutableCollectionKind(value.Kind) && len(vm.sObjectCollectionAliasRefs) == 0 && vm.sObjectCollectionContentsCannotContain(value, kind) {
			return true
		}
	}
	return valueCannotContainAliasRef(value, ref, kind)
}

func newSObjectFieldAliasLookupCache() *sObjectFieldAliasLookupCache {
	return &sObjectFieldAliasLookupCache{entries: make(map[sObjectFieldAliasLookupKey][]string)}
}

func (c *sObjectFieldAliasLookupCache) load(key sObjectFieldAliasLookupKey) ([]string, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	aliases, ok := c.entries[key]
	return aliases, ok
}

func (c *sObjectFieldAliasLookupCache) store(key sObjectFieldAliasLookupKey, aliases []string) []string {
	if c == nil {
		return aliases
	}
	c.mu.Lock()
	c.entries[key] = aliases
	c.mu.Unlock()
	return aliases
}

func (vm *VM) populatedFieldsMapAliasLookup(receiver, key Value) (Value, bool) {
	if receiver.Kind != ValueMap || key.Kind != ValueString || !strings.HasPrefix(receiver.Runtime, "sobject-populated-fields:") {
		return Null, false
	}
	namespace := ""
	if vm != nil && vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	if namespace == "" {
		return Null, false
	}
	for rawKey, value := range receiver.Coll.GetMap() {
		candidate := valueFromMapKey(rawKey)
		if candidate.Kind == ValueString && schemaDescribeMapKeyMatches(namespace, candidate.Text, key.Text) {
			return value, true
		}
	}
	return Null, false
}
func populatedFieldsMapAllowsAliasContains(receiver Value) bool {
	if receiver.Kind != ValueMap || receiver.Fields == nil {
		return false
	}
	marker, ok := receiver.Fields[sobjectPopulatedFieldsAliasContainsField]
	return ok && marker.Kind == ValueBool && marker.Bool
}
func (vm *VM) sObjectFieldMapLookupAliases(fieldName string) []string {
	namespace := ""
	if vm != nil && vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	cacheKey := sObjectFieldAliasLookupKey{Namespace: namespace, FieldName: fieldName}
	if vm != nil {
		if vm.sObjectFieldAliasCache == nil {
			vm.sObjectFieldAliasCache = newSObjectFieldAliasLookupCache()
		}
		if aliases, ok := vm.sObjectFieldAliasCache.load(cacheKey); ok {
			return aliases
		}
	}
	seen := map[string]bool{}
	var aliases []string
	add := func(alias string) {
		alias = strings.TrimSpace(alias)
		if alias == "" || seen[alias] {
			return
		}
		seen[alias] = true
		aliases = append(aliases, alias)
		if lowered := strings.ToLower(alias); lowered != alias && !seen[lowered] {
			seen[lowered] = true
			aliases = append(aliases, lowered)
		}
	}
	add(fieldName)
	if dot := strings.LastIndex(fieldName, "."); dot >= 0 && dot+1 < len(fieldName) {
		add(fieldName[dot+1:])
	}
	if namespace != "" {
		for _, alias := range append([]string(nil), aliases...) {
			add(storage.NamespaceTokenName(namespace, alias))
			add(storage.StripNamespaceToken(namespace, alias))
		}
	}
	if vm != nil {
		return vm.sObjectFieldAliasCache.store(cacheKey, aliases)
	}
	return aliases
}
func (vm *VM) propagateCollectionMutation(previous, updated Value) {
	vm.updateMapKeySetBacking(updated)
	if !sameCollectionType(previous, updated) {
		return
	}
	if previous.Ref == updated.Ref && vm.publishCollection(&updated) {
		vm.noteSharedMutation(aliasSnapshot{ref: updated.Ref, kind: updated.Kind, typeName: updated.Type}, updated, nil, false)
		return
	}
	vm.collectionMutationSeq++
	vm.recordCollectionMutation(updated.Ref, updated)
	vm.propagateValueMutationToScope(vm.Globals, previous, updated)
	vm.propagateValueMutationToStatics(previous, updated)
}
func (vm *VM) propagateCollectionMutationFromSnapshot(previous aliasSnapshot, updated Value) {
	vm.propagateCollectionMutationFromSnapshotWithStaticIndexDelta(previous, updated, nil, nil)
}
func (vm *VM) propagateCollectionMutationFromSnapshotWithStaticIndexDelta(previous aliasSnapshot, updated Value, delta *staticAliasIndexDelta, insertion *scalarInsertionWriteback) {
	vm.updateMapKeySetBacking(updated)
	if !previous.valid() {
		return
	}
	switch updated.Kind {
	case ValueList, ValueSet, ValueMap:
	default:
		return
	}
	if previous.ref == updated.Ref && vm.publishCollection(&updated) {
		vm.noteSharedMutation(previous, updated, delta, insertion != nil)
		return
	}
	vm.collectionMutationSeq++
	seqBefore := vm.aliasContainmentMutationSeq
	vm.recordCollectionMutation(updated.Ref, updated)
	vm.noteListMutationEpoch(previous, updated, seqBefore)
	vm.finishMapPutParentContainment(delta)
	vm.propagateTopLevelCollectionAliases(vm.Globals, updated)
	localOnly := vm.localOnlyAlias(previous)
	if !localOnly {
		vm.rememberEscapedCollectionMutation(updated)
		var rows *listRowAliases
		if insertion != nil && insertion.indexedSet {
			if index := vm.staticRefIndex(); !index.known(updated.Ref) {
				rows = vm.publishScalarRow(updated, insertion.rows)
			}
		}
		if rows == nil {
			vm.propagateAliasSnapshotToScope(vm.Globals, previous, updated)
		}
		vm.propagateAliasSnapshotToStaticsAfterWriteback(previous, updated, delta, insertion)
		if rows != nil {
			if index := vm.staticRefIndex(); !index.known(updated.Ref) {
				vm.rowAliases = rows
			}
		}
		// Every holder has this content now. A collection known to be local was only
		// looked for among the variables, so it stays without an owner. So does one
		// whose elements were written while a cache holds it too.
		if c := updated.Coll.root(); c == nil || !c.cached {
			vm.ownCollection(&updated)
		}
	}
}

// noteSharedMutation follows a change every holder already sees. What is left
// is what the VM remembers about which values contain which.
func (vm *VM) noteSharedMutation(previous aliasSnapshot, updated Value, delta *staticAliasIndexDelta, scalar bool) {
	vm.finishMapPutParentContainment(delta)
	if scalar {
		vm.followFixedSearchResults(updated)
		return
	}
	seqBefore := vm.aliasContainmentMutationSeq
	vm.recordCollectionMutation(updated.Ref, updated)
	vm.noteListMutationEpoch(previous, updated, seqBefore)
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil || vm.localOnlyAlias(previous) {
		return
	}
	if index := vm.staticRefIndex(); index.known(updated.Ref) {
		vm.propagateAliasSnapshotToStaticsAfterWriteback(previous, updated, delta, nil)
	}
}
func (vm *VM) rememberLocalOnlyCollection(value Value) {
	if vm == nil || value.Ref == 0 || !mutableCollectionKind(value.Kind) {
		return
	}
	if vm.localOnlyCollectionRefs == nil {
		vm.localOnlyCollectionRefs = make(map[uint64]bool)
	}
	vm.localOnlyCollectionRefs[value.Ref] = true
}
func (vm *VM) rememberLocalOnlyObject(value Value) {
	if vm == nil || value.Ref == 0 || value.Kind != ValueObject {
		return
	}
	if vm.localOnlyObjectRefs == nil {
		vm.localOnlyObjectRefs = make(map[uint64]bool)
	}
	vm.localOnlyObjectRefs[value.Ref] = true
}
func (vm *VM) markCollectionRefsEscaped(values ...Value) {
	if vm == nil || (len(vm.localOnlyCollectionRefs) == 0 && len(vm.localOnlyObjectRefs) == 0) {
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	for _, value := range values {
		vm.markCollectionRefsEscapedSeen(value, seen)
	}
}

// scalarInsertionWriteback describes one collection mutation that stored only
// scalar leaves. The field already published the receiver's original contents.
// If assignment kept both backings, only the root itself needs marking.
type scalarInsertionWriteback struct {
	before, after   insertionBacking
	staticListField staticFieldRef
	indexedSet      bool
	rows            *listRowAliases
}

// Keep the backing headers alive through assignment without retaining the
// receiver variable itself on every call to the collection dispatcher.
type insertionBacking struct {
	aliasRuntimeBacking
	ref      uint64
	typeName string
}

func insertionBackingOf(value Value) insertionBacking {
	return insertionBacking{aliasRuntimeBacking: aliasBackingOf(value), ref: value.Ref, typeName: value.Type}
}

func (w *scalarInsertionWriteback) matches(stored, value Value) bool {
	return w != nil && sameStaticCollectionWriteback(stored, value) &&
		w.before.matchesInsertion(stored) && w.after.matchesInsertion(value)
}

func (backing insertionBacking) matchesInsertion(value Value) bool {
	if backing.kind != value.Kind || backing.ref != value.Ref || backing.typeName != value.Type {
		return false
	}
	switch value.Kind {
	case ValueList:
		return sameSliceBacking(backing.items, value.Coll.GetList())
	case ValueSet:
		return sameSliceBacking(backing.items, value.Coll.GetSet()) && sameSliceBacking(backing.setInsertionHashes, value.Coll.getHashes())
	case ValueMap:
		return sameMapBacking(backing.fieldsOrMap, value.Coll.GetMap()) && sameMapBacking(backing.mapKeys, value.Coll.GetMapKeys()) && sameSliceBacking(backing.mapOrder, value.Coll.GetMapOrder())
	default:
		return false
	}
}

// markCollectionRefsEscapedSince marks the values a field store makes
// reachable. A writeback of the collection already stored in the field (same
// identity and kind, for example after list.add) only adds the elements that
// differ from the stored ones: every element kept at its slot was marked when it
// was inserted, and walking the whole collection again on each writeback made a
// growing instance-field list O(N^2).
func (vm *VM) markCollectionRefsEscapedSince(previous, value Value) {
	if vm == nil || (len(vm.localOnlyCollectionRefs) == 0 && len(vm.localOnlyObjectRefs) == 0) {
		return
	}
	if !sameStaticCollectionWriteback(previous, value) {
		vm.markCollectionRefsEscaped(value)
		return
	}
	delete(vm.localOnlyCollectionRefs, value.Ref)
	if value.Kind == ValueList {
		// Non-container values without references and children retained at the same
		// slot cannot add to the traversal set. Acquire one only when needed.
		first := 0
		if n := len(previous.Coll.GetList()); n > 0 && n <= len(value.Coll.GetList()) && &previous.Coll.GetList()[0] == &value.Coll.GetList()[0] {
			// One backing array: an append kept every earlier slot, and List.add and
			// List.set mark each stored element when they store it. Only the tail is new.
			first = n
		}
		for ; first < len(value.Coll.GetList()); first++ {
			child := &value.Coll.GetList()[first]
			if child.Ref == 0 {
				if child.Kind != ValueObject && !mutableCollectionKind(child.Kind) {
					continue
				}
			} else if first < len(previous.Coll.GetList()) && previous.Coll.GetList()[first].Ref == child.Ref && previous.Coll.GetList()[first].Kind == child.Kind {
				continue
			}
			break
		}
		if first == len(value.Coll.GetList()) {
			return
		}
		seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
		seen := *seenPtr
		clear(seen)
		defer aliasRefSetPool.Put(seenPtr)
		seen[value.Ref] = true
		for i := first; i < len(value.Coll.GetList()); i++ {
			child := value.Coll.GetList()[i]
			if i < len(previous.Coll.GetList()) && sameEscapedCollectionElement(previous.Coll.GetList()[i], child) {
				continue
			}
			vm.markCollectionRefsEscapedSeen(child, seen)
		}
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	seen[value.Ref] = true
	switch value.Kind {
	case ValueSet:
		for i, child := range value.Coll.GetSet() {
			if i < len(previous.Coll.GetSet()) && sameEscapedCollectionElement(previous.Coll.GetSet()[i], child) {
				continue
			}
			vm.markCollectionRefsEscapedSeen(child, seen)
		}
	case ValueMap:
		for key, child := range value.Coll.GetMap() {
			if stored, ok := previous.Coll.GetMap()[key]; ok && sameEscapedCollectionElement(stored, child) {
				continue
			}
			vm.markCollectionRefsEscapedSeen(child, seen)
		}
		for key, child := range value.Coll.GetMapKeys() {
			if stored, ok := previous.Coll.GetMapKeys()[key]; ok && sameEscapedCollectionElement(stored, child) {
				continue
			}
			vm.markCollectionRefsEscapedSeen(child, seen)
		}
	default:
		vm.markCollectionRefsEscapedSeen(value, seen)
	}
}

// sameEscapedCollectionElement reports whether a stored element and the element
// now at the same slot share one identity, so the slot gained nothing new.
func sameEscapedCollectionElement(stored, child Value) bool {
	return child.Ref != 0 && stored.Ref == child.Ref && stored.Kind == child.Kind
}

func (vm *VM) markRootCollectionRefsEscaped(values ...Value) {
	if vm == nil || (vm.localOnlyCollectionRefs == nil && vm.localOnlyObjectRefs == nil) {
		return
	}
	for _, value := range values {
		if value.Ref != 0 && mutableCollectionKind(value.Kind) {
			delete(vm.localOnlyCollectionRefs, value.Ref)
		}
		if value.Ref != 0 && value.Kind == ValueObject {
			delete(vm.localOnlyObjectRefs, value.Ref)
		}
	}
}
func (vm *VM) markCollectionRefsEscapedSeen(value Value, seen map[uint64]bool) {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return
		}
		seen[value.Ref] = true
		if mutableCollectionKind(value.Kind) {
			delete(vm.localOnlyCollectionRefs, value.Ref)
		}
		if value.Kind == ValueObject {
			delete(vm.localOnlyObjectRefs, value.Ref)
		}
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			vm.markCollectionRefsEscapedSeen(child, seen)
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			vm.markCollectionRefsEscapedSeen(child, seen)
		}
		for _, child := range value.Coll.GetMapKeys() {
			vm.markCollectionRefsEscapedSeen(child, seen)
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			vm.markCollectionRefsEscapedSeen(child, seen)
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			vm.markCollectionRefsEscapedSeen(child, seen)
		}
	}
}
func (vm *VM) localOnlyAlias(snapshot aliasSnapshot) bool {
	if vm == nil || snapshot.ref == 0 {
		return false
	}
	if snapshot.kind == ValueObject {
		return vm.localOnlyObjectRefs != nil && vm.localOnlyObjectRefs[snapshot.ref]
	}
	return mutableCollectionKind(snapshot.kind) && vm.localOnlyCollectionRefs != nil && vm.localOnlyCollectionRefs[snapshot.ref]
}
func mutableCollectionKind(kind ValueKind) bool {
	switch kind {
	case ValueList, ValueSet, ValueMap:
		return true
	default:
		return false
	}
}
func (vm *VM) propagateCollectionMutationToScope(scope map[string]Value, previous, updated Value) {
	vm.propagateValueMutationToScope(scope, previous, updated)
}

type nestedCollectionRefreshTraversalObserver interface {
	nestedCollectionRefreshVisited(uint64)
}

type scopeAliasTraversalObserver interface {
	scopeAliasRootVisited()
	scopeAliasBatchFallback(string)
}

type methodReturnAliasMutation struct {
	previous                    aliasSnapshot
	original                    Value
	updated                     Value
	refreshNestedCollections    bool
	collectionMutationSeqBefore uint64
}

type methodReturnAliasMutationCollector struct {
	first    methodReturnAliasMutation
	hasFirst bool
	many     []methodReturnAliasMutation
}

func (collector *methodReturnAliasMutationCollector) append(mutation methodReturnAliasMutation, capacityHint int) {
	if !collector.hasFirst {
		collector.first = mutation
		collector.hasFirst = true
		return
	}
	if collector.many == nil {
		if capacityHint < 2 {
			capacityHint = 2
		}
		collector.many = make([]methodReturnAliasMutation, 0, capacityHint)
		collector.many = append(collector.many, collector.first)
	}
	collector.many = append(collector.many, mutation)
}

func (collector *methodReturnAliasMutationCollector) single() (methodReturnAliasMutation, bool) {
	return collector.first, collector.hasFirst && len(collector.many) == 0
}

func (collector *methodReturnAliasMutationCollector) batch() []methodReturnAliasMutation {
	return collector.many
}

type methodReturnAliasTargetKey struct {
	ref  uint64
	kind ValueKind
}

type methodReturnAliasBatchMemo struct {
	original    Value
	value       Value
	changedMask uint64
}

type methodReturnAliasBatchState struct {
	targets            map[methodReturnAliasTargetKey]int
	updates            []Value
	crossTargetChecked uint64
	crossTargetUnsafe  uint64
	visiting           map[methodReturnAliasTargetKey]bool
	memo               map[methodReturnAliasTargetKey]methodReturnAliasBatchMemo
}

func (vm *VM) propagateValueMutationToScope(scope map[string]Value, previous, updated Value) {
	vm.prepareFlatObjectAliasReplacement(snapshotAlias(previous), updated)
	if sameAliasValue(previous, updated) {
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	for name, value := range scope {
		clearRefSeen(seen)
		replaced, changed := replaceValueAlias(value, previous, updated, seen)
		if changed {
			scope[name] = replaced
		}
	}
}
func (vm *VM) propagateUpdatedValueAliases(scope map[string]Value, updated Value, mutationSeqBefore ...uint64) {
	if len(scope) == 0 {
		return
	}
	topLevelAliasesPtr := aliasRefSliceMapPool.Get().(*map[uint64][]string)
	topLevelAliases := *topLevelAliasesPtr
	clear(topLevelAliases)
	defer func() {
		// Drop large slices so the pool entry stays compact.
		for k, v := range topLevelAliases {
			if cap(v) > 16 {
				delete(topLevelAliases, k)
			}
		}
		aliasRefSliceMapPool.Put(topLevelAliasesPtr)
	}()
	for name, value := range scope {
		if value.Ref != 0 && value.Ref != updated.Ref {
			topLevelAliases[value.Ref] = append(topLevelAliases[value.Ref], name)
		}
	}
	if len(topLevelAliases) == 0 {
		return
	}
	refreshNestedCollections := vm.scopeHasNestedCollectionAliasNeedingRefresh(scope, updated, mutationSeqBefore...)
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	var walk func(Value, bool)
	walk = func(value Value, root bool) {
		if value.Ref != 0 {
			if seen[value.Ref] {
				return
			}
			seen[value.Ref] = true
			if !root {
				if refreshNestedCollections && mutableCollectionKind(value.Kind) {
					// A caller can retain this collection inside another receiver.
					// Refresh that alias before the receiver returns stale state.
					vm.propagateAliasSnapshotToScope(scope, snapshotAlias(value), value)
				}
				for _, name := range topLevelAliases[value.Ref] {
					scope[name] = value
				}
			}
		}
		switch value.Kind {
		case ValueObject:
			for _, child := range value.Fields {
				walk(child, false)
			}
		case ValueMap:
			for _, child := range value.Coll.GetMap() {
				walk(child, false)
			}
			for _, child := range value.Coll.GetMapKeys() {
				walk(child, false)
			}
		case ValueList:
			for _, child := range value.Coll.GetList() {
				walk(child, false)
			}
		case ValueSet:
			for _, child := range value.Coll.GetSet() {
				walk(child, false)
			}
		}
	}
	walk(updated, true)
}
func valueHasNestedAlias(value Value) bool {
	if value.Ref == 0 {
		seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
		seen := *seenPtr
		clear(seen)
		defer aliasRefSetPool.Put(seenPtr)
		return valueHasRef(value, seen)
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	return valueHasNestedAliasRef(value, value.Ref, seen)
}
func cloneValuePreserveRefs(value Value) Value {
	return cloneValuePreserveRefsSeen(value, make(map[uint64]bool))
}

func (vm *VM) cloneValuePreserveRefs(value Value) Value {
	if vm == nil {
		return cloneValuePreserveRefs(value)
	}
	return cloneValuePreserveRefsSeenWithObserver(value, make(map[uint64]bool), func(ref uint64) {
		vm.markSplitBackingRef(ref)
	})
}

func cloneValueDetachedPreserveRefs(value Value) Value {
	return cloneValueDetachedPreserveRefsSeen(value, make(map[uint64]Value))
}

func cloneValueDetachedPreserveRefsSeen(value Value, memo map[uint64]Value) Value {
	keySet := value.Kind == ValueSet && value.mapKeySetSource != nil
	if keySet {
		value = value.currentMapKeySet()
	}
	out := value
	out.detachOptionalCheck()
	out.setPrimitive(clonePrimitiveSetState(value.Coll.getPrimitive()))
	if keySet {
		// The copy holds the keys of now. It must not follow the map of the
		// original.
		out.mapKeySetSource = nil
		out.setKeyHashes(nil)
	}
	if value.Ref != 0 && cloneDetachedRefKind(value.Kind) {
		if existing, ok := memo[value.Ref]; ok {
			if mutableCollectionKind(value.Kind) {
				// Each holder keeps the type under which it sees the one
				// collection, whichever holder was copied first.
				existing.Type, existing.Static, existing.Runtime = value.Type, value.Static, value.Runtime
			}
			return existing
		}
		out.Ref = newValueRef()
		if value.Fields != nil {
			out.Fields = make(map[string]Value, len(value.Fields))
		}
		out.Coll = out.emptied(value.Coll)
		if value.Coll.GetSet() == nil {
			out.setHashes(nil)
		}
		memo[value.Ref] = out
	} else {
		if value.Fields != nil {
			out.Fields = make(map[string]Value, len(value.Fields))
		}
		out.Coll = out.emptied(value.Coll)
	}
	if value.Fields != nil {
		for key, child := range value.Fields {
			out.Fields[key] = cloneValueDetachedPreserveRefsSeen(child, memo)
		}
	}
	// Identity-key encodings must follow the renewed key Ref. Keep all other
	// encodings (including custom hash buckets/collisions and mutated SObject
	// keys) as insertion history; recomputing hashes would change membership.
	rekeyed := make(map[string]string, len(value.Coll.GetMapKeys()))
	for encoded, key := range value.Coll.GetMapKeys() {
		clonedKey := cloneValueDetachedPreserveRefsSeen(key, memo)
		clonedEncoding := encoded
		if key.Kind == ValueObject && key.Ref != 0 {
			identity := string(ValueObject) + ":" + key.Type + ":ref:"
			if encoded == identity+strconv.FormatUint(key.Ref, 10) {
				clonedEncoding = identity + strconv.FormatUint(clonedKey.Ref, 10)
			}
		}
		rekeyed[encoded] = clonedEncoding
		out.Coll.GetMapKeys()[clonedEncoding] = clonedKey
	}
	for encoded, child := range value.Coll.GetMap() {
		clonedEncoding := encoded
		if replacement, ok := rekeyed[encoded]; ok {
			clonedEncoding = replacement
		}
		out.Coll.GetMap()[clonedEncoding] = cloneValueDetachedPreserveRefsSeen(child, memo)
	}
	// Mutate the allocated slice so memoized cycles see the same order.
	for i, encoded := range value.Coll.GetMapOrder() {
		if replacement, ok := rekeyed[encoded]; ok {
			out.Coll.GetMapOrder()[i] = replacement
		}
	}
	if value.Coll.GetList() != nil {
		for i, child := range value.Coll.GetList() {
			out.Coll.GetList()[i] = cloneValueDetachedPreserveRefsSeen(child, memo)
		}
	}
	// Preserve the insertion-time hashes of the members. As for map keys, only
	// an identity follows the renewed Ref: the copy must find its own members.
	if value.Coll.GetSet() != nil {
		hashes := out.Coll.getHashes()
		for i, child := range value.Coll.GetSet() {
			member := cloneValueDetachedPreserveRefsSeen(child, memo)
			out.Coll.GetSet()[i] = member
			if i < len(hashes) && hashes[i].tracked && child.Kind == ValueObject && child.Ref != 0 && hashes[i].key == graphIdentityMapKey(child) {
				hashes[i].key = graphIdentityMapKey(member)
			}
		}
	}
	bindPrimitiveSetCloneState(value, &out)
	return out
}

func cloneDetachedRefKind(kind ValueKind) bool {
	switch kind {
	case ValueObject, ValueList, ValueSet, ValueMap:
		return true
	default:
		return false
	}
}

func snapshotAlias(value Value) aliasSnapshot {
	return aliasSnapshot{ref: value.Ref, kind: value.Kind, typeName: value.Type}
}

// valueSameHeaderAndBacking checks every Value field so scope propagation can
// only be skipped when the store leaves the record header and backing intact.
func valueSameHeaderAndBacking(before, after Value) bool {
	return before.numericOrigin == after.numericOrigin &&
		before.datetimeWeekTerm == after.datetimeWeekTerm &&
		before.soqlEmptyCurrencyDisplay == after.soqlEmptyCurrencyDisplay &&
		before.soqlProjection == after.soqlProjection &&
		before.jsonGeneratorBuffer == after.jsonGeneratorBuffer &&
		before.platformHTTPDTO == after.platformHTTPDTO &&
		before.projectClass == after.projectClass &&
		before.cmsTopicFixtureObject == after.cmsTopicFixtureObject &&
		before.classInstance == after.classInstance &&
		before.nativePaginationCursor == after.nativePaginationCursor &&
		before.jsonDecodedPropertyBacking == after.jsonDecodedPropertyBacking &&
		before.lexicalClassLiteral == after.lexicalClassLiteral &&
		before.dependencyClassLiteral == after.dependencyClassLiteral &&
		before.jsonCompoundAddressClassLiteral == after.jsonCompoundAddressClassLiteral &&
		before.exceptionAnonymousCallerLine == after.exceptionAnonymousCallerLine &&
		before.inventoryDisplayName == after.inventoryDisplayName &&
		before.exceptionFlags == after.exceptionFlags &&
		before.idOriginalDisplay == after.idOriginalDisplay &&
		before.reportEmptyDimension == after.reportEmptyDimension &&
		before.describeKeySetText == after.describeKeySetText &&
		before.describeKeySetReadOnly == after.describeKeySetReadOnly &&
		before.Kind == after.Kind &&
		before.Int == after.Int &&
		before.Decimal == after.Decimal &&
		before.Bool == after.Bool &&
		before.Text == after.Text &&
		before.Type == after.Type &&
		before.Static == after.Static &&
		before.Runtime == after.Runtime &&
		before.Ref == after.Ref &&
		before.ExplicitScale == after.ExplicitScale &&
		before.nativeListMembership == after.nativeListMembership &&
		before.listOrigin == after.listOrigin &&
		before.schemaIDConstructor == after.schemaIDConstructor &&
		before.schemaBlankConstructor == after.schemaBlankConstructor &&
		before.schemaLoadedConstructor == after.schemaLoadedConstructor &&
		before.sobjectClonedFromIdentifiedRecord == after.sobjectClonedFromIdentifiedRecord &&
		before.pluginBatchableDetached == after.pluginBatchableDetached &&
		before.sobjectListNullMapKey == after.sobjectListNullMapKey &&
		before.mapBackingShared == after.mapBackingShared &&
		before.mapEntriesShared == after.mapEntriesShared &&
		before.fieldsShared == after.fieldsShared &&
		before.globalDescribeEntriesCanonical == after.globalDescribeEntriesCanonical &&
		before.mapKeySetSource == after.mapKeySetSource &&
		before.nativeListElement == after.nativeListElement &&
		before.sobjectFieldMapPolicy == after.sobjectFieldMapPolicy &&
		sameMapIdentity(before.Fields, after.Fields) &&
		before.optionalChecked == after.optionalChecked &&
		sameContentHeaders(before.Coll.root(), after.Coll.root())
}

// sameContentHeaders compares every part of two collections by its header and backing.
func sameContentHeaders(before, after *Coll) bool {
	return before == after || before.getPrimitive() == after.getPrimitive() &&
		sameSliceHeaderBacking(before.getHashes(), after.getHashes()) &&
		before.getKeyHashes() == after.getKeyHashes() &&
		sameSliceHeaderBacking(before.GetList(), after.GetList()) &&
		sameSliceHeaderBacking(before.GetSet(), after.GetSet()) &&
		sameMapIdentity(before.GetMap(), after.GetMap()) &&
		sameMapIdentity(before.GetMapKeys(), after.GetMapKeys()) &&
		sameSliceHeaderBacking(before.GetMapOrder(), after.GetMapOrder()) &&
		// The same map finds other entries with the mark than without it, so a
		// holder that lacks it is not up to date.
		before.hasDigests() == after.hasDigests()
}

func sameMapIdentity[K comparable, V any](left, right map[K]V) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return mapIdentityPointer(left) == mapIdentityPointer(right)
}

func mapIdentityPointer[K comparable, V any](value map[K]V) uintptr {
	if value == nil {
		return 0
	}
	return reflect.ValueOf(value).Pointer()
}

func (vm *VM) shouldElideRecordScopeWalk(before, after Value) bool {
	if vm == nil || before.Kind != ValueObject || before.Ref == 0 || before.Fields == nil || !valueSameHeaderAndBacking(before, after) {
		return false
	}
	if vm.splitBacking(before.Ref) {
		vm.perfRecorder.recordScopeAliasElisionFallback()
		return false
	}
	if aliasShadowEnabled && !vm.shadowCheckOccurrences(after) {
		vm.perfRecorder.recordScopeAliasElisionFallback()
		return false
	}
	return true
}

func sameSliceHeaderBacking[T any](left, right []T) bool {
	if len(left) != len(right) || cap(left) != cap(right) || (left == nil) != (right == nil) {
		return false
	}
	if left == nil || cap(left) == 0 {
		return true
	}
	return unsafe.SliceData(left) == unsafe.SliceData(right)
}

func cloneValuePreserveRefsSeen(value Value, seen map[uint64]bool) Value {
	return cloneValuePreserveRefsSeenWithObserver(value, seen, nil)
}

func cloneValuePreserveRefsSeenWithObserver(value Value, seen map[uint64]bool, observeRef func(uint64)) Value {
	out := value
	out.detachOptionalCheck()
	out.setPrimitive(clonePrimitiveSetState(value.Coll.getPrimitive()))
	if value.Ref != 0 {
		if seen[value.Ref] {
			return out
		}
		seen[value.Ref] = true
		defer delete(seen, value.Ref)
		if observeRef != nil && (value.Kind == ValueObject || mutableCollectionKind(value.Kind)) {
			observeRef(value.Ref)
		}
	}
	if value.Fields != nil {
		out.Fields = make(map[string]Value, len(value.Fields))
		for key, child := range value.Fields {
			out.Fields[key] = cloneValuePreserveRefsSeenWithObserver(child, seen, observeRef)
		}
	}
	out.Coll = out.emptied(value.Coll)
	if value.Coll.GetMap() != nil {
		for key, child := range value.Coll.GetMap() {
			out.Coll.GetMap()[key] = cloneValuePreserveRefsSeenWithObserver(child, seen, observeRef)
		}
	}
	if value.Coll.GetMapKeys() != nil {
		for key, child := range value.Coll.GetMapKeys() {
			out.Coll.GetMapKeys()[key] = cloneValuePreserveRefsSeenWithObserver(child, seen, observeRef)
		}
	}
	if value.Coll.GetList() != nil {
		for i, child := range value.Coll.GetList() {
			out.Coll.GetList()[i] = cloneValuePreserveRefsSeenWithObserver(child, seen, observeRef)
		}
	}
	if value.Coll.GetSet() != nil {
		for i, child := range value.Coll.GetSet() {
			out.Coll.GetSet()[i] = cloneValuePreserveRefsSeenWithObserver(child, seen, observeRef)
		}
	}
	bindPrimitiveSetCloneState(value, &out)
	return out
}

func (vm *VM) markSplitBackingRef(ref uint64) {
	if vm == nil || ref == 0 || vm.splitBackingAll {
		return
	}
	if vm.splitBackingRefs == nil {
		vm.splitBackingRefs = make(map[uint64]struct{}, 64)
	} else if len(vm.splitBackingRefs) >= collectionMutationRefSeqMaxEntries {
		clear(vm.splitBackingRefs)
		vm.splitBackingAll = true
		return
	}
	vm.splitBackingRefs[ref] = struct{}{}
}

func (vm *VM) splitBacking(ref uint64) bool {
	if vm == nil {
		return false
	}
	if vm.splitBackingAll {
		return true
	}
	_, ok := vm.splitBackingRefs[ref]
	return ok
}
func (vm *VM) propagateCollectionMutationToStatics(previous, updated Value) {
	vm.propagateValueMutationToStatics(previous, updated)
}
func (vm *VM) propagateValueMutationToStatics(previous, updated Value) {
	vm.prepareFlatObjectAliasReplacement(snapshotAlias(previous), updated)
	if previous.Ref == 0 {
		return
	}
	vm.forgetStaticMapPutPathsForRef(previous.Ref)
	if sameAliasValue(previous, updated) {
		return
	}
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		vm.buildStaticValueRefs()
	}
	index := vm.staticRefIndex()
	if !index.known(previous.Ref) {
		return
	}
	locations := index.locations(previous.Ref)
	if locations.empty() {
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	locations.forEach(func(location staticFieldRef) {
		vm.forgetStaticMapPutPathsInField(location)
		if len(vm.platformCache) != 0 && vm.propagateAliasSnapshotToCacheEntry(location, snapshotAlias(previous), updated) {
			return
		}
		class, ok := vm.ensureMutableClass(location.ClassName)
		if !ok || class.StaticFields == nil {
			return
		}
		field, ok := class.StaticFields[location.FieldName]
		if !ok {
			return
		}
		was := field.Value
		previousAlias := snapshotAlias(previous)
		if handled, changed := vm.tryIndexedStaticObjectAliasRoot(field.Value, previousAlias, updated); handled {
			if !changed {
				vm.forgetStaticValueRefInField(previous.Ref, location)
				return
			}
			class.StaticFields[location.FieldName] = field
			vm.storeStaticAliasField(location, class, was)
			vm.rememberStaticAliasUpdateRefs(previousAlias, updated, location)
			return
		}
		if replaced, hint, ok := vm.replaceStaticAliasUsingDirectChildIndex(field.Value, location, previousAlias, updated); ok {
			field.Value = replaced
			class.StaticFields[location.FieldName] = field
			vm.storeStaticAliasField(location, class, was)
			vm.rememberStaticAliasUpdateRefs(previousAlias, updated, location)
			vm.rememberStaticAliasDirectChildHint(previousAlias, updated, location, hint)
			return
		}
		if replaced, hint, ok := vm.replaceStaticAliasUsingChildHint(field.Value, location, previousAlias, updated); ok {
			field.Value = replaced
			class.StaticFields[location.FieldName] = field
			vm.storeStaticAliasField(location, class, was)
			vm.rememberStaticAliasUpdateRefs(previousAlias, updated, location)
			vm.rememberStaticAliasChildHint(previousAlias, updated, location, hint)
			return
		}
		clearRefSeen(seen)
		replaced, changed, hint, hintOK := replaceAliasSnapshotWithStaticChildHint(field.Value, previousAlias, updated, seen)
		if !changed {
			vm.forgetStaticValueRefInField(previous.Ref, location)
			return
		}
		wasTopLevelAlias := field.Value.Ref != 0 && field.Value.Ref == previousAlias.ref && field.Value.Kind == previousAlias.kind
		previousFieldValue := field.Value
		field.Value = replaced
		class.StaticFields[location.FieldName] = field
		vm.storeStaticAliasField(location, class, was)
		if wasTopLevelAlias {
			vm.rememberAdditionalStaticValueRefsInField(previousFieldValue, updated, location)
		} else {
			vm.rememberStaticAliasUpdateRefs(previousAlias, updated, location)
		}
		if hintOK {
			vm.rememberStaticAliasChildHint(previousAlias, updated, location, hint)
			vm.rememberStaticAliasDirectChildHint(previousAlias, updated, location, hint)
		}
	})
}
func (vm *VM) propagateAliasSnapshotToScope(scope map[string]Value, previous aliasSnapshot, updated Value) {
	vm.propagateAliasSnapshotToScopeWithMapPutParent(scope, previous, updated, nil)
}
func (vm *VM) propagateAliasSnapshotToScopeWithMapPutParent(scope map[string]Value, previous aliasSnapshot, updated Value, delta *staticAliasIndexDelta) {
	vm.propagateScopeAlias(scope, previous, updated, delta, nil)
}

func (vm *VM) propagateScopeAlias(scope map[string]Value, previous aliasSnapshot, updated Value, delta *staticAliasIndexDelta, direct *dmlListAliases) {
	recorder := vm.perfRecorder
	// Callee-frame assignments are inputs to the method-return traversal, not
	// additional caller-root visits. Keep the scope-alias counters aligned with
	// the caller scope that is actually propagated on return.
	perfOn := recorder != nil && !(len(vm.scopeStack) > 0 && sameMapBacking(scope, vm.Globals))
	var probe scopeAliasProbe
	var probePtr *scopeAliasProbe
	var perfStarted time.Time
	if perfOn {
		probePtr = &probe
		perfStarted = time.Now()
	}
	if !previous.valid() {
		if perfOn {
			recorder.recordScopeAliasProbe(probe, time.Since(perfStarted))
		}
		return
	}
	if vm.localOnlyAlias(previous) {
		if perfOn {
			probe.roots = uint64(len(scope))
			started := time.Now()
			probe.replacedRoots = propagateTopLevelAliasSnapshotToScopeCount(scope, previous, updated)
			probe.replacementDuration = time.Since(started)
		} else {
			propagateTopLevelAliasSnapshotToScope(scope, previous, updated)
		}
		if perfOn {
			recorder.recordScopeAliasProbe(probe, time.Since(perfStarted))
		}
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	for name, value := range scope {
		if perfOn {
			probe.roots++
		}
		var containmentStarted time.Time
		if perfOn {
			containmentStarted = time.Now()
		}
		if vm.valueCannotContainAliasRef(value, previous.ref, previous.kind) {
			if perfOn {
				probe.containmentDuration += time.Since(containmentStarted)
			}
			continue
		}
		if value.Kind == ValueList || value.Kind == ValueSet {
			handled, changed := false, false
			if value.Kind == ValueList {
				if direct != nil {
					handled, changed = direct.replace(value, previous, updated)
				} else if loop := vm.heapCheck.recordLoop; loop != nil && previous.kind == ValueObject && sameScope(scope, vm.Globals) &&
					heapRootSigOf(value) == heapRootSigOf(loop.list) && previous.ref == loop.list.Coll.GetList()[loop.index].Ref && vm.heapCheck.rowWrite {
					// The disjoint-tree check found exactly one slot for this row.
					slot := &value.Coll.GetList()[loop.index]
					if slot.Static == "" || slot.Static == updated.Static {
						*slot = updated
						handled, changed = true, true
					}
				}
				if handled {
					// These slots may also back a cached flat-list index.
					// Publishing a boxed Id, for example, ends its flat proof.
					vm.prepareFlatObjectAliasReplacement(previous, updated)
					if probePtr != nil {
						probePtr.shortcutVisits++
					}
				} else {
					handled, changed = vm.tryIndexedFlatObjectAliasRoot(value, previous, updated, probePtr)
				}
			}
			if !handled {
				vm.prepareFlatObjectAliasReplacement(previous, updated)
				handled, changed = tryFlatObjectAliasRoot(value, previous, updated, probePtr)
			}
			if handled {
				if perfOn {
					// The flat path combines verification and replacement.
					probe.containmentDuration += time.Since(containmentStarted)
					if changed {
						probe.replacedRoots++
					}
				}
				continue
			}
		}
		clearRefSeen(seen)
		contains, certified := vm.mapPutParentContainsAliasRef(value, previous, delta, probePtr)
		if !certified && perfOn {
			contains = vm.valueContainsAliasRefCachedWithProbe(value, previous, seen, probePtr)
		} else if !certified {
			contains = vm.valueContainsAliasRefCached(value, previous, seen)
		}
		if perfOn {
			probe.containmentDuration += time.Since(containmentStarted)
		}
		if !contains {
			continue
		}
		clearRefSeen(seen)
		var replacementStarted time.Time
		if perfOn {
			replacementStarted = time.Now()
		}
		vm.prepareFlatObjectAliasReplacement(previous, updated)
		replaced, changed := replaceValueAliasRefWithMissCache(vm, value, previous, updated, seen, !certified)
		if perfOn {
			probe.replacementDuration += time.Since(replacementStarted)
		}
		if changed {
			scope[name] = replaced
			if perfOn {
				probe.replacedRoots++
			}
		}
	}
	if perfOn {
		recorder.recordScopeAliasProbe(probe, time.Since(perfStarted))
	}
}
func (vm *VM) propagateAliasSnapshotToStatics(previous aliasSnapshot, updated Value) {
	vm.propagateAliasSnapshotToStaticsWithIndexDelta(previous, updated, nil)
}

func (vm *VM) tryIndexedStaticObjectAliasRoot(value Value, previous aliasSnapshot, updated Value) (handled bool, changed bool) {
	if vm.perfRecorder == nil {
		return vm.tryIndexedFlatObjectAliasRoot(value, previous, updated, nil)
	}
	var probe scopeAliasProbe
	handled, changed = vm.tryIndexedFlatObjectAliasRoot(value, previous, updated, &probe)
	vm.perfRecorder.staticAlias.replacementVisits.Add(probe.shortcutVisits)
	return handled, changed
}

func (vm *VM) propagateAliasSnapshotToStaticsWithIndexDelta(previous aliasSnapshot, updated Value, delta *staticAliasIndexDelta) {
	vm.propagateAliasSnapshotToStaticsAfterWriteback(previous, updated, delta, nil)
}

func (vm *VM) propagateAliasSnapshotToStaticsAfterWriteback(previous aliasSnapshot, updated Value, delta *staticAliasIndexDelta, insertion *scalarInsertionWriteback) {
	vm.prepareFlatObjectAliasReplacement(previous, updated)
	if !previous.valid() {
		return
	}
	if vm.localOnlyAlias(previous) {
		return
	}
	recorder := vm.perfRecorder
	perfOn := recorder != nil
	var started time.Time
	var locationVisits uint64
	var changedAny bool
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		vm.buildStaticValueRefs()
	}
	if index := vm.staticRefIndex(); !index.known(previous.ref) {
		if perfOn {
			recorder.recordStaticAliasPerf(0, true, 0, false)
		}
		return
	}
	if perfOn {
		started = time.Now()
		defer func() {
			recorder.recordStaticAliasPerf(time.Since(started), false, locationVisits, changedAny)
		}()
	}
	staticIndex := vm.staticRefIndex()
	locations := staticIndex.locations(previous.ref)
	if locations.empty() {
		return
	}
	var seenPtr *map[uint64]bool
	var seen map[uint64]bool
	defer func() {
		if seenPtr != nil {
			aliasRefSetPool.Put(seenPtr)
		}
	}()
	locations.forEach(func(location staticFieldRef) {
		if delta == nil || delta.inserted {
			vm.forgetStaticMapPutPathsInField(location)
		}
		if len(vm.platformCache) != 0 && vm.propagateAliasSnapshotToCacheEntryWithIndexDelta(location, previous, updated, delta) {
			return
		}
		class, ok := vm.ensureMutableClass(location.ClassName)
		if !ok || class.StaticFields == nil {
			return
		}
		field, ok := class.StaticFields[location.FieldName]
		if !ok {
			return
		}
		was := field.Value
		var fieldPerfName string
		var fieldPerfKind string
		var fieldPerfChildren int
		var fieldPerfStarted time.Time
		if perfOn {
			locationVisits++
			fieldPerfName = location.ClassName + "." + location.FieldName
			fieldPerfKind, fieldPerfChildren = staticAliasPerfValueShape(field.Value)
			fieldPerfStarted = time.Now()
		}
		recordFieldPerf := func(changed bool) {
			if perfOn {
				recorder.recordStaticAliasFieldPerf(fieldPerfName, fieldPerfKind, fieldPerfChildren, time.Since(fieldPerfStarted), changed)
			}
		}
		if field.Value.Ref != 0 && field.Value.Ref == previous.ref && field.Value.Kind == previous.kind {
			previousFieldValue := field.Value
			field.Value = aliasReplacementKeepingSlotView(field.Value, updated)
			class.StaticFields[location.FieldName] = field
			vm.storeStaticAliasField(location, class, was)
			// This exact static field already indexed the original list. A scalar
			// append or replacement introduces no references. Other aliases can
			// have different backing and must still discover the updated contents.
			indexUnchanged := insertion != nil && insertion.staticListField == location &&
				sameAliasRuntimeBacking(previousFieldValue, updated)
			if indexUnchanged {
				if perfOn {
					recorder.recordStaticAliasRefScanVisits(1)
				}
			} else if delta != nil && delta.inserted && sameStaticCollectionWriteback(previousFieldValue, updated) {
				vm.indexInsertedStaticRefs(delta, location)
			} else if !vm.rememberStaticIndexDeltaInField(delta, location) {
				vm.rememberAdditionalStaticValueRefsInField(previousFieldValue, updated, location)
			}
			recordFieldPerf(true)
			changedAny = true
			return
		}
		if handled, changed := vm.tryIndexedStaticObjectAliasRoot(field.Value, previous, updated); handled {
			if !changed {
				vm.forgetStaticValueRefInField(previous.ref, location)
				recordFieldPerf(false)
				return
			}
			class.StaticFields[location.FieldName] = field
			vm.storeStaticAliasField(location, class, was)
			if !vm.rememberStaticIndexDeltaInField(delta, location) {
				vm.rememberStaticAliasUpdateRefs(previous, updated, location)
			}
			recordFieldPerf(true)
			changedAny = true
			return
		}
		if replaced, ok := vm.replaceStaticAliasUsingMapPutPath(field.Value, location, previous, updated, delta); ok {
			field.Value = replaced
			class.StaticFields[location.FieldName] = field
			vm.storeStaticAliasField(location, class, was)
			if !vm.rememberStaticIndexDeltaInField(delta, location) {
				vm.rememberStaticAliasUpdateRefs(previous, updated, location)
			}
			recordFieldPerf(true)
			changedAny = true
			return
		}
		if replaced, hint, ok := vm.replaceStaticAliasUsingDirectChildIndex(field.Value, location, previous, updated); ok {
			field.Value = replaced
			class.StaticFields[location.FieldName] = field
			vm.storeStaticAliasField(location, class, was)
			if !vm.rememberStaticIndexDeltaInField(delta, location) {
				vm.rememberStaticAliasUpdateRefsAtSlot(previous, updated, location, hint, true)
			}
			vm.rememberStaticAliasDirectChildHint(previous, updated, location, hint)
			recordFieldPerf(true)
			changedAny = true
			return
		}
		if replaced, hint, ok := vm.replaceStaticAliasUsingChildHint(field.Value, location, previous, updated); ok {
			field.Value = replaced
			class.StaticFields[location.FieldName] = field
			vm.storeStaticAliasField(location, class, was)
			if !vm.rememberStaticIndexDeltaInField(delta, location) {
				vm.rememberStaticAliasUpdateRefsAtSlot(previous, updated, location, hint, true)
			}
			vm.rememberStaticAliasChildHint(previous, updated, location, hint)
			recordFieldPerf(true)
			changedAny = true
			return
		}
		if seenPtr == nil {
			seenPtr = aliasRefSetPool.Get().(*map[uint64]bool)
			seen = *seenPtr
		}
		clearRefSeen(seen)
		replaced, changed, hint, hintOK := replaceAliasSnapshotWithStaticChildHint(field.Value, previous, updated, seen)
		if !changed {
			vm.forgetStaticValueRefInField(previous.ref, location)
			recordFieldPerf(false)
			return
		}
		field.Value = replaced
		class.StaticFields[location.FieldName] = field
		vm.storeStaticAliasField(location, class, was)
		if !vm.rememberStaticIndexDeltaInField(delta, location) {
			vm.rememberStaticAliasUpdateRefsAtSlot(previous, updated, location, hint, hintOK)
		}
		if hintOK {
			vm.rememberStaticAliasChildHint(previous, updated, location, hint)
			vm.rememberStaticAliasDirectChildHint(previous, updated, location, hint)
		}
		recordFieldPerf(true)
		changedAny = true
	})
}
func (vm *VM) propagateAliasSnapshotMutationToScope(scope map[string]Value, previous aliasSnapshot, original, updated Value, refreshNestedCollections bool, mutationSeqBefore ...uint64) bool {
	if !scopeHasAnyRef(scope) {
		return false
	}
	if sameAliasListCollectionViewOnly(original, updated) {
		return false
	}
	if sameAliasRuntimeBacking(original, updated) {
		if refreshNestedCollections && vm.scopeHasNestedCollectionAliasNeedingRefresh(scope, updated, mutationSeqBefore...) {
			vm.propagateUpdatedValueAliases(scope, updated, mutationSeqBefore...)
		}
		if propagateStaleTopLevelAliasSnapshotToScope(scope, previous, updated) {
			return true
		}
		return false
	}
	if sameAliasRuntimeData(original, updated) || sameAliasRuntimeDataWithCallerCollectionView(original, updated) {
		if valueHasNestedAliasRef(original, previous.ref, make(map[uint64]bool)) {
			vm.propagateUpdatedValueAliases(scope, updated, mutationSeqBefore...)
		}
		return false
	}
	if refreshNestedCollections && sameBackingAliasRefreshKind(updated.Kind) && vm.propagateTopLevelCollectionAliases(scope, updated) {
		// A caller can retain this collection both directly and inside a map
		// or another container. Updating the direct alias does not refresh nested aliases.
		vm.propagateAliasSnapshotToScope(scope, previous, updated)
		return true
	}
	if refreshNestedCollections && sameBackingAliasRefreshKind(updated.Kind) && vm.propagateCollectionValueAliasToScope(scope, original, updated) {
		return true
	}
	if propagateTopLevelAliasSnapshotToScope(scope, previous, updated) {
		return true
	}
	vm.propagateAliasSnapshotToScope(scope, previous, updated)
	return true
}

func (vm *VM) propagateMethodReturnAliasSnapshotMutationToScope(scope map[string]Value, previous aliasSnapshot, original, updated Value, refreshNestedCollections bool, mutationSeqBefore ...uint64) bool {
	if vm.scopeAliasTraversalObserver != nil {
		for range scope {
			vm.scopeAliasTraversalObserver.scopeAliasRootVisited()
		}
	}
	return vm.propagateAliasSnapshotMutationToScope(scope, previous, original, updated, refreshNestedCollections, mutationSeqBefore...)
}

func (vm *VM) tryPropagateMethodReturnAliasSnapshotMutationsToScope(scope map[string]Value, mutations []methodReturnAliasMutation) bool {
	if len(mutations) < 2 {
		return false
	}
	if reason := vm.methodReturnAliasBatchIneligible(scope, mutations); reason != "" {
		vm.recordMethodReturnAliasBatchFallback(reason)
		return false
	}

	state := methodReturnAliasBatchState{
		targets:  make(map[methodReturnAliasTargetKey]int, len(mutations)),
		updates:  make([]Value, len(mutations)),
		visiting: make(map[methodReturnAliasTargetKey]bool),
		memo:     make(map[methodReturnAliasTargetKey]methodReturnAliasBatchMemo),
	}
	for i, mutation := range mutations {
		key := methodReturnAliasTargetKey{ref: mutation.previous.ref, kind: mutation.previous.kind}
		state.targets[key] = i
		state.updates[i] = mutation.updated
	}

	pending := make(map[string]Value, len(scope))
	replacedRoots := uint64(0)
	recursiveVisits := uint64(0)
	started := time.Now()
	for name, root := range scope {
		if vm.scopeAliasTraversalObserver != nil {
			vm.scopeAliasTraversalObserver.scopeAliasRootVisited()
		}
		replaced, changedMask, safe := replaceMethodReturnAliasBatch(root, &state, &recursiveVisits)
		if !safe {
			vm.recordMethodReturnAliasBatchFallback("unsafe caller graph")
			return false
		}
		if changedMask != 0 {
			pending[name] = replaced
			replacedRoots++
		}
	}
	if vm.methodReturnAliasBatchChangedContainersMayBeExternallyShared(scope, &state) {
		vm.recordMethodReturnAliasBatchFallback("changed caller container may be externally shared")
		return false
	}
	for name, value := range pending {
		scope[name] = value
	}
	if vm.perfRecorder != nil {
		vm.perfRecorder.recordScopeAliasProbe(scopeAliasProbe{
			roots:               uint64(len(scope)),
			recursiveVisits:     recursiveVisits,
			replacedRoots:       replacedRoots,
			replacementDuration: time.Since(started),
		}, time.Since(started))
	}
	return true
}

func (vm *VM) methodReturnAliasBatchChangedContainersMayBeExternallyShared(caller map[string]Value, state *methodReturnAliasBatchState) bool {
	if len(state.memo) == 0 {
		return false
	}
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		vm.buildStaticValueRefs()
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	defer aliasRefSetPool.Put(seenPtr)
	scopeContains := func(scope map[string]Value, key methodReturnAliasTargetKey) bool {
		for _, value := range scope {
			clearRefSeen(seen)
			if vm.valueContainsAliasRef(value, key.ref, key.kind, seen) {
				return true
			}
		}
		return false
	}
	for key, memo := range state.memo {
		if memo.changedMask == 0 {
			continue
		}
		if staticIndex := vm.staticRefIndex(); staticIndex.known(key.ref) {
			return true
		}
		if len(vm.Globals) > 0 && !sameMapBacking(caller, vm.Globals) && scopeContains(vm.Globals, key) {
			return true
		}
		for _, owner := range vm.suspendedScopes() {
			if len(owner) == 0 || sameMapBacking(caller, owner) {
				continue
			}
			if scopeContains(owner, key) {
				return true
			}
		}
	}
	return false
}

func (vm *VM) recordMethodReturnAliasBatchFallback(reason string) {
	if vm.scopeAliasTraversalObserver != nil {
		vm.scopeAliasTraversalObserver.scopeAliasBatchFallback(reason)
	}
}

func (vm *VM) methodReturnAliasBatchIneligible(scope map[string]Value, mutations []methodReturnAliasMutation) string {
	if len(mutations) > 64 {
		return "too many mutation targets"
	}
	if !scopeHasAnyRef(scope) {
		return "caller scope has no references"
	}
	seenTargets := make(map[methodReturnAliasTargetKey]bool, len(mutations))
	for _, mutation := range mutations {
		if !mutation.previous.valid() || mutation.updated.Ref == 0 {
			return "incomplete mutation provenance"
		}
		if mutation.previous.kind != ValueObject || mutation.updated.Kind != ValueObject {
			return "non-object mutation"
		}
		if mutation.refreshNestedCollections ||
			sameAliasListCollectionViewOnly(mutation.original, mutation.updated) ||
			sameAliasRuntimeBacking(mutation.original, mutation.updated) ||
			sameAliasRuntimeData(mutation.original, mutation.updated) ||
			sameAliasRuntimeDataWithCallerCollectionView(mutation.original, mutation.updated) {
			return "specialized mutation path"
		}
		key := methodReturnAliasTargetKey{ref: mutation.previous.ref, kind: mutation.previous.kind}
		if seenTargets[key] {
			return "duplicate mutation target"
		}
		seenTargets[key] = true
		for _, root := range scope {
			if root.Ref == mutation.previous.ref && root.Kind == mutation.previous.kind {
				return "top-level caller alias"
			}
		}
	}
	return ""
}

func replaceMethodReturnAliasBatch(value Value, state *methodReturnAliasBatchState, recursiveVisits *uint64) (Value, uint64, bool) {
	*recursiveVisits++
	key := methodReturnAliasTargetKey{ref: value.Ref, kind: value.Kind}
	if value.Ref != 0 {
		if target, ok := state.targets[key]; ok {
			if state.methodReturnAliasBatchUpdateContainsOtherTarget(target) {
				return value, 0, false
			}
			return state.updates[target], uint64(1) << target, true
		}
		if memo, ok := state.memo[key]; ok {
			if !sameMethodReturnAliasBatchBacking(value, memo.original) {
				return value, 0, false
			}
			return methodReturnAliasBatchValueWithBacking(value, memo.value), memo.changedMask, true
		}
		if state.visiting[key] {
			return value, 0, false
		}
		state.visiting[key] = true
		defer delete(state.visiting, key)
	} else {
		switch value.Kind {
		case ValueObject, ValueMap, ValueList, ValueSet:
			return value, 0, false
		}
	}

	replaced := value
	changedMask := uint64(0)
	safe := true
	switch value.Kind {
	case ValueNull, ValueInt, ValueDecimal, ValueBool, ValueString:
	case ValueObject:
		var fields map[string]Value
		for name, child := range value.Fields {
			childReplaced, childChangedMask, childSafe := replaceMethodReturnAliasBatch(child, state, recursiveVisits)
			if !childSafe {
				safe = false
				break
			}
			if childChangedMask != 0 {
				if fields == nil {
					fields = cloneMethodReturnAliasBatchMap(value.Fields)
				}
				fields[name] = childReplaced
				changedMask |= childChangedMask
			}
		}
		if safe && changedMask != 0 {
			replaced.Fields = fields
		}
	case ValueMap:
		var values map[string]Value
		for mapKey, child := range value.Coll.GetMap() {
			childReplaced, childChangedMask, childSafe := replaceMethodReturnAliasBatch(child, state, recursiveVisits)
			if !childSafe {
				safe = false
				break
			}
			if childChangedMask != 0 {
				if values == nil {
					values = cloneMethodReturnAliasBatchMap(value.Coll.GetMap())
				}
				values[mapKey] = childReplaced
				changedMask |= childChangedMask
			}
		}
		var keys map[string]Value
		if safe {
			for mapKey, child := range value.Coll.GetMapKeys() {
				childReplaced, childChangedMask, childSafe := replaceMethodReturnAliasBatch(child, state, recursiveVisits)
				if !childSafe {
					safe = false
					break
				}
				if childChangedMask != 0 {
					if keys == nil {
						keys = cloneMethodReturnAliasBatchMap(value.Coll.GetMapKeys())
					}
					keys[mapKey] = childReplaced
					changedMask |= childChangedMask
				}
			}
		}
		if safe && changedMask != 0 {
			if values != nil {
				replaced.SetMap(values)
			}
			if keys != nil {
				replaced.SetMapKeys(keys)
			}
		}
	case ValueList:
		var values []Value
		for i, child := range value.Coll.GetList() {
			childReplaced, childChangedMask, childSafe := replaceMethodReturnAliasBatch(child, state, recursiveVisits)
			if !childSafe {
				safe = false
				break
			}
			if childChangedMask != 0 {
				if values == nil {
					values = append([]Value(nil), value.Coll.GetList()...)
				}
				values[i] = childReplaced
				changedMask |= childChangedMask
			}
		}
		if safe && changedMask != 0 {
			replaced.SetList(values)
		}
	case ValueSet:
		var values []Value
		for i, child := range value.Coll.GetSet() {
			childReplaced, childChangedMask, childSafe := replaceMethodReturnAliasBatch(child, state, recursiveVisits)
			if !childSafe {
				safe = false
				break
			}
			if childChangedMask != 0 {
				if values == nil {
					values = append([]Value(nil), value.Coll.GetSet()...)
				}
				values[i] = childReplaced
				changedMask |= childChangedMask
			}
		}
		if safe && changedMask != 0 {
			replaced.SetSet(values)
		}
	default:
		safe = false
	}
	if !safe {
		return value, changedMask, false
	}
	if value.Ref != 0 {
		state.memo[key] = methodReturnAliasBatchMemo{
			original:    value,
			value:       replaced,
			changedMask: changedMask,
		}
	}
	return replaced, changedMask, true
}

func (state *methodReturnAliasBatchState) methodReturnAliasBatchUpdateContainsOtherTarget(target int) bool {
	bit := uint64(1) << target
	if state.crossTargetChecked&bit != 0 {
		return state.crossTargetUnsafe&bit != 0
	}
	state.crossTargetChecked |= bit
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	defer aliasRefSetPool.Put(seenPtr)
	for key, otherTarget := range state.targets {
		if otherTarget == target {
			continue
		}
		clearRefSeen(seen)
		if valueContainsAliasRef(state.updates[target], key.ref, key.kind, seen) {
			state.crossTargetUnsafe |= bit
			return true
		}
	}
	return false
}

func sameMethodReturnAliasBatchBacking(left, right Value) bool {
	if left.Kind != right.Kind || left.Ref == 0 || left.Ref != right.Ref {
		return false
	}
	switch left.Kind {
	case ValueObject:
		return sameMapBacking(left.Fields, right.Fields)
	case ValueMap:
		return sameMapBacking(left.Coll.GetMap(), right.Coll.GetMap()) &&
			sameMapBacking(left.Coll.GetMapKeys(), right.Coll.GetMapKeys()) &&
			sameSliceBacking(left.Coll.GetMapOrder(), right.Coll.GetMapOrder())
	case ValueList:
		return sameSliceBacking(left.Coll.GetList(), right.Coll.GetList())
	case ValueSet:
		return sameSliceBacking(left.Coll.GetSet(), right.Coll.GetSet()) && sameSetInsertionHistory(left, right)
	default:
		return true
	}
}

func methodReturnAliasBatchValueWithBacking(value, backing Value) Value {
	switch value.Kind {
	case ValueObject:
		value.Fields = backing.Fields
	case ValueMap:
		value.SetMap(backing.Coll.GetMap())
		value.SetMapKeys(backing.Coll.GetMapKeys())
		value.SetMapOrder(backing.Coll.GetMapOrder())
	case ValueList:
		value.SetList(backing.Coll.GetList())
	case ValueSet:
		value.SetSet(backing.Coll.GetSet())
		value.setHashes(backing.Coll.getHashes())
		value.setPrimitive(backing.Coll.getPrimitive())
	}
	return value
}

func cloneMethodReturnAliasBatchMap(source map[string]Value) map[string]Value {
	cloned := make(map[string]Value, len(source))
	for key, value := range source {
		cloned[key] = value
	}
	return cloned
}

func propagateTopLevelAliasSnapshotToScope(scope map[string]Value, previous aliasSnapshot, updated Value) bool {
	return propagateTopLevelAliasSnapshotToScopeCount(scope, previous, updated) > 0
}

func propagateTopLevelAliasSnapshotToScopeCount(scope map[string]Value, previous aliasSnapshot, updated Value) uint64 {
	if !previous.valid() || updated.Ref == 0 {
		return 0
	}
	var changed uint64
	for name, value := range scope {
		if value.Ref == 0 || value.Ref != previous.ref || value.Kind != previous.kind {
			continue
		}
		replacement := updated
		replacement.Type = value.Type
		replacement.Static = value.Static
		replacement.Runtime = value.Runtime
		scope[name] = replacement
		changed++
	}
	return changed
}

func propagateStaleTopLevelAliasSnapshotToScope(scope map[string]Value, previous aliasSnapshot, updated Value) bool {
	if !previous.valid() || updated.Ref == 0 {
		return false
	}
	changed := false
	for name, value := range scope {
		if value.Ref == 0 || value.Ref != previous.ref || value.Kind != previous.kind {
			continue
		}
		if sameAliasRuntimeBacking(value, updated) || sameAliasRuntimeData(value, updated) || sameAliasRuntimeDataWithCallerCollectionView(value, updated) {
			continue
		}
		replacement := updated
		replacement.Type = value.Type
		replacement.Static = value.Static
		replacement.Runtime = value.Runtime
		scope[name] = replacement
		changed = true
	}
	return changed
}

func (vm *VM) propagateTopLevelCollectionAliases(scope map[string]Value, updated Value) bool {
	if updated.Ref == 0 {
		return false
	}
	changed := false
	for name, value := range scope {
		owner := scope
		if value.Fields != nil && isIteratorValue(value) {
			owner, name = value.Fields, "__collection"
			value = owner[name]
		}
		if value.Ref == 0 || value.Ref != updated.Ref || value.Kind != updated.Kind {
			continue
		}
		replacement := updated
		replacement.Type = value.Type
		replacement.Static = value.Static
		replacement.Runtime = value.Runtime
		owner[name] = replacement
		changed = true
	}
	return changed
}
func (vm *VM) propagateCollectionValueAliasToScope(scope map[string]Value, original, updated Value) bool {
	vm.prepareFlatObjectAliasReplacement(snapshotAlias(original), updated)
	if original.Ref == 0 || original.Ref != updated.Ref || original.Kind != updated.Kind {
		return false
	}
	if sameAliasValue(original, updated) {
		return false
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	changed := false
	for name, value := range scope {
		clearRefSeen(seen)
		replaced, replacedValue := replaceValueAlias(value, original, updated, seen)
		if replacedValue {
			scope[name] = replaced
			changed = true
		}
	}
	return changed
}
func sameAliasRuntimeBacking(original, updated Value) bool {
	if original.Ref == 0 || original.Ref != updated.Ref || original.Kind != updated.Kind ||
		original.Type != updated.Type || original.Text != updated.Text ||
		original.Static != updated.Static || original.Runtime != updated.Runtime {
		return false
	}
	switch original.Kind {
	case ValueObject:
		return sameMapBacking(original.Fields, updated.Fields)
	case ValueMap:
		return sameMapBacking(original.Coll.GetMap(), updated.Coll.GetMap()) &&
			sameMapBacking(original.Coll.GetMapKeys(), updated.Coll.GetMapKeys()) &&
			sameSliceBacking(original.Coll.GetMapOrder(), updated.Coll.GetMapOrder())
	case ValueList:
		return sameSliceBacking(original.Coll.GetList(), updated.Coll.GetList())
	case ValueSet:
		return sameSliceBacking(original.Coll.GetSet(), updated.Coll.GetSet()) && sameSetInsertionHistory(original, updated)
	default:
		return false
	}
}
func sameMapBacking[K comparable, V any](left, right map[K]V) bool {
	if len(left) != len(right) {
		return false
	}
	if len(left) == 0 {
		return (left == nil) == (right == nil)
	}
	return reflect.ValueOf(left).Pointer() == reflect.ValueOf(right).Pointer()
}
func sameSliceBacking[T any](left, right []T) bool {
	if len(left) != len(right) {
		return false
	}
	if len(left) == 0 {
		return (left == nil) == (right == nil)
	}
	return &left[0] == &right[0]
}

// Bound the per-identity mutation index. Pruning only widens the fallback to
// the conservative caller-graph scan; it never skips a refresh.
const collectionMutationRefSeqMaxEntries = 1 << 16

func (vm *VM) rememberCollectionMutationRef(ref uint64) {
	if vm.collectionMutationRefSeq == nil {
		vm.collectionMutationRefSeq = make(map[uint64]uint64, 64)
	} else if len(vm.collectionMutationRefSeq) >= collectionMutationRefSeqMaxEntries {
		clear(vm.collectionMutationRefSeq)
		vm.collectionMutationRefFloor = vm.collectionMutationSeq
	}
	vm.collectionMutationRefSeq[ref] = vm.collectionMutationSeq
}

// Restrict a method return to nested collections mutated since call entry.
// Callers without an entry sequence retain the conservative scan, including
// repair of snapshots that were already stale before a call.
func (vm *VM) nestedCollectionsUnchangedSince(updated Value, since uint64, visits *uint64) bool {
	if since < vm.collectionMutationRefFloor {
		return false
	}
	// An idle call cannot have a newly mutated nested collection.
	if since == vm.collectionMutationSeq || len(vm.collectionMutationRefSeq) == 0 {
		return true
	}
	if cached, ok := vm.nestedReceiverCache[updated.Ref]; ok && updated.Ref != 0 && cached.root.matches(updated) {
		if visits != nil {
			*visits++
		}
		return since >= cached.latestMutation
	}
	seenPtr := aliasReceiverBackingMapPool.Get().(*map[uint64]aliasRuntimeBacking)
	seen := *seenPtr
	clear(seen)
	defer func() {
		clear(seen)
		aliasReceiverBackingMapPool.Put(seenPtr)
	}()
	if valueHasCollectionMutatedSince(updated, updated.Ref, vm.collectionMutationRefSeq, since, seen, visits) {
		return false
	}
	vm.rememberNestedReceiverGraph(updated, seen)
	return true
}

func valueHasCollectionMutatedSince(value Value, rootRef uint64, mutated map[uint64]uint64, since uint64, seen map[uint64]aliasRuntimeBacking, visits *uint64) bool {
	if visits != nil {
		*visits++
	}
	if value.Kind != ValueObject && !mutableCollectionKind(value.Kind) {
		return false
	}
	if value.Ref == 0 {
		// Untracked containers cannot participate in identity-based invalidation.
		seen[0] = aliasRuntimeBacking{}
	}
	if value.Ref != 0 {
		if previous, ok := seen[value.Ref]; ok {
			// Another backing can expose descendants absent from the first
			// snapshot. Fall back rather than hiding that part of the graph.
			if value.Kind == ValueSet && previous.kind == ValueSet {
				// Comparing shared Set history contents here could rescan a
				// large Set for every occurrence. Storage identity is enough
				// for the fast path; different storage can fall back safely.
				return !sameSliceBacking(previous.items, value.Coll.GetSet()) ||
					!sameSliceBacking(previous.setInsertionHashes, value.Coll.getHashes())
			}
			return !previous.matches(value)
		}
		seen[value.Ref] = aliasBackingOf(value)
		if value.Ref != rootRef && sameBackingAliasRefreshKind(value.Kind) {
			if seq, ok := mutated[value.Ref]; ok && seq > since {
				return true
			}
		}
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if valueHasCollectionMutatedSince(child, rootRef, mutated, since, seen, visits) {
				return true
			}
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			if valueHasCollectionMutatedSince(child, rootRef, mutated, since, seen, visits) {
				return true
			}
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			if valueHasCollectionMutatedSince(child, rootRef, mutated, since, seen, visits) {
				return true
			}
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			if valueHasCollectionMutatedSince(child, rootRef, mutated, since, seen, visits) {
				return true
			}
		}
		for _, child := range value.Coll.GetMapKeys() {
			if valueHasCollectionMutatedSince(child, rootRef, mutated, since, seen, visits) {
				return true
			}
		}
	}
	return false
}

func (vm *VM) scopeHasNestedCollectionAliasNeedingRefresh(scope map[string]Value, updated Value, mutationSeqBefore ...uint64) bool {
	if updated.Ref == 0 || len(scope) == 0 {
		return false
	}
	var visits uint64
	var visitCounter *uint64
	if observer, ok := vm.scopeAliasTraversalObserver.(nestedCollectionRefreshTraversalObserver); ok {
		visitCounter = &visits
		defer func() { observer.nestedCollectionRefreshVisited(visits) }()
	}
	if len(mutationSeqBefore) != 0 && vm.nestedCollectionsUnchangedSince(updated, mutationSeqBefore[0], visitCounter) {
		return false
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	// Flat receivers cannot carry a nested alias update. Check the
	// receiver before examining potentially much larger unrelated caller graphs.
	if !valueHasNestedAliasRef(updated, updated.Ref, seen) {
		return false
	}
	refsPtr := aliasRefBackingMapPool.Get().(*map[uint64]aliasRuntimeBacking)
	refs := *refsPtr
	clear(refs)
	defer func() {
		clear(refs) // Do not retain caller graphs in the pool.
		aliasRefBackingMapPool.Put(refsPtr)
	}()
	for _, value := range scope {
		if value.Ref == 0 || value.Ref == updated.Ref {
			continue
		}
		if collectAliasBackings(value, refs, visitCounter) {
			// Distinct snapshots of one identity need the conservative refresh.
			return true
		}
	}
	if len(refs) == 0 {
		return false
	}
	clear(seen)
	return valueContainsStaleNestedCollectionAlias(updated, updated.Ref, refs, seen, visitCounter)
}

// Compare backing state as well as identity. Merely sharing a current nested
// collection does not require a separate caller-graph scan for every collection.
func collectAliasBackings(value Value, refs map[uint64]aliasRuntimeBacking, visits *uint64) bool {
	if visits != nil {
		*visits++
	}
	if value.Kind != ValueObject && !mutableCollectionKind(value.Kind) {
		return false
	}
	if value.Ref != 0 {
		if previous, ok := refs[value.Ref]; ok {
			return !previous.matches(value)
		}
		refs[value.Ref] = aliasBackingOf(value)
	}
	if scalarTypedCollectionCannotHoldAlias(value) {
		return false
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if collectAliasBackings(child, refs, visits) {
				return true
			}
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			if collectAliasBackings(child, refs, visits) {
				return true
			}
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			if collectAliasBackings(child, refs, visits) {
				return true
			}
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			if collectAliasBackings(child, refs, visits) {
				return true
			}
		}
		for _, child := range value.Coll.GetMapKeys() {
			if collectAliasBackings(child, refs, visits) {
				return true
			}
		}
	}
	return false
}
func sameBackingAliasRefreshKind(kind ValueKind) bool {
	switch kind {
	case ValueList, ValueSet, ValueMap:
		return true
	default:
		return false
	}
}

// scalarTypedCollectionCannotHoldAlias reports a List or Set declared with a
// scalar element type. Its elements cannot be collections or objects, so alias
// traversals need not visit them one by one.
func scalarTypedCollectionCannotHoldAlias(value Value) bool {
	if value.Kind != ValueList && value.Kind != ValueSet {
		return false
	}
	elementType, ok := collectionElementType(value.Type)
	return ok && scalarTypeCannotContainCollectionAlias(elementType)
}

func valueContainsStaleNestedCollectionAlias(value Value, rootRef uint64, refs map[uint64]aliasRuntimeBacking, seen map[uint64]bool, visits *uint64) bool {
	if visits != nil {
		*visits++
	}
	if value.Ref != 0 {
		if seen[value.Ref] {
			return false
		}
		seen[value.Ref] = true
		if previous, ok := refs[value.Ref]; ok && value.Ref != rootRef && sameBackingAliasRefreshKind(value.Kind) && !previous.matches(value) {
			return true
		}
	}
	if scalarTypedCollectionCannotHoldAlias(value) {
		return false
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if valueContainsStaleNestedCollectionAlias(child, rootRef, refs, seen, visits) {
				return true
			}
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			if valueContainsStaleNestedCollectionAlias(child, rootRef, refs, seen, visits) {
				return true
			}
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			if valueContainsStaleNestedCollectionAlias(child, rootRef, refs, seen, visits) {
				return true
			}
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			if valueContainsStaleNestedCollectionAlias(child, rootRef, refs, seen, visits) {
				return true
			}
		}
		for _, child := range value.Coll.GetMapKeys() {
			if valueContainsStaleNestedCollectionAlias(child, rootRef, refs, seen, visits) {
				return true
			}
		}
	}
	return false
}

// scopeHasAnyRef returns true if any binding in scope carries a non-zero
// reference id. Most scopes during expression evaluation contain only
// primitives or null; this lets us bail before invoking the deep
// sameAliasRuntimeData comparison.
func scopeHasAnyRef(scope map[string]Value) bool {
	for _, value := range scope {
		if value.Ref != 0 {
			return true
		}
	}
	return false
}
func sameAliasListCollectionViewOnly(original, updated Value) bool {
	if original.Ref == 0 || original.Ref != updated.Ref || original.Kind != ValueList || updated.Kind != ValueList {
		return false
	}
	if strings.EqualFold(original.Type, updated.Type) || collectionBase(original.Type) != "List" || collectionBase(updated.Type) != "List" {
		return false
	}
	if len(original.Coll.GetList()) != len(updated.Coll.GetList()) {
		return false
	}
	// Widening a list parameter changes its type view without changing the
	// collection. A mutator such as sort can instead replace the backing slice
	// while keeping its reference and length, and that update must reach callers.
	return sameSliceBacking(original.Coll.GetList(), updated.Coll.GetList())
}
func sameAliasRuntimeDataWithCallerCollectionView(original, updated Value) bool {
	if original.Ref == 0 || original.Ref != updated.Ref || original.Kind != updated.Kind {
		return false
	}
	switch original.Kind {
	case ValueList, ValueSet, ValueMap:
	default:
		return false
	}
	callerView := updated
	callerView.Type = original.Type
	return sameAliasRuntimeData(original, callerView)
}

func (vm *VM) rememberStaticValueRefs(value Value) {
	if vm.staticValueRefs == nil {
		return
	}
	vm.ensureStaticValueRefsOwned()
	index := vm.staticRefIndex()
	collectValueRefsInto(value, &index, make(map[uint64]bool))
}
func (vm *VM) rememberStaticValueRefsInField(value Value, location staticFieldRef) {
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		return
	}
	location = vm.canonicalStaticFieldLocation(location)
	vm.forgetStaticValueRefsInField(location)
	vm.collectStaticFieldValueRefsInField(value, location)
}
func (vm *VM) replaceStaticValueRefsInField(previous, value Value, location staticFieldRef) {
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		return
	}
	location = vm.canonicalStaticFieldLocation(location)
	vm.forgetStaticMapPutPathsInField(location)
	if sameStaticCollectionWriteback(previous, value) {
		vm.forgetStaticAliasDirectChildrenInField(location)
		return
	}
	vm.forgetStaticAliasChildHintsInField(location)
	vm.forgetStaticAliasDirectChildrenInField(location)
	vm.forgetStaticValueRefsFromValue(previous, location)
	vm.collectStaticFieldValueRefsInField(value, location)
}
func (vm *VM) rememberAdditionalStaticValueRefsInField(previous, value Value, location staticFieldRef) {
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		return
	}
	location = vm.canonicalStaticFieldLocation(location)
	if sameStaticCollectionWriteback(previous, value) {
		vm.collectAdditionalStaticFieldValueRefsInFieldWithChildHints(value, location)
		return
	}
	if sameStaticCollectionRefSurface(previous, value) {
		return
	}
	vm.forgetStaticAliasChildHintsInField(location)
	vm.forgetStaticAliasDirectChildrenInField(location)
	vm.collectStaticFieldValueRefsInField(value, location)
}
func (vm *VM) rememberStaticAliasUpdateRefs(previous aliasSnapshot, updated Value, location staticFieldRef) {
	vm.rememberStaticAliasUpdateRefsAtSlot(previous, updated, location, staticAliasChildHint{}, false)
}

// rememberStaticAliasUpdateRefsAtSlot indexes the refs of an updated subtree.
// When the caller knows the top-level slot the update landed in, child hints
// of refs inside the subtree that already point at that same slot stay valid:
// the update cannot have given them an occurrence anywhere else.
func (vm *VM) rememberStaticAliasUpdateRefsAtSlot(previous aliasSnapshot, updated Value, location staticFieldRef, slot staticAliasChildHint, slotOK bool) {
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		return
	}
	location = vm.canonicalStaticFieldLocation(location)
	// An update can only change containment for refs inside the updated
	// subtree: a new occurrence of any other ref cannot appear, and removals
	// self-heal because hint replay re-verifies containment before replacing.
	// Forget hints for exactly those refs; hints for untouched siblings keep
	// their verified-unique top-level slot.
	vm.forgetStaticAliasChildHintForRef(previous.ref, location)
	if previous.valid() && updated.Ref == previous.ref && updated.Kind == previous.kind {
		seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
		seen := *seenPtr
		clear(seen)
		hasNested := valueHasNestedAliasRef(updated, updated.Ref, seen)
		aliasRefSetPool.Put(seenPtr)
		if !hasNested {
			return
		}
	}
	vm.collectStaticFieldValueRefsInFieldForgettingHints(updated, location, slot, slotOK)
}

// sameStaticAliasChildSlot reports whether two hints name the same top-level
// child slot of a static field value.
func sameStaticAliasChildSlot(a, b staticAliasChildHint) bool {
	return a.Kind == b.Kind && a.Name == b.Name && a.Key == b.Key && a.Index == b.Index
}

// aliasRefValueKinds lists every ValueKind that can carry a Ref and therefore
// key a static alias child hint.
var aliasRefValueKinds = [...]ValueKind{ValueObject, ValueMap, ValueList, ValueSet}

func (vm *VM) forgetStaticAliasChildHintForRef(ref uint64, location staticFieldRef) {
	if ref == 0 {
		return
	}
	if len(vm.staticAliasChildHints) != 0 {
		for _, kind := range aliasRefValueKinds {
			delete(vm.staticAliasChildHints, staticAliasChildHintKey{Ref: ref, Kind: kind, Location: location})
		}
	}
	if index, ok := vm.staticAliasDirectChildren[location]; ok {
		for _, kind := range aliasRefValueKinds {
			delete(index.Children, staticAliasDirectChildKey{Ref: ref, Kind: kind})
		}
	}
}

// collectStaticFieldValueRefsInFieldForgettingHints records the refs of an
// updated subtree and drops the child hints of exactly those refs, whose
// unique top-level slot may have changed with this update. With a known slot,
// a hint that already names that slot is kept: the subtree landed in the slot
// the hint points at, so the ref gained no occurrence elsewhere.
func (vm *VM) collectStaticFieldValueRefsInFieldForgettingHints(value Value, location staticFieldRef, slot staticAliasChildHint, slotOK bool) {
	vm.ensureStaticValueRefsOwned()
	index := vm.staticRefIndex()
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	if vm.perfRecorder != nil {
		var visits uint64
		collectStaticFieldValueRefsIdx(value, &index, location, seen, &visits)
		vm.perfRecorder.recordStaticAliasRefScanVisits(visits)
	} else {
		collectStaticFieldValueRefsIdx(value, &index, location, seen, nil)
	}
	if len(vm.staticAliasChildHints) == 0 {
		return
	}
	for ref := range seen {
		if !slotOK {
			vm.forgetStaticAliasChildHintForRef(ref, location)
			continue
		}
		for _, kind := range aliasRefValueKinds {
			key := staticAliasChildHintKey{Ref: ref, Kind: kind, Location: location}
			if hint, ok := vm.staticAliasChildHints[key]; ok && !sameStaticAliasChildSlot(hint, slot) {
				delete(vm.staticAliasChildHints, key)
			}
		}
		if index, ok := vm.staticAliasDirectChildren[location]; ok {
			for _, kind := range aliasRefValueKinds {
				key := staticAliasDirectChildKey{Ref: ref, Kind: kind}
				if hint, ok := index.Children[key]; ok && !sameStaticAliasChildSlot(hint, slot) {
					delete(index.Children, key)
				}
			}
		}
	}
}
func (vm *VM) collectAdditionalStaticFieldValueRefsInField(value Value, location staticFieldRef) {
	vm.ensureStaticValueRefsOwned()
	index := vm.staticRefIndex()
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	if vm.perfRecorder != nil {
		var visits uint64
		collectAdditionalStaticFieldValueRefsWithVisits(value, &index, location, seen, true, &visits, nil)
		vm.perfRecorder.recordStaticAliasRefScanVisits(visits)
	} else {
		collectAdditionalStaticFieldValueRefsWithVisits(value, &index, location, seen, true, nil, nil)
	}
}

// collectAdditionalStaticFieldValueRefsInFieldWithChildHints indexes refs that a
// collection writeback introduced. When exactly one top-level child slot holds a
// new subtree, every ref newly indexed by this scan is provably unique inside
// this field (a ref already present anywhere else in the field is known and
// skipped), so each gets a child hint pointing at that slot. First mutations of
// freshly appended subtrees then skip the full static deep walk.
func (vm *VM) collectAdditionalStaticFieldValueRefsInFieldWithChildHints(value Value, location staticFieldRef) {
	vm.ensureStaticValueRefsOwned()
	index := vm.staticRefIndex()
	if scalars, ok := scalarOnlyCollectionChildren(value); ok {
		// No child can carry a ref: the walk below would only index the
		// collection itself and visit each child once without effect.
		root := value
		root.SetList(nil)
		root.SetSet(nil)
		seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
		seen := *seenPtr
		clear(seen)
		defer aliasRefSetPool.Put(seenPtr)
		if vm.perfRecorder != nil {
			visits := uint64(scalars)
			collectAdditionalStaticFieldValueRefsWithVisits(root, &index, location, seen, true, &visits, nil)
			vm.perfRecorder.recordStaticAliasRefScanVisits(visits)
		} else {
			collectAdditionalStaticFieldValueRefsWithVisits(root, &index, location, seen, true, nil, nil)
		}
		return
	}
	known := func(ref uint64) bool {
		return ref != 0 && index.known(ref) && index.locations(ref).contains(location)
	}
	harvest := true
	newChildren := 0
	var newChildHint staticAliasChildHint
	addCandidate := func(child Value, hint staticAliasChildHint) {
		switch child.Kind {
		case ValueList, ValueSet, ValueMap, ValueObject:
		default:
			return
		}
		if child.Ref == 0 {
			// Without an identity the slot cannot prove uniqueness.
			harvest = false
			return
		}
		if known(child.Ref) {
			return
		}
		newChildren++
		newChildHint = hint
	}
	switch value.Kind {
	case ValueList:
		for i, child := range value.Coll.GetList() {
			addCandidate(child, staticAliasChildHint{Kind: staticAliasChildHintListIndex, Index: i})
		}
	case ValueSet:
		for i, child := range value.Coll.GetSet() {
			addCandidate(child, staticAliasChildHint{Kind: staticAliasChildHintSetIndex, Index: i})
		}
	case ValueMap:
		for key, child := range value.Coll.GetMap() {
			addCandidate(child, staticAliasChildHint{Kind: staticAliasChildHintMapValue, Key: key})
		}
		for key, child := range value.Coll.GetMapKeys() {
			addCandidate(child, staticAliasChildHint{Kind: staticAliasChildHintMapKey, Key: key})
		}
	default:
		harvest = false
	}
	var record func(ref uint64, kind ValueKind)
	if harvest && newChildren == 1 {
		hint := newChildHint
		record = func(ref uint64, kind ValueKind) {
			vm.rememberStaticAliasChildHintEntry(staticAliasChildHintKey{Ref: ref, Kind: kind, Location: location}, hint)
		}
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	if vm.perfRecorder != nil {
		var visits uint64
		collectAdditionalStaticFieldValueRefsWithVisits(value, &index, location, seen, true, &visits, record)
		vm.perfRecorder.recordStaticAliasRefScanVisits(visits)
	} else {
		collectAdditionalStaticFieldValueRefsWithVisits(value, &index, location, seen, true, nil, record)
	}
}

// scalarOnlyCollectionChildren reports a List or Set none of whose elements
// can carry an alias ref (no identity and not a collection or object), with
// the element count.
func scalarOnlyCollectionChildren(value Value) (int, bool) {
	var children []Value
	switch value.Kind {
	case ValueList:
		children = value.Coll.GetList()
	case ValueSet:
		children = value.Coll.GetSet()
	default:
		return 0, false
	}
	for i := range children {
		if !staticRefWalkSkipsValue(&children[i]) {
			return 0, false
		}
	}
	return len(children), true
}

// staticRefWalkDescends reports the kinds collectAdditionalStaticFieldValueRefsWithVisits
// recurses into.
func staticRefWalkDescends(kind ValueKind) bool {
	switch kind {
	case ValueObject, ValueMap, ValueList, ValueSet:
		return true
	}
	return false
}

// staticRefWalkSkipsValue reports a value the static ref walk visits without
// effect: it has no ref to index and is not a kind the walk recurses into.
func staticRefWalkSkipsValue(value *Value) bool {
	return value.Ref == 0 && !staticRefWalkDescends(value.Kind)
}

func (vm *VM) collectStaticFieldValueRefsInField(value Value, location staticFieldRef) {
	vm.ensureStaticValueRefsOwned()
	index := vm.staticRefIndex()
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	if vm.perfRecorder != nil {
		var visits uint64
		collectStaticFieldValueRefsIdx(value, &index, location, seen, &visits)
		vm.perfRecorder.recordStaticAliasRefScanVisits(visits)
	} else {
		collectStaticFieldValueRefsIdx(value, &index, location, seen, nil)
	}
}
func (vm *VM) forgetStaticValueRefsInField(location staticFieldRef) {
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		return
	}
	location = vm.canonicalStaticFieldLocation(location)
	vm.forgetStaticAliasChildHintsInField(location)
	vm.forgetStaticAliasDirectChildrenInField(location)
	index := vm.staticRefIndex()
	index.each(func(ref uint64) { vm.forgetStaticValueRefInField(ref, location) })
}
func (vm *VM) forgetStaticValueRefsFromValue(value Value, location staticFieldRef) {
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	vm.forgetStaticFieldValueRefs(value, location, seen)
}
func (vm *VM) forgetStaticFieldValueRefs(value Value, location staticFieldRef, seen map[uint64]bool) {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return
		}
		seen[value.Ref] = true
		vm.forgetStaticValueRefInField(value.Ref, location)
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			vm.forgetStaticFieldValueRefs(child, location, seen)
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			vm.forgetStaticFieldValueRefs(child, location, seen)
		}
		for _, child := range value.Coll.GetMapKeys() {
			vm.forgetStaticFieldValueRefs(child, location, seen)
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			vm.forgetStaticFieldValueRefs(child, location, seen)
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			vm.forgetStaticFieldValueRefs(child, location, seen)
		}
	}
}
func (vm *VM) forgetStaticValueRefInField(ref uint64, location staticFieldRef) {
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil || ref == 0 {
		return
	}
	index := vm.staticRefIndex()
	if !index.locations(ref).contains(location) {
		return
	}
	vm.ensureStaticValueRefsOwned()
	index = vm.staticRefIndex()
	index.remove(ref, location)
}
func (vm *VM) invalidateStaticValueRefs() {
	// Rebinding does not mutate the shared maps, so no copy is needed here.
	vm.staticValueRefs = nil
	vm.staticValueRefFields = nil
	vm.staticValueRefsShared = false
	vm.staticRefBaseRefs, vm.staticRefBaseFields = nil, nil
	vm.staticAliasChildHints = nil
	vm.staticMapPutPathHints = false
	vm.staticAliasDirectChildren = nil
}
func (vm *VM) invalidateStaticValueRefsForChange(previous, updated Value) {
	if vm.staticValueRefs == nil {
		return
	}
	vm.invalidateStaticValueRefs()
}
func valueHasRef(value Value, seen map[uint64]bool) bool {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return false
		}
		return true
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if valueHasRef(child, seen) {
				return true
			}
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			if valueHasRef(child, seen) {
				return true
			}
		}
		for _, child := range value.Coll.GetMapKeys() {
			if valueHasRef(child, seen) {
				return true
			}
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			if valueHasRef(child, seen) {
				return true
			}
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			if valueHasRef(child, seen) {
				return true
			}
		}
	}
	return false
}
func (vm *VM) collectStaticValueRefs() (map[uint64]bool, map[uint64]staticFieldRefSet) {
	if recorder := vm.perfRecorder; recorder != nil {
		started := time.Now()
		defer func() { recorder.recordStaticAliasCollectPerf(time.Since(started)) }()
	}
	var visits uint64
	var visitCounter *uint64
	if vm.perfRecorder != nil {
		visitCounter = &visits
		defer func() { vm.perfRecorder.recordStaticAliasRefScanVisits(visits) }()
	}
	refs := make(map[uint64]bool)
	fields := make(map[uint64]staticFieldRefSet)
	seen := make(map[uint64]bool)
	seenLocations := make(map[staticFieldRef]bool)
	for className, class := range vm.classEntriesNoLazy() {
		for fieldName, field := range class.StaticFields {
			location := canonicalStaticFieldLocationForClass(class, className, fieldName)
			if seenLocations[location] {
				continue
			}
			seenLocations[location] = true
			clearRefSeen(seen)
			collectStaticFieldValueRefsWithVisits(field.Value, refs, fields, location, seen, visitCounter)
		}
	}
	// Cache values are escaped roots just like statics. Enumerate only populated
	// partitions; nearly all VMs have no cache entries.
	for partition, entries := range vm.platformCache {
		for key, entry := range entries {
			clearRefSeen(seen)
			collectStaticFieldValueRefsWithVisits(entry.Value, refs, fields, staticFieldRef{ClassName: partition, FieldName: key}, seen, visitCounter)
		}
	}
	return refs, fields
}

func canonicalStaticFieldLocationForClass(class Class, fallbackClassName, fieldName string) staticFieldRef {
	className := runtimeClassName(class)
	if strings.TrimSpace(className) == "" {
		className = fallbackClassName
	}
	return staticFieldRef{ClassName: className, FieldName: fieldName}
}

func (vm *VM) canonicalStaticFieldLocation(location staticFieldRef) staticFieldRef {
	if vm == nil || strings.TrimSpace(location.ClassName) == "" {
		return location
	}
	class, ok := vm.classEntry(location.ClassName)
	if !ok {
		return location
	}
	return canonicalStaticFieldLocationForClass(class, location.ClassName, location.FieldName)
}

type aliasContainmentCacheKey struct {
	ValueRef     uint64
	ValueKind    ValueKind
	ValueType    string
	PreviousRef  uint64
	PreviousKind ValueKind
}

const aliasContainmentCacheMaxEntries = 16_384

// Keep tiny walks out of the epoch-bound miss cache. Maps count both values
// and separately stored keys; only containers above eight entries use it.
const aliasContainmentCacheMinEntries = 8

func (vm *VM) advanceAliasContainmentMutation() {
	if vm != nil {
		vm.clearNestedReceiverCache()
		vm.aliasContainmentMutationSeq++
	}
}

// aliasContainmentMutationLogSize bounds how many recent epoch bumps a cached
// miss can be carried across. It must be a power of two.
const aliasContainmentMutationLogSize = 8

// aliasContainmentMutation records that the epoch bump to `seq` was a
// mutation of List (ref) and nothing else.
type aliasContainmentMutation struct {
	seq uint64
	ref uint64
}

// noteListMutationEpoch logs an epoch bump caused only by a mutation of the
// List `updated`. A cached miss "V does not reach P" can be carried across such
// a bump when V provably does not reach the mutated List either, because the
// mutation then cannot change V. An epoch bump that is not logged here keeps
// the global invalidation.
func (vm *VM) noteListMutationEpoch(previous aliasSnapshot, updated Value, seqBefore uint64) {
	// A mutation that changes the List's identity is not logged: the bump
	// keeps the global invalidation.
	if vm == nil || updated.Ref == 0 || updated.Kind != ValueList || updated.Ref != previous.ref || vm.aliasContainmentMutationSeq != seqBefore+1 {
		return
	}
	seq := vm.aliasContainmentMutationSeq
	vm.aliasContainmentLog[seq&(aliasContainmentMutationLogSize-1)] = aliasContainmentMutation{seq: seq, ref: updated.Ref}
}

// aliasContainmentMissCurrent reports whether a cached miss is still valid. A
// miss stamped at an earlier epoch stays valid when every bump since then was
// a logged List mutation that either targeted the entry's own previous
// collection (V never reached it, so changing it cannot change V) or has its
// own valid miss entry for the same V (V does not reach the mutated List). A
// carried entry is re-stamped to the current epoch.
func (vm *VM) aliasContainmentMissCurrent(key aliasContainmentCacheKey, stamped uint64) bool {
	current := vm.aliasContainmentMutationSeq
	if stamped == current {
		return true
	}
	if vm.disableAliasMissCarry || stamped > current || current-stamped > aliasContainmentMutationLogSize {
		return false
	}
	for seq := stamped + 1; seq <= current; seq++ {
		entry := vm.aliasContainmentLog[seq&(aliasContainmentMutationLogSize-1)]
		if entry.seq != seq {
			return false
		}
		if entry.ref == key.PreviousRef && key.PreviousKind == ValueList {
			continue
		}
		other := key
		other.PreviousRef = entry.ref
		other.PreviousKind = ValueList
		if vm.aliasContainmentCache[other] != seq {
			return false
		}
	}
	vm.aliasContainmentCache[key] = current
	return true
}

// followFixedSearchResults keeps the Ids of Test.setFixedSearchResults in step
// with the list that the test gave.
func (vm *VM) followFixedSearchResults(list Value) {
	if list.Ref != 0 && list.Ref == vm.fixedSearchResultsRef && list.Kind == ValueList {
		vm.fixedSearchResults = append(vm.fixedSearchResults[:0:0], list.Coll.GetList()...)
	}
}

func (vm *VM) recordCollectionMutation(ref uint64, updated ...Value) {
	if vm == nil {
		return
	}
	vm.invalidateFlatObjectAliasIndexes(ref)
	vm.invalidateNestedReceiverCache(ref, updated...)
	vm.aliasContainmentMutationSeq++
	if ref == 0 {
		return
	}
	vm.rememberCollectionMutationRef(ref)
	if len(updated) > 0 {
		for a := vm.flowAttempt; a != nil; a = a.outer {
			if a.statics != nil {
				a.statics.noteCollection(updated[0])
			}
		}
		vm.followFixedSearchResults(updated[0])
	}
	recorder := vm.perfRecorder
	if recorder != nil {
		recorder.recordScopeAliasMutationEpoch(vm.collectionMutationSeq)
	}
	if len(vm.aliasContainmentCache) > aliasContainmentCacheMaxEntries {
		if recorder != nil {
			recorder.recordScopeAliasContainmentCacheClear(len(vm.aliasContainmentCache))
		}
		clear(vm.aliasContainmentCache)
	}
}

const aliasScalarPrefixMin = 200

func scalarAliasWalkValue(value Value, previous aliasSnapshot) bool {
	if value.Ref != 0 || previous.ref == 0 {
		return false
	}
	switch value.Kind {
	case ValueNull, ValueInt, ValueDecimal, ValueBool, ValueString:
		return true
	default:
		return false
	}
}

func scalarAliasPrefixLength(values []Value, previous aliasSnapshot) int {
	if len(values) < aliasScalarPrefixMin {
		return 0
	}
	for i, value := range values {
		if !scalarAliasWalkValue(value, previous) {
			if i >= aliasScalarPrefixMin {
				return i
			}
			return 0
		}
	}
	return len(values)
}

func (vm *VM) valueContainsAliasRefCached(value Value, previous aliasSnapshot, seen map[uint64]bool) bool {
	if !previous.valid() {
		return false
	}
	var cacheKey aliasContainmentCacheKey
	cacheable := false
	if value.Ref != 0 {
		if value.Ref == previous.ref && value.Kind == previous.kind {
			return true
		}
		if seen[value.Ref] {
			return false
		}
		seen[value.Ref] = true
		if cacheableAliasContainmentValue(value) {
			cacheable = true
			cacheKey = aliasContainmentCacheKey{
				ValueRef:     value.Ref,
				ValueKind:    value.Kind,
				ValueType:    firstAliasContainmentType(value),
				PreviousRef:  previous.ref,
				PreviousKind: previous.kind,
			}
			if vm != nil && vm.aliasContainmentCache != nil {
				if mutationSeq, ok := vm.aliasContainmentCache[cacheKey]; ok && vm.aliasContainmentMissCurrent(cacheKey, mutationSeq) {
					return false
				}
			}
		}
	}
	if vm.valueCannotContainAliasRef(value, previous.ref, previous.kind) {
		if cacheable {
			vm.rememberAliasContainmentMiss(cacheKey)
		}
		return false
	}
	found := false
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if scalarAliasWalkValue(child, previous) {
				continue
			}
			if previous.kind == ValueObject && mutableCollectionKind(child.Kind) && valueDeclaredTypesCannotContainAliasKind(child, previous.kind) {
				continue
			}
			if vm.valueContainsAliasRefCached(child, previous, seen) {
				found = true
				break
			}
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			if vm.valueContainsAliasRefCached(child, previous, seen) {
				found = true
				break
			}
		}
		if !found {
			for _, child := range value.Coll.GetMapKeys() {
				if vm.valueContainsAliasRefCached(child, previous, seen) {
					found = true
					break
				}
			}
		}
	case ValueList:
		for _, child := range value.Coll.GetList()[scalarAliasPrefixLength(value.Coll.GetList(), previous):] {
			if vm.valueContainsAliasRefCached(child, previous, seen) {
				found = true
				break
			}
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet()[scalarAliasPrefixLength(value.Coll.GetSet(), previous):] {
			if vm.valueContainsAliasRefCached(child, previous, seen) {
				found = true
				break
			}
		}
	}
	if cacheable && !found {
		vm.rememberAliasContainmentMiss(cacheKey)
	}
	return found
}

func (vm *VM) valueContainsAliasRefCachedWithProbe(value Value, previous aliasSnapshot, seen map[uint64]bool, probe *scopeAliasProbe) bool {
	if probe != nil {
		probe.recursiveVisits++
	}
	if !previous.valid() {
		return false
	}
	var cacheKey aliasContainmentCacheKey
	cacheable := false
	if value.Ref != 0 {
		if value.Ref == previous.ref && value.Kind == previous.kind {
			return true
		}
		if seen[value.Ref] {
			return false
		}
		seen[value.Ref] = true
		if cacheableAliasContainmentValue(value) {
			cacheable = true
			cacheKey = aliasContainmentCacheKey{
				ValueRef:     value.Ref,
				ValueKind:    value.Kind,
				ValueType:    firstAliasContainmentType(value),
				PreviousRef:  previous.ref,
				PreviousKind: previous.kind,
			}
			if vm != nil && vm.aliasContainmentCache != nil {
				if mutationSeq, ok := vm.aliasContainmentCache[cacheKey]; ok && vm.aliasContainmentMissCurrent(cacheKey, mutationSeq) {
					if probe != nil {
						probe.containmentCacheHits++
					}
					return false
				}
			}
			if probe != nil {
				probe.containmentCacheMisses++
			}
		}
	}
	if vm.valueCannotContainAliasRef(value, previous.ref, previous.kind) {
		if cacheable {
			vm.rememberAliasContainmentMiss(cacheKey)
		}
		return false
	}
	found := false
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if scalarAliasWalkValue(child, previous) {
				continue
			}
			if previous.kind == ValueObject && mutableCollectionKind(child.Kind) && valueDeclaredTypesCannotContainAliasKind(child, previous.kind) {
				continue
			}
			if vm.valueContainsAliasRefCachedWithProbe(child, previous, seen, probe) {
				found = true
				break
			}
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			if vm.valueContainsAliasRefCachedWithProbe(child, previous, seen, probe) {
				found = true
				break
			}
		}
		if !found {
			for _, child := range value.Coll.GetMapKeys() {
				if vm.valueContainsAliasRefCachedWithProbe(child, previous, seen, probe) {
					found = true
					break
				}
			}
		}
	case ValueList:
		for _, child := range value.Coll.GetList()[scalarAliasPrefixLength(value.Coll.GetList(), previous):] {
			if vm.valueContainsAliasRefCachedWithProbe(child, previous, seen, probe) {
				found = true
				break
			}
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet()[scalarAliasPrefixLength(value.Coll.GetSet(), previous):] {
			if vm.valueContainsAliasRefCachedWithProbe(child, previous, seen, probe) {
				found = true
				break
			}
		}
	}
	if cacheable && !found {
		vm.rememberAliasContainmentMiss(cacheKey)
	}
	return found
}

func firstAliasContainmentType(value Value) string {
	if strings.TrimSpace(value.Type) != "" {
		return value.Type
	}
	if strings.TrimSpace(value.Static) != "" {
		return value.Static
	}
	return value.Runtime
}

func (vm *VM) rememberAliasContainmentMiss(key aliasContainmentCacheKey) {
	if vm == nil || key.ValueRef == 0 || key.PreviousRef == 0 {
		return
	}
	if strings.TrimSpace(key.ValueType) == "" {
		return
	}
	if vm.aliasContainmentCache == nil {
		vm.aliasContainmentCache = make(map[aliasContainmentCacheKey]uint64)
	}
	if _, exists := vm.aliasContainmentCache[key]; !exists &&
		len(vm.aliasContainmentCache) >= aliasContainmentCacheMaxEntries {
		if recorder := vm.perfRecorder; recorder != nil {
			recorder.recordScopeAliasContainmentCacheClear(len(vm.aliasContainmentCache))
		}
		clear(vm.aliasContainmentCache)
	}
	vm.aliasContainmentCache[key] = vm.aliasContainmentMutationSeq
}

func cacheableAliasContainmentValue(value Value) bool {
	switch value.Kind {
	case ValueList:
		return len(value.Coll.GetList()) > aliasContainmentCacheMinEntries
	case ValueSet:
		return len(value.Coll.GetSet()) > aliasContainmentCacheMinEntries
	case ValueMap:
		return len(value.Coll.GetMap())+len(value.Coll.GetMapKeys()) > aliasContainmentCacheMinEntries
	default:
		return false
	}
}
func collectValueRefs(value Value, refs, seen map[uint64]bool) {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return
		}
		seen[value.Ref] = true
		refs[value.Ref] = true
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			collectValueRefs(child, refs, seen)
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			collectValueRefs(child, refs, seen)
		}
		for _, child := range value.Coll.GetMapKeys() {
			collectValueRefs(child, refs, seen)
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			collectValueRefs(child, refs, seen)
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			collectValueRefs(child, refs, seen)
		}
	}
}
func collectValueRefsInto(value Value, index *staticRefIdx, seen map[uint64]bool) {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return
		}
		seen[value.Ref] = true
		index.markKnown(value.Ref)
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			collectValueRefsInto(child, index, seen)
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			collectValueRefsInto(child, index, seen)
		}
		for _, child := range value.Coll.GetMapKeys() {
			collectValueRefsInto(child, index, seen)
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			collectValueRefsInto(child, index, seen)
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			collectValueRefsInto(child, index, seen)
		}
	}
}
func collectStaticFieldValueRefs(value Value, refs map[uint64]bool, fields map[uint64]staticFieldRefSet, location staticFieldRef, seen map[uint64]bool) {
	collectStaticFieldValueRefsWithVisits(value, refs, fields, location, seen, nil)
}
func collectStaticFieldValueRefsWithVisits(value Value, refs map[uint64]bool, fields map[uint64]staticFieldRefSet, location staticFieldRef, seen map[uint64]bool, visits *uint64) {
	index := staticRefIdx{refs: refs, fields: fields}
	collectStaticFieldValueRefsIdx(value, &index, location, seen, visits)
}
func collectStaticFieldValueRefsIdx(value Value, index *staticRefIdx, location staticFieldRef, seen map[uint64]bool, visits *uint64) {
	if visits != nil {
		*visits++
	}
	if value.Ref != 0 {
		if seen[value.Ref] {
			return
		}
		seen[value.Ref] = true
		index.add(value.Ref, location)
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			collectStaticFieldValueRefsIdx(child, index, location, seen, visits)
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			collectStaticFieldValueRefsIdx(child, index, location, seen, visits)
		}
		for _, child := range value.Coll.GetMapKeys() {
			collectStaticFieldValueRefsIdx(child, index, location, seen, visits)
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			collectStaticFieldValueRefsIdx(child, index, location, seen, visits)
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			collectStaticFieldValueRefsIdx(child, index, location, seen, visits)
		}
	}
}
func collectAdditionalStaticFieldValueRefs(value Value, refs map[uint64]bool, fields map[uint64]staticFieldRefSet, location staticFieldRef, seen map[uint64]bool, scanKnownChildren bool) {
	index := staticRefIdx{refs: refs, fields: fields}
	collectAdditionalStaticFieldValueRefsWithVisits(value, &index, location, seen, scanKnownChildren, nil, nil)
}
func collectAdditionalStaticFieldValueRefsWithVisits(value Value, index *staticRefIdx, location staticFieldRef, seen map[uint64]bool, scanKnownChildren bool, visits *uint64, record func(ref uint64, kind ValueKind)) {
	if visits != nil {
		*visits++
	}
	if value.Ref != 0 {
		if seen[value.Ref] {
			return
		}
		seen[value.Ref] = true
		knownInField := index.known(value.Ref) && index.locations(value.Ref).contains(location)
		if !knownInField {
			index.add(value.Ref, location)
			if record != nil {
				record(value.Ref, value.Kind)
			}
		} else if !scanKnownChildren {
			return
		}
	}
	// scalarOnlyCollectionChildren relies on this: only these kinds are walked.
	if !staticRefWalkDescends(value.Kind) {
		return
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			collectAdditionalStaticFieldValueRefsWithVisits(child, index, location, seen, false, visits, record)
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			collectAdditionalStaticFieldValueRefsWithVisits(child, index, location, seen, false, visits, record)
		}
		for _, child := range value.Coll.GetMapKeys() {
			collectAdditionalStaticFieldValueRefsWithVisits(child, index, location, seen, false, visits, record)
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			collectAdditionalStaticFieldValueRefsWithVisits(child, index, location, seen, false, visits, record)
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			collectAdditionalStaticFieldValueRefsWithVisits(child, index, location, seen, false, visits, record)
		}
	}
}

type staticFieldRefSet struct {
	single    staticFieldRef
	hasSingle bool
	many      map[staticFieldRef]struct{}
}

func (s *staticFieldRefSet) add(location staticFieldRef) {
	if s.hasSingle {
		if s.single == location {
			return
		}
		if s.many == nil {
			s.many = make(map[staticFieldRef]struct{}, 1)
		}
		s.many[location] = struct{}{}
		return
	}
	if len(s.many) == 0 {
		s.single = location
		s.hasSingle = true
		return
	}
	s.many[location] = struct{}{}
}

func (s *staticFieldRefSet) remove(location staticFieldRef) bool {
	if s.hasSingle && s.single == location {
		s.single = staticFieldRef{}
		s.hasSingle = false
		return true
	}
	if len(s.many) == 0 {
		return false
	}
	if _, ok := s.many[location]; !ok {
		return false
	}
	delete(s.many, location)
	if len(s.many) == 0 {
		s.many = nil
	}
	return true
}

func (s staticFieldRefSet) contains(location staticFieldRef) bool {
	if s.hasSingle && s.single == location {
		return true
	}
	if len(s.many) == 0 {
		return false
	}
	_, ok := s.many[location]
	return ok
}

func (s staticFieldRefSet) empty() bool {
	return !s.hasSingle && len(s.many) == 0
}

func (s staticFieldRefSet) len() int {
	n := len(s.many)
	if s.hasSingle {
		n++
	}
	return n
}

func (s staticFieldRefSet) forEach(fn func(staticFieldRef)) {
	if s.hasSingle {
		fn(s.single)
	}
	for location := range s.many {
		fn(location)
	}
}

func (s staticFieldRefSet) locations() []staticFieldRef {
	out := make([]staticFieldRef, 0, s.len())
	s.forEach(func(location staticFieldRef) {
		out = append(out, location)
	})
	return out
}

type staticAliasChildHintKind string

const (
	staticAliasDirectMapChildIndexMinChildren                           = 64
	staticAliasDirectListChildIndexMinChildren                          = 16
	staticAliasChildHintObjectField            staticAliasChildHintKind = "objectField"
	staticAliasChildHintMapValue               staticAliasChildHintKind = "mapValue"
	staticAliasChildHintMapKey                 staticAliasChildHintKind = "mapKey"
	staticAliasChildHintListIndex              staticAliasChildHintKind = "listIndex"
	staticAliasChildHintSetIndex               staticAliasChildHintKind = "setIndex"
	staticAliasChildHintObjectMapField         staticAliasChildHintKind = "objectMapField"
	staticAliasChildHintMapValueMapField       staticAliasChildHintKind = "mapValueMapField"
)

type staticAliasChildHintKey struct {
	Ref      uint64
	Kind     ValueKind
	Location staticFieldRef
}

type staticAliasChildHint struct {
	Kind      staticAliasChildHintKind
	Name      string
	Key       string
	Index     int
	RootRef   uint64
	ParentRef uint64
}

type staticAliasDirectChildKey struct {
	Ref  uint64
	Kind ValueKind
}

type staticAliasDirectChildIndex struct {
	RootRef    uint64
	RootKind   ValueKind
	ChildCount int
	Children   map[staticAliasDirectChildKey]staticAliasChildHint
}

func (vm *VM) staticAliasChildHintKey(previous aliasSnapshot, location staticFieldRef) staticAliasChildHintKey {
	return staticAliasChildHintKey{Ref: previous.ref, Kind: previous.kind, Location: location}
}

func (vm *VM) replaceStaticAliasUsingDirectChildIndex(value Value, location staticFieldRef, previous aliasSnapshot, updated Value) (Value, staticAliasChildHint, bool) {
	if vm == nil || !previous.valid() {
		return value, staticAliasChildHint{}, false
	}
	if value.Ref != 0 && value.Ref == previous.ref && value.Kind == previous.kind {
		// A top-level alias (for example a collection writeback) is replaced by
		// the caller's own fast path; building a child index here would only be
		// invalidated by that same writeback.
		return value, staticAliasChildHint{}, false
	}
	index, ok := vm.staticAliasDirectChildIndex(value, location)
	if !ok {
		return value, staticAliasChildHint{}, false
	}
	key := staticAliasDirectChildKey{Ref: previous.ref, Kind: previous.kind}
	hint, ok := index.Children[key]
	if !ok {
		return value, staticAliasChildHint{}, false
	}
	if hint.Kind == staticAliasChildHintMapKey && mapKeyTypeCannotContainAlias(value.Type, previous) {
		delete(index.Children, key)
		vm.staticAliasDirectChildren[location] = index
		return value, staticAliasChildHint{}, false
	}
	child, ok := staticAliasChildHintValue(value, hint)
	if !ok || child.Ref != previous.ref || child.Kind != previous.kind {
		delete(index.Children, key)
		vm.staticAliasDirectChildren[location] = index
		return value, staticAliasChildHint{}, false
	}
	if vm.perfRecorder != nil {
		vm.perfRecorder.recordStaticAliasDirectChildHit()
	}
	return replaceStaticAliasChildHintValue(value, hint, aliasReplacementKeepingSlotView(child, updated)), hint, true
}

func (vm *VM) staticAliasDirectChildIndex(value Value, location staticFieldRef) (staticAliasDirectChildIndex, bool) {
	childCount := staticAliasDirectChildCount(value)
	if childCount == 0 {
		return staticAliasDirectChildIndex{}, false
	}
	if vm.staticAliasDirectChildren != nil {
		if index, ok := vm.staticAliasDirectChildren[location]; ok &&
			index.RootRef == value.Ref &&
			index.RootKind == value.Kind &&
			index.ChildCount == childCount {
			return index, true
		}
	}
	index := staticAliasDirectChildIndex{
		RootRef:    value.Ref,
		RootKind:   value.Kind,
		ChildCount: childCount,
		Children:   make(map[staticAliasDirectChildKey]staticAliasChildHint),
	}
	duplicates := make(map[staticAliasDirectChildKey]bool)
	add := func(child Value, hint staticAliasChildHint) {
		if child.Ref == 0 {
			return
		}
		key := staticAliasDirectChildKey{Ref: child.Ref, Kind: child.Kind}
		if duplicates[key] {
			return
		}
		if _, exists := index.Children[key]; exists {
			delete(index.Children, key)
			duplicates[key] = true
			return
		}
		index.Children[key] = hint
	}
	switch value.Kind {
	case ValueObject:
		for name, child := range value.Fields {
			add(child, staticAliasChildHint{Kind: staticAliasChildHintObjectField, Name: name})
		}
	case ValueMap:
		for key, child := range value.Coll.GetMap() {
			add(child, staticAliasChildHint{Kind: staticAliasChildHintMapValue, Key: key})
		}
		for key, child := range value.Coll.GetMapKeys() {
			add(child, staticAliasChildHint{Kind: staticAliasChildHintMapKey, Key: key})
		}
	case ValueList:
		for i, child := range value.Coll.GetList() {
			add(child, staticAliasChildHint{Kind: staticAliasChildHintListIndex, Index: i})
		}
	case ValueSet:
		for i, child := range value.Coll.GetSet() {
			add(child, staticAliasChildHint{Kind: staticAliasChildHintSetIndex, Index: i})
		}
	default:
		return staticAliasDirectChildIndex{}, false
	}
	if vm.staticAliasDirectChildren == nil {
		vm.staticAliasDirectChildren = make(map[staticFieldRef]staticAliasDirectChildIndex)
	}
	vm.staticAliasDirectChildren[location] = index
	return index, true
}

func staticAliasDirectChildCount(value Value) int {
	switch value.Kind {
	case ValueObject:
		return len(value.Fields)
	case ValueMap:
		childCount := len(value.Coll.GetMap()) + len(value.Coll.GetMapKeys())
		if childCount < staticAliasDirectMapChildIndexMinChildren {
			return 0
		}
		return childCount
	case ValueList:
		// A growing static list (for example a log-entry buffer) otherwise deep-walks
		// every element on the first mutation of each appended child: O(N^2).
		if len(value.Coll.GetList()) < staticAliasDirectListChildIndexMinChildren {
			return 0
		}
		return len(value.Coll.GetList())
	case ValueSet:
		if len(value.Coll.GetSet()) < staticAliasDirectListChildIndexMinChildren {
			return 0
		}
		return len(value.Coll.GetSet())
	default:
		return 0
	}
}

func (vm *VM) rememberStaticAliasDirectChildHint(previous aliasSnapshot, updated Value, location staticFieldRef, hint staticAliasChildHint) {
	if vm == nil || !previous.valid() || vm.staticAliasDirectChildren == nil {
		return
	}
	if !staticAliasDirectChildHintKind(hint.Kind) {
		return
	}
	index, ok := vm.staticAliasDirectChildren[location]
	if !ok {
		return
	}
	previousKey := staticAliasDirectChildKey{Ref: previous.ref, Kind: previous.kind}
	if updated.Ref == 0 {
		delete(index.Children, previousKey)
		vm.staticAliasDirectChildren[location] = index
		return
	}
	updatedKey := staticAliasDirectChildKey{Ref: updated.Ref, Kind: updated.Kind}
	if updatedKey != previousKey {
		delete(vm.staticAliasDirectChildren, location)
		return
	}
	index.Children[updatedKey] = hint
	vm.staticAliasDirectChildren[location] = index
}

func staticAliasDirectChildHintKind(kind staticAliasChildHintKind) bool {
	switch kind {
	case staticAliasChildHintObjectField, staticAliasChildHintMapValue, staticAliasChildHintMapKey,
		staticAliasChildHintListIndex, staticAliasChildHintSetIndex:
		return true
	default:
		return false
	}
}

func (vm *VM) replaceStaticAliasUsingChildHint(value Value, location staticFieldRef, previous aliasSnapshot, updated Value) (Value, staticAliasChildHint, bool) {
	if vm == nil || len(vm.staticAliasChildHints) == 0 || !previous.valid() {
		return value, staticAliasChildHint{}, false
	}
	key := vm.staticAliasChildHintKey(previous, location)
	hint, ok := vm.staticAliasChildHints[key]
	if !ok {
		return value, staticAliasChildHint{}, false
	}
	child, ok := staticAliasChildHintValue(value, hint)
	if !ok {
		delete(vm.staticAliasChildHints, key)
		return value, staticAliasChildHint{}, false
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	if !vm.valueContainsAliasRef(child, previous.ref, previous.kind, seen) {
		delete(vm.staticAliasChildHints, key)
		return value, staticAliasChildHint{}, false
	}
	clearRefSeen(seen)
	replacedChild, changed := replaceAliasSnapshot(child, previous, updated, seen)
	if !changed {
		delete(vm.staticAliasChildHints, key)
		return value, staticAliasChildHint{}, false
	}
	if vm.perfRecorder != nil {
		vm.perfRecorder.recordStaticAliasChildHintHit()
	}
	return replaceStaticAliasChildHintValue(value, hint, replacedChild), hint, true
}

func (vm *VM) rememberStaticAliasChildHint(previous aliasSnapshot, updated Value, location staticFieldRef, hint staticAliasChildHint) {
	if vm == nil || !previous.valid() {
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	key := vm.staticAliasChildHintKey(previous, location)
	if !vm.valueContainsAliasRef(updated, previous.ref, previous.kind, seen) {
		if vm.staticAliasChildHints != nil {
			delete(vm.staticAliasChildHints, key)
		}
		return
	}
	vm.rememberStaticAliasChildHintEntry(key, hint)
}

func (vm *VM) forgetStaticAliasChildHintsInField(location staticFieldRef) {
	if vm == nil || len(vm.staticAliasChildHints) == 0 {
		return
	}
	for key := range vm.staticAliasChildHints {
		if key.Location == location {
			delete(vm.staticAliasChildHints, key)
		}
	}
}

func (vm *VM) forgetStaticAliasDirectChildrenInField(location staticFieldRef) {
	if vm == nil || len(vm.staticAliasDirectChildren) == 0 {
		return
	}
	delete(vm.staticAliasDirectChildren, location)
}

func staticAliasChildHintValue(value Value, hint staticAliasChildHint) (Value, bool) {
	switch hint.Kind {
	case staticAliasChildHintObjectField:
		if value.Kind != ValueObject || value.Fields == nil {
			return Value{}, false
		}
		child, ok := value.Fields[hint.Name]
		return child, ok
	case staticAliasChildHintMapValue:
		if value.Kind != ValueMap || value.Coll.GetMap() == nil {
			return Value{}, false
		}
		child, ok := value.Coll.GetMap()[hint.Key]
		return child, ok
	case staticAliasChildHintMapKey:
		if value.Kind != ValueMap || value.Coll.GetMapKeys() == nil {
			return Value{}, false
		}
		child, ok := value.Coll.GetMapKeys()[hint.Key]
		return child, ok
	case staticAliasChildHintListIndex:
		if value.Kind != ValueList || hint.Index < 0 || hint.Index >= len(value.Coll.GetList()) {
			return Value{}, false
		}
		return value.Coll.GetList()[hint.Index], true
	case staticAliasChildHintSetIndex:
		if value.Kind != ValueSet || hint.Index < 0 || hint.Index >= len(value.Coll.GetSet()) {
			return Value{}, false
		}
		return value.Coll.GetSet()[hint.Index], true
	default:
		return Value{}, false
	}
}

func replaceStaticAliasChildHintValue(value Value, hint staticAliasChildHint, child Value) Value {
	switch hint.Kind {
	case staticAliasChildHintObjectField:
		if value.Fields != nil {
			value.detachSharedFields()
			value.Fields[hint.Name] = child
		}
	case staticAliasChildHintMapValue:
		if value.Coll.GetMap() != nil {
			value.detachSharedEntries()
			value.Coll.GetMap()[hint.Key] = child
		}
	case staticAliasChildHintMapKey:
		if value.Coll.GetMapKeys() != nil {
			value.Coll.GetMapKeys()[hint.Key] = child
		}
	case staticAliasChildHintListIndex:
		if hint.Index >= 0 && hint.Index < len(value.Coll.GetList()) {
			value.Coll.GetList()[hint.Index] = child
		}
	case staticAliasChildHintSetIndex:
		if hint.Index >= 0 && hint.Index < len(value.Coll.GetSet()) {
			value.Coll.GetSet()[hint.Index] = child
		}
	}
	return value
}

func replaceAliasSnapshotWithStaticChildHint(value Value, previous aliasSnapshot, updated Value, seen map[uint64]bool) (Value, bool, staticAliasChildHint, bool) {
	if !previous.valid() {
		return value, false, staticAliasChildHint{}, false
	}
	if value.Ref != 0 && value.Ref == previous.ref && value.Kind == previous.kind {
		return aliasReplacementKeepingSlotView(value, updated), true, staticAliasChildHint{}, false
	}
	changedCount := 0
	var hint staticAliasChildHint
	recordHint := func(next staticAliasChildHint) {
		changedCount++
		if changedCount == 1 {
			hint = next
		}
	}
	switch value.Kind {
	case ValueObject:
		for name, child := range value.Fields {
			if valueCannotContainAliasRef(child, previous.ref, previous.kind) {
				continue
			}
			replaced, childChanged := replaceValueAliasRef(child, previous, updated, seen)
			if childChanged {
				value.detachSharedFields()
				value.Fields[name] = replaced
				recordHint(staticAliasChildHint{Kind: staticAliasChildHintObjectField, Name: name})
			}
		}
	case ValueMap:
		for key, child := range value.Coll.GetMap() {
			if valueCannotContainAliasRef(child, previous.ref, previous.kind) {
				continue
			}
			replaced, childChanged := replaceValueAliasRef(child, previous, updated, seen)
			if childChanged {
				value.detachSharedEntries()
				value.Coll.GetMap()[key] = replaced
				recordHint(staticAliasChildHint{Kind: staticAliasChildHintMapValue, Key: key})
			}
		}
		if !mapKeyTypeCannotContainAlias(value.Type, previous) {
			for key, child := range value.Coll.GetMapKeys() {
				if valueCannotContainAliasRef(child, previous.ref, previous.kind) {
					continue
				}
				replaced, childChanged := replaceValueAliasRef(child, previous, updated, seen)
				if childChanged {
					value.Coll.GetMapKeys()[key] = replaced
					recordHint(staticAliasChildHint{Kind: staticAliasChildHintMapKey, Key: key})
				}
			}
		}
	case ValueList:
		if listCannotContainAliasRef(value.Coll.GetList(), previous.ref, previous.kind) {
			return value, false, staticAliasChildHint{}, false
		}
		for i, child := range value.Coll.GetList() {
			replaced, childChanged := replaceValueAliasRef(child, previous, updated, seen)
			if childChanged {
				value.Coll.GetList()[i] = replaced
				recordHint(staticAliasChildHint{Kind: staticAliasChildHintListIndex, Index: i})
			}
		}
	case ValueSet:
		if listCannotContainAliasRef(value.Coll.GetSet(), previous.ref, previous.kind) {
			return value, false, staticAliasChildHint{}, false
		}
		for i, child := range value.Coll.GetSet() {
			replaced, childChanged := replaceValueAliasRef(child, previous, updated, seen)
			if childChanged {
				value.Coll.GetSet()[i] = replaced
				recordHint(staticAliasChildHint{Kind: staticAliasChildHintSetIndex, Index: i})
			}
		}
	default:
		replaced, changed := replaceAliasSnapshot(value, previous, updated, seen)
		return replaced, changed, staticAliasChildHint{}, false
	}
	return value, changedCount > 0, hint, changedCount == 1
}

func sameStaticCollectionWriteback(previous, value Value) bool {
	return previous.Ref != 0 &&
		previous.Ref == value.Ref &&
		previous.Kind == value.Kind &&
		mutableCollectionKind(value.Kind) &&
		len(previous.Fields) == 0 &&
		len(value.Fields) == 0
}

func sameStaticCollectionRefSurface(previous, value Value) bool {
	if previous.Ref == 0 || previous.Ref != value.Ref || previous.Kind != value.Kind || !mutableCollectionKind(value.Kind) {
		return false
	}
	switch value.Kind {
	case ValueList:
		if len(previous.Coll.GetList()) != len(value.Coll.GetList()) {
			return false
		}
		for i := range value.Coll.GetList() {
			if !sameAliasRefKind(previous.Coll.GetList()[i], value.Coll.GetList()[i]) {
				return false
			}
		}
		return true
	case ValueSet:
		if !sameSetInsertionHistory(previous, value) {
			return false
		}
		for i := range value.Coll.GetSet() {
			if !sameAliasRefKind(previous.Coll.GetSet()[i], value.Coll.GetSet()[i]) {
				return false
			}
		}
		return true
	case ValueMap:
		if len(previous.Coll.GetMap()) != len(value.Coll.GetMap()) || len(previous.Coll.GetMapKeys()) != len(value.Coll.GetMapKeys()) {
			return false
		}
		for key, child := range value.Coll.GetMap() {
			previousChild, ok := previous.Coll.GetMap()[key]
			if !ok || !sameAliasRefKind(previousChild, child) {
				return false
			}
		}
		for key, child := range value.Coll.GetMapKeys() {
			previousChild, ok := previous.Coll.GetMapKeys()[key]
			if !ok || !sameAliasRefKind(previousChild, child) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func sameAliasRefKind(left, right Value) bool {
	return left.Ref == right.Ref && left.Kind == right.Kind
}

func replaceCollectionAlias(value, previous, updated Value, seen map[uint64]bool) (Value, bool) {
	return replaceValueAlias(value, previous, updated, seen)
}
func replaceValueAlias(value, previous, updated Value, seen map[uint64]bool) (Value, bool) {
	if previous.Ref == 0 {
		return value, false
	}
	return replaceValueAliasRef(value, snapshotAlias(previous), updated, seen)
}

// aliasReplacementKeepingSlotView stores the updated reference in the slot of
// the value it replaces without changing that slot's declared type view. The
// updated value carries the view of the variable that was mutated, which can
// be a supertype of the field or element it is written back into.
func aliasReplacementKeepingSlotView(slot, updated Value) Value {
	if slot.Kind == ValueObject && updated.Kind == ValueObject {
		if slot.Static != "" && slot.Static != updated.Static {
			updated.Static = slot.Static
		}
		updated.inventoryDisplayName = slot.inventoryDisplayName
	}
	return updated
}

func replaceAliasSnapshot(value Value, previous aliasSnapshot, updated Value, seen map[uint64]bool) (Value, bool) {
	if !previous.valid() {
		return value, false
	}
	return replaceValueAliasRef(value, previous, updated, seen)
}
func replaceValueAliasRef(value Value, previous aliasSnapshot, updated Value, seen map[uint64]bool) (Value, bool) {
	return replaceValueAliasRefWithCache(nil, value, previous, updated, seen)
}
func replaceValueAliasRefWithCache(vm *VM, value Value, previous aliasSnapshot, updated Value, seen map[uint64]bool) (Value, bool) {
	return replaceValueAliasRefWithMissCache(vm, value, previous, updated, seen, true)
}
func replaceValueAliasRefWithMissCache(vm *VM, value Value, previous aliasSnapshot, updated Value, seen map[uint64]bool, useMissCache bool) (Value, bool) {
	if value.Ref != 0 {
		if value.Ref == previous.ref && value.Kind == previous.kind {
			return aliasReplacementKeepingSlotView(value, updated), true
		}
		if seen[value.Ref] {
			return value, false
		}
		seen[value.Ref] = true
		// The preceding containment walk already proved these branches absent.
		// Reuse only its existing epoch-valid negative entries; do not retain
		// new misses or weaken invalidation while applying an alias update.
		if useMissCache && vm != nil && cacheableAliasContainmentValue(value) {
			key := aliasContainmentCacheKey{ValueRef: value.Ref, ValueKind: value.Kind,
				ValueType: firstAliasContainmentType(value), PreviousRef: previous.ref, PreviousKind: previous.kind}
			if seq, ok := vm.aliasContainmentCache[key]; ok && vm.aliasContainmentMissCurrent(key, seq) {
				return value, false
			}
		}
	}
	if vm != nil && vm.valueCannotContainAliasRef(value, previous.ref, previous.kind) {
		return value, false
	}
	changed := false
	switch value.Kind {
	case ValueObject:
		for name, child := range value.Fields {
			if scalarAliasWalkValue(child, previous) {
				continue
			}
			if vm.valueCannotContainAliasRef(child, previous.ref, previous.kind) {
				continue
			}
			replaced, childChanged := replaceValueAliasRefWithMissCache(vm, child, previous, updated, seen, useMissCache)
			if childChanged {
				value.detachSharedFields()
				value.Fields[name] = replaced
				changed = true
			}
		}
	case ValueMap:
		for key, child := range value.Coll.GetMap() {
			if vm.valueCannotContainAliasRef(child, previous.ref, previous.kind) {
				continue
			}
			replaced, childChanged := replaceValueAliasRefWithMissCache(vm, child, previous, updated, seen, useMissCache)
			if childChanged {
				value.detachSharedEntries()
				value.Coll.GetMap()[key] = replaced
				changed = true
			}
		}
		if mapKeyTypeCannotContainAlias(value.Type, previous) {
			return value, changed
		}
		for key, child := range value.Coll.GetMapKeys() {
			if vm.valueCannotContainAliasRef(child, previous.ref, previous.kind) {
				continue
			}
			replaced, childChanged := replaceValueAliasRefWithMissCache(vm, child, previous, updated, seen, useMissCache)
			if childChanged {
				value.Coll.GetMapKeys()[key] = replaced
				changed = true
			}
		}
	case ValueList:
		if vm.listCannotContainAliasRef(value.Coll.GetList(), previous.ref, previous.kind) {
			return value, false
		}
		for i := scalarAliasPrefixLength(value.Coll.GetList(), previous); i < len(value.Coll.GetList()); i++ {
			child := value.Coll.GetList()[i]
			replaced, childChanged := replaceValueAliasRefWithMissCache(vm, child, previous, updated, seen, useMissCache)
			if childChanged {
				value.Coll.GetList()[i] = replaced
				changed = true
			}
		}
	case ValueSet:
		if vm.listCannotContainAliasRef(value.Coll.GetSet(), previous.ref, previous.kind) {
			return value, false
		}
		for i := scalarAliasPrefixLength(value.Coll.GetSet(), previous); i < len(value.Coll.GetSet()); i++ {
			child := value.Coll.GetSet()[i]
			replaced, childChanged := replaceValueAliasRefWithMissCache(vm, child, previous, updated, seen, useMissCache)
			if childChanged {
				value.Coll.GetSet()[i] = replaced
				changed = true
			}
		}
	}
	return value, changed
}
func valueContainsAliasRef(value Value, previousRef uint64, previousKind ValueKind, seen map[uint64]bool) bool {
	return (*VM)(nil).valueContainsAliasRef(value, previousRef, previousKind, seen)
}
func (vm *VM) valueContainsAliasRef(value Value, previousRef uint64, previousKind ValueKind, seen map[uint64]bool) bool {
	if previousRef == 0 {
		return false
	}
	if value.Ref != 0 {
		if value.Ref == previousRef && value.Kind == previousKind {
			return true
		}
		if seen[value.Ref] {
			return false
		}
		seen[value.Ref] = true
	}
	if vm != nil && vm.valueCannotContainAliasRef(value, previousRef, previousKind) {
		return false
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			switch child.Kind {
			case ValueNull, ValueInt, ValueDecimal, ValueBool, ValueString:
				continue
			}
			if vm.valueCannotContainAliasRef(child, previousRef, previousKind) {
				continue
			}
			if vm.valueContainsAliasRef(child, previousRef, previousKind, seen) {
				return true
			}
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			if vm.valueCannotContainAliasRef(child, previousRef, previousKind) {
				continue
			}
			if vm.valueContainsAliasRef(child, previousRef, previousKind, seen) {
				return true
			}
		}
		if mapKeyTypeCannotContainAlias(value.Type, aliasSnapshot{ref: previousRef, kind: previousKind}) {
			return false
		}
		for _, child := range value.Coll.GetMapKeys() {
			if vm.valueCannotContainAliasRef(child, previousRef, previousKind) {
				continue
			}
			if vm.valueContainsAliasRef(child, previousRef, previousKind, seen) {
				return true
			}
		}
	case ValueList:
		if vm.listCannotContainAliasRef(value.Coll.GetList(), previousRef, previousKind) {
			return false
		}
		for _, child := range value.Coll.GetList() {
			if vm.valueContainsAliasRef(child, previousRef, previousKind, seen) {
				return true
			}
		}
	case ValueSet:
		if vm.listCannotContainAliasRef(value.Coll.GetSet(), previousRef, previousKind) {
			return false
		}
		for _, child := range value.Coll.GetSet() {
			if vm.valueContainsAliasRef(child, previousRef, previousKind, seen) {
				return true
			}
		}
	}
	return false
}
func listCannotContainObjectRef(values []Value, previousRef uint64) bool {
	return listCannotContainAliasRef(values, previousRef, ValueObject)
}
func listCannotContainAliasRef(values []Value, previousRef uint64, previousKind ValueKind) bool {
	return (*VM)(nil).listCannotContainAliasRef(values, previousRef, previousKind)
}
func (vm *VM) listCannotContainAliasRef(values []Value, previousRef uint64, previousKind ValueKind) bool {
	if previousRef == 0 || len(values) == 0 {
		return false
	}
	for _, value := range values {
		if vm.valueCannotContainAliasRef(value, previousRef, previousKind) {
			continue
		}
		if value.Kind != previousKind || value.Ref == 0 {
			return false
		}
		if value.Ref == previousRef {
			return false
		}
		// A different collection ref can still contain the target collection.
		// The checks above exclude scalar/empty branches; leave remaining
		// containers to the recursive alias walk, including nested lists.
		if mutableCollectionKind(value.Kind) {
			return false
		}
	}
	if previousKind == ValueObject {
		// A different object ref can still hold the target in its fields.
		// Prove those fields empty of aliases only after ruling out direct
		// matches, so the common list-of-records hit needs no extra field scan.
		for _, value := range values {
			if value.Kind == ValueObject && len(value.Fields) != 0 &&
				!objectFieldsCannotContainAliasRef(value.Fields, previousRef, previousKind) {
				return false
			}
		}
	}
	return true
}
func objectFieldsCannotContainObjectRef(fields map[string]Value, previousRef uint64) bool {
	return objectFieldsCannotContainAliasRef(fields, previousRef, ValueObject)
}
func objectFieldsCannotContainAliasRef(fields map[string]Value, previousRef uint64, previousKind ValueKind) bool {
	if previousRef == 0 || len(fields) == 0 {
		return false
	}
	for _, value := range fields {
		if !valueCannotContainAliasRef(value, previousRef, previousKind) {
			return false
		}
	}
	return true
}
func mapCannotContainObjectRef(value Value, previousRef uint64) bool {
	return mapCannotContainAliasRef(value, previousRef, ValueObject)
}
func mapCannotContainAliasRef(value Value, previousRef uint64, previousKind ValueKind) bool {
	if previousRef == 0 || len(value.Coll.GetMap())+len(value.Coll.GetMapKeys()) == 0 {
		return false
	}
	for _, child := range value.Coll.GetMap() {
		if !valueCannotContainAliasRef(child, previousRef, previousKind) {
			return false
		}
	}
	for _, child := range value.Coll.GetMapKeys() {
		if !valueCannotContainAliasRef(child, previousRef, previousKind) {
			return false
		}
	}
	return true
}
func mapKeyTypeCannotContainAlias(mapType string, previous aliasSnapshot) bool {
	switch previous.kind {
	case ValueObject:
	case ValueList, ValueSet, ValueMap:
	default:
		return false
	}
	typeName := ""
	if previous.kind == ValueObject {
		typeName = strings.TrimSpace(previous.typeName)
	}
	cacheKey := mapKeyAliasKindCacheKey{MapType: mapType, Kind: previous.kind, TypeName: typeName}
	if cached, ok := mapKeyAliasKindCache.Load(cacheKey); ok {
		return cached.(bool)
	}
	mapType = strings.TrimSpace(mapType)
	keyType, _, ok := mapTypeArgs(mapType)
	if !ok {
		mapKeyAliasKindCache.Store(cacheKey, false)
		return false
	}
	out := !declaredTypeCanContainAlias(keyType, previous)
	mapKeyAliasKindCache.Store(cacheKey, out)
	return out
}
func declaredTypeCanContainAlias(typeName string, previous aliasSnapshot) bool {
	if previous.kind == ValueObject {
		return declaredTypeCanContainObjectAlias(typeName, previous.typeName)
	}
	return declaredTypeCanContainAliasKind(typeName, previous.kind)
}
func declaredTypeCanContainAliasKind(typeName string, kind ValueKind) bool {
	typeName = strings.TrimSpace(typeName)
	if rest, ok := stripLeadingSystemNamespace(typeName); ok {
		typeName = rest
	}
	if typeName == "" || strings.EqualFold(typeName, "Object") || strings.EqualFold(typeName, "sObject") {
		return true
	}
	switch kind {
	case ValueObject:
		// Unlike collection targets, object targets must keep Type, Schema
		// values, and every unknown class or type variable conservative.
		switch strings.ToLower(typeName) {
		case "string", "boolean", "integer", "long", "double", "decimal", "id", "date", "datetime", "time", "blob":
			return false
		}
		return declaredCollectionTypeCanContainObjectAlias(typeName)
	case ValueList, ValueSet, ValueMap:
	default:
		return true
	}
	if collectionKindMatchesType(kind, typeName) {
		return true
	}
	if elementType, ok := collectionElementType(typeName); ok {
		return declaredTypeCanContainAliasKind(elementType, kind)
	}
	if keyType, valueType, ok := mapTypeArgs(typeName); ok {
		return declaredTypeCanContainAliasKind(keyType, kind) || declaredTypeCanContainAliasKind(valueType, kind)
	}
	return !scalarTypeCannotContainCollectionAlias(typeName)
}

func declaredCollectionTypeCanContainObjectAlias(typeName string) bool {
	typeName = strings.TrimSpace(typeName)
	if rest, ok := stripLeadingSystemNamespace(typeName); ok {
		typeName = rest
	}
	if strings.HasSuffix(typeName, "[]") {
		return declaredTypeCanContainAliasKind(strings.TrimSuffix(typeName, "[]"), ValueObject)
	}
	open := strings.IndexByte(typeName, '<')
	if open < 0 {
		return true
	}
	// The argument helpers alone accept arbitrary generic bases. Only these
	// collection types prove that scalar-only arguments exclude object aliases.
	switch strings.ToLower(strings.TrimSpace(typeName[:open])) {
	case "list", "set":
		if elementType, ok := collectionElementType(typeName); ok {
			return declaredTypeCanContainAliasKind(elementType, ValueObject)
		}
	case "map":
		if keyType, valueType, ok := mapTypeArgs(typeName); ok {
			return declaredTypeCanContainAliasKind(keyType, ValueObject) || declaredTypeCanContainAliasKind(valueType, ValueObject)
		}
	}
	return true
}
func declaredTypeCanContainObjectAlias(typeName, previousType string) bool {
	typeName = strings.TrimSpace(typeName)
	previousType = strings.TrimSpace(previousType)
	if rest, ok := stripLeadingSystemNamespace(typeName); ok {
		typeName = rest
	}
	if rest, ok := stripLeadingSystemNamespace(previousType); ok {
		previousType = rest
	}
	if typeName == "" || previousType == "" || strings.EqualFold(typeName, "Object") || strings.EqualFold(typeName, "sObject") {
		return true
	}
	if strings.EqualFold(typeName, previousType) {
		return true
	}
	if elementType, ok := collectionElementType(typeName); ok {
		return declaredTypeCanContainObjectAlias(elementType, previousType)
	}
	if keyType, valueType, ok := mapTypeArgs(typeName); ok {
		return declaredTypeCanContainObjectAlias(keyType, previousType) || declaredTypeCanContainObjectAlias(valueType, previousType)
	}
	if scalarTypeCannotContainCollectionAlias(typeName) {
		return false
	}
	return true
}
func collectionKindMatchesType(kind ValueKind, typeName string) bool {
	switch kind {
	case ValueList:
		return collectionBase(typeName) == "List"
	case ValueSet:
		return collectionBase(typeName) == "Set"
	case ValueMap:
		return isMapType(typeName)
	default:
		return false
	}
}
func scalarTypeCannotContainCollectionAlias(typeName string) bool {
	typeName = strings.TrimSpace(typeName)
	if rest, ok := stripLeadingSystemNamespace(typeName); ok {
		typeName = rest
	}
	var buf asciiLowerBuffer
	switch string(buf.lower(typeName)) {
	case "blob", "boolean", "bool", "currency", "date", "datetime", "decimal", "double", "id", "integer", "int", "long", "string", "time", "type", "url", "uuid":
		return true
	case "schema.fieldset":
		// FieldSet.getFields retains a mutable member list on this instance.
		return false
	}
	return strings.HasPrefix(typeName, "Schema.")
}
func valueCannotContainObjectRef(value Value, previousRef uint64) bool {
	return valueCannotContainAliasRef(value, previousRef, ValueObject)
}
func valueCannotContainAliasRef(value Value, previousRef uint64, previousKind ValueKind) bool {
	if value.Ref == previousRef && value.Kind == previousKind {
		return false
	}
	switch value.Kind {
	case ValueNull, ValueInt, ValueDecimal, ValueBool, ValueString:
		return true
	}
	if (previousKind != ValueObject || mutableCollectionKind(value.Kind)) && valueDeclaredTypesCannotContainAliasKind(value, previousKind) {
		return true
	}
	if mutableCollectionKind(value.Kind) && mutableCollectionKind(previousKind) && valueDeclaredElementsCannotContainAliasKind(value, previousKind) {
		return true
	}
	switch value.Kind {
	case ValueObject:
		return value.Ref != previousRef && (len(value.Fields) == 0 || platformTokenReader(value))
	case ValueList:
		return value.Ref != previousRef && len(value.Coll.GetList()) == 0
	case ValueSet:
		return value.Ref != previousRef && len(value.Coll.GetSet()) == 0
	case ValueMap:
		return value.Ref != previousRef && len(value.Coll.GetMap())+len(value.Coll.GetMapKeys()) == 0
	default:
		return false
	}
}

// valueDeclaredElementsCannotContainAliasKind is for a collection already known
// not to be the alias itself. Its own kind then proves nothing: a List<String>
// cannot hold another List, however many strings it has. Every declared name
// has to agree, and a platform marker such as the one on the global describe
// map counts as the scalar it is.
func valueDeclaredElementsCannotContainAliasKind(value Value, previousKind ValueKind) bool {
	sawCollection := false
	for _, name := range [...]string{value.Type, value.Static, value.Runtime} {
		if name == "" {
			continue
		}
		switch declaredElementsAliasVerdict(name, previousKind) {
		case aliasElementsFree:
			sawCollection = true
		case aliasMarker:
		default:
			return false
		}
	}
	return sawCollection
}

type aliasElementVerdict uint8

const (
	aliasElementsUnknown aliasElementVerdict = iota
	aliasElementsFree                        // a collection whose elements cannot hold the kind
	aliasMarker                              // not a collection type, and nothing that could hold one
)

// Verdicts for List, Set and Map targets, by exact type spelling.
var declaredElementAliasCaches [3]sync.Map

func declaredElementsAliasVerdict(typeName string, kind ValueKind) aliasElementVerdict {
	var cache *sync.Map
	switch kind {
	case ValueList:
		cache = &declaredElementAliasCaches[0]
	case ValueSet:
		cache = &declaredElementAliasCaches[1]
	case ValueMap:
		cache = &declaredElementAliasCaches[2]
	default:
		return aliasElementsUnknown
	}
	if cached, ok := cache.Load(typeName); ok {
		return cached.(aliasElementVerdict)
	}
	verdict := aliasElementsUnknown
	name := strings.TrimSpace(typeName)
	if rest, ok := stripLeadingSystemNamespace(name); ok {
		name = rest
	}
	if element, ok := strings.CutSuffix(name, "[]"); ok {
		if !declaredTypeCanContainAliasKind(element, kind) {
			verdict = aliasElementsFree
		}
	} else if base := collectionBase(name); base == "List" || base == "Set" {
		if element, ok := collectionElementType(name); ok && !declaredTypeCanContainAliasKind(element, kind) {
			verdict = aliasElementsFree
		}
	} else if isMapType(name) {
		if key, item, ok := mapTypeArgs(name); ok && !declaredTypeCanContainAliasKind(key, kind) && !declaredTypeCanContainAliasKind(item, kind) {
			verdict = aliasElementsFree
		}
	} else if scalarTypeCannotContainCollectionAlias(name) {
		verdict = aliasMarker
	}
	cache.Store(typeName, verdict)
	return verdict
}

// platformTokenReader reports a reader over parsed text. Its token graph is
// built from that text and handed out as scalars, so no Apex collection or
// object can be reached through it, however many tokens it holds.
func platformTokenReader(value Value) bool {
	return !value.classInstance && (value.Type == "XmlStreamReader" || value.Type == "JSONParser")
}

func valueDeclaredTypesCannotContainAliasKind(value Value, previousKind ValueKind) bool {
	switch previousKind {
	case ValueObject:
		if !mutableCollectionKind(value.Kind) {
			return false
		}
	case ValueList, ValueSet, ValueMap:
	default:
		return false
	}
	sawType := false
	sawType, canContain := declaredValueTypeCanContainAliasKind(value.Type, previousKind, sawType)
	if canContain {
		return false
	}
	sawType, canContain = declaredValueTypeCanContainAliasKind(value.Static, previousKind, sawType)
	if canContain {
		return false
	}
	sawType, canContain = declaredValueTypeCanContainAliasKind(value.Runtime, previousKind, sawType)
	return sawType && !canContain
}

func declaredValueTypeCanContainAliasKind(typeName string, previousKind ValueKind, sawType bool) (bool, bool) {
	if typeName == "" {
		return sawType, false
	}
	var cache *sync.Map
	switch previousKind {
	case ValueObject:
		cache = &declaredAliasKindCaches[0]
	case ValueList:
		cache = &declaredAliasKindCaches[1]
	case ValueSet:
		cache = &declaredAliasKindCaches[2]
	case ValueMap:
		cache = &declaredAliasKindCaches[3]
	}
	if cache != nil {
		if cached, ok := cache.Load(typeName); ok {
			return true, cached.(bool)
		}
	}
	if strings.TrimSpace(typeName) == "" {
		return sawType, false
	}
	var canContain bool
	if previousKind == ValueObject {
		canContain = declaredCollectionTypeCanContainObjectAlias(typeName)
	} else {
		canContain = declaredTypeCanContainAliasKind(typeName, previousKind)
	}
	if cache != nil {
		cache.Store(typeName, canContain)
	}
	return true, canContain
}
func collectionAliasMatch(left, right Value) bool {
	return valueAliasMatch(left, right)
}
func sameAliasValue(left, right Value) bool {
	if left.Ref == 0 || left.Ref != right.Ref || left.Kind != right.Kind {
		return false
	}
	seenPtr := aliasPairSetPool.Get().(*map[[2]uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasPairSetPool.Put(seenPtr)
	return sameAliasContent(left, right, seen)
}
func sameAliasContent(left, right Value, seen map[[2]uint64]bool) bool {
	if left.Kind != right.Kind || left.Type != right.Type || left.Text != right.Text || left.Static != right.Static || left.Runtime != right.Runtime {
		return false
	}
	if left.Ref != 0 && right.Ref != 0 {
		key := [2]uint64{left.Ref, right.Ref}
		if seen[key] {
			return true
		}
		seen[key] = true
	}
	switch left.Kind {
	case ValueObject:
		if len(left.Fields) != len(right.Fields) {
			return false
		}
		for name, leftValue := range left.Fields {
			rightValue, ok := right.Fields[name]
			if !ok || !sameAliasContent(leftValue, rightValue, seen) {
				return false
			}
		}
		return true
	case ValueList:
		if len(left.Coll.GetList()) != len(right.Coll.GetList()) {
			return false
		}
		for i := range left.Coll.GetList() {
			if !sameAliasContent(left.Coll.GetList()[i], right.Coll.GetList()[i], seen) {
				return false
			}
		}
		return true
	case ValueSet:
		if len(left.Coll.GetSet()) != len(right.Coll.GetSet()) {
			return false
		}
		matched := make([]bool, len(right.Coll.GetSet()))
		for index, leftValue := range left.Coll.GetSet() {
			match := -1
			for i, rightValue := range right.Coll.GetSet() {
				if !matched[i] && left.setInsertionHashAt(index) == right.setInsertionHashAt(i) && sameAliasContent(leftValue, rightValue, seen) {
					match = i
					break
				}
			}
			if match < 0 {
				return false
			}
			matched[match] = true
		}
		return true
	case ValueMap:
		if len(left.Coll.GetMap()) != len(right.Coll.GetMap()) || len(left.Coll.GetMapKeys()) != len(right.Coll.GetMapKeys()) {
			return false
		}
		for key, leftValue := range left.Coll.GetMap() {
			rightValue, ok := right.Coll.GetMap()[key]
			if !ok || !sameAliasContent(leftValue, rightValue, seen) {
				return false
			}
		}
		for key, leftValue := range left.Coll.GetMapKeys() {
			rightValue, ok := right.Coll.GetMapKeys()[key]
			if !ok || !sameAliasContent(leftValue, rightValue, seen) {
				return false
			}
		}
		return true
	default:
		return left.Equal(right)
	}
}
func sameAliasRuntimeData(left, right Value) bool {
	seenPtr := aliasPairSetPool.Get().(*map[[2]uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasPairSetPool.Put(seenPtr)
	return sameAliasRuntimeContent(left, right, seen)
}
func sameAliasRuntimeContent(left, right Value, seen map[[2]uint64]bool) bool {
	if left.Kind != right.Kind || left.Type != right.Type || left.Text != right.Text ||
		left.Int != right.Int || left.Decimal != right.Decimal || left.Bool != right.Bool {
		return false
	}
	if left.Ref != 0 && right.Ref != 0 && left.Ref != right.Ref {
		return false
	}
	if left.Ref != 0 && right.Ref != 0 {
		key := [2]uint64{left.Ref, right.Ref}
		if seen[key] {
			return true
		}
		seen[key] = true
	}
	switch left.Kind {
	case ValueObject:
		if len(left.Fields) != len(right.Fields) {
			return false
		}
		for name, leftValue := range left.Fields {
			rightValue, ok := right.Fields[name]
			if !ok || !sameAliasRuntimeContent(leftValue, rightValue, seen) {
				return false
			}
		}
		return true
	case ValueList:
		if len(left.Coll.GetList()) != len(right.Coll.GetList()) {
			return false
		}
		for i := range left.Coll.GetList() {
			if !sameAliasRuntimeContent(left.Coll.GetList()[i], right.Coll.GetList()[i], seen) {
				return false
			}
		}
		return true
	case ValueSet:
		if len(left.Coll.GetSet()) != len(right.Coll.GetSet()) {
			return false
		}
		matched := make([]bool, len(right.Coll.GetSet()))
		for index, leftValue := range left.Coll.GetSet() {
			match := -1
			for i, rightValue := range right.Coll.GetSet() {
				if !matched[i] && left.setInsertionHashAt(index) == right.setInsertionHashAt(i) && sameAliasRuntimeContent(leftValue, rightValue, seen) {
					match = i
					break
				}
			}
			if match < 0 {
				return false
			}
			matched[match] = true
		}
		return true
	case ValueMap:
		if len(left.Coll.GetMap()) != len(right.Coll.GetMap()) || len(left.Coll.GetMapKeys()) != len(right.Coll.GetMapKeys()) || len(left.Coll.GetMapOrder()) != len(right.Coll.GetMapOrder()) {
			return false
		}
		for key, leftValue := range left.Coll.GetMap() {
			rightValue, ok := right.Coll.GetMap()[key]
			if !ok || !sameAliasRuntimeContent(leftValue, rightValue, seen) {
				return false
			}
		}
		for key, leftValue := range left.Coll.GetMapKeys() {
			rightValue, ok := right.Coll.GetMapKeys()[key]
			if !ok || !sameAliasRuntimeContent(leftValue, rightValue, seen) {
				return false
			}
		}
		for i := range left.Coll.GetMapOrder() {
			if left.Coll.GetMapOrder()[i] != right.Coll.GetMapOrder()[i] {
				return false
			}
		}
		return true
	default:
		return left.Equal(right)
	}
}
func valueHasNestedAliasRef(value Value, rootRef uint64, seen map[uint64]bool) bool {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return false
		}
		seen[value.Ref] = true
		if value.Ref != rootRef {
			return true
		}
	}
	if scalarTypedCollectionCannotHoldAlias(value) {
		return false
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if valueHasNestedAliasRef(child, rootRef, seen) {
				return true
			}
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			if valueHasNestedAliasRef(child, rootRef, seen) {
				return true
			}
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			if valueHasNestedAliasRef(child, rootRef, seen) {
				return true
			}
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			if valueHasNestedAliasRef(child, rootRef, seen) {
				return true
			}
		}
		for _, child := range value.Coll.GetMapKeys() {
			if valueHasNestedAliasRef(child, rootRef, seen) {
				return true
			}
		}
	}
	return false
}
func clearRefSeen(seen map[uint64]bool) {
	for ref := range seen {
		delete(seen, ref)
	}
}
func valueAliasMatch(left, right Value) bool {
	if left.Kind != right.Kind {
		return false
	}
	switch left.Kind {
	case ValueObject, ValueList, ValueSet, ValueMap:
		return left.Ref != 0 && left.Ref == right.Ref
	default:
		return false
	}
}
func valueAliasSnapshotMatch(left aliasSnapshot, right Value) bool {
	return left.valid() && left.kind == right.Kind && left.ref == right.Ref
}
func sameCollectionType(left, right Value) bool {
	if left.Kind != right.Kind || !strings.EqualFold(left.Type, right.Type) {
		return false
	}
	switch left.Kind {
	case ValueList, ValueSet, ValueMap:
		return true
	default:
		return false
	}
}

// staticFieldValueByRef consults the per-VM reverse index built by
// collectStaticValueRefs. It avoids scanning every class for every lookup;
// large profiles showed findValueByRef at 184 s cum / 15 % CPU when this
// walked all classes × all static fields per ref.
func (vm *VM) staticFieldValueByRef(ref uint64) (Value, bool) {
	if ref == 0 {
		return Null, false
	}
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		vm.buildStaticValueRefs()
	}
	index := vm.staticRefIndex()
	if !index.known(ref) {
		return Null, false
	}
	locations := index.locations(ref)
	found := Null
	foundOK := false
	locations.forEach(func(location staticFieldRef) {
		if foundOK {
			return
		}
		if len(vm.platformCache) != 0 {
			if value, ok := vm.cacheAliasRoot(location); ok {
				found, foundOK = findValueByRef(value, ref, make(map[uint64]bool))
				return
			}
		}
		class, ok := vm.classEntry(location.ClassName)
		if !ok {
			return
		}
		field, ok := class.StaticFields[location.FieldName]
		if !ok {
			return
		}
		if field.Value.Ref == ref {
			found = field.Value
			foundOK = true
			return
		}
		if value, ok := findValueByRef(field.Value, ref, make(map[uint64]bool)); ok {
			found = value
			foundOK = true
			return
		}
	})
	return found, foundOK
}
func (vm *VM) scanStaticFieldValueByRef(ref uint64) (Value, bool) {
	for _, class := range vm.classEntriesNoLazy() {
		for _, field := range class.StaticFields {
			if field.Value.Ref == ref {
				return field.Value, true
			}
			if value, ok := findValueByRef(field.Value, ref, make(map[uint64]bool)); ok {
				return value, true
			}
		}
	}
	return Null, false
}
func (vm *VM) liveScopes() []map[string]Value {
	waiting := vm.suspendedScopes()
	scopes := make([]map[string]Value, 0, len(waiting)+1)
	scopes = append(scopes, vm.Globals)
	for i := len(waiting) - 1; i >= 0; i-- {
		scopes = append(scopes, waiting[i])
	}
	return scopes
}
func directValueByRefInScope(scope map[string]Value, ref uint64) (Value, bool) {
	for _, value := range scope {
		if value.Ref == ref {
			return value, true
		}
	}
	return Null, false
}
func findValueByRefInScope(scope map[string]Value, ref uint64, seen map[uint64]bool) (Value, bool) {
	for _, value := range scope {
		if found, ok := findValueByRef(value, ref, seen); ok {
			return found, true
		}
	}
	return Null, false
}

// escapedCollectionMutation is the newest value of a collection that left its
// creating frame (stored in a static or field) and was mutated in place.
type escapedCollectionMutation struct {
	seq   uint64
	value Value
}

const escapedCollectionLatestMaxEntries = 1 << 14

func (vm *VM) rememberEscapedCollectionMutation(updated Value) {
	if vm == nil || updated.Ref == 0 || !mutableCollectionKind(updated.Kind) {
		return
	}
	if vm.escapedCollectionLatest == nil {
		vm.escapedCollectionLatest = make(map[uint64]escapedCollectionMutation, 16)
	} else if len(vm.escapedCollectionLatest) >= escapedCollectionLatestMaxEntries {
		clear(vm.escapedCollectionLatest)
	}
	vm.escapedCollectionLatest[updated.Ref] = escapedCollectionMutation{seq: vm.collectionMutationSeq, value: updated}
	vm.escapedCollectionLatestSeq = vm.collectionMutationSeq
}

// refreshCallerEscapedCollectionAliases gives a caller's local the in-place
// mutation a callee made through a static or field that shares the collection.
// Parameters and the receiver reach the caller through the argument path; a
// collection reached only through shared state needs this identity refresh.
func (vm *VM) refreshCallerEscapedCollectionAliases(caller map[string]Value, since uint64) {
	if vm == nil || len(vm.escapedCollectionLatest) == 0 || len(caller) == 0 || vm.collectionMutationSeq == since || vm.escapedCollectionLatestSeq <= since {
		// No escaped collection was mutated during the call.
		return
	}
	refreshObjectLists := (apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion)
	budget := 4096
	for name, local := range caller {
		if refreshObjectLists && local.Kind == ValueObject && local.projectClass {
			vm.refreshCallerEscapedObjectLists(local, since)
			continue
		}
		if !mutableCollectionKind(local.Kind) {
			continue
		}
		if local.Ref != 0 {
			if latest, ok := vm.escapedCollectionLatest[local.Ref]; ok && latest.seq > since && latest.value.Kind == local.Kind {
				caller[name] = latest.value
				continue
			}
		}
		// A local whose declared element type cannot hold a collection has
		// nothing to refresh; the answer is memoized per type text. Otherwise a
		// nested slot can only be stale if a collection inside this local was
		// mutated during the call, which the cached receiver graph answers
		// without visiting the elements again.
		if !collectionTypeMayHoldCollectionsCached(local.Type) {
			continue
		}
		if local.Ref != 0 && vm.nestedCollectionsUnchangedSince(local, since, nil) {
			continue
		}
		vm.refreshEscapedNestedCollections(local, since, &budget)
	}
}

// Grid row anonfixture-8e10eebb4045b4d4f8b818e9 captures two instances
// sharing a List<Integer> through a plain Object field. Appending through the
// static holder must update the caller's instance before its next list write.
func (vm *VM) refreshCallerEscapedObjectLists(local Value, since uint64) {
	index := vm.staticRefIndex()
	for name, item := range local.Fields {
		if item.Kind != ValueList || item.Ref == 0 || !strings.EqualFold(item.Type, "List<Integer>") {
			continue
		}
		latest, ok := vm.escapedCollectionLatest[item.Ref]
		if !ok || latest.seq <= since || latest.value.Kind != ValueList || len(latest.value.Coll.GetList()) != len(item.Coll.GetList())+1 {
			continue
		}
		locations := index.locations(item.Ref)
		if locations.empty() {
			continue
		}
		class, ok := vm.lookupClass(runtimeObjectType(local))
		if !ok || class.Namespace != "" {
			return
		}
		field, ok := class.Fields[name]
		if !ok || !plainInstanceField(field) || !strings.EqualFold(field.Type, "Object") {
			continue
		}
		locations.forEach(func(location staticFieldRef) {
			owner, ok := vm.classEntry(location.ClassName)
			if !ok {
				return
			}
			holder := owner.StaticFields[location.FieldName].Value
			if holder.Kind == ValueObject && holder.Ref != local.Ref && holder.Type == local.Type && holder.Fields[name].Ref == item.Ref {
				local.Fields[name] = methodReturnAliasBatchValueWithBacking(item, latest.value)
			}
		})
	}
}

// refreshEscapedNestedCollections replaces, inside a caller's local Map or List,
// the collections that a callee mutated through a static field or a returned
// reference since the call began (rollup_trigger_timing x_alias: a static List
// put into a Map is the same list natively). The nested slot is updated in
// place; the container keeps its own identity.
func (vm *VM) refreshEscapedNestedCollections(container Value, since uint64, budget *int) {
	refresh := func(item *Value) {
		// Every visited item spends budget, scalars and records included, so a
		// large caller collection costs a bounded amount per call.
		if *budget <= 0 {
			return
		}
		*budget--
		if !mutableCollectionKind(item.Kind) {
			return
		}
		if item.Ref != 0 {
			if latest, ok := vm.escapedCollectionLatest[item.Ref]; ok && latest.seq > since && latest.value.Kind == item.Kind {
				vm.rowAliases = nil
				*item = latest.value
				return
			}
		}
		vm.refreshEscapedNestedCollections(*item, since, budget)
	}
	switch container.Kind {
	case ValueMap:
		for key, item := range container.Coll.GetMap() {
			if *budget <= 0 {
				return
			}
			before := item
			refresh(&item)
			if item.Ref != before.Ref || item.Kind != before.Kind || len(item.Coll.GetList()) != len(before.Coll.GetList()) || len(item.Coll.GetMap()) != len(before.Coll.GetMap()) {
				container.Coll.GetMap()[key] = item
			}
		}
	case ValueList:
		for i := range container.Coll.GetList() {
			if *budget <= 0 {
				return
			}
			refresh(&container.Coll.GetList()[i])
		}
	}
}

// collectionTypeMayHoldCollections reports whether a List, Set or Map of this
// declared type can hold a collection element. Only collection-typed, Object
// and untyped elements can; scalar, SObject and class elements are never
// replaced by the nested refresh.
func collectionTypeMayHoldCollections(typeName string) bool {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" {
		return true
	}
	var element string
	if strings.HasSuffix(typeName, "[]") {
		element = strings.TrimSpace(strings.TrimSuffix(typeName, "[]"))
	} else if _, value, ok := mapTypeArgs(typeName); ok {
		element = value
	} else if only, ok := collectionElementType(typeName); ok {
		element = only
	} else {
		return true
	}
	element = strings.ToLower(strings.TrimSpace(element))
	if element == "" || element == "object" || strings.HasSuffix(element, "[]") {
		return true
	}
	return strings.Contains(element, "<") || strings.HasPrefix(element, "list") || strings.HasPrefix(element, "set") || strings.HasPrefix(element, "map") || strings.HasPrefix(element, "iterable")
}

// collectionTypeMayHoldCache memoizes the declared-type answer per type text.
// It holds at most collectionTypeMayHoldCacheLimit entries and restarts empty
// beyond that, so a long-lived server or daemon cannot grow it without bound.
var (
	collectionTypeMayHoldCache sync.Map // declared type text -> bool
	collectionTypeMayHoldCount atomic.Int64
)

const collectionTypeMayHoldCacheLimit = 2048

func collectionTypeMayHoldCollectionsCached(typeName string) bool {
	if cached, ok := collectionTypeMayHoldCache.Load(typeName); ok {
		return cached.(bool)
	}
	result := collectionTypeMayHoldCollections(typeName)
	if collectionTypeMayHoldCount.Add(1) > collectionTypeMayHoldCacheLimit {
		collectionTypeMayHoldCache.Clear()
		collectionTypeMayHoldCount.Store(1)
	}
	collectionTypeMayHoldCache.Store(typeName, result)
	return result
}
