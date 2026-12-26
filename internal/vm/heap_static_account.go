package vm

import (
	"bytes"
	"os"
	"sort"
	"strings"
	"unsafe"
)

// The static snapshot (heapCheck.statics) prices the static graph without
// walking it. It lives as long as the VM's static graph stays unchanged, not
// just for one frame, and is dropped by the first event that can change that
// graph:
//
//   - a static store that changes the static roots or adds or removes a
//     container or a shared string (see repriceStaticScalar);
//   - a mutation site (heapChange, heapClear, heapFieldChange and the other
//     slot writers) whose owner is a static container or shares backing
//     storage with one;
//   - an opaque native operation that can reach a static container through
//     its receiver or arguments, or that called back into Apex;
//   - a DML statement, whose engine writes record fields between triggers;
//   - entry to Apex bytecode called by native code that could have written
//     the static graph before the callback; its writes after the callback
//     are checked at the next callback or when the native code returns.
//
// Apex statements report every write to a container at a mutation site, so
// Apex code calling Apex code keeps the snapshot. The priced total is the
// same as a full walk: heapVerifyAgainstFullWalk compares them in tests.

// heapStaticSpan is the element range of a static List or Set backing.
type heapStaticSpan struct{ lo, hi uintptr }

// A scalar replacement can change the charge without changing which containers
// and shared strings the statement walk visits. Explicit samples deduplicate
// short strings too, so they still rebuild their scalar index.
func (vm *VM) repriceStaticScalar(fields map[string]Field, previous, next Value) {
	if !vm.heapStaticRootsOK || vm.heapStaticRootsLen != len(vm.Classes) ||
		!heapScalarKind(previous.Kind) || !heapScalarKind(next.Kind) ||
		heapLongString(previous) || heapLongString(next) {
		return
	}
	delta := approxValueSizeSeen(next, nil) - approxValueSizeSeen(previous, nil)
	if delta != 0 {
		totalDelta, addr := 0, heapFieldsAddr(fields)
		for _, root := range vm.heapStaticRoots {
			if heapFieldsAddr(root) == addr {
				totalDelta += delta
			}
		}
		vm.heapStaticScalarTotal += totalDelta
		if snapshot := vm.heapCheck.statics; snapshot != nil {
			snapshot.total += totalDelta
		}
	}
	vm.heapStaticFlatOK = true
	vm.heapStaticSampleOK = false
	if account := vm.heapAccount; account != nil {
		account.staticsDirty = true
	}
	vm.invalidateHeapCheckLocals()
}

// record notes the backing storage of a static container during capture.
// Two values with different identities can still share a backing.
func (s *heapStaticWalk) record(v Value, bit uint8) {
	switch bit {
	case heapObjectBit:
		s.addMap(heapMapAddr(v.Fields))
	case heapMapBit:
		s.addMap(heapMapAddr(v.Coll.GetMap()))
	case heapListBit:
		s.addSpan(v.Coll.GetList())
	case heapSetBit:
		s.addSpan(v.Coll.GetSet())
	}
}

func (s *heapStaticWalk) addMap(ptr uintptr) {
	if ptr == 0 {
		return
	}
	if s.maps == nil {
		s.maps = make(map[uintptr]struct{})
	}
	s.maps[ptr] = struct{}{}
}

func heapSliceSpan(items []Value) (heapStaticSpan, bool) {
	if len(items) == 0 {
		return heapStaticSpan{}, false
	}
	lo := uintptr(unsafe.Pointer(unsafe.SliceData(items)))
	return heapStaticSpan{lo, lo + uintptr(len(items))*unsafe.Sizeof(items[0])}, true
}

func (s *heapStaticWalk) addSpan(items []Value) {
	if span, ok := heapSliceSpan(items); ok {
		s.spans = append(s.spans, span)
		s.spansSorted = false
	}
}

// overlaps reports whether items shares any element slot with a static
// List or Set backing.
func (s *heapStaticWalk) overlaps(items []Value) bool {
	span, ok := heapSliceSpan(items)
	if !ok || len(s.spans) == 0 {
		return false
	}
	if !s.spansSorted {
		sort.Slice(s.spans, func(i, j int) bool { return s.spans[i].lo < s.spans[j].lo })
		// Merge overlapping spans so each probe needs one predecessor.
		merged := s.spans[:0]
		for _, next := range s.spans {
			if n := len(merged); n != 0 && next.lo <= merged[n-1].hi {
				merged[n-1].hi = max(merged[n-1].hi, next.hi)
				continue
			}
			merged = append(merged, next)
		}
		s.spans = merged
		s.spansSorted = true
	}
	i := sort.Search(len(s.spans), func(i int) bool { return s.spans[i].lo >= span.hi })
	return i > 0 && s.spans[i-1].hi > span.lo
}

// holds reports whether a write to v can change the static graph.
func (s *heapStaticWalk) holds(v Value) bool {
	if v.Ref != 0 {
		if _, ok := s.views[v.Ref]; ok {
			return true
		}
	}
	switch v.Kind {
	case ValueMap:
		if v.mapKeySetSource != nil {
			return true
		}
		_, ok := s.maps[heapMapAddr(v.Coll.GetMap())]
		return ok
	case ValueObject:
		_, ok := s.maps[heapMapAddr(v.Fields)]
		return ok
	case ValueList:
		return s.overlaps(v.Coll.GetList())
	case ValueSet:
		return s.overlaps(v.Coll.GetSet())
	}
	return false
}

// reaches reports whether any container under the values is held by the
// static graph, so native code given the values could change it.
func (s *heapStaticWalk) reaches(values ...Value) bool {
	var seen map[uintptr]struct{}
	var walk func(v Value, depth int) bool
	walk = func(v Value, depth int) bool {
		if !heapContainerKind(v.Kind) {
			return false
		}
		if s.holds(v) {
			return true
		}
		var key uintptr
		switch v.Kind {
		case ValueMap:
			key = heapMapAddr(v.Coll.GetMap())
		case ValueObject:
			key = heapMapAddr(v.Fields)
		case ValueList:
			key = uintptr(unsafe.Pointer(unsafe.SliceData(v.Coll.GetList())))
		case ValueSet:
			key = uintptr(unsafe.Pointer(unsafe.SliceData(v.Coll.GetSet())))
		}
		if key != 0 {
			if seen == nil {
				seen = make(map[uintptr]struct{})
			}
			if _, done := seen[key]; done {
				return false
			}
			seen[key] = struct{}{}
		}
		switch v.Kind {
		case ValueList:
			for i := range v.Coll.GetList() {
				if walk(v.Coll.GetList()[i], depth+1) {
					return true
				}
			}
		case ValueSet:
			for i := range v.Coll.GetSet() {
				if walk(v.Coll.GetSet()[i], depth+1) {
					return true
				}
			}
		case ValueMap:
			for _, item := range v.Coll.GetMap() {
				if walk(item, depth+1) {
					return true
				}
			}
			for _, item := range v.Coll.GetMapKeys() {
				if walk(item, depth+1) {
					return true
				}
			}
		case ValueObject:
			for _, item := range v.Fields {
				if walk(item, depth+1) {
					return true
				}
			}
		}
		return false
	}
	for _, v := range values {
		if walk(v, 0) {
			return true
		}
	}
	return false
}

// noteHeapStaticWrite runs at a mutation site before or after owner changes.
func (vm *VM) noteHeapStaticWrite(owner Value) {
	vm.heapMutations++
	if s := vm.heapCheck.statics; s != nil && s.holds(owner) {
		vm.heapCheck.statics = nil
	}
}

func (vm *VM) dropHeapStaticSnapshot() {
	vm.heapMutations++
	vm.heapCheck.statics = nil
}

// heapOpaqueSection is native code that runs between Apex statements. With
// reach set, it writes only to containers under values.
type heapOpaqueSection struct {
	reach  bool
	values []Value
	name   string
	// named marks a call written as a dotted name. The name may not resolve
	// before dispatch, or may resolve to a property's backing value, so
	// callValueMember reports the receiver it dispatches on.
	named bool
	// receiver is an object the section may write. With getter set it is a
	// describe object read by a getter, which may write only its own fields,
	// such as a lazily built member list.
	receiver    Value
	getter      bool
	receiverSig uint64
	// The heap bound prices what a section may have written when it ends (see
	// heapBoundSection). call marks one native call expression, dispatched
	// that callValueMember judged its receiver, and wrote the values its
	// member calls may have written without a hook.
	call, dispatched bool
	wrote            []Value
	// called: Apex bytecode ran inside the section.
	called bool
	// path: the receiver is named by a path that resolves only as the call is
	// dispatched. reports: the native code reports its own writes to the bound.
	path, reports bool
	// owned is the storage watch fills, and end closes the section. Both stay
	// with the section when it is reused.
	owned []Value
	end   func()
}

// watch has the section cover a receiver and the arguments of its call.
func (o *heapOpaqueSection) watch(receiver Value, args []Value) {
	o.owned = append(append(o.owned[:0], receiver), args...)
	o.values = o.owned
}

// mayWriteStatics reports whether the section could have written the static
// graph the snapshot describes.
func (o *heapOpaqueSection) mayWriteStatics(s *heapStaticWalk) bool {
	if o.getter {
		if s.holds(o.receiver) && heapShallowSig(o.receiver) != o.receiverSig {
			return true
		}
	} else if s.reaches(o.receiver) {
		return true
	}
	return !o.reach || s.reaches(o.values...)
}

func (o *heapOpaqueSection) setGetter(receiver Value) {
	o.receiver, o.getter, o.receiverSig = receiver, true, heapShallowSig(receiver)
}

// heapShallowSig summarizes an object's own fields: names, kinds and
// container identities. A getter that caches a member in the object changes
// it.
func heapShallowSig(v Value) uint64 {
	h := uint64(len(v.Fields))*0x9e3779b97f4a7c15 ^ uint64(heapMapAddr(v.Fields))
	if sharedDescribeResult(v) {
		return h // A write moves the object to a map of its own.
	}
	for key, item := range v.Fields {
		sig := heapRootSigOf(item)
		e := uint64(len(key))<<32 ^ item.Ref ^ uint64(sig.ptr) ^ uint64(sig.n)<<40 ^ uint64(len(item.Text))<<16
		for i := 0; i < len(key); i++ {
			e = e*1099511628211 ^ uint64(key[i])
		}
		for i := 0; i < len(item.Kind); i++ {
			e = e*1099511628211 ^ uint64(item.Kind[i])
		}
		h += e * 0xbf58476d1ce4e5b9 // Order-independent: map iteration order varies.
	}
	return h
}

// heapPureStaticCall reports a platform static method that writes none of
// its arguments: String, Math and JSON serialization. An Apex toString or
// serializer callback still reports its own writes.
func heapPureStaticCall(callee string) bool {
	var buf asciiLowerBuffer
	owner, member, ok := bytes.Cut(buf.lower(callee), []byte("."))
	if !ok || bytes.IndexByte(member, '.') >= 0 {
		return false
	}
	switch string(owner) {
	case "string", "math":
		return true
	case "json":
		return bytes.HasPrefix(member, []byte("serialize"))
	}
	return false
}

// heapDescribeGetter reports a getter on a describe object: a
// Schema.Describe*Result, token or other Schema value. These return values
// and write at most the object's own fields.
func heapDescribeGetter(method string, receiver Value) bool {
	if receiver.Kind != ValueObject || receiver.classInstance || receiver.Fields == nil {
		return false
	}
	typ := strings.TrimPrefix(receiver.Type, "Schema.")
	if typ == receiver.Type && !strings.HasPrefix(typ, "Describe") {
		return false
	}
	lower := strings.ToLower(method)
	return strings.HasPrefix(lower, "get") || strings.HasPrefix(lower, "is")
}

func (vm *VM) enterHeapGetter(receiver Value) *heapOpaqueSection {
	section := vm.openHeapSection(true)
	section.setGetter(receiver)
	return section
}

// noteHeapReceiver adds the receiver a dotted call dispatches on to its
// section. Implicit fields, properties and outer variables resolve only
// during dispatch. Collection methods report their own writes at a mutation
// site, and so do the statements of an Apex method.
func (vm *VM) noteHeapReceiver(receiver Value, method string) {
	n := len(vm.heapCheck.sections)
	if n == 0 || !vm.heapCheck.sections[n-1].named {
		return
	}
	section := vm.heapCheck.sections[n-1]
	section.named = false
	if receiver.Kind != ValueObject || vm.heapApexCallee(method, receiver, true) {
		return
	}
	if len(section.values) != 0 && receiver.Fields != nil && heapMapAddr(section.values[0].Fields) == heapMapAddr(receiver.Fields) {
		return // The name already resolved to this object.
	}
	if heapDescribeGetter(method, receiver) {
		section.setGetter(receiver)
		return
	}
	section.receiver = receiver
}

// enterHeapOpaque marks native code that can call back into Apex. The
// returned function ends the section. The snapshot survives the section when
// reach is set and no container under values belongs to the static graph.
func (vm *VM) enterHeapOpaque(reach bool, values ...Value) func() {
	if vm.limitMode != LimitModeStrict {
		return func() {}
	}
	section := vm.openHeapSection(reach)
	section.values = values
	return section.end
}

// enterHeapDML marks a DML statement. The engine writes records around triggers
// and flows, including the Trigger.new records it handed to them, not only the
// operand, so no static snapshot survives it. The bound does: the engine works
// on its own records, and populateDMLResultFields reports what it writes back.
func (vm *VM) enterHeapDML() func() {
	if vm.limitMode != LimitModeStrict {
		return func() {}
	}
	section := vm.openHeapSection(false)
	section.reports = true
	return section.end
}

// openHeapPathSection covers a call on a path that can name any container,
// so no static snapshot survives it. The bound waits for the dispatcher to
// judge the receiver (heapBoundMemberCall).
func (vm *VM) openHeapPathSection(args []Value) *heapOpaqueSection {
	section := vm.openHeapSection(false)
	section.values, section.path = args, true
	return section
}

// openHeapSection starts a section in a record a closed section left behind.
// Nearly every native call opens one and it holds whole values, so a new
// record each time cost more than many of the calls it watched.
func (vm *VM) openHeapSection(reach bool) *heapOpaqueSection {
	c := &vm.heapCheck
	var section *heapOpaqueSection
	if n := len(c.closed); n != 0 {
		section, c.closed = c.closed[n-1], c.closed[:n-1]
	} else {
		section = new(heapOpaqueSection)
		section.end = func() { vm.closeHeapSection(section) }
	}
	section.reach = reach
	c.sections = append(c.sections, section)
	return section
}

func (vm *VM) closeHeapSection(section *heapOpaqueSection) {
	c := &vm.heapCheck
	vm.heapBoundSection(section, true)
	n := len(c.sections)
	last := n != 0 && c.sections[n-1] == section
	if last {
		c.sections = c.sections[:n-1]
	}
	if c.statics != nil && section.mayWriteStatics(c.statics) {
		c.statics = nil
	}
	if last {
		clear(section.owned)
		clear(section.wrote)
		*section = heapOpaqueSection{owned: section.owned[:0], wrote: section.wrote[:0], end: section.end}
		c.closed = append(c.closed, section)
	}
}

// enterHeapCallback runs when bytecode starts. Called from native code, it
// drops the snapshot if the open sections could have written the static
// graph so far. Their later writes are checked at the next callback or at the
// end of the section, before any other Apex statement runs. The callback's
// own statements report their writes as usual.
func (vm *VM) enterHeapCallback() func() {
	c := &vm.heapCheck
	if len(c.sections) == 0 {
		return nil
	}
	sections := c.sections
	c.sections = sections[len(sections):]
	for _, section := range sections {
		section.called = true
		vm.heapBoundSection(section, false)
	}
	if c.statics != nil {
		for _, section := range sections {
			if section.mayWriteStatics(c.statics) {
				c.statics = nil
				break
			}
		}
	}
	return func() { c.sections = sections }
}

// heapPureNativeCall reports a native call that writes no existing value:
// String methods, and reads of a List, Set or Map. Apex callbacks for keys
// and elements still count as callbacks.
func heapPureNativeCall(method string, receiver Value) bool {
	switch receiver.Kind {
	case ValueString:
		// A String read off an SObject field dispatches addError to the
		// record, which grows it.
		return !strings.EqualFold(method, "addError")
	case ValueList, ValueSet, ValueMap:
		if receiver.mapKeySetSource != nil && fieldMapHolderDescriptor(receiver) == nil {
			return false
		}
		switch strings.ToLower(method) {
		case "size", "isempty", "get", "containskey", "contains", "containsall", "indexof", "keyset", "values", "clone", "deepclone", "equals", "hashcode", "tostring", "getsobjecttype":
			return true
		}
	}
	return false
}

// heapApexCallee reports a call that dispatches to an Apex method or
// constructor of a project class. Its statements report their own writes.
// Anything else is treated as native.
func (vm *VM) heapApexCallee(callee string, receiver Value, hasReceiver bool) bool {
	if strings.HasPrefix(callee, "new:") || strings.HasPrefix(callee, "newlit:") {
		// Construction makes a new value; a project constructor is Apex.
		return true
	}
	if hasReceiver {
		if receiver.Kind != ValueObject || !receiver.classInstance {
			return false
		}
		return vm.heapClassDeclares(receiver.Type, callee, true)
	}
	owner, member, inherit := vm.currentClass, callee, true
	if dot := strings.LastIndexByte(callee, '.'); dot >= 0 {
		owner, member, inherit = callee[:dot], callee[dot+1:], false
		if strings.EqualFold(owner, "this") {
			owner, inherit = vm.currentClass, true
		} else if strings.EqualFold(owner, "super") {
			// The class's own method of that name does not answer. Often a
			// platform base class does, for a method the class overrides.
			class, ok := vm.classEntryRaw(vm.currentClass)
			if !ok {
				return false
			}
			owner, inherit = vm.resolvedSuperClassName(class), true
		} else if v, ok := vm.heapPathValue(owner); ok {
			return v.Kind == ValueObject && v.classInstance && vm.heapClassDeclares(v.Type, member, true)
		} else if v, ok := vm.Globals["this"].Fields[owner]; ok {
			// An instance field hides a class of the same name.
			return v.Kind == ValueObject && v.classInstance && vm.heapClassDeclares(v.Type, member, true)
		}
	}
	if owner == "" || member == "" || strings.Contains(member, ":") || strings.HasPrefix(member, "__") {
		return false
	}
	return vm.heapClassDeclares(owner, member, inherit)
}

// heapPathValue resolves a dotted path that starts at a local, through
// object fields, as the evaluator would read the receiver of a call.
func (vm *VM) heapPathValue(path string) (Value, bool) {
	first, rest, _ := strings.Cut(path, ".")
	name, ok := vm.lookupGlobalName(first)
	if !ok {
		return Value{}, false
	}
	v := vm.Globals[name]
	for rest != "" {
		var segment string
		segment, rest, _ = strings.Cut(rest, ".")
		if v.Kind != ValueObject {
			return Value{}, false
		}
		next, ok := v.Fields[segment]
		if !ok {
			found := false
			for key, item := range v.Fields {
				if strings.EqualFold(key, segment) {
					next, found = item, true
					break
				}
			}
			if !found {
				return Value{}, false
			}
		}
		v = next
	}
	return v, true
}

type heapApexKey struct {
	class, member string
	inherit       bool
}

// heapClassDeclares reports whether a project class, or with inherit one of
// its superclasses, declares a method named member.
func (vm *VM) heapClassDeclares(className, member string, inherit bool) bool {
	c := &vm.heapCheck
	if c.apexCallees == nil || c.apexClasses != len(vm.Classes) {
		c.apexCallees, c.apexClasses = make(map[heapApexKey]bool), len(vm.Classes)
	}
	key := heapApexKey{className, member, inherit} // The lookup below ignores case.
	if declared, ok := c.apexCallees[key]; ok {
		return declared
	}
	declared := vm.heapClassDeclaresUncached(className, member, inherit)
	c.apexCallees[key] = declared
	return declared
}

func (vm *VM) heapClassDeclaresUncached(className, member string, inherit bool) bool {
	for depth := 0; className != "" && depth < 16; depth++ {
		class, ok := vm.classEntryRaw(className)
		if !ok || class.PlatformType || class.lazy != nil {
			return false
		}
		name := className + "." + member
		if _, owner := vm.methodOverlay.lookupMethod(name); owner != nil {
			return true
		}
		if _, ok := vm.Methods[name]; ok {
			return true
		}
		for name, method := range class.Methods {
			if strings.EqualFold(name, member) || strings.EqualFold(apexMethodMemberName(method.Name), member) {
				return true
			}
		}
		if !inherit {
			return false
		}
		className = class.SuperClass
	}
	return false
}

// heapOpaqueCall opens a native section for a call the evaluator dispatches
// outside Apex bytecode. It returns nil for an Apex callee.
func (vm *VM) heapOpaqueCall(callee string, receiver Value, hasReceiver bool, args []Value) *heapOpaqueSection {
	if vm.limitMode != LimitModeStrict || vm.heapApexCallee(callee, receiver, hasReceiver) {
		return nil
	}
	section := vm.enterHeapCall(callee, receiver, hasReceiver, args)
	section.call, section.name = true, callee
	return section
}

func (vm *VM) enterHeapCall(callee string, receiver Value, hasReceiver bool, args []Value) *heapOpaqueSection {
	if hasReceiver {
		if heapDescribeGetter(callee, receiver) {
			return vm.enterHeapGetter(receiver)
		}
		section := vm.openHeapSection(true)
		if !heapPureNativeCall(callee, receiver) && !heapObservedXmlReaderCall(receiver, callee) {
			section.watch(receiver, args)
		}
		return section
	}
	dot := strings.LastIndexByte(callee, '.')
	if dot <= 0 {
		section := vm.openHeapSection(true)
		section.values = args
		return section
	}
	if heapPureStaticCall(callee) {
		if _, local := vm.lookupGlobalName(callee[:dot]); !local {
			return vm.openHeapSection(true)
		}
	}
	root := callee[:dot]
	v, ok := vm.heapPathValue(root)
	if !ok {
		v, ok = vm.heapStoredRead(root)
	}
	if ok {
		if heapPureNativeCall(callee[dot+1:], v) || heapObservedXmlReaderCall(v, callee[dot+1:]) {
			return vm.openHeapSection(true)
		}
		if heapDescribeGetter(callee[dot+1:], v) {
			return vm.enterHeapGetter(v)
		}
		// The name may still resolve elsewhere during dispatch.
		section := vm.openHeapSection(true)
		section.watch(v, args)
		section.named = true
		return section
	}
	first, _, _ := strings.Cut(root, ".")
	if strings.EqualFold(first, "this") || strings.EqualFold(first, "super") {
		// A field of this object can hold a static container.
		return vm.openHeapPathSection(args)
	}
	if _, local := vm.lookupGlobalName(first); local {
		// A path through a local can name any container under it.
		return vm.openHeapPathSection(args)
	}
	if class, ok := vm.classEntryRaw(first); ok && !class.PlatformType {
		// A path through a project class can name a static container.
		return vm.openHeapPathSection(args)
	}
	section := vm.openHeapSection(true)
	section.values, section.named = args, true
	return section
}

// SetHeapFullWalkVerification makes strict heap measurements compare
// themselves with a full walk and panic on a mismatch. Sampled verification
// checks the first heapVerifyFullBudget measurements of each VM, then every
// heapVerifyThinEvery-th, so a long conformance run stays linear. The checks
// between those run as they do outside of tests: the bound decides them. For
// the first heapVerifyFullBudget checks of each VM the bound starts every
// statement at the exact figure, so growth that native code does not report
// shows at once. Conformance tests turn it on; it is not safe to toggle while a
// VM runs.
func SetHeapFullWalkVerification(on, sampled bool) (restore func()) {
	previous, previousSampled, previousBound := heapVerifyAgainstFullWalk, heapVerifySampled, heapBoundSampled
	previousEvery, previousFirst := heapBoundVerifyEvery, heapBoundVerifyFirst
	heapVerifyAgainstFullWalk, heapVerifySampled, heapBoundSampled = on, sampled, sampled
	if on && os.Getenv("GLADE_HEAP_BOUND_VERIFY") == "" {
		heapBoundVerifyEvery, heapBoundVerifyFirst = 1, heapVerifyFullBudget
	}
	return func() {
		heapVerifyAgainstFullWalk, heapVerifySampled, heapBoundSampled = previous, previousSampled, previousBound
		heapBoundVerifyEvery, heapBoundVerifyFirst = previousEvery, previousFirst
	}
}
