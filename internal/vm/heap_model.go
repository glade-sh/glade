package vm

import (
	"strings"
	"unsafe"

	"github.com/glade-sh/glade/internal/apexversion"
)

// The strict heap model, calibrated against native Limits.getHeapSize()
// growth on API 50-68. A local or static costs only its value; names and
// slots of roots are free. Collections and objects cost a handle plus one
// slot per element, entry or field. The absolute base native reports before
// any user value exists depends on the org and is not modelled.
const (
	heapNullSize    = 0
	heapIntegerSize = 8
	heapLongSize    = 12
	heapDoubleSize  = 12
	heapDecimalSize = 28
	heapBooleanSize = 5
	// heapHandleSize is an empty collection, an object header or a Blob
	// handle; heapSlotSize one list or set element or one object field.
	heapHandleSize = 4
	heapSlotSize   = 4
	// heapMapEntrySize is one map entry before its key and value.
	heapMapEntrySize = 8
	// heapProbeSize stays on the heap once a transaction has called
	// Limits.getHeapSize().
	heapProbeSize = 4
	// heapFrameSize is one call frame compiled at heapFrameMinAPI or later;
	// earlier versions report no frame cost.
	heapFrameSize   = 5
	heapFrameMinAPI = 67
	// Statement checks only identify strings of this length or longer by
	// their backing. Explicit heap samples track all nonempty strings.
	heapSharedStringMin = 1024
)

func heapLongString(v Value) bool {
	return v.Kind == ValueString && len(v.Text) >= heapSharedStringMin
}

// heapFrameCost is the heap one call frame of the given API version holds.
func heapFrameCost(apiVersion string) int {
	major := 0
	for i := 0; i < len(apiVersion) && apiVersion[i] >= '0' && apiVersion[i] <= '9'; i++ {
		major = major*10 + int(apiVersion[i]-'0')
	}
	if major >= heapFrameMinAPI {
		return heapFrameSize
	}
	return 0
}

// heapOverhead is the part of the heap no value owns.
func (vm *VM) heapOverhead() int {
	total := vm.heapFrameTotal + vm.limits.heapClassBytes
	if vm.limits.heapProbed {
		total += heapProbeSize
	}
	return total
}

// sampleHeapSize includes the suspended test method when its direct static
// helper reads the heap. The hosted growth captures cover this route for
// same-class frames at API 50–68. Statement checks use their own heap walk.
func (vm *VM) sampleHeapSize() int {
	var caller map[string]Value
	entry := vm.testExecutionEntry
	if entry != nil && len(vm.callStack) == entry.depth+1 &&
		len(vm.scopeStack) >= 2 && vm.currentAsyncKind == "" && !vm.currentTrigger &&
		vm.currentMethod.IsStatic && strings.EqualFold(vm.currentMethod.ClassName, entry.className) {
		callerAPI := vm.callStack[entry.depth-1].APIVersion
		major, ok := apexversion.Major(callerAPI)
		if ok && major >= 50 && major <= 68 && callerAPI == vm.currentMethod.APIVersion {
			caller = vm.scopeStack[len(vm.scopeStack)-1]
		}
	}
	if !vm.heapStaticFlatOK || !vm.heapStaticRootsOK || vm.heapStaticRootsLen != len(vm.Classes) {
		vm.buildStaticHeapFlat()
	}
	if !vm.heapStaticSampleOK {
		vm.buildStaticHeapSample()
	}
	if total, ok := vm.sampleHeapSizeFromRoots(caller, true); ok {
		return total
	}
	total, _ := vm.sampleHeapSizeFromRoots(caller, false)
	return total
}

// buildStaticHeapSample reuses the statement check's scalar sum, then removes
// duplicate string payloads. The sample visitor treats this index as already
// counted, so it never has to copy it into its scratch set.
func (vm *VM) buildStaticHeapSample() {
	clear(vm.heapStaticStrings)
	total := vm.heapStaticScalarTotal
	for _, fields := range vm.heapStaticRoots {
		for _, field := range fields {
			if field.Static && field.Value.Kind == ValueString && field.Value.Text != "" {
				text := field.Value.Text
				key := heapStringKeyOf(text)
				if _, seen := vm.heapStaticStrings[key]; seen {
					total -= len(text)
				} else {
					if vm.heapStaticStrings == nil {
						vm.heapStaticStrings = make(map[heapStringKey]struct{})
					}
					vm.heapStaticStrings[key] = struct{}{}
				}
			}
		}
	}
	vm.heapStaticSampleTotal = total
	vm.heapStaticSampleOK = true
}

func (vm *VM) sampleHeapSizeFromRoots(caller map[string]Value, cached bool) (int, bool) {
	literal := vm.heapMapLiteral
	nativeAllocations := literal != nil || vm.limits.heapPlatformBytes != 0 || vm.limits.heapPlatformObjects != nil ||
		vm.limits.heapPageReferenceUsed || vm.limits.heapEnums != nil
	seen := vm.heapSeenScratch()
	defer vm.releaseHeapSeen(seen)
	// A string can be held by many locals or collection slots without
	// allocating another copy of its contents.
	seen.sampleStrings = true
	total := vm.heapOverhead()
	if nativeAllocations {
		seen.nativeSample = true
		// The saved sample is represented by its Integer root when native
		// expression and platform allocations are tracked.
		total = vm.heapFrameTotal + vm.limits.heapClassBytes + vm.limits.heapPlatformBytes
		for enum := vm.limits.heapEnums; enum != nil; enum = enum.previous {
			if seen.enumTypes == nil {
				seen.enumTypes = make(map[string]struct{})
			}
			seen.enumTypes[enum.typeName] = struct{}{}
			total += enum.size
		}
		for allocation := vm.limits.heapPlatformObjects; allocation != nil; allocation = allocation.previous {
			if !seen.visitRef(allocation.ref, heapObjectBit) {
				total += allocation.size
			}
		}
	}
	total += heapIntegerSize * len(vm.heapForIntegers)
	if cached {
		seen.staticStrings = vm.heapStaticStrings
		total += vm.heapStaticSampleTotal + heapLocalSize(vm.Globals, seen)
		containers, ok := vm.staticHeapContainerSize(seen)
		if !ok {
			return 0, false
		}
		// Visit current collection snapshots before any suspended aliases.
		total += containers + heapLocalSize(caller, seen)
	} else {
		total += vm.heapRootSize(vm.heapStaticRootMaps(), caller, seen)
	}
	for ; literal != nil; literal = literal.outer {
		total += heapHandleSize + approxValueSizeSeen(literal.key, seen)
		for _, entry := range literal.entries {
			total += heapMapEntrySize +
				approxValueSizeSeen(entry.Fields["__key"], seen) +
				approxValueSizeSeen(entry.Fields["__value"], seen)
		}
	}
	return total, true
}

// A classic for initializer's Integer remains in its frame after the
// lexical binding ends. Explicit samples cover this on synchronous and
// batch execute routes at these source APIs.
func (vm *VM) samplesDepartedForIntegers() bool {
	switch vm.currentMethod.APIVersion {
	case "62.0", "67.0", "68.0":
		return !vm.currentTrigger && (vm.currentAsyncKind == "" || vm.inBatchStartOrExecute())
	}
	return false
}

// A map literal and its evaluated operands remain live when an entry
// expression samples the heap. The VM materializes the map after evaluation.
type heapMapLiteral struct {
	outer   *heapMapLiteral
	entries []Value
	key     Value
}

// Native samples retain supported platform object allocations after the
// value leaves scope. Keep its reference identity so live aliases are free.
type heapPlatformAllocation struct {
	previous *heapPlatformAllocation
	ref      uint64
	size     int
}

func (vm *VM) retainHeapPlatformObject(value Value, size int) {
	vm.limits.heapPlatformObjects = &heapPlatformAllocation{
		previous: vm.limits.heapPlatformObjects,
		ref:      value.Ref,
		size:     size,
	}
}

func (vm *VM) rememberHeapPageReference(page Value) Value {
	if vm.hasNativeSavedHostedHeapSizes() {
		vm.limits.heapPageReferenceUsed = true
	}
	return page
}

func heapPageReferenceSize(page Value) int {
	return heapHandleSize + len(pageReferenceURL(page).Text)
}

type heapEnumAllocation struct {
	previous *heapEnumAllocation
	typeName string
	size     int
}

// Native user enum constants are initialized together, once per transaction.
func (vm *VM) rememberHeapEnumClass(class Class) {
	if class.PlatformType || class.Dependency || !vm.hasNativeSavedHostedHeapSizes() {
		return
	}
	for loaded := vm.limits.heapEnums; loaded != nil; loaded = loaded.previous {
		if loaded.typeName == class.Name {
			return
		}
	}
	const enumConstantSize = 16
	size := 0
	for _, name := range class.EnumValues {
		size += enumConstantSize + len(name)
	}
	vm.limits.heapEnums = &heapEnumAllocation{previous: vm.limits.heapEnums, typeName: class.Name, size: size}
}

// Named synchronous tests retain PDF Blob handles and count the partially
// evaluated map while an entry samples the heap (API 50–68).
func (vm *VM) tracksSavedTestHeapOperands() bool {
	return vm.testExecutionEntry != nil && vm.currentAsyncKind == "" && !vm.currentTrigger &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion)
}

func (vm *VM) hasNativeHostedHeapSizes() bool {
	switch vm.currentMethod.APIVersion {
	case "62.0", "67.0":
		return vm.currentAsyncKind == "" && !vm.currentTrigger
	}
	return false
}

// Blob.toPdf, page content and App Analytics have synchronous saved-test
// allocation captures at APIs 50–68 with the entry and helpers at the same API.
func (vm *VM) hasNativeSavedHostedHeapSizes() bool {
	if vm.hasNativeHostedHeapSizes() {
		return true
	}
	entry := vm.testExecutionEntry
	if entry == nil || vm.currentAsyncKind != "" || vm.currentTrigger ||
		entry.depth < 1 || entry.depth > len(vm.callStack) {
		return false
	}
	api := vm.currentMethod.APIVersion
	major, ok := apexversion.Major(api)
	return ok && major >= 50 && major <= 68 && vm.callStack[entry.depth-1].APIVersion == api
}

// The wider saved-test captures sample a map expression after a hosted
// operation, including calls through a separately initialized helper.
func (vm *VM) hasNativeHostedExpressionSizes() bool {
	return vm.hasNativeHostedHeapSizes() ||
		(vm.limits.heapPageReferenceUsed || vm.limits.heapAppAnalyticsLoaded) && vm.hasNativeSavedHostedHeapSizes()
}

// The PDF capture samples the map in a helper on the same class.
func (vm *VM) hasNativeMapLiteralHeapSizes() bool {
	return vm.hasNativeHostedExpressionSizes() ||
		vm.limits.heapPDFBlobRetained && vm.hasNativeSavedHostedHeapSizes()
}

// heapMapKeySize sizes an encoded map key ("kind:text") as its key value.
func heapMapKeySize(key string) int {
	kind, text, ok := strings.Cut(key, ":")
	if !ok {
		return len(key)
	}
	switch kind {
	case "integer":
		return heapIntegerSize
	case "long":
		return heapLongSize
	case "double":
		return heapDoubleSize
	case "decimal":
		return heapDecimalSize
	case "boolean":
		return heapBooleanSize
	}
	return len(text)
}

// heapStringKey identifies one long string value. A substring shares its
// backing with the string it was cut from but is a value of its own, so the
// length is part of the identity.
type heapStringKey struct {
	ptr uintptr
	n   int
}

func heapStringKeyOf(text string) heapStringKey {
	return heapStringKey{ptr: uintptr(unsafe.Pointer(unsafe.StringData(text))), n: len(text)}
}

// heapLongSig summarises a set of long string roots, whatever order they are
// met in. The cache prices scalar roots by value; the share a walk found
// between them and the rest of the heap holds while the set is unchanged.
type heapLongSig struct {
	n   int
	mix uint64
}

func (s *heapLongSig) add(text string) {
	key := heapStringKeyOf(text)
	h := (uint64(key.ptr) ^ uint64(key.n)<<48) * 0x9E3779B97F4A7C15
	s.n++
	s.mix += h ^ h>>29
}

// visitString reports whether this string span was already counted.
func (s *heapVisitSet) visitString(text string) bool {
	if !s.sampleStrings {
		s.long = true
	}
	key := heapStringKeyOf(text)
	if _, ok := s.staticStrings[key]; ok {
		return true
	}
	if _, ok := s.strings[key]; ok {
		return true
	}
	if s.strings == nil {
		s.strings = make(map[heapStringKey]struct{})
	}
	s.strings[key] = struct{}{}
	return false
}

func approxValueSize(value Value) int { return approxValueSizeSeen(value, newHeapVisitSet()) }

// approxValueSizeSeen sizes value. A nil seen is for scalars only, and does
// not identify shared strings: callers that price from the cache refuse a
// long string instead.
func approxValueSizeSeen(value Value, seen *heapVisitSet) int {
	switch value.Kind {
	case ValueNull:
		return heapNullSize
	case ValueInt:
		if value.Type == "Long" {
			return heapLongSize
		}
		return heapIntegerSize
	case ValueDecimal:
		if isFloatBackedDecimal(value) {
			return heapDoubleSize
		}
		return heapDecimalSize
	case ValueBool:
		return heapBooleanSize
	case ValueString:
		if seen != nil && ((seen.sampleStrings && len(value.Text) != 0) || len(value.Text) >= heapSharedStringMin) && seen.visitString(value.Text) {
			return 0
		}
		return len(value.Text)
	}
	if value.Type == "JSONParser" && value.Fields["tokens"].Type == jsonParserPackedType {
		return jsonParserHeapSize(value, seen)
	}
	return approxHeapContainer(value, seen)
}

func approxHeapContainer(value Value, seen *heapVisitSet) int {
	if value.Kind == ValueMap && value.mapKeySetSource != nil {
		value = value.currentFieldMapHolder()
	}
	switch value.Kind {
	case ValueList:
		if seen.visited(value, heapListBit) {
			return 0
		}
		total := heapHandleSize + heapSlotSize*len(value.List)
		for i := range value.List {
			total += approxValueSizeSeen(value.List[i], seen)
		}
		return total
	case ValueSet:
		if seen.visited(value, heapSetBit) {
			return 0
		}
		total := heapHandleSize + heapSlotSize*len(value.Set)
		for i := range value.Set {
			total += approxValueSizeSeen(value.Set[i], seen)
		}
		return total
	case ValueMap:
		if seen.visited(value, heapMapBit) {
			return 0
		}
		total := heapHandleSize
		for key, item := range value.Map {
			total += heapMapEntrySize + heapMapKeySize(key) + approxValueSizeSeen(item, seen)
		}
		return total
	case ValueObject:
		if seen.visited(value, heapObjectBit) {
			return 0
		}
		if seen.nativeSample && !value.classInstance {
			if _, enum := seen.enumTypes[value.Type]; enum && value.Ref == 0 && value.Text != "" {
				return 0
			}
			if strings.EqualFold(value.Type, "PageReference") {
				return heapPageReferenceSize(value)
			}
		}
		// A Blob is a handle; its payload is outside the Apex heap.
		if !value.classInstance && strings.EqualFold(value.Type, "Blob") {
			return heapHandleSize
		}
		total := heapHandleSize + heapSlotSize*len(value.Fields)
		if value.classInstance {
			for _, item := range value.Fields {
				total += approxValueSizeSeen(item, seen)
			}
			return total
		}
		// Schema fields and platform scalars can reuse Go string storage
		// for independently represented values. Preserve their existing
		// short string charges in ordinary heap samples.
		chargeBackingText := seen.sampleStrings && !seen.nativeSample &&
			(strings.HasPrefix(value.Type, "Schema.") || platformScalarObject(value.Type))
		// A record also holds the name of each field it has set.
		for key, item := range value.Fields {
			total += len(key)
			if chargeBackingText && item.Kind == ValueString && len(item.Text) < heapSharedStringMin {
				total += len(item.Text)
				continue
			}
			total += approxValueSizeSeen(item, seen)
		}
		return total
	default:
		return 0
	}
}
