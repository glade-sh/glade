package vm

import (
	"strings"
	"unsafe"

	"github.com/glade-sh/glade/internal/ir"
)

// A frame's retained allocations across observed writes. Reads reconcile the
// live bindings, including block cleanup. Only newly reachable or departing
// allocations need their contents charged. The two totals share a graph:
// samples deduplicate short strings, statement checks charge them per slot.
type heapAccount struct {
	// Adjusted triggers use the native sample for both limits and reads.
	// In that mode a flat record is one allocation, including its fields.
	trigger          *triggerHeap
	suspended        map[heapStaticBinding]heapRootPart
	retainedLists    map[uint64]struct{}
	dirtyRows        map[*heapAllocation]Value
	recordTexts      map[heapStringKey]struct{}
	callback         queueableHeapRoots
	scope            map[string]Value
	nodes            map[heapPart]*heapAllocation
	storage          map[unsafe.Pointer]*heapAllocation
	locals           map[string]heapRootPart
	statics          map[heapStaticBinding]heapRootPart
	epoch, search    uint64
	staticsDirty     bool
	entryRecords     bool
	records          bool                 // a value only a full native walk prices was attached
	keyTexts         map[uintptr]struct{} // texts met as map keys
	checked, sampled int
}

type heapStaticBinding struct {
	fields uintptr
	name   string
}

type heapRootPart struct {
	part heapPart
	seen uint64
}

// A pointer keeps a string span alive until its last edge is removed. Equal
// text produced by different allocations has distinct backing. An Id handle has
// a ref and a size but no kind, and is charged as a short string is.
type heapPart struct {
	kind ValueKind
	ref  uint64
	data *byte
	size int
	// id separates an Id from a String over the same text.
	id bool
}

type heapAllocation struct {
	objectType             string
	classInstance          bool
	sharesStorage          bool // with other allocations; no write reaches it in place
	backing                unsafe.Pointer
	items                  []Value
	part                   heapPart
	bytes                  int // header, slots, field names and scalars
	slots, roots, incoming int
	parents, children      map[*heapAllocation]int
	mark                   uint64
}

// scalar reports a part whose every slot is charged alone.
func (p heapPart) scalar() bool { return p.kind == "" && p.data == nil && p.ref == 0 }

func heapPartOf(v Value) heapPart {
	if triggerReading(v) {
		// Like a short string, each slot counts on a raw statement walk,
		// but a sample owns the allocation only once.
		return heapPart{data: (*byte)(unsafe.Pointer(v.optionalChecked)), size: heapIntegerSize}
	}
	if v.Kind == ValueObject && v.Ref == 0 && v.Fields == nil && v.Type == "TriggerOperation" {
		// The immutable context enum has no backing or children.
		return heapPart{size: heapHandleSize}
	}
	if heapIDHandle(v) {
		if v.Kind == ValueString {
			return heapPart{data: unsafe.StringData(v.Text), size: heapHandleSize, id: true}
		}
		return heapPart{ref: v.Ref, size: heapHandleSize, id: true}
	}
	if heapContainerKind(v.Kind) {
		return heapPart{kind: v.Kind, ref: v.Ref}
	}
	if v.Kind == ValueString && v.Text != "" {
		return heapPart{data: unsafe.StringData(v.Text), size: len(v.Text)}
	}
	if v.Kind == "" {
		return heapPart{}
	}
	return heapPart{size: approxValueSizeSeen(v, nil)}
}

func (a *heapAccount) tracks(owner Value) bool {
	return owner.Ref != 0 && a.nodes[heapPart{kind: owner.Kind, ref: owner.Ref}] != nil
}

// Different Apex identities can expose the same mutable backing, and a
// preserved identity can have split views. Only use deltas when one write
// has a single owner. Slice elements are registered by address so overlapping
// subslices are detected too.
func heapStorage(v Value) (unsafe.Pointer, []Value) {
	switch v.Kind {
	case ValueObject:
		if heapIDHandle(v) {
			return nil, nil
		}
		return *(*unsafe.Pointer)(unsafe.Pointer(&v.Fields)), nil
	case ValueMap:
		entries := v.Coll.GetMap()
		return *(*unsafe.Pointer)(unsafe.Pointer(&entries)), nil
	case ValueList:
		return nil, v.Coll.GetList()
	case ValueSet:
		return nil, v.Coll.GetSet()
	}
	return nil, nil
}

func (a *heapAccount) bindStorage(n *heapAllocation, ptr unsafe.Pointer, items []Value) bool {
	if n.backing != ptr {
		if a.storage[n.backing] == n {
			delete(a.storage, n.backing)
		}
		if ptr != nil && !n.sharesStorage {
			if other := a.storage[ptr]; other != nil && other != n {
				return false
			}
			a.storage[ptr] = n
		}
		n.backing = ptr
	}
	common := 0
	if unsafe.SliceData(n.items) == unsafe.SliceData(items) {
		common = min(len(n.items), len(items))
	}
	for i := common; i < len(n.items); i++ {
		delete(a.storage, unsafe.Pointer(&n.items[i]))
	}
	for i := common; i < len(items); i++ {
		cell := unsafe.Pointer(&items[i])
		if other := a.storage[cell]; other != nil && other != n {
			return false
		}
		a.storage[cell] = n
	}
	n.items = items
	return true
}

func (n *heapAllocation) sameStorage(v Value) bool {
	ptr, items := heapStorage(v)
	if v.Kind == ValueObject && (v.Type != n.objectType || v.classInstance != n.classInstance) {
		return false
	}
	return n.backing == ptr && len(items) == len(n.items) && (len(items) == 0 || &items[0] == &n.items[0])
}

func (vm *VM) observeHeapSliceWrite(owner Value) func([]Value) {
	a := vm.heapAccount
	n := a.nodes[heapPartOf(owner)]
	// An untracked receiver may overlap a live slice. Resume from the roots
	// at the next check so appending to a new collection stays linear.
	if n == nil || !n.sameStorage(owner) {
		vm.heapUntrack()
		return func([]Value) {}
	}
	return func(updated []Value) {
		if vm.heapAccount == a && (len(updated) != n.slots || !a.bindStorage(n, nil, updated)) {
			vm.heapUntrack()
		}
	}
}

func (a *heapAccount) charge(owner *heapAllocation, n int) {
	if owner != nil {
		owner.bytes += n
	}
	a.checked += n
	a.sampled += n
}

func (a *heapAccount) attach(owner *heapAllocation, v Value, p heapPart) bool {
	if v.Kind == ValueString && v.optionalChecked == &literalMarker {
		a.records = true
	}
	if p.scalar() {
		a.charge(owner, p.size)
		return true
	}
	if a.callback.context != 0 && v.Kind == ValueObject && (v.Ref == a.callback.context || v.Ref == a.callback.jobID) {
		a.records = true
	}
	if p.kind != "" && (p.ref == 0 || v.fieldsShared && !sharedDescribeResult(v) || v.mapEntriesShared || v.mapBackingShared || v.mapKeySetSource != nil ||
		v.Type == "JSONParser" && v.Fields["tokens"].Type == jsonParserPackedType ||
		a.entryRecords && v.Kind == ValueObject && !v.classInstance && heapConstructedRecord(v)) {
		return false
	}
	n := a.nodes[p]
	fresh := n == nil
	if fresh {
		n = &heapAllocation{part: p, objectType: v.Type, classInstance: v.classInstance, sharesStorage: v.fieldsShared}
		a.nodes[p] = n
		ptr, items := heapStorage(v)
		if !a.bindStorage(n, ptr, items) {
			return false
		}
	} else if !n.sameStorage(v) || p.kind != "" && n.slots != heapSlots(v) {
		return false
	}
	if owner == nil {
		n.roots++
	} else {
		if owner.children == nil {
			owner.children = make(map[*heapAllocation]int)
		}
		owner.children[n]++
		if p.kind != "" {
			if n.parents == nil {
				n.parents = make(map[*heapAllocation]int)
			}
			n.parents[owner]++
		}
	}
	n.incoming++
	if p.kind == "" {
		if p.size < heapSharedStringMin || fresh {
			a.checked += p.size
		}
		if fresh {
			a.sampled += p.size
			ptr := uintptr(unsafe.Pointer(p.data))
			_, shared := a.recordTexts[heapStringKey{ptr: ptr, n: p.size}]
			if _, ok := a.keyTexts[ptr]; ok || shared {
				a.records = true
			}
		}
		return true
	}
	if !fresh {
		return true
	}
	a.charge(n, heapHandleSize)
	switch v.Kind {
	case ValueList, ValueSet:
		items := collectionMembers(v)
		n.slots = len(items)
		a.charge(n, heapSlotSize*n.slots)
		for i := range items {
			if !a.attach(n, items[i], heapPartOf(items[i])) {
				return false
			}
		}
	case ValueMap:
		a.records = a.records || nativeDescribeMap(v)
		n.slots = len(v.Coll.GetMap())
		for key, item := range v.Coll.GetMap() {
			a.charge(n, heapMapEntrySize)
			k := v.Coll.GetMapKeys()[key]
			if heapObjectKey(k) {
				if !a.attach(n, k, heapPartOf(k)) {
					return false
				}
			} else {
				a.charge(n, heapMapKeySize(key))
				if k.Kind == ValueString {
					a.records = a.records || k.optionalChecked == &literalMarker
					a.noteKeyText(k.Text)
				}
			}
			if !a.attach(n, item, heapPartOf(item)) {
				return false
			}
		}
	case ValueObject:
		if !v.classInstance && strings.EqualFold(v.Type, "Blob") {
			return true
		}
		if a.trigger != nil && !v.classInstance && sObjectValueType(v.Type) {
			a.priceTriggerRecord(n, v)
			return true
		}
		if !a.records && !v.classInstance {
			_, emptyService := emptyServiceBytes(v)
			a.records = emptyService || sObjectValueType(v.Type) || strings.HasPrefix(v.Type, "Schema.") || isAccessLevelValue(v)
		}
		n.slots = len(v.Fields)
		a.charge(n, heapSlotSize*n.slots)
		for key, item := range v.Fields {
			if !v.classInstance {
				if queryHandleContextField(v.Type, key) {
					a.charge(n, -heapSlotSize)
					continue
				}
				a.charge(n, len(key))
			}
			item = heapFieldValue(v, item)
			if !a.attach(n, item, heapFieldPart(v, item)) {
				return false
			}
		}
	}
	return true
}

// noteKeyText remembers the text of a map key. A native sample counts it once,
// so a text another key or String holds needs the full walk. An address that
// was used again only costs that walk.
func (a *heapAccount) noteKeyText(text string) {
	if a.records || text == "" {
		return
	}
	ptr := unsafe.StringData(text)
	_, shared := a.recordTexts[heapStringKeyOf(text)]
	if _, ok := a.keyTexts[uintptr(unsafe.Pointer(ptr))]; ok || shared || a.nodes[heapPart{data: ptr, size: len(text)}] != nil {
		a.records = true
		return
	}
	if a.keyTexts == nil {
		a.keyTexts = map[uintptr]struct{}{}
	}
	a.keyTexts[uintptr(unsafe.Pointer(ptr))] = struct{}{}
}

func heapFieldPart(owner, v Value) heapPart {
	if !owner.classInstance && v.Kind == ValueString && len(v.Text) < heapSharedStringMin &&
		(strings.HasPrefix(owner.Type, "Schema.") || platformScalarObject(owner.Type)) {
		return heapPart{size: len(v.Text)}
	}
	return heapPartOf(v)
}

func heapSlots(v Value) int {
	switch v.Kind {
	case ValueList:
		return len(v.Coll.GetList())
	case ValueSet:
		return len(v.Coll.GetSet())
	case ValueMap:
		return len(v.Coll.GetMap())
	case ValueObject:
		if v.classInstance || !strings.EqualFold(v.Type, "Blob") && v.Type != "Id" {
			return len(v.Fields)
		}
	}
	return 0
}

func dropHeapEdge(edges map[*heapAllocation]int, n *heapAllocation, count int) {
	if edges[n] == count {
		delete(edges, n)
	} else {
		edges[n] -= count
	}
}

// Another incoming edge can be part of a detached cycle. Follow parents
// only until reaching a live root.
func (n *heapAllocation) rooted(mark uint64) bool {
	if n.roots != 0 {
		return true
	}
	if n.mark == mark || n.incoming < 0 {
		return false
	}
	n.mark = mark
	for p := range n.parents {
		if p.rooted(mark) {
			return true
		}
	}
	return false
}

func (a *heapAccount) detach(owner *heapAllocation, part heapPart) bool {
	if part.scalar() {
		a.charge(owner, -part.size)
		return true
	}
	n := a.nodes[part]
	if n == nil || owner != nil && owner.children[n] == 0 {
		return false
	}
	if owner == nil {
		n.roots--
	} else {
		dropHeapEdge(owner.children, n, 1)
	}
	a.release(owner, n, 1)
	return true
}

func (a *heapAccount) release(owner, n *heapAllocation, count int) {
	if n.incoming < 0 { // back edge to an allocation being released
		return
	}
	n.incoming -= count
	p := n.part
	if p.kind == "" {
		if p.size < heapSharedStringMin {
			a.checked -= count * p.size
		} else if n.incoming == 0 {
			a.checked -= p.size
		}
		if n.incoming == 0 {
			a.sampled -= p.size
			delete(a.nodes, p)
		}
		return
	}
	if owner != nil {
		dropHeapEdge(n.parents, owner, count)
	}
	if n.incoming != 0 {
		a.search++
		if n.rooted(a.search) {
			return
		}
	}
	n.incoming = -1
	a.bindStorage(n, nil, nil)
	delete(a.nodes, p)
	a.charge(nil, -n.bytes)
	for child, edges := range n.children {
		a.release(n, child, edges)
	}
}

// Building the graph costs several walks of the same heap. An opaque call or
// the end of a frame can discard it before it has priced that many reads.
// After consecutive discards, the next rebuilds use the visitor instead; the
// number skipped doubles until a graph pays for itself.
const (
	heapAccountBreakEven = 16
	heapAccountIdleLimit = 2
	heapAccountHoldMin   = 8
	heapAccountHoldMax   = 512
)

// heapAccountDeferStatements is how many checks a scope prices with the
// visitor and the static snapshot before it builds an account graph. Building
// one binds every static container, so short helper frames never pay for it.
const heapAccountDeferStatements = 32

// deferHeapAccount reports whether this check should use the visitor instead
// of building an account. It does so for the first checks of a scope while the
// static snapshot is valid, plus one check that can capture the snapshot.
func (vm *VM) deferHeapAccount() bool {
	c := &vm.heapCheck
	if len(vm.heapStaticContainers) == 0 || vm.hasDebugHooks {
		return false
	}
	if scope := heapMapAddr(vm.Globals); scope != c.deferScope {
		c.deferScope, c.deferCount = scope, 0
	}
	if c.deferCount >= heapAccountDeferStatements || c.statics == nil && c.deferCount != 0 {
		return false
	}
	c.deferCount++
	return true
}

func (vm *VM) heapAccountDiscarded() {
	if vm.heapAccountReads >= heapAccountBreakEven {
		vm.heapAccountIdle = 0
		return
	}
	vm.heapAccountIdle++
	if over := vm.heapAccountIdle - heapAccountIdleLimit; over >= 0 {
		vm.heapAccountHold = min(heapAccountHoldMin<<min(over, 6), heapAccountHoldMax)
	}
}

func (vm *VM) heapUntrack() {
	if vm.heapAccount != nil {
		vm.heapAccountDiscarded()
	}
	vm.heapAccount = nil
	vm.heapChanged = false
}

func (vm *VM) heapClear(owner Value) {
	if vm.heapMaySample && (owner.Kind == ValueMap || owner.Kind == ValueList) {
		clear(owner.Coll.heapKeys())
	}
	if vm.heapLoops.writes != nil && owner.Kind == ValueObject {
		for name := range owner.Fields {
			vm.retireTriggerField(owner, name)
		}
	}
	vm.noteHeapStaticWrite(owner)
	vm.heapChanged = vm.heapWindow
	if a := vm.heapAccount; a != nil {
		n := a.nodes[heapPartOf(owner)]
		ptr, _ := heapStorage(owner)
		if ptr != nil && a.storage[ptr] != n || n != nil && !n.sameStorage(owner) {
			vm.heapUntrack()
			return
		}
		if n != nil {
			if a.invalidateTriggerRecord(n, owner) {
				return
			}
			for child, edges := range n.children {
				delete(n.children, child)
				a.release(n, child, edges)
			}
			a.charge(n, heapHandleSize-n.bytes)
			n.slots = 0
		}
	}
}

func (vm *VM) heapFieldChange(owner Value, key string, added Value) {
	if vm.heapLoops.writes != nil && owner.Kind == ValueObject {
		vm.retireTriggerField(owner, key)
	}
	vm.noteHeapStaticWrite(owner)
	if vm.heapAccount == nil {
		vm.heapBoundField(owner, key, added)
		vm.heapChanged = vm.heapWindow
		return
	}
	old := owner.Fields[key]
	if old.Kind == "" && added.Kind == "" {
		return
	}
	structure := 0
	if old.Kind == "" || added.Kind == "" {
		structure = heapSlotSize
		if !owner.classInstance {
			structure += len(key)
		}
		if added.Kind == "" {
			structure = -structure
		}
	}
	vm.heapChange(owner, structure, old, added)
}

// Value{} denotes absence and is distinct from an Apex null in a slot.
func (vm *VM) heapChange(owner Value, structure int, old, added Value) {
	vm.noteHeapStaticWrite(owner)
	if owner.Kind == ValueObject {
		old, added = heapFieldValue(owner, old), heapFieldValue(owner, added)
	}
	if vm.hb.valid {
		vm.heapBoundGrow(owner, structure, old, added)
	}
	vm.heapChanged = vm.heapWindow
	a := vm.heapAccount
	if a == nil {
		return
	}
	n := a.nodes[heapPartOf(owner)]
	if owner.Kind == ValueMap || owner.Kind == ValueObject {
		ptr, _ := heapStorage(owner)
		if a.storage[ptr] != n || n != nil && !n.sameStorage(owner) {
			vm.heapUntrack()
			return
		}
	}
	if n == nil || owner.Kind == ValueObject && !owner.classInstance && strings.EqualFold(owner.Type, "Blob") {
		return
	}
	if a.invalidateTriggerRecord(n, owner) {
		return
	}
	before, after := heapPartOf(old), heapPartOf(added)
	if owner.Kind == ValueObject {
		before, after = heapFieldPart(owner, old), heapFieldPart(owner, added)
	}
	if old.Kind == "" && added.Kind != "" {
		n.slots++
	} else if old.Kind != "" && added.Kind == "" {
		n.slots--
	}
	a.charge(n, structure)
	if before == after {
		if after.ref != 0 {
			child := a.nodes[after]
			if child == nil || !child.sameStorage(added) || child.slots != heapSlots(added) {
				vm.heapUntrack()
			}
		}
		return
	}
	// The replacement can itself be a descendant of the old edge.
	if !a.attach(n, added, after) || !a.detach(n, before) {
		vm.heapUntrack()
	}
}

func bindHeapRoot[K comparable](a *heapAccount, roots map[K]heapRootPart, key K, v Value) bool {
	p := heapPartOf(v)
	old, exists := roots[key]
	if !exists || p != old.part {
		if !a.attach(nil, v, p) || exists && !a.detach(nil, old.part) {
			return false
		}
	}
	roots[key] = heapRootPart{part: p, seen: a.epoch}
	if p.ref != 0 {
		n := a.nodes[p]
		return n.sameStorage(v) && n.slots == heapSlots(v)
	}
	return true
}

func dropDepartedHeapRoots[K comparable](a *heapAccount, roots map[K]heapRootPart) {
	for key, b := range roots {
		if b.seen != a.epoch {
			a.detach(nil, b.part)
			delete(roots, key)
		}
	}
}

// heapOutsideAccount reports a frame that only the visitor can price: it knows
// which Queueable context references are already counted.
func (vm *VM) heapOutsideAccount() bool {
	return vm.heapLoops.trigger == nil && (vm.heapQueueableRoots.context != 0 || vm.savedBatch.scope.Ref != 0)
}

func (vm *VM) accountedHeap() (*heapAccount, bool) {
	if !vm.heapWindow || heapStatementPlansOff || vm.heapOutsideAccount() {
		return nil, false
	}
	a := vm.heapAccount
	entryRecords := vm.inHeapSampleEntry()
	fresh := a == nil || !sameScope(a.scope, vm.Globals) || a.entryRecords != entryRecords || a.trigger != vm.heapLoops.trigger
	if fresh {
		if a != nil {
			vm.heapAccountDiscarded()
		}
		if vm.heapLoops.trigger == nil && vm.heapAccountHold > 0 {
			vm.heapAccountHold--
			vm.heapAccount = nil
			return nil, false
		}
		if vm.heapLoops.trigger == nil && vm.deferHeapAccount() {
			vm.heapAccount = nil
			return nil, false
		}
		vm.heapAccountReads = 0
		a = &heapAccount{
			trigger:      vm.heapLoops.trigger,
			callback:     vm.heapQueueableRoots,
			scope:        vm.Globals,
			nodes:        make(map[heapPart]*heapAllocation),
			storage:      make(map[unsafe.Pointer]*heapAllocation),
			locals:       make(map[string]heapRootPart),
			statics:      make(map[heapStaticBinding]heapRootPart),
			staticsDirty: true,
			entryRecords: entryRecords,
		}
		vm.heapAccount = a
	} else {
		vm.heapAccountReads++
	}
	if !vm.heapStaticFlatOK || !vm.heapStaticRootsOK || vm.heapStaticRootsLen != len(vm.Classes) {
		vm.buildStaticHeapFlat()
	}
	for n, row := range a.dirtyRows {
		if a.nodes[n.part] == n {
			a.priceTriggerRecord(n, row)
		}
		delete(a.dirtyRows, n)
	}
	a.epoch++
	for name, v := range vm.Globals {
		if !bindHeapRoot(a, a.locals, name, v) {
			vm.heapUntrack()
			return nil, false
		}
	}
	if a.staticsDirty {
		for _, fields := range vm.heapStaticRoots {
			table := mapIdentityPointer(fields)
			for name, f := range fields {
				if f.Static && !bindHeapRoot(a, a.statics, heapStaticBinding{table, name}, f.Value) {
					vm.heapUntrack()
					return nil, false
				}
			}
		}
		dropDepartedHeapRoots(a, a.statics)
		a.staticsDirty = false
	}
	dropDepartedHeapRoots(a, a.locals)
	if a.trigger != nil {
		// A handler can read its heap repeatedly without receiving any
		// trigger rows as arguments. Keep the suspended roots in the same
		// graph so those rows and shared readings are already accounted for.
		for _, frame := range vm.suspendedHeapFrames() {
			if a.suspended == nil {
				a.suspended = make(map[heapStaticBinding]heapRootPart)
			}
			table := mapIdentityPointer(frame)
			for name, v := range frame {
				if !bindHeapRoot(a, a.suspended, heapStaticBinding{table, name}, v) {
					vm.heapUntrack()
					return nil, false
				}
			}
		}
		dropDepartedHeapRoots(a, a.suspended)
	}
	if fresh {
		// Subsequent checks can use these edges directly.
		vm.invalidateHeapCheckLocals()
	}
	return a, fresh
}

// Platform code can change Go backings outside the Apex mutation sites.
// A call with such effects uses the ordinary heap path for its duration.
func (vm *VM) heapObservedCall(callee string, receiver Value, args []Value) bool {
	if strings.HasPrefix(callee, "new:") || strings.HasPrefix(callee, "newlit:") {
		_, name, _ := strings.Cut(callee, ":")
		base := collectionBase(name)
		return base == "List" || base == "Set" || isMapType(name) || vm.isSObjectLikeType(name)
	}
	method := callee
	if receiver.Kind == "" {
		dot := strings.LastIndexByte(callee, '.')
		if dot < 0 {
			return false
		}
		root := callee[:dot]
		method = callee[dot+1:]
		receiver = vm.Globals[root]
		if receiver.Kind == "" {
			// A read of an initialized plain static collection of the current
			// class writes nothing.
			if field, plain := vm.heapPlainStatic(root); plain && field.Value.Kind != ValueObject && heapContainerKind(field.Value.Kind) && field.Value.mapKeySetSource == nil {
				switch strings.ToLower(method) {
				case "contains", "containskey", "get", "size", "isempty":
					return true
				}
			}
			// A qualified call on a stored String field has the same heap
			// effects as a call on a String local. Keep the observed writes
			// live through the call so a row update can charge its own delta.
			if owner, field, dotted := strings.Cut(root, "."); dotted &&
				len(vm.currentMethod.triggerLocalMethods) == 0 &&
				!strings.EqualFold(field, "class") && vm.heapRecordFieldKind(root) == ValueString &&
				!vm.shouldUseBuiltinStaticPrecedence(callee, normalizeStaticCallCasing(callee)) {
				if _, static := builtinStaticField(owner, field); !static {
					return true
				}
			}
			if strings.EqualFold(root, "Limits") || strings.EqualFold(root, "System.Limits") || heapPureStaticCalls[strings.ToLower(callee)] {
				return true
			}
			if strings.EqualFold(root, "System") {
				switch strings.ToLower(method) {
				case "debug", "assert", "assertequals", "assertnotequals":
					// Formatting and comparing scalar results cannot mutate a
					// retained value. Object arguments can invoke Apex.
					for i := range args {
						if !heapScalarKind(args[i].Kind) {
							return false
						}
					}
					return true
				}
			}
			return len(args) == 1 && heapScalarKind(args[0].Kind) && strings.EqualFold(method, "valueOf") &&
				(strings.EqualFold(root, "String") || strings.EqualFold(root, "Blob"))
		}
	}
	switch receiver.Kind {
	case ValueList, ValueMap, ValueSet:
		switch strings.ToLower(method) {
		case "add", "addall", "put", "putall", "get", "set", "remove", "removeall", "retainall", "clear", "size", "isempty",
			// Membership reads hash their argument the way get does.
			"containskey", "contains":
			return receiver.mapKeySetSource == nil
		}
	case ValueString:
		return true
	case ValueObject:
		if receiver.Type == "JSONGenerator" || receiver.Type == "XmlStreamWriter" || heapObservedXmlReaderCall(receiver, method) {
			return true
		}
		return !receiver.classInstance && vm.isSObjectLikeType(receiver.Type) &&
			(strings.EqualFold(method, "get") || strings.EqualFold(method, "put") || strings.EqualFold(method, "putSObject") || strings.EqualFold(method, "clear") ||
				// A parent read returns the stored record or null.
				strings.EqualFold(method, "getSObject"))
	}
	return false
}

// heapScalarCastTargets are the cast targets whose conversion yields a scalar
// or throws. The conversion writes no retained value.
var heapScalarCastTargets = map[string]bool{
	"id": true, "string": true, "integer": true, "long": true, "decimal": true,
	"double": true, "boolean": true, "date": true, "datetime": true, "time": true,
}

// heapTransparentIntrinsic reports a lowered operator that only combines the
// values of its operands: a ternary, or a cast to a scalar type. Each operand
// is evaluated through evalExpression and applies its own heap guard, so the
// operator itself need not suspend the frame's account.
func heapTransparentIntrinsic(expr ir.Expr) bool {
	if expr.Kind != ir.ExprCall || len(expr.NamedArgs) != 0 || expr.Left != nil {
		return false
	}
	if expr.Callee == "__ternary" {
		return len(expr.Args) == 3
	}
	target, cast := strings.CutPrefix(expr.Callee, "__cast:")
	if !cast || len(expr.Args) != 1 {
		return false
	}
	target = strings.ToLower(strings.TrimSpace(target))
	target = strings.TrimPrefix(target, "system.")
	return heapScalarCastTargets[target]
}

func (vm *VM) suspendHeapAccount() func() {
	vm.heapMutations++
	return vm.suspendHeapFrame()
}

// suspendHeapAccountForApexCall suspends the caller's account around a call
// that runs Apex. The callee's writes reach the caller's graph only through
// the observed mutation sites, and its opaque operations suspend; both count
// in heapMutations. When the count is unchanged on return the caller's account
// is still exact and is kept. The callee can have initialized or rebound
// statics outside those sites, so the kept account rebinds its statics.
func (vm *VM) suspendHeapAccountForApexCall() func() {
	a, changed, reads := vm.heapAccount, vm.heapChanged, vm.heapAccountReads
	if a == nil {
		return vm.suspendHeapFrame()
	}
	vm.heapAccount = nil
	resume := vm.suspendHeapFrame()
	seq := vm.heapMutations
	return func() {
		resume()
		vm.heapAccountReads = reads
		if vm.heapMutations != seq || !vm.heapWindow || !sameScope(a.scope, vm.Globals) {
			vm.heapAccountDiscarded()
			return
		}
		a.staticsDirty = true
		vm.heapAccount, vm.heapChanged = a, changed
	}
}

// suspendHeapFrame ends the current frame's account for a nested frame
// without counting a mutation: method dispatch itself writes nothing.
func (vm *VM) suspendHeapFrame() func() {
	previous := vm.heapWindow
	vm.heapUntrack()
	vm.heapWindow = false
	return func() {
		vm.heapWindow = previous
		vm.heapUntrack()
	}
}
