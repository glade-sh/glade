package vm

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unsafe"
	"weak"

	"github.com/glade-sh/glade/internal/apexcov"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
)

// The strict heap model, calibrated against native Limits.getHeapSize()
// growth on API 50-68. A local or static costs only its value; names and
// slots of roots are free. Collections and objects cost a handle plus one
// slot per element, entry or field. Saved named tests also retain their
// measured transaction startup heap.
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
	// Under explicit local caps, a heap reading retains one slot.
	heapProbeSize = 4
	// heapFrameSize is one call frame compiled at heapFrameMinAPI or later;
	// earlier versions report no frame cost.
	heapFrameSize   = 5
	heapFrameMinAPI = 67
	// heapDescribeResultSlots are the slots of a held DescribeSObjectResult.
	heapDescribeResultSlots = 10
	// Statement checks only identify strings of this length or longer by
	// their backing. Explicit heap samples track all nonempty strings.
	heapSharedStringMin = 1024

	// saved_tests/org.tsv: saved invocation, first Test use, and the
	// QueueableContext passed beside the queued instance (APIs 50–68).
	anonymousEntrySize        = 160
	heapSystemLibrarySize     = 14
	savedTestEntrySize        = anonymousEntrySize + heapSystemLibrarySize
	savedTestLibrarySize      = 118
	savedQueueableContextSize = 23

	// Cold saved Integer Math library allocation.
	heapIntegerMathBytes = 230
)

func heapLongString(v Value) bool {
	return v.Kind == ValueString && len(v.Text) >= heapSharedStringMin && !heapIDHandle(v)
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

// Compute source line bytes once, when the transaction first needs its heap.
type anonymousHeapEntry struct {
	integerBytes                 int // pending Integer literals of the anonymous caller
	api                          string
	source                       string
	bytes                        int
	systemLoaded                 bool
	patternLoaded, matcherLoaded bool
}

// The captured Limits calls and System.debug load the same 14 bytes once.
func (vm *VM) loadAnonymousSystemHeap() {
	if vm.anonymousEntry && vm.currentAsyncKind == "" && !vm.currentTrigger {
		vm.anonymousHeap.systemLoaded = true
	}
}

func (vm *VM) anonymousEntryBytes() int {
	if vm.currentAsyncKind != "" || vm.currentTrigger || vm.heapLoops.trigger != nil {
		return 0
	}
	return vm.anonymousHeap.loadedBytes()
}

func (entry *anonymousHeapEntry) loadedBytes() int {
	if entry.source != "" {
		entry.bytes = anonymousEntrySize + apexcov.AnonymousLineBytes(entry.source)
		entry.source = ""
	}
	if entry.bytes != 0 && entry.systemLoaded {
		return entry.bytes + heapSystemLibrarySize
	}
	return entry.bytes
}

// heapOverhead is the part of the heap no value owns.
func (vm *VM) heapOverhead() int {
	anonymous := vm.anonymousEntryBytes()
	total := vm.heapRootOverhead(vm.usesNamedTestHeap(false)) + anonymous
	if !vm.limitCaps.nativeDefaults && vm.limits.heapSampleCount != 0 && !vm.retainsHeapSamples(nil, true) {
		total += heapProbeSize
	}
	return total
}

func (vm *VM) inUnsampledSavedHeapHelper() bool {
	entry := vm.testExecutionEntry
	return entry != nil && entry.heapClass != "" && len(vm.callStack) > entry.depth &&
		vm.limits.heapSampleCount == 0 && vm.samplesSavedTestOperandSizes()
}

// Native can exhaust the heap while creating the string argument of a
// list insertion, before the new element occupies a slot. Use the latest
// statement reading to avoid a second root walk away from the boundary.
func (vm *VM) checkHeapStringAllocation(size int) error {
	if vm.limitMode != LimitModeStrict || !vm.limitCaps.nativeDefaults {
		return nil
	}
	if h := vm.heapLoops.trigger; h != nil {
		// Include the original field text until the first write.
		if vm.currentAsyncKind == "BatchApex" {
			return nil
		}
		if vm.heapBoundSetting() == heapBoundFast && !vm.hasDebugHooks && !heapStatementPlansOff &&
			vm.triggerHeapEstimate(h) <= vm.heapEnforcementThreshold()-size {
			return nil
		}
		used := vm.triggerHeapForLimit(h) + size
		if used > vm.heapEnforcementThreshold() {
			vm.limits.HeapSize, vm.hb.pending = used, false
			return vm.checkLimit("heapSize", used, vm.limitCaps.HeapSize)
		}
		return nil
	}
	edge := min(anonymousHeapThreshold, vm.heapEnforcementThreshold())
	if vm.hb.pending {
		// The latest statement was not measured, only bounded.
		if vm.hb.estimate+size <= edge {
			return nil
		}
		vm.heapBoundSettle()
	}
	if vm.limits.HeapSize+size <= edge {
		return nil
	}
	// Scheduled and batch callbacks use the statement check after insertion.
	if vm.currentAsyncKind == "ScheduledApex" || vm.currentAsyncKind == "BatchApex" {
		return nil
	}
	used := vm.currentHeapSize() + size
	if used > vm.heapEnforcementThreshold() {
		vm.limits.HeapSize, vm.hb.pending = used, false
		return vm.checkLimit("heapSize", used, vm.limitCaps.HeapSize)
	}
	return nil
}

func (vm *VM) checkSavedClassLoadHeap(class *Class) error {
	if vm.limitMode != LimitModeStrict || !vm.limitCaps.nativeDefaults || class.SavedLineBytes == 0 ||
		vm.currentMethod.APIVersion != class.APIVersion || !(apexversion.Range{Since: 67, Until: 69}).Allows(class.APIVersion) ||
		!vm.inUnsampledSavedHeapHelper() {
		return nil
	}
	// The class's line bytes are already retained. Include the suspended
	// caller, completed loop Integers and the loaded Math library at this read.
	retained := vm.heapForLimit()
	// The API 67 and 68 pass controls bracket a single four-byte slot below the
	// helper limit. Check for crossing its upper edge during the load.
	// The four faults report 15 bytes above the retained heap at that point.
	// NATIVE internal/apextest/testdata/conformance/g2p_heap_boundary_repeat/org.tsv:3317-3327 isTest 67.0
	// NATIVE internal/apextest/testdata/conformance/g2p_heap_class_boundary/org.tsv:329-341 isTest 68.0
	limit := vm.heapEnforcementThreshold()
	checkpoint := limit - limit%heapSlotSize
	if retained >= checkpoint || retained+heapSlotSize < checkpoint {
		return nil
	}
	const loadOverhead = 15
	vm.limits.HeapSize, vm.hb.pending = retained+loadOverhead, false
	err := vm.checkLimit("heapSize", vm.limits.HeapSize, vm.limitCaps.HeapSize)
	if fault, ok := err.(*RuntimeError); ok {
		// The loader suspends the reading helper as well as its caller.
		fault.stackLead, fault.stackText = stackLeadHeapWithCallers, ""
	}
	return err
}

func (vm *VM) loadTestHeap() {
	entry := vm.testExecutionEntry
	if entry != nil && entry.heapClass != "" && !entry.heapTestLoaded {
		entry.heapTestLoaded = true
		entry.heapBase += savedTestLibrarySize
	}
}

// savedAsyncHeap holds the portion of the callback frame still live in a
// nested method. Forwarded arguments already have roots in the active frame.
type savedAsyncHeap struct {
	values                   []Value
	header, depth, suspended int
	// frame holds the callback's locals.
	frame map[string]Value
}

func (h *savedAsyncHeap) nestedBytes(args []Value) int {
	bytes := h.header
	used := make([]bool, len(args))
	for _, v := range h.values {
		// The callback controls measure scalar payloads. Keep container roots on
		// the normal heap visitor, which also accounts for mutation and cycles.
		if !heapScalarKind(v.Kind) {
			continue
		}
		matched := false
		for i, arg := range args {
			if !used[i] && sameHeapArgument(v, arg) {
				used[i] = true
				matched = true
				break
			}
		}
		if !matched {
			bytes += approxValueSizeSeen(v, nil)
		}
	}
	return bytes
}

func sameHeapArgument(v, arg Value) bool {
	if v.Kind != arg.Kind {
		return false
	}
	if v.Kind == ValueString {
		return heapIDHandle(v) == heapIDHandle(arg) && heapStringKeyOf(v.Text) == heapStringKeyOf(arg.Text)
	}
	return v.Type == arg.Type && v.Equal(arg)
}

// A source-backed named test retains its class line tables and a platform
// startup heap. The compact run in heap_throw_point's captures measures 174
// bytes before user frames and line tables; the independent org measures 990.
func (vm *VM) beginNamedTestHeap(method Method) {
	entry := vm.testExecutionEntry
	if entry == nil || entry.heapClass != "" || entry.depth != len(vm.callStack)+1 || !strings.EqualFold(entry.className, method.ClassName) {
		return
	}
	if !(apexversion.Range{Since: 50, Until: 69}).Allows(method.APIVersion) {
		return
	}
	entry.heapBase = vm.namedTestHeapBaseline() + method.testStatementLineBytes
	if class, ok := vm.lookupClass(method.ClassName); ok {
		entry.heapBase += heapDeclarationLineBytes(class)
	}
}

func (vm *VM) namedTestHeapBaseline() int {
	if vm.testHeapBaselineBytes != 0 {
		return vm.testHeapBaselineBytes
	}
	return savedTestEntrySize
}

// Saved non-test method and constructor declarations retain a separate line table.
func heapDeclarationLineBytes(class Class) int {
	lines := map[int]bool{}
	for _, m := range class.Methods {
		if m.Line > 0 && !methodHasModifier(m.Modifiers, "isTest") && !methodHasModifier(m.Modifiers, "testmethod") && !strings.Contains(m.Name, ".<") {
			lines[m.Line] = true
		}
	}
	for _, m := range class.Constructors {
		if m.Line > 0 {
			lines[m.Line] = true
		}
	}
	total := 0
	for line := range lines {
		total += len(strconv.Itoa(line)) + 1
	}
	return max(0, total-1)
}

// Source-backed heap captures retain the test entry through startTest,
// stopTest, and delivered Future or Queueable callbacks. The fallback
// estimate for older metadata applies to the sampled test and called helpers.
func (vm *VM) usesNamedTestHeap(sample bool) bool {
	entry := vm.testExecutionEntry
	if entry == nil || entry.heapBase == 0 || vm.currentTrigger || (!sample && !vm.limitCaps.nativeDefaults) {
		return false
	}
	if entry.heapClass != "" {
		switch vm.currentAsyncKind {
		case "", "Future", "Queueable", "BatchApex", "ScheduledApex":
			return true
		}
		return false
	}
	switch vm.currentAsyncKind {
	case "":
		return vm.testContext != nil && !vm.testContext.Started && (sample || len(vm.callStack) > entry.depth)
	case "Future", "Queueable":
		depth := vm.limits.heapAsyncEntryDepth
		return depth != 0 && len(vm.callStack) > depth
	}
	return false
}

func (vm *VM) heapRootOverhead(named bool) int {
	if h := vm.heapLoops.trigger; h != nil {
		base := vm.anonymousHeap.loadedBytes() + vm.limits.heapClassBytes
		if entry := vm.testExecutionEntry; entry != nil {
			base = entry.heapBase
		}
		return base + vm.heapFrameTotal - h.discount
	}
	total := vm.heapFrameTotal
	if vm.limits.heapLocalLongUsed {
		total += heapHandleSize
	}
	if !named {
		return total + vm.limits.heapClassBytes
	}
	entry := vm.testExecutionEntry
	total += vm.limits.heapTestClassBytes + entry.heapBase + vm.limits.heapSuspendedQueueBytes
	if async := entry.asyncHeap; async != nil {
		total += async.suspended
	}
	return total
}

// Direct execute-anonymous bodies and saved test entries have native sample
// controls at each API from 50 through 68.
func (vm *VM) inHeapSampleEntry() bool {
	if vm.currentAsyncKind != "" || vm.currentTrigger {
		return false
	}
	entry := vm.testExecutionEntry
	return (vm.inTopLevelAnonymousSource() || entry != nil && len(vm.callStack) == entry.depth) &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion)
}

// Assigning a Long local for the first time leaves four bytes on the
// transaction heap, even after the local is cleared. Its value costs 12.
func (vm *VM) storeHeapLocal(name string, value Value) {
	if entry := vm.testExecutionEntry; entry != nil && entry.heapSampleLocal == name && len(vm.callStack) == entry.depth {
		entry.heapSampleLocal = ""
	}
	vm.Globals[name] = value
	if value.Kind == ValueInt && value.Type == "Long" && !vm.limits.heapLocalLongUsed && vm.inHeapSampleEntry() {
		vm.limits.heapLocalLongUsed = true
	}
}

// The class loader and adjusted triggers check a retained heap. Neither
// checkpoint is an explicit reading, even though both walk sampled roots.
func (vm *VM) heapForLimit() int {
	previous := vm.heapEnforcing
	vm.heapEnforcing = true
	defer func() { vm.heapEnforcing = previous }()
	return vm.sampleHeapSize()
}

// sampleHeapSize includes the suspended frames of a saved test or an Execute
// Anonymous request when code either called reads the heap. Statement checks
// exclude them.
func (vm *VM) sampleHeapSize() int {
	caller := vm.heapSampleCaller()
	total := vm.readHeapSize(caller)
	if heapVerifyAgainstFullWalk {
		vm.verifyHeapReading(total, caller)
	}
	return total
}

// verifyHeapReading walks every root again and uses no size an earlier reading
// or a running account kept.
func (vm *VM) verifyHeapReading(total int, caller map[string]Value) {
	if vm.skipsHeapVerification() {
		return
	}
	vm.heapReadAnew = true
	defer func() { vm.heapReadAnew = false }()
	if again, _ := vm.sampleHeapSizeFromRoots(caller, false); again != total {
		panic(verificationFault(fmt.Sprintf("heap reading %d, walked again %d", total, again)))
	}
}

// heapSampleCaller returns the locals of the direct caller a sample counts.
func (vm *VM) heapSampleCaller() map[string]Value {
	entry := vm.testExecutionEntry
	if frames := vm.suspendedHeapFrames(); len(frames) != 0 {
		return frames[len(frames)-1]
	} else if entry != nil && len(vm.callStack) == entry.depth+1 &&
		len(vm.scopeStack) >= 2 && vm.currentAsyncKind == "" && !vm.currentTrigger &&
		vm.currentMethod.IsStatic && strings.EqualFold(vm.currentMethod.ClassName, entry.className) {
		callerAPI := vm.callStack[entry.depth-1].APIVersion
		major, ok := apexversion.Major(callerAPI)
		if ok && major >= 50 && major <= 68 && callerAPI == vm.currentMethod.APIVersion {
			return vm.suspendedScopes()[len(vm.scopeStack)-1]
		}
	}
	return nil
}

func (vm *VM) readHeapSize(caller map[string]Value) int {
	// A one-off probe only needs the current size. When Apex samples again,
	// retain the graph so later reads can take the mutation deltas.
	if vm.limits.heapPlatformBytes != 0 || vm.limits.heapPlatformObjects != nil || vm.limits.heapPageReferenceUsed || vm.limits.heapEnums != nil ||
		vm.heapOutsideAccount() || vm.testExecutionEntry != nil && (vm.testExecutionEntry.heapSharedScalars || vm.testExecutionEntry.heapHeldPrices || len(vm.testExecutionEntry.heapParentLoops) != 0) {
		vm.hb.probeWalks = true
	} else if (vm.heapLoops.trigger != nil || vm.heapAccount != nil || vm.limits.heapSampleCount != 0) && vm.heapMapLiteral == nil {
		a, _ := vm.accountedHeap()
		native := vm.samplesNativeValues()
		if a != nil {
			// Some graphs still need the ordered native visitor.
			vm.hb.probeWalks = native && a.records
			for ref := range a.retainedLists {
				if a.nodes[heapPart{kind: ValueList, ref: ref}] == nil {
					vm.hb.probeWalks = true
					break
				}
			}
		} else if vm.heapAccountHold > 0 {
			// Accounts of this heap keep failing, and the next reads and checks
			// do not try one. Otherwise building it was only postponed.
			vm.hb.probeWalks = true
		}
		if a != nil && !vm.hb.probeWalks && !(native && vm.hasDepartedHeap(caller != nil)) {
			total := a.sampled + vm.sampleHeapOverhead(false, caller)
			var regexEdges regexHeapEdges
			if native && (vm.anonymousHeap.patternLoaded || vm.testExecutionEntry != nil && vm.testExecutionEntry.heapLibraries["pattern"]) {
				if vm.heapCheck.regex == nil {
					vm.heapCheck.regex = new(regexHeapSample)
				}
				delta, edges, ok := vm.heapCheck.regex.adjustment(a, vm.heapMutations)
				if !ok {
					total, _ = vm.sampleHeapSizeFromRoots(caller, false)
					return total
				}
				total += delta
				regexEdges = edges
			}
			if caller != nil && a.trigger == nil {
				seen := vm.heapSeenScratch()
				seen.account, seen.sampleStrings, seen.regexEdges = a, true, regexEdges
				vm.sampleNativeValues(seen)
				total += vm.suspendedHeapSize(caller, seen) + seen.drain()
				vm.releaseHeapSeen(seen)
			}
			return total
		}
	}
	if vm.samplesNativeValues() {
		// The static snapshot prices records with Glade's markers.
		total, _ := vm.sampleHeapSizeFromRoots(caller, false)
		return total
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

const heapRegexSize = 16

func heapRegexDelegate(name string) bool {
	return name == "Pattern" || name == "Matcher"
}

// Regex calls invalidate the account. Keep only weak references to the
// graph so the last sample cannot keep a completed frame alive.
type regexHeapEdges map[weak.Pointer[heapAllocation]]int

type regexHeapSample struct {
	account            weak.Pointer[heapAccount]
	refs               []uint64
	mutations, statics uint64
	locals             map[string]weak.Pointer[heapAllocation]
	suspended          map[heapStaticBinding]weak.Pointer[heapAllocation]
	delta              int
	hidden             regexHeapEdges
	valid              bool
}

// Binding and dropping a root changes aliases without a container write.
// Scalar roots cannot share storage with a delegate.
func regexRootsChanged[K comparable](a *heapAccount, live map[K]heapRootPart, saved *map[K]weak.Pointer[heapAllocation]) bool {
	count := 0
	for k, root := range live {
		if root.part.scalar() {
			continue
		}
		count++
		if (*saved)[k].Value() != a.nodes[root.part] {
			count = -1
			break
		}
	}
	if count == len(*saved) {
		return false
	}
	clear(*saved)
	for k, root := range live {
		if !root.part.scalar() {
			if *saved == nil {
				*saved = make(map[K]weak.Pointer[heapAllocation])
			}
			(*saved)[k] = weak.Make(a.nodes[root.part])
		}
	}
	return true
}

func (s *regexHeapSample) adjustment(a *heapAccount, mutations uint64) (int, regexHeapEdges, bool) {
	if s.account.Value() != a {
		s.valid = false
		s.account = weak.Make(a)
		s.refs = s.refs[:0]
		for key, node := range a.nodes {
			if key.kind == ValueObject && !node.classInstance && heapRegexDelegate(node.objectType) {
				s.refs = append(s.refs, key.ref)
			}
		}
	}
	if len(s.refs) == 0 {
		return 0, nil, true
	}
	// The account rebinds all statics together.
	var statics uint64
	for _, root := range a.statics {
		statics = root.seen
		break
	}
	localsChanged := regexRootsChanged(a, a.locals, &s.locals)
	suspendedChanged := regexRootsChanged(a, a.suspended, &s.suspended)
	if s.valid && !localsChanged && !suspendedChanged && mutations == s.mutations && statics == s.statics {
		return s.delta, s.hidden, true
	}
	s.valid = false
	delta := 0
	hidden := s.hidden
	clear(hidden)
	for _, ref := range s.refs {
		node := a.nodes[heapPart{kind: ValueObject, ref: ref}]
		if node == nil {
			continue
		}
		delta += heapRegexSize - node.bytes
		for child, count := range node.children {
			if len(child.children) != 0 {
				return 0, nil, false
			}
			if hidden == nil {
				hidden = make(regexHeapEdges)
			}
			key := weak.Make(child)
			hidden[key] += count
			// A string or match offset list counts separately only
			// while some other Apex value still owns it.
			if hidden[key] == child.incoming {
				delta -= child.bytes + child.part.size
			}
		}
	}
	s.mutations, s.statics = mutations, statics
	s.delta, s.hidden, s.valid = delta, hidden, true
	return delta, hidden, true
}

// A suspended caller can still hold a string or list that the current
// frame reaches only through a regex delegate. Count it at its first use.
func (s *heapVisitSet) accounted(part heapPart) bool {
	if s.account == nil {
		return false
	}
	node := s.account.nodes[part]
	return node != nil && (len(s.regexEdges) == 0 || node.incoming > s.regexEdges[weak.Make(node)])
}

// instanceSampleBytes is what a heap reading holds for calls. Code that Execute
// Anonymous called holds the call until it returns. The first instance call
// leaves an invocation footprint: in a test's transaction it stays after the
// call returns, in anonymous Apex it goes with the frame. Each live constructor whose frame has a cost and that does
// not start with this(...) holds more of its own.
//
// NATIVE instance calls internal/apextest/testdata/conformance/async_callback_heap/instance/org.tsv:2-115 isTest 50.0-68.0
// NATIVE static calls internal/apextest/testdata/conformance/heap_anonymous_classes/org.tsv:42-136 anonymous 50.0,62.0,66.0-68.0
func (vm *VM) instanceSampleBytes() int {
	if vm.heapLoops.trigger != nil || vm.currentAsyncKind != "" || vm.currentTrigger || !vm.limitCaps.nativeDefaults ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		return 0
	}
	constructors := vm.heapConstructorFrames * heapConstructorFrameSize
	if vm.anonymousHeap.bytes != 0 && !vm.inTopLevelAnonymousSource() {
		if vm.heapInstanceFrames != 0 {
			constructors += heapInstanceCallSize
		}
		return heapAnonymousCallSize + constructors
	}
	if e := vm.testExecutionEntry; e != nil && e.heapClass != "" && (e.heapInstanceCalled || !vm.heapEnforcing && e.heapImplicitCall) {
		return heapInstanceCallSize + constructors
	}
	return 0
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
				key, size := heapStringKeyOf(text), len(text)
				if heapIDHandle(field.Value) {
					key, size = heapIDKeyOf(text), heapHandleSize
				}
				if _, seen := vm.heapStaticStrings[key]; seen {
					total -= size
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
	seen := vm.heapSeenScratch()
	defer vm.releaseHeapSeen(seen)
	return vm.sampleHeapRoots(caller, cached, seen)
}

func (vm *VM) sampleHeapRoots(caller map[string]Value, cached bool, seen *heapVisitSet) (int, bool) {
	literal := vm.heapMapLiteral
	nativeAllocations := literal != nil || vm.limits.heapPlatformBytes != 0 || vm.limits.heapPlatformObjects != nil ||
		vm.limits.heapPageReferenceUsed || vm.limits.heapEnums != nil
	// A string can be held by many locals or collection slots without
	// allocating another copy of its contents.
	seen.sampleStrings = true
	vm.sampleNativeValues(seen)
	total := vm.sampleHeapOverhead(nativeAllocations, caller) + vm.batchScopeHeap(seen)
	if nativeAllocations {
		seen.nativeSample = true
		// The saved sample is represented by its Integer root when native
		// expression and platform allocations are tracked.
		total += vm.limits.heapPlatformBytes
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
	total += vm.departedHeapSize(caller != nil, seen) + seen.drainQueue()
	for ; literal != nil; literal = literal.outer {
		total += heapHandleSize + approxValueSizeSeen(literal.key, seen)
		for _, entry := range literal.entries {
			total += heapMapEntrySize +
				approxValueSizeSeen(entry.Fields["__key"], seen) +
				approxValueSizeSeen(entry.Fields["__value"], seen)
		}
	}
	total += seen.drain()
	return total + vm.retainedProjectionSize(seen), true
}

// sampleHeapOverhead applies the same charges to both sampled heap paths.
func (vm *VM) sampleHeapOverhead(nativeAllocations bool, caller map[string]Value) int {
	anonymous := vm.anonymousEntryBytes()
	total := vm.heapRootOverhead(vm.usesNamedTestHeap(true)) + anonymous + vm.instanceSampleBytes()
	// NATIVE regex_anonymous/org.tsv:2-5. The first compilation includes
	// one instance call. Both libraries stay loaded for this transaction.
	if anonymous != 0 {
		if vm.anonymousHeap.patternLoaded {
			total += heapPrices["pattern"].once + heapInstanceCallSize
		}
		if vm.anonymousHeap.matcherLoaded {
			total += heapPrices["matcher"].once
		}
	}
	if !vm.heapEnforcing {
		total += vm.heapSampleFrames
		if entry := vm.testExecutionEntry; entry != nil && (vm.usesNamedTestHeap(true) || vm.heapLoops.trigger != nil) {
			total += entry.heapSampleExtra
		}
	}
	// NATIVE heap_sample_values/org.tsv:358-359 vs 376-379. The
	// return slot in a kept runAs site is absent while it is active.
	if n := len(vm.runAsFrameDepths); !vm.heapEnforcing && n != 0 && vm.runAsFrameDepths[n-1] == len(vm.callStack) &&
		vm.inHeapSampleEntry() && vm.samplesSavedTestOperandSizes() && vm.keepsDepartedLocals(vm.currentSource) {
		total -= heapSlotSize
	}
	// NATIVE async_callback_heap/org.tsv:1062-1125 vs 1000-1061.
	// Static roots include folded defaults before the class runs. Leave
	// them in the statement bound, but omit dormant Integers from samples.
	if entry := vm.testExecutionEntry; !vm.heapEnforcing && entry != nil && entry.heapClass != "" && vm.tracksSavedTestHeapOperands() {
		vm.heapStaticRootMaps()
		for owner, bytes := range vm.dormantIntegerBytes() {
			if vm.staticInitState[owner] == staticInitUninitialized {
				total -= bytes
			}
		}
	}
	// Each retained Integer already owns its reading's footprint.
	retainedSamples := !vm.limitCaps.nativeDefaults && vm.retainsHeapSamples(caller, !vm.samplesSavedTestOperandSizes())
	if !vm.limitCaps.nativeDefaults && vm.limits.heapSampleCount != 0 && !nativeAllocations && !retainedSamples {
		total += heapProbeSize
	}
	entry := vm.testExecutionEntry
	// NATIVE heap_batch_launch and heap_scheduled_batch. A second
	// submission reuses the transaction library. Delivery retains additional
	// state in the test body only, never in the callback itself.
	if !vm.heapEnforcing && entry != nil && vm.inHeapSampleEntry() && vm.samplesSavedTestOperandSizes() {
		stopped := vm.testContext != nil && vm.testContext.Stopped
		addSubmission := func(op string) {
			price := heapPrices[op]
			total += price.once
			if stopped {
				total += price.held
			}
		}
		if entry.heapBatchSubmitted {
			addSubmission("Database.executeBatch")
		}
		if entry.heapScheduledBatch {
			addSubmission("System.scheduleBatch")
		}
		if stopped {
			total += entry.heapEmptyScope
		}
	}
	// NATIVE async_callback_heap/org.tsv:99-102,191,198,205,945-950.
	// Math survives the limit reset at startTest and callback entry. Keep
	// the allocation checkpoint's Integer flag independent of this sample.
	warm := !vm.heapEnforcing && entry != nil && entry.heapMathLoaded && (vm.samplesSavedSetupHeap() || vm.inSavedCallback() && vm.heapLoops.trigger == nil)
	if vm.limits.heapIntegerMathLoaded && vm.samplesSavedSetupHeap() {
		// The original cold Integer Math charge is part of the load checkpoint.
		total += heapIntegerMathBytes
	} else if warm {
		total += heapPrices["Math"].once
	}
	if !vm.heapEnforcing && (vm.limits.heapQueryLoopUsed || vm.limits.heapSampleLoopUsed) {
		total += heapPrices["SOQL.loop"].once
	}
	forIntegerSize := heapIntegerSize
	if len(vm.heapLoops.integers) != 0 && retainedSamples && vm.samplesSavedSetupHeap() {
		// Explicit caps price the saved loop slot alongside its Integer.
		forIntegerSize += heapSlotSize
	}
	return total + forIntegerSize*len(vm.heapLoops.integers)
}

// Leave one probe charge when a previous read has no live Integer root.
const maxTrackedHeapSamples = 255 - uint8(heapSampleOrigin)

func (vm *VM) retainsHeapSamples(caller map[string]Value, overwritesOnly bool) bool {
	count := vm.limits.heapSampleCount
	if count == 0 || count > maxTrackedHeapSamples || int(count) > len(vm.Globals)+len(caller) ||
		overwritesOnly && (count != vm.limits.heapOverwriteCount || !vm.inHeapSampleEntry()) {
		return false
	}
	end := heapSampleOrigin + numericValueOrigin(count)
	var seen [256]bool
	for _, locals := range [...]map[string]Value{vm.Globals, caller} {
		for _, value := range locals {
			origin := value.numericOrigin
			if origin >= heapSampleOrigin && origin < end && !seen[origin] && value.Kind == ValueInt && !isLongIntValue(value) {
				seen[origin] = true
				count--
				if count == 0 {
					return true
				}
			}
		}
	}
	return false
}

// A call frame retains one slot for each nesting level reached by while,
// classic for and foreach loops. Sequential loops reuse their slots.
type heapLoopFrame struct {
	trigger  *triggerHeap
	writes   *triggerHeap // nearest adjusted activation, even across an unadjusted trigger
	depth    int
	slots    int
	integers map[*ir.Instruction]struct{}
	queries  map[int]bool
	// departed holds locals of finished blocks, caller those of the suspended
	// frames.
	departed, caller []heapDepartedValue
	// order and callerOrder hold where each local was declared.
	order, callerOrder map[string]int
}

// departedChain is what the frame a call starts from and its callers keep.
func (f *heapLoopFrame) departedChain() []heapDepartedValue {
	if len(f.caller) == 0 {
		return f.departed
	}
	if len(f.departed) == 0 {
		return f.caller
	}
	return append(slices.Clip(f.caller), f.departed...)
}

func (vm *VM) enterHeapLoop() {
	vm.heapLoops.depth++
	if vm.limitCaps.nativeDefaults && vm.heapLoops.depth > vm.heapLoops.slots {
		vm.heapLoops.slots++
		vm.heapFrameTotal += heapSlotSize
	}
}

func (vm *VM) leaveHeapLoop() { vm.heapLoops.depth-- }

func (vm *VM) restoreHeapLoops(caller heapLoopFrame) {
	vm.heapFrameTotal -= vm.heapLoops.slots * heapSlotSize
	vm.heapLoops = caller
}

// Saved setup and Integer Math controls cover APIs 50–68. A successful
// cold call retains the library even when it precedes the first heap sample.
// See g2p_math_heap/org.tsv:10,298 and g2p_heap_boundary_repeat/org.tsv:118,1738.
func (vm *VM) samplesSavedSetupHeap() bool {
	return vm.samplesSavedTestOperandSizes() && vm.staticInitState[vm.currentClass] != staticInitRunning
}

// A successful Math call loads the library once in a saved transaction.
// NATIVE async_callback_heap/org.tsv:99-102,191,198,205,945-950.
func (vm *VM) noteSavedMath() {
	if entry := vm.testExecutionEntry; entry != nil && entry.heapClass != "" && vm.samplesSavedSetupHeap() {
		entry.heapMathLoaded = true
	}
}

func (vm *VM) rememberIntegerMathResult(value Value, err error) (Value, error) {
	if !vm.limits.heapIntegerMathLoaded && err == nil && value.Kind == ValueInt && !isLongIntValue(value) && vm.samplesSavedSetupHeap() {
		vm.limits.heapIntegerMathLoaded = true
		if vm.heapMaySample {
			vm.noteSavedMath()
		}
	}
	return value, err
}

// inHeapOperandHelper reports code that a saved test or Execute Anonymous called.
// Both hold operands: the growth between two readings with texts of different
// length is the same on both routes.
//
// NATIVE describeSmall internal/apextest/testdata/conformance/heap_check_timing/org.tsv:140-187 isTest,anonymous 67.0
// NATIVE anonymous_class_heap internal/apextest/testdata/conformance/heap_anonymous_classes/org.tsv:7-16 anonymous 50.0,62.0,66.0-68.0
func (vm *VM) inHeapOperandHelper() bool {
	if entry := vm.testExecutionEntry; entry != nil {
		return len(vm.callStack) > entry.depth
	}
	return vm.samplesAnonymousHeap() && !vm.inTopLevelAnonymousSource()
}

// While a saved helper evaluates its next operand, earlier scalar values
// still occupy the evaluation stack, including a copy of an Integer local.
// See g2p_heap_boundary_repeat/org.tsv:112-117 and :1732-1737.
func (vm *VM) savedHelperOperandBytes(v Value) int {
	if !vm.heapMaySample || !heapScalarKind(v.Kind) || !vm.inHeapOperandHelper() {
		return 0
	}
	return approxValueSizeSeen(v, nil)
}

// A classic for initializer's Integer remains in its frame after the
// lexical binding ends. Explicit samples cover this on synchronous and
// batch execute routes at API 50.0 through 68.0.
func (vm *VM) samplesDepartedForIntegers() bool {
	return (apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) &&
		!vm.currentTrigger && (vm.currentAsyncKind == "" || vm.inBatchStartOrExecute())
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
	if class.PlatformType || class.Dependency {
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

// Hosted allocation captures cover top-level anonymous execution and
// synchronous saved tests whose entry and helpers share a source API.
func (vm *VM) hasNativeSavedHostedHeapSizes() bool {
	if vm.hasNativeHostedHeapSizes() {
		return true
	}
	if vm.currentAsyncKind != "" || vm.currentTrigger ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		return false
	}
	if vm.inTopLevelAnonymousSource() {
		return true
	}
	entry := vm.testExecutionEntry
	return entry != nil && entry.depth >= 1 && entry.depth <= len(vm.callStack) &&
		vm.callStack[entry.depth-1].APIVersion == vm.currentMethod.APIVersion
}

// The wider saved-test captures sample a map expression after a hosted
// operation, including calls through a separately initialized helper.
func (vm *VM) hasNativeHostedExpressionSizes() bool {
	return vm.hasNativeHostedHeapSizes() ||
		(vm.limits.heapPageReferenceUsed || vm.limits.heapAppAnalyticsLoaded) && vm.hasNativeSavedHostedHeapSizes()
}

// The saved test and its same-class helpers retain the operands of the
// heap sample, including before the first hosted allocation.
func (vm *VM) samplesSavedTestOperandSizes() bool {
	entry := vm.testExecutionEntry
	return entry != nil && strings.EqualFold(vm.currentMethod.ClassName, entry.className) &&
		vm.tracksSavedTestHeapOperands()
}

// Object keys retain their Apex value. The lookup token, including any
// reference number, hash or collision suffix, takes no Apex heap space.
// NATIVE map_key_heap internal/apextest/testdata/conformance/map_key_heap/org.tsv:2-121 anonymous istest 50.0 62.0 67.0 68.0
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
	case "object", "\x00unhashed":
		return 0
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
	s.n++
	s.mix += heapLongMix(text)
}

func (s *heapLongSig) remove(text string) {
	s.n--
	s.mix -= heapLongMix(text)
}

func heapLongMix(text string) uint64 {
	key := heapStringKeyOf(text)
	h := (uint64(key.ptr) ^ uint64(key.n)<<48) * 0x9E3779B97F4A7C15
	return h ^ h>>29
}

// visitString reports whether this string span was already counted.
func (s *heapVisitSet) visitString(text string) bool {
	if s.accounted(heapPart{data: unsafe.StringData(text), size: len(text)}) {
		return true
	}
	if !s.sampleStrings {
		s.long = true
	}
	return s.visitStringKey(heapStringKeyOf(text))
}

func (s *heapVisitSet) visitStringKey(key heapStringKey) bool {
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
		if seen != nil && seen.sampleStrings && !isLongIntValue(value) && seen.sharedScalar(value) {
			return 0
		}
		if seen != nil && seen.sampleStrings && triggerReading(value) && seen.visitTriggerReading(value) {
			return 0
		}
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
		if heapIDHandle(value) {
			// Samples find aliases; statement checks charge each slot, as for
			// short strings.
			if seen != nil && seen.sampleStrings && seen.visitID(value) {
				return 0
			}
			return heapHandleSize
		}
		if seen != nil && ((seen.sampleStrings && len(value.Text) != 0) || len(value.Text) >= heapSharedStringMin) && !seen.ownTexts && seen.visitText(value) {
			return 0
		}
		return len(value.Text)
	}
	if value.Type == "JSONParser" && value.Fields["tokens"].Type == jsonParserPackedType && !(seen != nil && seen.savedEntry && seen.loads["JSONParser"]) {
		return jsonParserHeapSize(value, seen)
	}
	if seen != nil && seen.nativeValues {
		// See heapVisitSet.drain.
		seen.queue = append(seen.queue, heapQueued{value: value, query: seen.heapQuery})
		return 0
	}
	return approxHeapContainer(value, seen)
}

// The reader and child relationship version belong to page execution.
// Keeping them on a cursor or locator does not allocate Apex fields.
func queryHandleContextField(typ, key string) bool {
	if typ != "Database.Cursor" && typ != "Database.QueryLocator" {
		return false
	}
	switch key {
	case queryReaderField, queryExemptField, querySharingField, queryUserModeField, queryNullNamesField, queryChildAPIField, queryOpenerField, queryRecordAccessField, queryOrderAccessField:
		return true
	}
	return false
}

func approxHeapContainer(value Value, seen *heapVisitSet) int {
	if value.mapKeySetSource != nil {
		value = value.currentMapKeySet()
	}
	switch value.Kind {
	case ValueList:
		if seen.visited(value, heapListBit) {
			return 0
		}
		items := value.Coll.GetList()
		total := heapHandleSize + heapSlotSize*len(items)
		if seen.savedEntry && seen.trigger == nil && len(items) > 0 && items[0].Type == "Schema.RecordTypeInfo" {
			custom := false
			for _, item := range items {
				if item.Type != "Schema.RecordTypeInfo" {
					custom = false
					break
				}
				custom = custom || !item.Fields["master"].Bool
			}
			if custom {
				total += heapPrices["Schema.RecordTypeInfo.custom"].once
			}
		}
		if seen.nativeValues && !seen.enforcing && seen.trigger == nil && len(items) != 0 && items[0].soqlProjection != nil && items[0].soqlProjection.heapNameOwner != 0 {
			return total + seen.queryNameList(items)
		}
		var keyTexts map[string]bool
		if seen.savedEntry {
			keyTexts = value.Coll.heapKeys()
		}
		for i := range items {
			if keyTexts != nil && items[i].Kind == ValueString && keyTexts[items[i].Text] {
				total += len(items[i].Text)
				continue
			}
			total += approxValueSizeSeen(items[i], seen)
		}
		return total
	case ValueSet:
		if seen.visited(value, heapSetBit) {
			return 0
		}
		total := heapHandleSize + heapSlotSize*len(value.Coll.GetSet())
		for i := range value.Coll.GetSet() {
			total += approxValueSizeSeen(value.Coll.GetSet()[i], seen)
		}
		return total
	case ValueMap:
		if seen.visited(value, heapMapBit) {
			return 0
		}
		// An immutable token map can also supply the first static root's
		// object views. Mixed static graphs retain the ordinary walk.
		if len(value.Coll.GetMap()) >= 32 && len(seen.describeShares) != 0 && !seen.sampleStrings && !seen.nativeSample &&
			(seen.staticWalk == nil || seen.canCaptureDescribeMap(value)) {
			if size, ok := seen.sharedDescribeMapSize(value); ok {
				return size
			}
		}
		if seen.nativeValues && nativeDescribeMap(value) {
			return heapHandleSize + seen.describeSize(value)
		}
		total := heapHandleSize
		first := len(seen.queue)
		var sharedKeys map[string]bool
		if seen.savedEntry {
			sharedKeys = value.Coll.heapKeys()
		}
		for key, item := range value.Coll.GetMap() {
			total += heapMapEntrySize + seen.mapKeySize(value, key)
			if sharedKeys == nil || !sharedKeys[key] || item.Kind != ValueInt || isLongIntValue(item) {
				total += approxValueSizeSeen(item, seen)
			}
			seen.nameQueued(key)
		}
		seen.sortQueued(first)
		return total
	case ValueObject:
		if heapIDHandle(value) {
			if seen.sampleStrings && seen.visitID(value) {
				return 0
			}
			return heapHandleSize
		}
		if seen.visited(value, heapObjectBit) {
			return 0
		}
		if seen.nativeValues && seen.savedEntry {
			if n, ok := seen.platformSize(value); ok {
				return n
			}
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
		if seen.nativeValues && !value.classInstance {
			// NATIVE regex_heap/org.tsv:2-17. Pattern and Matcher retain a
			// delegate, independent of the expression and input lengths.
			if heapRegexDelegate(value.Type) {
				return heapRegexSize
			}
			if seen.emptyServices {
				if size, ok := emptyServiceBytes(value); ok {
					return size
				}
			}
			if size, ok := nativeDescribeSize(value, seen); ok {
				return size
			}
			if sObjectValueType(value.Type) {
				return nativeRecordSize(value, seen)
			}
		}
		// So is what a describe result can answer: the field table, record
		// types and field sets. NATIVE heap_check_timing/org.tsv:47, 94, 141,
		// 235, 282 (describeFull, 50.0, 62.0, 67.0): 2,000 held results cost
		// 42 to 47 bytes and their object name each.
		if !value.classInstance && value.Type == "Schema.DescribeSObjectResult" {
			return heapHandleSize + heapDescribeResultSlots*heapSlotSize + len(value.Fields["name"].Text)
		}
		total := heapHandleSize + heapSlotSize*len(value.Fields)
		if value.classInstance {
			first := len(seen.queue)
			for key, item := range value.Fields {
				total += approxValueSizeSeen(item, seen)
				seen.nameQueued(key)
			}
			seen.sortQueued(first)
			return total
		}
		// Schema fields and platform scalars can reuse Go string storage
		// for independently represented values. Preserve their existing
		// short string charges in ordinary heap samples.
		chargeBackingText := seen.sampleStrings && !seen.nativeSample &&
			(strings.HasPrefix(value.Type, "Schema.") || platformScalarObject(value.Type))
		// Entry frames omit provenance and defaults from constructed records.
		constructedRecord := (seen.entryRecords || seen.captureStatic) && heapConstructedRecord(value)
		for key, item := range value.Fields {
			if queryHandleContextField(value.Type, key) {
				total -= heapSlotSize
				continue
			}
			item = heapFieldValue(value, item)
			if constructedRecord && (isInternalSObjectField(key) || isDefaultedSObjectField(value, key)) {
				if seen.captureStatic {
					seen.staticWalk.byFrame = true
				}
				if seen.entryRecords {
					total -= heapSlotSize
					continue
				}
			}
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

func heapConstructedRecord(value Value) bool {
	_, queried := value.Fields[sobjectQueriedFieldsField]
	return !queried && sObjectValueType(value.Type)
}

// Only a registered immutable backing can retain this price. Entry keys are
// charged on every visit. Each distinct token keeps its ordinary object
// identity, including aliases held elsewhere in the current heap walk.
type describeMapHeap struct {
	entries int
	tokens  []describeHeapToken
	static  heapStaticWalk
}

type describeHeapToken struct {
	ref  uint64
	size int
}

// The map itself has already been visited. Only attach a read-only
// layer before any other static identity has been recorded. A token
// already seen in a local still causes a conflict in the visit below.
func (s *heapVisitSet) canCaptureDescribeMap(value Value) bool {
	w := s.staticWalk
	return s.captureStatic && !s.conflict && value.Ref != 0 && w.describe == nil && len(w.views) == 1
}

func indexDescribeMapHeap(entries map[string]Value) *describeMapHeap {
	out := &describeMapHeap{entries: heapHandleSize}
	out.static.views = make(map[uint64]heapStaticView, len(entries))
	unique := make(map[uint64]int, len(entries))
	for key, token := range entries {
		if token.Kind != ValueObject || token.Ref == 0 || token.classInstance || token.mapKeySetSource != nil || token.Type != "Schema.SObjectType" {
			return &describeMapHeap{}
		}
		// Inventory tokens can carry an extra spelling. Only independently
		// charged short strings can be priced without visiting their spans.
		if token.Fields["object"].Kind != ValueString || heapConstructedRecord(token) {
			return &describeMapHeap{}
		}
		size := heapHandleSize + heapSlotSize*len(token.Fields)
		for field, item := range token.Fields {
			if item.Kind != ValueString || len(item.Text) >= heapSharedStringMin {
				return &describeMapHeap{}
			}
			size += len(field) + len(item.Text)
		}
		if prev, ok := unique[token.Ref]; ok && prev != size {
			return &describeMapHeap{}
		}
		if _, compatible := out.static.view(token, true); !compatible {
			return &describeMapHeap{}
		}
		unique[token.Ref] = size
		out.entries += heapMapEntrySize + heapMapKeySize(key)
	}
	out.tokens = make([]describeHeapToken, 0, len(unique))
	for ref, size := range unique {
		out.tokens = append(out.tokens, describeHeapToken{ref, size})
	}
	return out
}

func (s *heapVisitSet) sharedDescribeMapSize(value Value) (int, bool) {
	key := heapMapAddr(value.Coll.GetMap())
	for _, share := range s.describeShares {
		share.mu.Lock()
		price, registered := share.sharedMaps[key]
		if registered && price == nil {
			price = indexDescribeMapHeap(value.Coll.GetMap())
			share.sharedMaps[key] = price
		}
		share.mu.Unlock()
		if price != nil && price.tokens != nil {
			if s.staticWalk != nil {
				if _, collision := price.static.views[value.Ref]; collision {
					return 0, false
				}
				s.staticWalk.describe = &price.static
			}
			total := price.entries
			for _, token := range price.tokens {
				if !s.visitRef(token.ref, heapObjectBit) {
					total += token.size
				} else if s.captureStatic {
					s.conflict = true
				}
			}
			return total, true
		}
	}
	return 0, false
}
