package vm

import (
	"sort"
	"strings"
	"unsafe"
)

// The static snapshot (heapCheck.statics) prices the static graph without
// walking it. It lives as long as the VM's static graph stays unchanged, not
// just for one frame, and is dropped by the first event that can change that
// graph:
//
//   - a static store, which clears heapStaticFlatOK and rebuilds the flat
//     field list (buildStaticHeapFlat);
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

// record notes the backing storage of a static container during capture.
// Two values with different identities can still share a backing.
func (s *heapStaticWalk) record(v Value, bit uint8) {
	switch bit {
	case heapObjectBit:
		s.addMap(heapMapAddr(v.Fields))
	case heapMapBit:
		s.addMap(heapMapAddr(v.Map))
	case heapListBit:
		s.addSpan(v.List)
	case heapSetBit:
		s.addSpan(v.Set)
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
		_, ok := s.maps[heapMapAddr(v.Map)]
		return ok
	case ValueObject:
		_, ok := s.maps[heapMapAddr(v.Fields)]
		return ok
	case ValueList:
		return s.overlaps(v.List)
	case ValueSet:
		return s.overlaps(v.Set)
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
			key = heapMapAddr(v.Map)
		case ValueObject:
			key = heapMapAddr(v.Fields)
		case ValueList:
			key = uintptr(unsafe.Pointer(unsafe.SliceData(v.List)))
		case ValueSet:
			key = uintptr(unsafe.Pointer(unsafe.SliceData(v.Set)))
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
			for i := range v.List {
				if walk(v.List[i], depth+1) {
					return true
				}
			}
		case ValueSet:
			for i := range v.Set {
				if walk(v.Set[i], depth+1) {
					return true
				}
			}
		case ValueMap:
			for _, item := range v.Map {
				if walk(item, depth+1) {
					return true
				}
			}
			for _, item := range v.MapKeys {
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
	if s := vm.heapCheck.statics; s != nil && s.holds(owner) {
		vm.heapCheck.statics = nil
	}
}

func (vm *VM) dropHeapStaticSnapshot() {
	vm.heapCheck.statics = nil
}

// heapOpaqueSection is native code that runs between Apex statements. With
// reach set, it writes only to containers under values.
type heapOpaqueSection struct {
	reach  bool
	values []Value
	name   string
	// getter is a describe object read by a getter; the section may write
	// only its own fields, such as a lazily built member list.
	getter    Value
	getterSig uint64
}

// mayWriteStatics reports whether the section could have written the static
// graph the snapshot describes.
func (o *heapOpaqueSection) mayWriteStatics(s *heapStaticWalk) bool {
	if o.getter.Fields != nil && heapShallowSig(o.getter) != o.getterSig {
		return true
	}
	return !o.reach || s.reaches(o.values...)
}

// heapShallowSig summarizes an object's own fields: names, kinds and
// container identities. A getter that caches a member in the object changes
// it.
func heapShallowSig(v Value) uint64 {
	h := uint64(len(v.Fields))*0x9e3779b97f4a7c15 ^ uint64(heapMapAddr(v.Fields))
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
	owner, member, ok := strings.Cut(strings.ToLower(callee), ".")
	if !ok || strings.Contains(member, ".") {
		return false
	}
	switch owner {
	case "string", "math":
		return true
	case "json":
		return strings.HasPrefix(member, "serialize")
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

func (vm *VM) enterHeapGetter(receiver Value) func() {
	end := vm.enterHeapOpaque(true)
	c := &vm.heapCheck
	if n := len(c.sections); n != 0 {
		c.sections[n-1].getter, c.sections[n-1].getterSig = receiver, heapShallowSig(receiver)
	}
	return end
}

// enterHeapOpaque marks native code that can call back into Apex. The
// returned function ends the section. The snapshot survives the section when
// reach is set and no container under values belongs to the static graph.
func (vm *VM) enterHeapOpaque(reach bool, values ...Value) func() {
	c := &vm.heapCheck
	if vm.limitMode != LimitModeStrict {
		return func() {}
	}
	section := &heapOpaqueSection{reach: reach, values: values}
	c.sections = append(c.sections, section)
	return func() {
		if n := len(c.sections); n != 0 && c.sections[n-1] == section {
			c.sections = c.sections[:n-1]
		}
		if c.statics != nil && section.mayWriteStatics(c.statics) {
			c.statics = nil
		}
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
	c.sections = nil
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
		return true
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
		if strings.EqualFold(owner, "this") || strings.EqualFold(owner, "super") {
			owner, inherit = vm.currentClass, true
		} else if v, ok := vm.heapPathValue(owner); ok {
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
	key := heapApexKey{className, strings.ToLower(member), inherit}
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
func (vm *VM) heapOpaqueCall(callee string, receiver Value, hasReceiver bool, args []Value) func() {
	if vm.limitMode != LimitModeStrict || vm.heapApexCallee(callee, receiver, hasReceiver) {
		return nil
	}
	if hasReceiver {
		if heapPureNativeCall(callee, receiver) {
			return vm.enterHeapOpaque(true)
		}
		if heapDescribeGetter(callee, receiver) {
			return vm.enterHeapGetter(receiver)
		}
		values := make([]Value, 0, len(args)+1)
		return vm.enterHeapOpaque(true, append(append(values, receiver), args...)...)
	}
	dot := strings.LastIndexByte(callee, '.')
	if dot <= 0 {
		return vm.enterHeapOpaque(true, args...)
	}
	if heapPureStaticCall(callee) {
		if _, local := vm.lookupGlobalName(callee[:dot]); !local {
			return vm.enterHeapOpaque(true)
		}
	}
	root := callee[:dot]
	v, ok := vm.heapPathValue(root)
	if !ok {
		v, ok = vm.heapStoredRead(root)
	}
	if ok {
		if heapPureNativeCall(callee[dot+1:], v) {
			return vm.enterHeapOpaque(true)
		}
		if heapDescribeGetter(callee[dot+1:], v) {
			return vm.enterHeapGetter(v)
		}
		values := make([]Value, 0, len(args)+1)
		return vm.enterHeapOpaque(true, append(append(values, v), args...)...)
	}
	first, _, _ := strings.Cut(root, ".")
	if strings.EqualFold(first, "this") || strings.EqualFold(first, "super") {
		// A field of this object can hold a static container.
		return vm.enterHeapOpaque(false)
	}
	if _, local := vm.lookupGlobalName(first); local {
		// A path through a local can name any container under it.
		return vm.enterHeapOpaque(false)
	}
	if class, ok := vm.classEntryRaw(first); ok && !class.PlatformType {
		// A path through a project class can name a static container.
		return vm.enterHeapOpaque(false)
	}
	return vm.enterHeapOpaque(true, args...)
}

// SetHeapFullWalkVerification makes strict heap measurements compare
// themselves with a full walk and panic on a mismatch. Sampled verification
// checks the first heapVerifyFullBudget measurements of each VM, then every
// heapVerifyThinEvery-th, so a long conformance run stays linear. Conformance
// tests turn it on; it is not safe to toggle while a VM runs.
func SetHeapFullWalkVerification(on, sampled bool) (restore func()) {
	previous, previousSampled := heapVerifyAgainstFullWalk, heapVerifySampled
	heapVerifyAgainstFullWalk, heapVerifySampled = on, sampled
	return func() { heapVerifyAgainstFullWalk, heapVerifySampled = previous, previousSampled }
}
