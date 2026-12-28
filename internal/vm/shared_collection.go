package vm

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

// Coll is the content of one Apex List, Set or Map. In Apex a collection is
// one object, and every variable, field and element that holds it sees each
// change. Here the holders are Values that share one Coll.
//
// Code that builds a changed copy of a collection works on a copy of the
// Coll: a setter never touches the content other holders see. The member that
// made the change then publishes it: the original object takes the content,
// and every holder has it. Elements are different: copies share the slices and
// maps themselves, and see an element that is written.
//
// Not every Value that reaches Apex may share this way. A describe cache or a
// frozen template keeps Values of its own, and a change must not reach those.
// So an object is owned by Apex only after an Apex constructor made it, or when
// an expression gives it to Apex for the first time, before a second holder can
// exist (adoptCollection). A cache of the VM marks what it keeps
// (keepInCache); such an object gets an owner only with its first change,
// after the search for its other holders, which leaves all of them on the new
// content.
//
// A member written in Go may put its changed copy into a field and never
// publish it. A variable that got the collection from that field before keeps
// the old content, as it always did, until Apex changes one of the two: the
// owned object counts the copies that were not published (apart), and while
// there is one, a change searches for the holders.
//
// The fields are exported for literals in NewColl. Never write to one of a
// Coll that a Value holds: v.Coll.List = x would go past the bookkeeping. Use
// the setters of Value. TestOnlySettersWriteTheContentOfACollection looks for
// such writes.
type Coll struct {
	// fwd points at the Coll this one was merged into.
	fwd *Coll
	// from is the owned object this one was copied from, until it is published.
	from *Coll
	// owned: Apex holds this object under ref, and every holder shares it.
	owned bool
	// cached: a cache of the VM holds this content too, so it must not change.
	cached bool
	// counted: this copy is one of those that from counts in apart.
	counted bool
	// digested: a stored job filed some entries of Map under a digest.
	digested bool
	apart    int32
	ref      uint64

	List     []Value
	Set      []Value
	Map      map[string]Value
	MapKeys  map[string]Value
	MapOrder []string

	// Set history belongs to this collection, not to its mutable elements.
	setInsertionHashes []setInsertionHash
	primitiveSetState  *primitiveSetState
	mapKeySetHashes    *mapKeySetState
}

// NewColl is for literals. Content without any part is no Coll at all, as in
// a Value nobody gave a collection, so that equal Values stay equal.
func NewColl(c Coll) *Coll {
	if c.List == nil && c.Set == nil && c.Map == nil && c.MapKeys == nil && c.MapOrder == nil &&
		c.setInsertionHashes == nil && c.primitiveSetState == nil && c.mapKeySetHashes == nil {
		return nil
	}
	return &c
}

func (c *Coll) GetList() []Value {
	if c = c.root(); c == nil {
		return nil
	}
	return c.List
}

func (c *Coll) GetSet() []Value {
	if c = c.root(); c == nil {
		return nil
	}
	return c.Set
}

func (c *Coll) markHeapKeys() {
	c = c.root()
	if c.mapKeySetHashes == nil {
		c.mapKeySetHashes = &mapKeySetState{}
	}
	if c.mapKeySetHashes.heapKeys == nil {
		c.mapKeySetHashes.heapKeys = make(map[string]bool, len(c.Map)+len(c.List))
	}
	for key := range c.Map {
		c.mapKeySetHashes.heapKeys[key] = true
	}
	for i := range c.List {
		c.mapKeySetHashes.heapKeys[c.List[i].Text] = true
	}
}

func (c *Coll) heapKeys() map[string]bool {
	if c = c.root(); c == nil || c.mapKeySetHashes == nil {
		return nil
	}
	return c.mapKeySetHashes.heapKeys
}

func (c *Coll) GetMap() map[string]Value {
	if c = c.root(); c == nil {
		return nil
	}
	return c.Map
}

func (c *Coll) GetMapKeys() map[string]Value {
	if c = c.root(); c == nil {
		return nil
	}
	return c.MapKeys
}

func (c *Coll) GetMapOrder() []string {
	if c = c.root(); c == nil {
		return nil
	}
	return c.MapOrder
}

func (c *Coll) getHashes() []setInsertionHash {
	if c = c.root(); c == nil {
		return nil
	}
	return c.setInsertionHashes
}

func (c *Coll) getPrimitive() *primitiveSetState {
	if c = c.root(); c == nil {
		return nil
	}
	return c.primitiveSetState
}

func (c *Coll) getKeyHashes() *mapKeySetState {
	// Only a Set carries hash history. New maps and lists have their own entries.
	if c = c.root(); c == nil || c.mapKeySetHashes == nil || c.mapKeySetHashes.heapKeys != nil {
		return nil
	}
	return c.mapKeySetHashes
}

func (c *Coll) root() *Coll {
	if c != nil {
		for c.fwd != nil {
			c = c.fwd
		}
	}
	return c
}

// fork gives v a Coll of its own, for a change of the content.
func (v *Value) fork() *Coll {
	c := v.forkIndex()
	c.count()
	return c
}

// forkIndex gives v a Coll of its own, for a change that is not one of the content.
func (v *Value) forkIndex() *Coll {
	c := new(Coll)
	c.copyFrom(v.Coll)
	v.Coll = c
	return c
}

// count tells the owned object that a changed copy of it exists.
func (c *Coll) count() {
	if from := c.from.root(); from != nil && !c.counted {
		from.apart++
		c.counted = true
	}
}

// uncount ends that: the copy was published, is another collection, or is gone.
func (c *Coll) uncount() {
	if from := c.from.root(); from != nil && c.counted && from.apart > 0 {
		from.apart--
	}
	c.counted = false
}

// copyFrom fills a new Coll, which remembers the owned object it was copied from.
func (c *Coll) copyFrom(old *Coll) {
	if old = old.root(); old == nil {
		return
	}
	*c = *old
	c.owned, c.cached, c.ref, c.apart = false, false, 0, 0
	if old.owned {
		c.from, c.counted = old, false
	}
}

// seal ends the link to the content v's object was copied from. A member call
// starts with it: whatever v was made from, its object is one of its own now.
func (v *Value) seal() {
	if c := v.Coll.root(); c != nil && c.from != nil {
		if c.from.root().ref != v.Ref {
			c.uncount()
		}
		// A copy with the same identity stays counted: the object has a sibling.
		c.from, c.counted = nil, false
	}
}

// searchNextTime is for a holder that gets a mark of its own beside the content
// it shares. A change carries the marks of the changed holder to the others, so
// the next one looks for them. After it all are equal again.
func (v *Value) searchNextTime() {
	c := v.Coll.root()
	if c != nil && c.from != nil {
		c = c.from.root()
	}
	if c != nil {
		c.apart++
	}
}

// begunWith gives a Set the members that it had when a member call began. An
// equals() or hashCode() of the program runs during the call and may change the
// set; the call goes on with what it began with, as it did when each holder had
// a header of its own.
func (vm *VM) begunWith(set *Value, members []Value, hashes []setInsertionHash) {
	if sameHeader(members, set.Coll.GetSet()) {
		return
	}
	set.setSetParts(members, hashes, nil)
	vm.heapUntrack()
	vm.noteHeapStaticWrite(*set)
	vm.heapBoundReach([]Value{*set})
}

// asOfNow gives a list the elements it has now, for work that goes on while Apex
// runs: a save goes by the rows it was given, and a trigger may change that very
// list. The result is for reading. The holders share the list itself, not this.
func (v Value) asOfNow() Value {
	if v.Kind == ValueList && v.Coll != nil {
		v.forkIndex().from = nil
	}
	return v
}

// partFrom ends the making of a copy that is another collection, with a Ref of
// its own. The setters alone do not do it: setting an empty part to an empty one
// changes nothing, and the copy would keep the content of the original.
func (v *Value) partFrom(original Value) {
	if v.Coll != nil && v.Coll.root() == original.Coll.root() {
		v.forkIndex()
	}
	v.seal()
}

func canShare(v *Value) bool {
	return !sharedCollectionsOff && v.Ref != 0 && v.mapKeySetSource == nil && !v.mapBackingShared && !v.mapEntriesShared
}

// ownCollection makes v's content the one object behind v.Ref.
func (vm *VM) ownCollection(v *Value) {
	if !canShare(v) {
		return
	}
	c := v.Coll.root()
	if c == nil || c.cached || c.ref != 0 && c.ref != v.Ref {
		c = v.forkIndex()
	}
	c.owned, c.ref, c.from, c.counted, c.apart = true, v.Ref, nil, false, 0
}

// adoptCollection gives a collection its owner when an expression hands it to
// Apex. The value and the place it was read from share the content already, so
// every holder that follows shares it too.
func (vm *VM) adoptCollection(v *Value) {
	c := v.Coll.root()
	if c == nil {
		// A list from Go code that never had a content. The place it was read from
		// may keep it without one, so the first change also looks for that.
		if v.Ref != 0 && mutableCollectionKind(v.Kind) && canShare(v) && !vm.splitBacking(v.Ref) {
			v.Coll = &Coll{owned: true, ref: v.Ref, apart: 1}
		}
		return
	}
	if c.owned && c.ref == v.Ref || c.cached || !canShare(v) || vm.splitBacking(v.Ref) {
		return
	}
	if c.owned {
		// A copy that nobody gave a content of its own (partFrom). The place v was
		// read from has the same fault, so v gets no owner: a change looks for it.
		if sharedCollectionsVerify {
			noteSharedCollectionFault("a copy of a " + v.Type + " still has the content of the original")
		}
		v.forkIndex().from = nil
		return
	}
	if c.from != nil {
		if c.from.root().ref == v.Ref {
			return // A changed copy that nobody published.
		}
		v.seal() // A clone.
	}
	c.owned, c.ref = true, v.Ref
}

// keepInCache marks the collections of a value that a cache of the VM is about
// to keep and hand out again. Apex may read them; a change then takes a content
// of its own. verifyNotCached finds a cache that does not call it.
func keepInCache(v Value) Value {
	markCached(&v, map[uint64]bool{})
	return v
}

// keepMapInCache is keepInCache for a describe map: its tokens hold no
// collection, and there can be thousands.
func keepMapInCache(v Value) Value {
	if c := v.Coll.root(); c != nil && !c.owned && !c.cached {
		c.cached = true
	}
	return v
}

func markCached(v *Value, seen map[uint64]bool) {
	if v.Fields == nil && v.Coll == nil {
		return
	}
	if v.Ref != 0 {
		if seen[v.Ref] {
			return
		}
		seen[v.Ref] = true
	}
	if c := v.Coll.root(); c != nil && !c.owned {
		if c.cached {
			return
		}
		c.cached = true
	}
	for _, item := range v.Fields {
		markCached(&item, seen)
	}
	if !v.mapEntriesShared {
		for _, item := range v.Coll.GetMap() {
			markCached(&item, seen)
		}
	}
	items := v.Coll.GetList()
	for i := range items {
		markCached(&items[i], seen)
	}
}

// ownConstructed takes over a collection an Apex constructor has just made.
func (vm *VM) ownConstructed(v *Value) {
	if mutableCollectionKind(v.Kind) {
		vm.ownCollection(v)
	}
}

// sharedObject returns the object v holds when a change made in place reaches
// every holder of it.
func (vm *VM) sharedObject(v *Value) *Coll {
	c := v.Coll.root()
	if c == nil || !c.owned || c.apart > 0 || c.ref != v.Ref || !canShare(v) || vm.splitBacking(v.Ref) {
		return nil
	}
	return c
}

// These change the object that every holder shares, or give v a new content
// when its other holders still have to be searched for. A member uses them for
// a change that can no longer fail.

// Detach the slots in place so all aliases keep the same list.
func (vm *VM) detachDescribeList(v *Value) {
	c := v.Coll.root()
	if c != nil && len(c.List) != 0 && vm.describeLists.backing[&c.List[0]] {
		c.List = append([]Value(nil), c.List...)
		vm.heapUntrack()
	}
}

func (vm *VM) setList(v *Value, items []Value) {
	if c := vm.sharedObject(v); c != nil {
		c.List = items
		return
	}
	v.SetList(items)
}

func (vm *VM) addMapOrder(v *Value, key string) {
	if c := vm.sharedObject(v); c != nil {
		c.MapOrder = append(c.MapOrder, key)
		return
	}
	v.AddMapOrder(key)
}

// indexSet gives a Set the state for finding its String and Id members. It is
// not content, so an owned object takes it in place.
func (vm *VM) indexSet(v *Value) {
	if v.Coll.getPrimitive().matches(*v) {
		return
	}
	state := &primitiveSetState{items: v.Coll.GetSet(), hashes: v.Coll.getHashes()}
	if c := vm.sharedObject(v); c != nil {
		c.primitiveSetState = state
		return
	}
	v.setPrimitive(state)
}

func (vm *VM) appendSetEntry(set, value Value, hash setInsertionHash) Value {
	return appendSetEntryTo(vm.sharedObject(&set), set, value, hash)
}

// setSetPartsOf changes the given object, or the Value's own content without one.
func (v *Value) setSetPartsOf(object *Coll, items []Value, hashes []setInsertionHash, state *primitiveSetState) {
	if object != nil {
		object.Set, object.setInsertionHashes, object.primitiveSetState = items, hashes, state
		return
	}
	v.setSetParts(items, hashes, state)
}

// publishCollection hands the content a member call left in v to the object
// it was copied from. It reports false when other holders still have to be
// searched for. That may be so although the object has the content: a changed
// copy that nobody published may be held somewhere, and the search gives its
// holders the object. One that was dropped costs that search and nothing else.
func (vm *VM) publishCollection(v *Value) bool {
	c := v.Coll
	if c == nil || !canShare(v) {
		return false
	}
	// A member that changed the object itself has nothing left to hand over.
	if vm.sharedObject(v) == nil {
		if c.fwd != nil {
			return false
		}
		from := c.from.root()
		if from == nil || from == c || from.ref != v.Ref || vm.splitBacking(v.Ref) {
			return false
		}
		others := from.apart
		if c.counted {
			others--
		}
		*from = *c
		from.from, from.counted, from.owned, from.ref, from.apart = nil, false, true, v.Ref, max(others, 0)
		if *c = (Coll{fwd: from}); others > 0 {
			return false
		}
	}
	// Every change at first, then one of many: a walk for each change would make
	// a growing list quadratic.
	if vm.publishedChanges++; sharedCollectionsVerify && (vm.publishedChanges < 200 || vm.publishedChanges%97 == 0) {
		vm.verifyHolders(v)
		if vm.publishedChanges < 64 || vm.publishedChanges%970 == 0 {
			vm.verifyNotCached(v)
		}
	}
	return true
}

// contentCopy shares no part with c. The index of a primitive set is left out.
func (c *Coll) contentCopy() Coll {
	saved := *c
	saved.List, saved.Set, saved.MapOrder = slices.Clone(c.List), slices.Clone(c.Set), slices.Clone(c.MapOrder)
	saved.Map, saved.MapKeys = maps.Clone(c.Map), maps.Clone(c.MapKeys)
	saved.setInsertionHashes, saved.primitiveSetState = slices.Clone(c.setInsertionHashes), nil
	if state := c.mapKeySetHashes; state != nil {
		copied := *state
		copied.hashes, copied.heapKeys = slices.Clone(state.hashes), maps.Clone(state.heapKeys)
		saved.mapKeySetHashes = &copied
	}
	return saved
}

// putContentBack takes back every change of the content since saved was made
// with contentCopy, for all holders. saved stays usable.
//
// What tells of the content goes back with it: the hashes of the members, the
// keys the heap has counted, and whether entries are filed under a digest. The
// index of a primitive set is built again when it is next used. What tells of
// the holders stays as it is now, because they stay: the owner, the cached mark
// and the copies apart. A copy that is gone since then costs one search.
//
// A cache can share its content with other VMs. Apex writes an element or entry
// of it in place all the same, and only then is there something to put back.
func (c *Coll) putContentBack(saved Coll) {
	if c = c.root(); c.cached && c.sameContent(&saved) {
		return
	}
	saved = saved.contentCopy()
	c.List, c.Set, c.Map, c.MapKeys, c.MapOrder = saved.List, saved.Set, saved.Map, saved.MapKeys, saved.MapOrder
	c.setInsertionHashes, c.primitiveSetState, c.mapKeySetHashes, c.digested = saved.setInsertionHashes, nil, saved.mapKeySetHashes, saved.digested
}

// mergeBack gives the holders of c, the content of a change that is taken back,
// the object they had before it. In Apex that is one object all the time.
func (c *Coll) mergeBack(old *Coll) {
	if c, old = c.root(), old.root(); c == old {
		return
	}
	c.uncount() // It is no copy apart from the old object any more.
	old.apart += c.apart
	*c = Coll{fwd: old}
}

func (c *Coll) sameContent(other *Coll) bool {
	same := valueSameHeaderAndBacking
	return slices.EqualFunc(c.List, other.List, same) && slices.EqualFunc(c.Set, other.Set, same) &&
		maps.EqualFunc(c.Map, other.Map, same) && maps.EqualFunc(c.MapKeys, other.MapKeys, same) && slices.Equal(c.MapOrder, other.MapOrder)
}

// publishConverted hands the content that a conversion made of before to the
// other holders. A copy that nobody had published before stays apart: a
// conversion is no change by Apex.
func (vm *VM) publishConverted(v *Value, before *Coll) {
	if c := before.root(); v.Coll == before || c == nil || c.from != nil {
		return
	}
	if vm.publishCollection(v); v.Coll.fwd == nil {
		return
	}
	// The converted members may be larger, in every place that holds them.
	vm.heapUntrack()
	vm.noteHeapStaticWrite(*v)
	vm.heapChanged = vm.heapWindow
	vm.heapBoundReach([]Value{*v})
}

// GLADE_SHARED=off keeps the search for other holders after every change.
var sharedCollectionsOff = os.Getenv("GLADE_SHARED") == "off"

// sharedCollectionsVerify looks for the holders all the same and stops the
// process when one of them holds other content. Package tests turn it on.
var sharedCollectionsVerify = os.Getenv("GLADE_SHARED") == "verify"

// callLeftUnchanged reports a call after which the caller has nothing to take
// over from an argument or the receiver: no collection was changed by way of the
// search, and the value came back with the header and content it went in with.
func (vm *VM) callLeftUnchanged(caller map[string]Value, original, updated Value, since uint64) bool {
	if vm.collectionMutationSeq != since || vm.splitBacking(updated.Ref) || !valueSameHeaderAndBacking(original, updated) {
		return false
	}
	if sharedCollectionsVerify && propagateStaleTopLevelAliasSnapshotToScope(caller, snapshotAlias(original), updated) {
		noteSharedCollectionFault("after a call that changed nothing the caller held other content of a " + updated.Type)
	}
	return true
}

// SetSharedCollectionVerification is for package tests: verify every change
// that no longer searches for the other holders of the collection, and note what
// is wrong (TakeSharedCollectionFaults).
func SetSharedCollectionVerification(on bool) (restore func()) {
	previous := sharedCollectionsVerify
	sharedCollectionsVerify = on
	return func() { sharedCollectionsVerify = previous }
}

// verifyHolders walks what the running method and the static fields reach.
// Frames of the callers are left out: they get their content on return. The
// way to a holder with other content is put together only when one is found,
// so that the check allocates nothing that a test could count.
func (vm *VM) verifyHolders(v *Value) {
	held := aliasRefSetPool.Get().(*map[uint64]bool)
	clear(*held)
	defer aliasRefSetPool.Put(held)
	check := holderCheck{ref: v.Ref, kind: v.Kind, content: v.Coll.root(), budget: 2000, seen: *held}
	way, found := check.inMap(vm.Globals)
	statics := func(name string, fields map[string]Field) {
		for field := range fields {
			value := fields[field].Value
			if way, found = check.in(&value); found {
				way = name + "." + field + way
				return
			}
		}
	}
	// A static variable gets its value when its class starts. A machine that has
	// started none, like the clone for a job, can have taken values over.
	for name := range vm.staticInitState {
		if found {
			break
		}
		if class, ok := vm.Classes[name]; ok {
			statics(name, class.StaticFields)
		}
	}
	if len(vm.staticInitState) == 0 {
		for name, class := range vm.Classes {
			if found {
				break
			}
			statics(name, class.StaticFields)
		}
	}
	if found {
		noteSharedCollectionFault(way + " holds other content of a " + v.Type)
	}
}

type holderCheck struct {
	ref     uint64
	kind    ValueKind
	content *Coll
	budget  int
	seen    map[uint64]bool
}

// cacheFields are the fields of a VM that keep values to hand them out again.
// liveFields are those through which Apex itself holds values, or that follow
// what Apex holds. TestEveryFieldWithValuesIsKnown asks for one or the other.
var cacheFields, liveFields = namesOfFields(`
	describeCache fieldDescribeCache globalDescribeCache globalDescribeVersionCaches namedGlobalDescribe changeEventGlobal
	plainTestGlobals plainTestGlobalRawBases plainGlobalProjection globalDescribeProjectionKeys globalDescribeKeysVerified
	globalDescribeOmission globalDescribeKeySize
	describeTabsCache customDataCache managedFeatureValues childRelCache describeShare describeTokenShares describeShareDefinitions
	sharedDescribeFieldMaps pendingFieldMaps standardAPI68Memo metadataDeploys reportInstances subMgmtTestRecords queryCursors
	keptDescribes describeShareTaken
	sfsqlqueryRows sfsqlqueryMetadata fixedSearchResults`), namesOfFields(`
	Globals scopeStack closedSOQLLocals triggerGlobals triggerHidden bindFrame anonymousLocal callStack activeExceptions beforeUpdateFrames
	triggerActivations eventBusTriggerContext testExecutionEntry finishedTestEntry testContext localAsyncJobs asyncLedger savedBatch
	currentFinalizer executionUser eventSubscriberLegacyUser currentPage pageMessages restRequest restResponse userModeDMLRecords
	slackSessions slackActiveSession platformCache cacheScanLocators platformEventSubscriberRoute legacySetTraversal
	frozenClassLookup classOverlay lastAmbiguous mapKeySetBackings localeCase
	heapStaticRoots heapStaticContainers heapSeen heapAccount heapPending heapCheck heapLoops heapMapLiteral heapQueueableRoots hb anonymousHeap
	flowAttempt limits outerTriggerLimits innerTriggerLimits callSite siteChoices boundFrames boundTop boundLearn boundMade
	describeLists escapedCollectionLatest nestedReceiverCache flatAliasIndex rowAliases mapPutParentContainment staticAliasDirectChildren`)

func namesOfFields(text string) map[string]bool {
	out := map[string]bool{}
	for _, name := range strings.Fields(text) {
		out[name] = true
	}
	return out
}

// verifyNotCached stops when a cache of the VM holds a collection that Apex has
// just changed in place: the next one to ask that cache would get the change.
func (vm *VM) verifyNotCached(v *Value) {
	c := v.Coll.root()
	machine := reflect.ValueOf(vm).Elem()
	look := cacheLook{target: reflect.ValueOf(c).Pointer(), budget: 4000, seen: map[uintptr]bool{}}
	for _, i := range cacheFieldsOfVM() {
		if look.in(machine.Field(i), 0) {
			noteSharedCollectionFault("vm." + machine.Type().Field(i).Name + " keeps a " + v.Type + " that Apex has changed; use keepInCache")
		}
	}
}

// cacheFieldsOfVM are the numbers of the cacheFields. Asking a type for its
// fields is slow, and the check runs after every change of a collection.
var cacheFieldsOfVM = sync.OnceValue(func() (numbers []int) {
	machine := reflect.TypeFor[VM]()
	for i := range machine.NumField() {
		if cacheFields[machine.Field(i).Name] {
			numbers = append(numbers, i)
		}
	}
	return numbers
})

var fieldsWithValues sync.Map // reflect.Type -> []int

// valueFields are the numbers of the fields of a struct that lead to a Value.
func valueFields(t reflect.Type) []int {
	if known, ok := fieldsWithValues.Load(t); ok {
		return known.([]int)
	}
	var numbers []int
	for i := range t.NumField() {
		if holdsValues(t.Field(i).Type) {
			numbers = append(numbers, i)
		}
	}
	fieldsWithValues.Store(t, numbers)
	return numbers
}

var valueHolders sync.Map // reflect.Type -> bool

// holdsValues reports a type through which a Value can be reached.
func holdsValues(t reflect.Type) bool {
	if known, ok := valueHolders.Load(t); ok {
		return known.(bool)
	}
	// Static fields are where Apex holds values, whatever index leads to the class.
	open := map[reflect.Type]bool{reflect.TypeOf(VM{}): true, reflect.TypeOf(Class{}): true}
	var reaches func(t reflect.Type) bool
	reaches = func(t reflect.Type) bool {
		if t == reflect.TypeOf(Value{}) {
			return true
		}
		if open[t] {
			return false
		}
		open[t] = true
		switch t.Kind() {
		case reflect.Map, reflect.Slice, reflect.Array, reflect.Pointer:
			return reaches(t.Elem())
		case reflect.Struct:
			for i := range t.NumField() {
				if reaches(t.Field(i).Type) {
					return true
				}
			}
		}
		return false
	}
	found := reaches(t)
	valueHolders.Store(t, found)
	return found
}

type cacheLook struct {
	target uintptr
	budget int
	seen   map[uintptr]bool
}

func (l *cacheLook) in(v reflect.Value, depth int) bool {
	if l.budget--; l.budget < 0 || depth > 12 {
		return false
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() || l.seen[v.Pointer()] {
			return false
		}
		l.seen[v.Pointer()] = true
		if v.Pointer() == l.target {
			return true
		}
		return holdsValues(v.Type()) && l.in(v.Elem(), depth+1)
	case reflect.Map:
		if v.IsNil() || l.seen[v.Pointer()] {
			return false
		}
		l.seen[v.Pointer()] = true
		if !holdsValues(v.Type().Elem()) {
			return false
		}
		for entries := v.MapRange(); entries.Next(); {
			if l.in(entries.Value(), depth+1) {
				return true
			}
		}
	case reflect.Slice, reflect.Array:
		if !holdsValues(v.Type().Elem()) {
			return false
		}
		for i := range v.Len() {
			if l.in(v.Index(i), depth+1) {
				return true
			}
		}
	case reflect.Struct:
		// Tests share some caches, and another one can write to it now.
		unlock, free := lockForReading(v)
		if !free {
			return false
		}
		defer unlock()
		for _, i := range valueFields(v.Type()) {
			if l.in(v.Field(i), depth+1) {
				return true
			}
		}
	}
	return false
}

var (
	mutexType   = reflect.TypeFor[sync.Mutex]()
	rwMutexType = reflect.TypeFor[sync.RWMutex]()
	typeLocks   sync.Map // reflect.Type -> int, the field with the lock or -1
)

// lockField finds the lock that a struct has beside its maps.
func lockField(t reflect.Type) int {
	if known, ok := typeLocks.Load(t); ok {
		return known.(int)
	}
	at := -1
	for i := range t.NumField() {
		if field := t.Field(i).Type; field == mutexType || field == rwMutexType {
			at = i
			break
		}
	}
	typeLocks.Store(t, at)
	return at
}

// lockForReading takes the lock of a cache, if it has one. It gives up after a
// while: the running test itself can hold the lock when it changes a collection.
func lockForReading(v reflect.Value) (unlock func(), free bool) {
	at := lockField(v.Type())
	if at < 0 || !v.CanAddr() {
		return func() {}, true
	}
	try := func() bool { return false }
	switch lock := unsafe.Pointer(v.Field(at).UnsafeAddr()); v.Field(at).Type() {
	case mutexType:
		try, unlock = (*sync.Mutex)(lock).TryLock, (*sync.Mutex)(lock).Unlock
	case rwMutexType:
		try, unlock = (*sync.RWMutex)(lock).TryRLock, (*sync.RWMutex)(lock).RUnlock
	}
	for tries := 0; !try(); tries++ {
		if tries == 200 {
			return nil, false
		}
		time.Sleep(50 * time.Microsecond)
	}
	return unlock, true
}

func (c *holderCheck) in(x *Value) (way string, found bool) {
	if c.budget--; c.budget < 0 || x.Ref == 0 && x.Fields == nil && x.Coll == nil {
		return "", false
	}
	if x.Ref == c.ref && x.Kind == c.kind && x.Coll.root() != c.content && canShare(x) {
		return "", true
	}
	if x.Ref != 0 {
		if c.seen[x.Ref] {
			return "", false
		}
		c.seen[x.Ref] = true
	}
	if way, found = c.inMap(x.Fields); found {
		return way, true
	}
	if way, found = c.inMap(x.Coll.GetMap()); found {
		return way, true
	}
	items := x.Coll.GetList()
	for i := range items {
		if way, found = c.in(&items[i]); found {
			return "[" + strconv.Itoa(i) + "]" + way, true
		}
	}
	return "", false
}

func (c *holderCheck) inMap(m map[string]Value) (way string, found bool) {
	for name, x := range m {
		if way, found = c.in(&x); found {
			return "." + name + way, true
		}
	}
	return "", false
}

// emptied gives a Coll for a clone to fill: new containers of the same sizes,
// a copy of the key order and the set history, and the state of v's own Coll.
func (v *Value) emptied(c *Coll) *Coll {
	if c = c.root(); c == nil {
		if v.Ref != 0 && mutableCollectionKind(v.Kind) {
			return &Coll{} // One object also when it is empty.
		}
		return nil
	}
	out := Coll{primitiveSetState: v.Coll.getPrimitive(), mapKeySetHashes: v.Coll.getKeyHashes(), digested: c.digested}
	if c.Map != nil {
		out.Map = make(map[string]Value, len(c.Map))
	}
	if c.MapKeys != nil {
		out.MapKeys = make(map[string]Value, len(c.MapKeys))
	}
	if c.MapOrder != nil {
		out.MapOrder = append([]string(nil), c.MapOrder...)
	}
	if c.List != nil {
		out.List = make([]Value, len(c.List))
	}
	if c.Set != nil {
		out.Set = make([]Value, len(c.Set))
		if c.setInsertionHashes != nil {
			out.setInsertionHashes = make([]setInsertionHash, len(c.Set))
			copy(out.setInsertionHashes, c.setInsertionHashes)
		}
	} else {
		out.setInsertionHashes = c.setInsertionHashes
	}
	if mutableCollectionKind(v.Kind) {
		return &out
	}
	return NewColl(out)
}

// settle drops a Coll that lost its last part. One that can still be published
// stays: the object it was copied from has to become empty too. And so does that
// of a collection with an identity: its holders share it, empty or not.
func (v *Value) settle() {
	if v.Coll.from == nil && (v.Ref == 0 || !mutableCollectionKind(v.Kind)) {
		v.Coll = NewColl(*v.Coll)
	}
}

func sameHeader[T any](a, b []T) bool {
	return unsafe.SliceData(a) == unsafe.SliceData(b) && len(a) == len(b) && cap(a) == cap(b)
}

func (v *Value) SetList(items []Value) {
	if sameHeader(items, v.Coll.GetList()) {
		return
	}
	if v.fork().List = items; items == nil {
		v.settle()
	}
}

func (v *Value) SetSet(items []Value) {
	if sameHeader(items, v.Coll.GetSet()) {
		return
	}
	if v.fork().Set = items; items == nil {
		v.settle()
	}
}

func (v *Value) SetMap(items map[string]Value) {
	if items == nil && v.Coll.GetMap() == nil {
		return
	}
	c := v.fork()
	c.Map, c.mapKeySetHashes = items, nil
	if items == nil {
		v.settle()
	}
}

func (v *Value) SetMapKeys(keys map[string]Value) {
	if keys == nil && v.Coll.GetMapKeys() == nil {
		return
	}
	if v.fork().MapKeys = keys; keys == nil {
		v.settle()
	}
}

func (v *Value) SetMapOrder(order []string) {
	if sameHeader(order, v.Coll.GetMapOrder()) {
		return
	}
	if v.fork().MapOrder = order; order == nil {
		v.settle()
	}
}

// setSetParts sets the members of a Set, their history and the state that
// belongs to both, with one new Coll.
func (v *Value) setSetParts(items []Value, hashes []setInsertionHash, state *primitiveSetState) {
	c := v.fork()
	c.Set, c.setInsertionHashes, c.primitiveSetState = items, hashes, state
}

// firstKey is the content of a map together with the order of its only key.
type firstKey struct {
	Coll
	key [1]string
}

// AddMapOrder appends a key text to the insertion order, in this Value only.
// The first key costs one allocation, for the content and the order together.
// Its order has no spare room: two copies that each add a key stay apart.
func (v *Value) AddMapOrder(key string) {
	order := v.Coll.GetMapOrder()
	if cap(order) != 0 {
		v.SetMapOrder(append(order, key))
		return
	}
	first := &firstKey{key: [1]string{key}}
	first.Coll.copyFrom(v.Coll)
	first.Coll.count()
	first.Coll.MapOrder = first.key[:]
	v.Coll = &first.Coll
}

func (v *Value) setHashes(hashes []setInsertionHash) {
	if sameHeader(hashes, v.Coll.getHashes()) {
		return
	}
	if v.fork().setInsertionHashes = hashes; hashes == nil {
		v.settle()
	}
}

func (v *Value) setPrimitive(state *primitiveSetState) {
	if state == v.Coll.getPrimitive() {
		return
	}
	if v.forkIndex().primitiveSetState = state; state == nil {
		v.settle()
	}
}

func (v *Value) setKeyHashes(cache *mapKeySetState) {
	if cache == v.Coll.getKeyHashes() {
		return
	}
	if v.forkIndex().mapKeySetHashes = cache; cache == nil {
		v.settle()
	}
}

// valueWire is the JSON form of a Value. Its fields keep their order.
type valueWire struct {
	Kind    ValueKind        `json:"kind"`
	Int     int64            `json:"int,omitempty"`
	Decimal float64          `json:"decimal,omitempty"`
	Bool    bool             `json:"bool,omitempty"`
	Text    string           `json:"text,omitempty"`
	Type    string           `json:"type,omitempty"`
	Fields  map[string]Value `json:"fields,omitempty"`
	List    []Value          `json:"list,omitempty"`
	Set     []Value          `json:"set,omitempty"`
	Map     map[string]Value `json:"map,omitempty"`
}

func wireValue(v Value) valueWire {
	return valueWire{Kind: v.Kind, Int: v.Int, Decimal: v.Decimal, Bool: v.Bool, Text: v.Text, Type: v.Type, Fields: v.Fields,
		List: v.Coll.GetList(), Set: v.Coll.GetSet(), Map: v.Coll.GetMap()}
}

func (v *Value) UnmarshalJSON(data []byte) error {
	w := wireValue(*v)
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	v.Kind, v.Int, v.Decimal, v.Bool, v.Text, v.Type, v.Fields = w.Kind, w.Int, w.Decimal, w.Bool, w.Text, w.Type, w.Fields
	v.SetList(w.List)
	v.SetSet(w.Set)
	v.SetMap(w.Map)
	return nil
}
