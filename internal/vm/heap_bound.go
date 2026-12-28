package vm

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

// heapBound is a running upper bound on the strict heap total.
//
// Strict mode has to know after every statement whether the heap is over its
// cap. Measuring the live heap each time costs a walk of everything the frame
// and the statics can reach, so a loop beside a large collection grew with
// statements times heap. heapBound works the way a garbage collector decides
// when to run: it counts growth as it happens and measures the live heap only
// when that count could have reached the cap. While the count is at or under
// the cap no LimitException can be due and the statement check is skipped. At
// the cap the exact check runs unchanged, so the throwing statement, its
// message and every heap figure stay where they were. For a test run under the
// native limits the cap that counts is where Salesforce throws, not the lower
// one it reports (heapBoundCeiling).
//
// The bound is: frame overhead, the scalars of the current frame and of the
// static fields (priced on every check), and bytes: every container the walk
// could reach, priced once when first seen and grown by each write. bytes
// never shrinks, so freed values keep their charge until the bound is seeded
// again from the live heap.
//
// Growth is reported from three places, and the exact accounting already
// relies on each of them:
//
//   - the mutation hooks (heapChange, heapFieldChange, setHeapMapEntry and the
//     collection writers), which see every write Apex bytecode makes;
//   - callValueMember, where the receiver and the method of a member call are
//     known however the call was written. A platform method the hooks do not
//     cover can write only what its receiver and arguments reach, so that much
//     is priced again after it ran (heapBoundMemberCall, heapBoundReach);
//   - native code that writes its own small part of a value and says so, a DML
//     statement above all (heapBoundNativeWrite).
//
// What is left, such as a new limit window, ends the bound's run, and the next
// check seeds it again. That prices everything the statics hold, so a suite
// that did it after every DML statement spent a quarter of its time there.
//
// GLADE_HEAP_BOUND=off turns the skip off. GLADE_HEAP_BOUND=verify keeps every
// exact check and records each statement where the bound was below it. Tests
// that compare the exact figure with a full walk also check the bound.

type heapBoundSetting uint8

const (
	heapBoundOff heapBoundSetting = iota
	heapBoundFast
	heapBoundVerify
)

// Verify-mode switches, comma separated in GLADE_HEAP_BOUND_VERIFY:
// "untrack" drops the account after every statement, so writes take the
// same paths as in the fast mode; "every=N" sets the bound to the exact figure
// after every N checks. Values freed since then leave it too high, which can
// hide growth nobody reported. With N=1 any such growth shows. "first=N" limits
// both to the first N checks of a VM, so long runs stay linear; "cap" compares
// only where the fast mode would, under the cap.
var heapBoundVerifyUntrack, heapBoundVerifyCap, heapBoundVerifyEvery, heapBoundVerifyFirst = func() (bool, bool, int, int) {
	untrack, capped, every, first := false, false, 0, math.MaxInt
	for _, opt := range strings.Split(os.Getenv("GLADE_HEAP_BOUND_VERIFY"), ",") {
		switch {
		case opt == "untrack":
			untrack = true
		case opt == "cap":
			capped = true
		case strings.HasPrefix(opt, "every="):
			fmt.Sscanf(opt, "every=%d", &every)
		case strings.HasPrefix(opt, "first="):
			fmt.Sscanf(opt, "first=%d", &first)
		}
	}
	return untrack, capped, every, first
}()

var heapBoundMode = func() heapBoundSetting {
	switch os.Getenv("GLADE_HEAP_BOUND") {
	case "0", "off":
		return heapBoundOff
	case "verify":
		return heapBoundVerify
	}
	return heapBoundFast
}()

const (
	// The bound rests for a doubling number of statements once the live heap
	// itself is at the cap: every check there has to be exact.
	heapBoundHoldMin = 16
	heapBoundHoldMax = 4096
	// A program that reads its heap keeps the exact account for this many
	// statements, so a loop that samples each row stays linear. A program that
	// logs its heap now and then gains nothing from that. When the statements
	// up to its next read visited locals or statics more often than
	// heapBoundProbeWalks, a doubling number of reads leaves the bound in place.
	// Reads that cannot use the account at all always leave it in place.
	heapBoundProbeHold  = 256
	heapBoundProbeWalks = 4
	heapBoundProbeRest  = 64
	// A visited set that grew past this is replaced, not cleared: clearing a
	// map costs its capacity.
	heapBoundKeepRefs = 4096
)

type heapBound struct {
	valid bool
	// seen holds every container already charged to bytes. again is the
	// scratch set for pricing one more time what a native call can reach.
	seen, again *heapVisitSet
	bytes       int
	// staticsGen is the static field list the static containers were last
	// scanned under.
	staticsGen     uint64
	staticsScanned bool
	// hold counts checks left to the exact path, backoff is its last length.
	hold, backoff int
	// probeRest counts heap reads that leave the bound in place, probeBackoff
	// is its last length. After a read that started a hold, probeHeld is set
	// and probeSince is the heapWalks count by then.
	probeRest, probeBackoff, probeSince int
	probeHeld                           bool
	// probeWalks is set while the account cannot answer the program's reads, so
	// each one visits the heap itself. sampleHeapSize keeps it.
	probeWalks bool
	// skips counts checks since the bound was seeded, seeds how often it was,
	// compared the checks of verify mode.
	skips, seeds, compared int
	// checks counts the checks of a sampled run. compare is set during one
	// that is compared with the exact figures.
	checks  int
	compare bool
	// estimate is the bound at the last skipped check.
	estimate int
	// violationsUnread is set by IgnoreLimitViolations.
	violationsUnread bool
	// finalUnread is set by IgnoreFinalHeapSize.
	finalUnread bool
	// repeatClass is the test class that repeats answers for, see
	// testClassRepeats.
	repeatClass string
	repeats     bool
	testMethods []Method
	// pending: limits.HeapSize is older than the last statement. The frame of
	// that statement is kept, because it can have returned when the figure is
	// asked for. Whoever sets limits.HeapSize to a newer figure clears it.
	pending      bool
	trigger      *triggerHeap // the activation of that statement
	scope        map[string]Value
	overhead     int
	entryRecords bool
	// waiting sums the scalars of the frames that wait in a trigger, from
	// scopeStack[waitFrom] on. They cannot change before they run again.
	waiting             []int
	waitFrom, waitSeeds int
	// platform sums what enums and objects stand for, see heapBoundPlatform.
	enums    *heapEnumAllocation
	objects  *heapPlatformAllocation
	platform int
	// depth counts nested programs; entry is the call depth of the outermost.
	depth, entry int
	// watchRef counts reported slot growth of one collection during a call.
	watchRef  uint64
	watchAdds int
	last      string
}

func (b *heapBound) seed() {
	if b.seen == nil || len(b.seen.refs) > heapBoundKeepRefs {
		b.seen = newHeapVisitSet()
	} else {
		b.seen.clear()
	}
	b.bytes = 0
	b.staticsScanned = false
	b.skips = 0
	b.seeds++
	b.valid = true
	heapBoundStats.count(&heapBoundStats.measured)
	heapBoundStats.note("seed")
}

func (vm *VM) heapBoundSeed() {
	vm.hb.seed()
	vm.hb.seen.ownTexts = vm.heapLoops.writes != nil
	vm.heapCheck.measured++
}

// heapBoundWaiting prices the frames that wait in an activation of a trigger:
// their containers go to bytes, their scalars are returned.
func (vm *VM) heapBoundWaiting(h *triggerHeap) int {
	b := &vm.hb
	if b.waitSeeds != b.seeds || b.waitFrom != h.scope {
		b.waitSeeds, b.waitFrom, b.waiting = b.seeds, h.scope, b.waiting[:0]
	}
	total := 0
	if n := len(b.waiting); n != 0 {
		total = b.waiting[n-1]
	}
	known := h.scope + len(b.waiting)
	if known >= len(vm.scopeStack) {
		return total
	}
	for _, scope := range vm.suspendedScopes()[known:] {
		total += vm.scopeBound(scope)
		b.waiting = append(b.waiting, total)
	}
	return total
}

// returned forgets the frame at depth, which runs again.
func (b *heapBound) returned(depth int) {
	if n := depth - b.waitFrom; n < len(b.waiting) {
		b.waiting = b.waiting[:max(n, 0)]
	}
}

func (vm *VM) scopeBound(scope map[string]Value) int {
	est := 0
	for _, v := range scope {
		if heapContainerKind(v.Kind) {
			est += vm.hb.root(v)
		} else {
			est += approxValueSizeSeen(v, nil)
		}
	}
	return est
}

func (vm *VM) heapBoundInvalidate(reason string) {
	b := &vm.hb
	if !b.valid {
		return
	}
	b.valid = false
	b.last = reason
	if heapBoundStatsOn {
		heapBoundStats.note("invalid:" + reason)
	}
}

// measure charges a value not yet in seen and returns its size.
// Identities without a Ref are keyed by backing address, which can be reused
// once the value is freed, so those marks do not outlive one measurement.
func (b *heapBound) measure(v Value) int {
	if len(b.seen.pointers) != 0 {
		clear(b.seen.pointers)
	}
	return approxValueSizeSeen(v, b.seen)
}

// root prices one root container. A container with a Ref is charged once. One
// without is priced on every check: only what it newly reaches is kept.
func (b *heapBound) root(v Value) int {
	if heapIDHandle(v) {
		return heapHandleSize // Every slot holds its own.
	}
	size := b.measure(v)
	if size == 0 || v.Ref != 0 {
		b.bytes += size
		return 0
	}
	own := b.measure(v)
	b.bytes += size - own
	return own
}

func (vm *VM) heapBoundScanStatics() bool {
	b := &vm.hb
	for _, ref := range vm.heapStaticContainers {
		field, ok := ref.fields[ref.name]
		if !ok || !field.Static || !heapContainerKind(field.Value.Kind) {
			return false
		}
		if own := b.root(field.Value); own != 0 {
			// Not rescanned until the list changes, so keep it.
			b.bytes += own
		}
	}
	return true
}

// heapBoundStatic charges a collection or an object that a static field took
// after the statics were scanned. Without a scan the next check finds it.
func (vm *VM) heapBoundStatic(v Value) {
	b := &vm.hb
	if !b.valid || !b.staticsScanned || b.staticsGen != vm.heapStaticFlatGen {
		return
	}
	if own := b.root(v); own != 0 {
		b.bytes += own
	}
}

// heapBoundEstimate returns a figure that is never below the exact total.
func (vm *VM) heapBoundEstimate() int {
	b := &vm.hb
	if !b.valid {
		vm.heapBoundSeed()
	}
	for stale := false; ; stale = true {
		if !vm.heapStaticFlatOK || !vm.heapStaticRootsOK || vm.heapStaticRootsLen != len(vm.Classes) {
			vm.buildStaticHeapFlat()
		}
		if b.staticsScanned && b.staticsGen == vm.heapStaticFlatGen {
			break
		}
		if vm.heapBoundScanStatics() {
			b.staticsScanned, b.staticsGen = true, vm.heapStaticFlatGen
			break
		}
		// The field list no longer matches the live statics.
		vm.staleStaticHeap()
		if stale {
			return math.MaxInt
		}
	}
	est := vm.heapOverhead() + vm.heapStaticScalarTotal + vm.scopeBound(vm.Globals)
	return est + b.bytes
}

// heapBoundSetting is the mode for this VM's checks. Comparing the exact
// figure with a full walk needs every exact check, so the bound is compared
// there and skips nothing.
func (vm *VM) heapBoundSetting() heapBoundSetting {
	if heapBoundMode == heapBoundFast && heapVerifyAgainstFullWalk {
		return heapBoundVerify
	}
	return heapBoundMode
}

// heapBoundSampled leaves most checks of a long verified run to the bound, as
// a normal run does. SetHeapFullWalkVerification sets it.
var heapBoundSampled bool

// heapBoundMaySkip reports whether the bound can decide checks in this run.
func heapBoundMaySkip() bool {
	return heapBoundMode == heapBoundFast && (!heapVerifyAgainstFullWalk || heapBoundSampled)
}

// heapBoundIdle reports a check the exact path decides alone.
func (vm *VM) heapBoundIdle() bool {
	b := &vm.hb
	if b.hold > 0 {
		b.hold--
		b.valid = false
		return true
	}
	if vm.hasDebugHooks || heapStatementPlansOff {
		b.valid = false
		return true
	}
	return false
}

// IgnoreLimitViolations says that the caller does not read
// Result.LimitViolations. A test run does not. Passing the reported cap of a
// native profile throws nothing: it only records the figure of the last
// statement above it. With nobody reading that figure, the statements between
// the reported cap and the point where Salesforce throws need no measuring.
func (vm *VM) IgnoreLimitViolations() { vm.hb.violationsUnread = true }

// IgnoreFinalHeapSize says that the caller does not read
// Result.Limits.HeapSize. A test run without a trace does not. That figure is
// then not worked out when a run ends, which visited all that the statics hold.
// It decides about no limit: it is wanted only after the bound has shown the
// heap to be under the point where the check throws. A program that reads its
// heap has it measured there.
//
// methods are the test methods registered for the running class. They are not
// among the members of the class, and one can call another.
func (vm *VM) IgnoreFinalHeapSize(methods ...Method) {
	vm.hb.finalUnread, vm.hb.testMethods, vm.hb.repeatClass = true, methods, ""
}

// heapBoundCeiling is the highest bound under which a statement check can be
// skipped for a heap cap that is set.
func (vm *VM) heapBoundCeiling() int {
	if vm.hb.violationsUnread && vm.limitCaps.nativeDefaults {
		return max(vm.limitCaps.HeapSize, vm.heapEnforcementThreshold())
	}
	return vm.limitCaps.HeapSize
}

// heapBoundFastCheck is the fast-mode statement check. It reports whether the
// bound proved that the check would do nothing.
func (vm *VM) heapBoundFastCheck() bool {
	b := &vm.hb
	if vm.heapBoundIdle() {
		b.pending = false
		heapBoundStats.count(&heapBoundStats.idle)
		return false
	}
	est := vm.heapBoundEstimate()
	if cap := vm.limitCaps.HeapSize; cap >= 0 && est > cap {
		ceiling := vm.heapBoundCeiling()
		if est > ceiling && b.skips != 0 {
			// Freed values keep their charge. Price what is live now.
			b.valid = false
			est = vm.heapBoundEstimate()
		}
		if est > ceiling {
			// The live heap is at the ceiling. The exact check decides from here.
			b.backoff = min(max(2*b.backoff, heapBoundHoldMin), heapBoundHoldMax)
			b.hold = b.backoff
			b.valid, b.pending = false, false
			heapBoundStats.note("hold")
			return false
		}
	}
	b.skips++
	b.estimate = est
	if b.skips == heapBoundHoldMin {
		b.backoff = 0
	}
	b.pending, b.scope, b.trigger = true, vm.Globals, nil
	b.overhead, b.entryRecords = vm.heapOverhead(), vm.inHeapSampleEntry()
	if vm.heapCheck.valid {
		vm.invalidateHeapCheckLocals()
	}
	// The next exact check prices the statics again. Until then calls need not
	// compare what they reach with a snapshot nothing uses.
	vm.heapCheck.statics = nil
	if vm.heapAccount != nil {
		vm.heapUntrack()
	}
	heapBoundStats.count(&heapBoundStats.skipped)
	return true
}

// heapBoundVerifyCheck compares the bound with the exact total of the same
// statement and otherwise moves the bound as the fast mode would.
func (vm *VM) heapBoundVerifyCheck(total int) {
	b := &vm.hb
	b.pending = false // The check set limits.HeapSize.
	est := vm.heapBoundEstimate()
	b.compared++
	close := b.compared <= heapBoundVerifyFirst
	if heapBoundVerifyUntrack && close && vm.heapAccount != nil {
		vm.heapUntrack()
	}
	over := vm.limitCaps.HeapSize >= 0 && est > vm.heapBoundCeiling()
	if est < total && !(heapBoundVerifyCap && over) {
		text := fmt.Sprintf("heap bound %d < exact %d (bytes %d, skips %d, last %q) at %s",
			est, total, b.bytes, b.skips, b.last, vm.heapBoundWhere())
		if heapBoundMode != heapBoundVerify {
			panic(text)
		}
		heapBoundStats.violation(text)
		vm.heapBoundInvalidate("violation")
		return
	}
	b.skips++
	heapBoundStats.count(&heapBoundStats.skipped)
	if over {
		b.valid = false
	} else if heapBoundVerifyEvery > 0 && close && b.skips%heapBoundVerifyEvery == 0 {
		measured := vm.heapCheck.measured
		b.valid = false
		vm.heapBoundEstimate()
		vm.heapCheck.measured = measured // Not a walk the program causes.
	}
}

// heapBoundEnter and heapBoundExit bracket executeProgram. When a run ends,
// limits.HeapSize has to hold the figure its last statement check would have
// left. The outermost program settles it as it ends. An error, a throw or a
// return from the outermost frame can leave from inside a nested block, so
// those settle before the block's locals are cleaned up.
func (vm *VM) heapBoundEnter() {
	if vm.hb.depth == 0 {
		vm.hb.entry = len(vm.callStack)
	}
	vm.hb.depth++
}

func (vm *VM) heapBoundExit(signal controlSignal, failed bool) {
	b := &vm.hb
	b.depth--
	if b.pending && (b.depth == 0 || failed || signal == signalThrow ||
		signal == signalReturn && len(vm.callStack) == b.entry) {
		vm.heapBoundLeave()
	}
}

// heapWalks counts visits of the locals and of the statics so far.
func (vm *VM) heapWalks() int { return vm.heapCheck.measured + vm.heapCheck.walked }

// heapBoundProbed runs when the program reads its heap. A loop that samples
// each row then finds the exact account it samples from.
func (vm *VM) heapBoundProbed() {
	b := &vm.hb
	if vm.limitMode != LimitModeStrict || !heapBoundMaySkip() {
		return
	}
	if vm.heapLoops.trigger != nil {
		return // Its exact reading does not get cheaper by the next statement.
	}
	if b.probeWalks {
		// An exact statement check beside this read would only visit the same
		// heap a second time on every pass.
		if b.probeHeld {
			b.probeHeld = false
			b.hold = 0
		}
		return
	}
	if b.probeHeld {
		b.probeHeld = false
		if vm.heapWalks()-b.probeSince > heapBoundProbeWalks {
			b.probeBackoff = min(max(2*b.probeBackoff, 1), heapBoundProbeRest)
			b.probeRest = b.probeBackoff
			b.hold = 0
		} else {
			b.probeBackoff = 0
		}
	}
	if b.probeRest > 0 {
		b.probeRest-- // Reading the heap changes nothing in it.
		return
	}
	b.hold = max(b.hold, heapBoundProbeHold)
	b.valid = false
	b.probeHeld, b.probeSince = true, vm.heapWalks()
}

// heapFarBelowEdge leaves room for any text below every threshold of
// checkHeapStringAllocation: ten million characters take at most 30 MB, and the
// lowest threshold is above 52 MB.
const heapFarBelowEdge = 20_000_000

// heapBoundLeave settles a skipped figure before the state it stands for is
// gone, or before vm.limits is put aside for a transaction of its own. After
// IgnoreFinalHeapSize only checkHeapStringAllocation still compares the figure.
// Far below its threshold the bound gives the same answer, except for
// String.repeat in the code of the test class: that check adds the repeated
// text to its result, and both can take 60 MB.
func (vm *VM) heapBoundLeave() {
	b := &vm.hb
	if b.pending && b.finalUnread &&
		(!vm.limitCaps.nativeDefaults || b.estimate <= heapFarBelowEdge && !vm.testClassRepeats()) {
		vm.limits.HeapSize, b.pending, b.scope = b.estimate, false, nil
		return
	}
	vm.heapBoundSettle()
}

// testClassRepeats reports a saved test whose class names repeat anywhere in its
// code. A class that cannot be read counts as one that does.
func (vm *VM) testClassRepeats() bool {
	entry := vm.testExecutionEntry
	if entry == nil || entry.heapClass == "" {
		return false
	}
	if b := &vm.hb; b.repeatClass != entry.className {
		class, ok := vm.lookupClass(entry.className)
		b.repeatClass = entry.className
		b.repeats = !ok || classNamesRepeat(class) || slices.ContainsFunc(b.testMethods, methodNamesRepeat)
	}
	return vm.hb.repeats
}

func methodNamesRepeat(method Method) bool { return namesRepeat(method.Program.Source) }

// namesRepeat looks for repeat in any case without copying the source.
func namesRepeat(source string) bool {
	const name = "repeat"
	for i := 0; i+len(name) <= len(source); i++ {
		if source[i]|0x20 == name[0] && strings.EqualFold(source[i:i+len(name)], name) {
			return true
		}
	}
	return false
}

func classNamesRepeat(class Class) bool {
	for _, method := range class.Methods {
		if methodNamesRepeat(method) {
			return true
		}
	}
	for _, methods := range [][]Method{class.Constructors, class.StaticInitializers, class.InstanceInitializers} {
		if slices.ContainsFunc(methods, methodNamesRepeat) {
			return true
		}
	}
	for _, fields := range []map[string]Field{class.Fields, class.StaticFields} {
		for _, field := range fields {
			if field.Getter != nil && methodNamesRepeat(*field.Getter) || field.Setter != nil && methodNamesRepeat(*field.Setter) {
				return true
			}
		}
	}
	return false
}

// heapBoundSettle replaces a skipped figure with the exact one. Callers that
// copy vm.limits run it first.
func (vm *VM) heapBoundSettle() {
	b := &vm.hb
	if !b.pending {
		return
	}
	// The figure can be of a waiting bound frame whose locals are in slots.
	vm.suspendedScopes()
	b.pending = false
	if h := b.trigger; h != nil && h == vm.heapLoops.trigger && sameScope(b.scope, vm.Globals) {
		vm.limits.HeapSize, b.scope = vm.triggerHeapForLimit(h), nil
		heapBoundStats.count(&heapBoundStats.settled)
		return
	}
	for range 2 {
		seen := vm.heapSeenScratch()
		seen.entryRecords = b.entryRecords
		total := heapLocalSize(b.scope, seen)
		statics, ok := vm.staticHeapSize(seen)
		vm.releaseHeapSeen(seen)
		if ok {
			vm.limits.HeapSize = total + statics + b.overhead
			break
		}
		// The static field list was stale and is built again.
	}
	b.scope = nil
	heapBoundStats.count(&heapBoundStats.settled)
}

func heapBoundCredit(old Value) int {
	switch old.Kind {
	case ValueInt, ValueDecimal, ValueBool:
	case ValueString:
		if len(old.Text) >= heapSharedStringMin {
			return 0 // It can be shared, so its slot may have cost nothing.
		}
	default:
		return 0
	}
	return approxValueSizeSeen(old, nil)
}

// heapBoundGrow charges a reported write: structure bytes and the new value.
func (vm *VM) heapBoundGrow(owner Value, structure int, old, added Value) {
	b := &vm.hb
	if structure > 0 {
		b.bytes += structure
		if owner.Ref != 0 && owner.Ref == b.watchRef {
			b.watchAdds++
		}
	}
	if added.Kind == "" {
		return
	}
	size := b.measure(added)
	if size == 0 {
		return
	}
	// The old value was charged only if its owner already was. An owner the
	// bound has not priced yet is priced later with the new value in place.
	if owner.Ref != 0 && owner.mapKeySetSource == nil && b.seen.hasRef(owner.Ref, heapKindBit(owner.Kind)) {
		size -= heapBoundCredit(old)
	}
	if size > 0 {
		b.bytes += size
	}
}

// heapBoundField charges a store into one field of an object.
func (vm *VM) heapBoundField(owner Value, key string, added Value) {
	if !vm.hb.valid || added.Kind == "" {
		return
	}
	old, exists := owner.Fields[key]
	structure := 0
	if !exists {
		structure = heapSlotSize + len(key)
	}
	if vm.heapLoops.writes != nil && !vm.hb.seen.ownTexts && heapLongString(added) {
		vm.hb.bytes += len(added.Text) // Each row of a trigger owns its text.
	}
	vm.heapBoundGrow(owner, structure, heapFieldValue(owner, old), heapFieldValue(owner, added))
}

func heapKindBit(kind ValueKind) uint8 {
	switch kind {
	case ValueList:
		return heapListBit
	case ValueSet:
		return heapSetBit
	case ValueMap:
		return heapMapBit
	case ValueObject:
		return heapObjectBit
	}
	return 0
}

// hasRef reports an identity already visited, without marking it.
func (s *heapVisitSet) hasRef(ref uint64, bit uint8) bool {
	return bit != 0 && s.refs[ref>>4]&(uint64(bit)<<((ref&15)*4)) != 0
}

// heapBoundFixed reports a value no call can change.
func heapBoundFixed(v Value) bool {
	return v.Kind == ValueObject && !v.classInstance &&
		(platformScalarObject(v.Type) || v.Type == "Schema.SObjectType" || v.Type == "Schema.SObjectField" || sharedDescribeResult(v))
}

// sharedDescribeResult reports a field describe, or a token or entry one holds,
// whose fields others share. Nothing writes them in place.
func sharedDescribeResult(v Value) bool {
	if !v.fieldsShared || v.Kind != ValueObject || v.classInstance {
		return false
	}
	switch v.Type {
	case "Schema.DescribeFieldResult", "Schema.SObjectField", "Schema.SObjectType", "Schema.PicklistEntry", "Schema.FilteredLookupInfo":
		return true
	}
	return false
}

// heapBoundReach prices again everything native code could have written
// through values. A native call returns before the next check, and what it
// added is still below the values it was given, so charging all of that covers
// the growth. The overcharge is the size of the values themselves and leaves
// with the next seed.
//
// Whoever appends to a List or Set argument publishes the longer header, which
// is a reported write; elements replaced in place show in the header held here.
// An object on shared storage takes a private copy when it is written. That
// ends the run instead.
func (vm *VM) heapBoundReach(values []Value) {
	b := &vm.hb
	if !b.valid || len(values) == 0 {
		return
	}
	if b.again == nil || len(b.again.refs) > heapBoundKeepRefs {
		b.again = newHeapVisitSet()
	} else {
		b.again.clear()
	}
	for i := range values {
		v := values[i]
		if heapBoundFixed(v) {
			continue
		}
		if heapContainerKind(v.Kind) {
			if v.fieldsShared || v.mapEntriesShared || v.mapBackingShared || v.mapKeySetSource != nil {
				vm.heapBoundInvalidate("native-shared")
				return
			}
			b.bytes += approxValueSizeSeen(v, b.again)
		}
	}
}

// heapBoundOwn prices an object's own fields again, and whatever they newly
// reach. It covers native code that sets fields of one object.
func (vm *VM) heapBoundOwn(v Value) {
	b := &vm.hb
	if !b.valid || v.Kind != ValueObject {
		return
	}
	size := heapHandleSize + heapSlotSize*len(v.Fields)
	for key, item := range v.Fields {
		size += len(key)
		item = heapFieldValue(v, item)
		if heapContainerKind(item.Kind) {
			size += b.measure(item)
		} else {
			size += approxValueSizeSeen(item, nil)
		}
	}
	b.bytes += size
}

// heapBoundNativeWrite runs before native code sets fields of one object. The
// function it returns charges what the object's own fields gained.
func (vm *VM) heapBoundNativeWrite(value *Value) func() {
	if !vm.hb.valid || value.Kind != ValueObject {
		return func() {}
	}
	own := func() int {
		size := heapHandleSize + heapSlotSize*len(value.Fields)
		for key, item := range value.Fields {
			size += len(key)
			item = heapFieldValue(*value, item)
			if !heapContainerKind(item.Kind) {
				size += approxValueSizeSeen(item, nil)
			}
		}
		return size
	}
	before := own()
	return func() {
		b := &vm.hb
		if !b.valid {
			return
		}
		b.bytes += max(own()-before, 0)
		for _, item := range value.Fields {
			if heapContainerKind(item.Kind) {
				b.bytes += b.measure(item)
			}
		}
	}
}

// heapBoundConstructed prices an object again once its constructor returned.
// Native code can set more fields after an initializer or a constructor body
// has already shown the object to a statement check.
func (vm *VM) heapBoundConstructed(v Value) {
	if vm.hb.valid && v.Kind == ValueObject && v.Ref != 0 && vm.hb.seen.hasRef(v.Ref, heapObjectBit) {
		vm.heapBoundOwn(v)
	}
}

// heapBoundResult does the same for a value native code built and handed back
// after it ran Apex, such as a deserialized object with field initializers.
func (vm *VM) heapBoundResult(o *heapOpaqueSection, v Value) {
	if o == nil || !o.called || o.dispatched && len(o.wrote) == 0 {
		return
	}
	vm.heapBoundReach([]Value{v})
}

// heapMethodNames is a set of method names, ignoring case. A name in its usual
// spelling is found without folding it.
type heapMethodNames map[string]struct{}

func newHeapMethodNames(names ...string) heapMethodNames {
	set := make(heapMethodNames, 2*len(names))
	for _, name := range names {
		set[name] = struct{}{}
		set[strings.ToLower(name)] = struct{}{}
	}
	return set
}

func (s heapMethodNames) has(name string) bool {
	if _, ok := s[name]; ok {
		return true
	}
	_, ok := s[strings.ToLower(name)]
	return ok
}

var (
	// Reads of a List, Set or Map, and the writes the mutation hooks and
	// heapBoundWatch report.
	heapBoundCollectionCalls = newHeapMethodNames(
		"add", "addAll", "clear", "clone", "contains", "containsAll", "containsKey", "containsValue", "deepClone",
		"equals", "get", "getSObjectType", "hashCode", "indexOf", "isEmpty", "iterator", "keySet", "put", "putAll",
		"remove", "removeAll", "retainAll", "set", "size", "sort", "toString", "values")
	// Reads of a record, and the writes the mutation hooks report.
	heapBoundRecordCalls = newHeapMethodNames(
		"clear", "clone", "equals", "get", "getCloneSourceId", "getErrors", "getPopulatedFieldsAsMap", "getSObject",
		"getSObjects", "getSObjectType", "hasErrors", "hashCode", "isClone", "isSet", "put", "putSObject", "toString")
	// Calls no object answers by writing itself. An Apex override reports its
	// own writes.
	heapBoundObjectReads = newHeapMethodNames("compareTo", "equals", "hashCode", "name", "ordinal", "toString")
	// Calls of describe objects and tokens that write nothing.
	heapBoundSchemaReads = newHeapMethodNames("newSObject")
)

// heapBoundSettledCall reports a member call that needs no pricing of its own:
// it writes nothing, or the hooks report what it writes.
func (vm *VM) heapBoundSettledCall(receiver Value, method string) bool {
	switch receiver.Kind {
	case ValueList, ValueSet, ValueMap:
		return heapBoundCollectionCalls.has(method)
	case ValueObject:
	case ValueNull:
		return !isImplicitCurrentPageNull(receiver)
	default:
		// A scalar. addError on one read off a record reports itself.
		return true
	}
	if platformScalarObject(receiver.Type) && !receiver.classInstance {
		// Type.newInstance builds an object around Apex initializers.
		return !strings.EqualFold(method, "newInstance")
	}
	if heapBoundObjectReads.has(method) {
		return true
	}
	if receiver.classInstance {
		// The statements of an Apex method report their own writes, and so do
		// the setters of an exception, which an overload can lead to.
		return vm.heapClassDeclares(receiver.Type, method, true)
	}
	if strings.HasPrefix(receiver.Type, "Schema.") {
		// Getters fill in members (heapDescribeGetter). A category pair has
		// setters, and a record can carry its type as Schema.Account.
		return heapBoundSchemaReads.has(method)
	}
	if isIteratorValue(receiver) && (strings.EqualFold(method, "hasNext") || strings.EqualFold(method, "next")) {
		return true // callQueryLocatorIterator reports the page it loads.
	}
	if heapObservedXmlReaderCall(receiver, method) {
		return true
	}
	return vm.isSObjectLikeType(receiver.Type) && heapBoundRecordCalls.has(method)
}

// heapBoundMemberCall runs as dispatch reaches a member call on a value. The
// name a call was written with can be an implicit field, a property or a path
// that resolves only here, and a retry can dispatch it again on another value,
// so each dispatch is judged by its own receiver. What the call may write is
// left with the open section, which prices it when native code hands control
// back to Apex. With no section open it opens one and returns its end.
func (vm *VM) heapBoundMemberCall(receiver Value, method string, args []Value) func() {
	c := &vm.heapCheck
	var open *heapOpaqueSection
	own := false
	if n := len(c.sections); n != 0 {
		open = c.sections[n-1]
		// Native code can dispatch other members while it runs. Those say
		// nothing about the arguments of the call that opened the section.
		if own = open.call && !open.dispatched && heapCalleeIs(open.name, method); own {
			open.dispatched = true
		}
	}
	if vm.heapBoundSettledCall(receiver, method) {
		return nil
	}
	if heapDescribeGetter(method, receiver) {
		if own && (open.named || open.getter && heapMapAddr(open.receiver.Fields) == heapMapAddr(receiver.Fields)) {
			return nil // The section itself watches this receiver.
		}
		return vm.enterHeapGetter(receiver).end
	}
	if isImplicitCurrentPageNull(receiver) {
		receiver = vm.currentPage
	}
	var end func()
	if open == nil {
		open = vm.openHeapSection(true)
		end = open.end
	}
	if heapContainerKind(receiver.Kind) {
		open.wrote = append(open.wrote, receiver)
	}
	for i := range args {
		if heapContainerKind(args[i].Kind) {
			open.wrote = append(open.wrote, args[i])
		}
	}
	if heapBoundStatsOn {
		heapBoundStats.note("member:" + method)
	}
	return end
}

// heapCalleeIs reports whether a call written as callee names this method.
func heapCalleeIs(callee, method string) bool {
	return strings.EqualFold(callee[strings.LastIndexByte(callee, '.')+1:], method)
}

// heapBoundSection prices what an open native section may have written so far.
// It runs before Apex bytecode the section calls and when the section ends.
func (vm *VM) heapBoundSection(o *heapOpaqueSection, ends bool) {
	if !vm.hb.valid {
		return
	}
	switch {
	case o.reports:
	case o.getter:
		if heapShallowSig(o.receiver) != o.receiverSig {
			vm.heapBoundOwn(o.receiver)
		}
	case o.dispatched:
		// heapBoundMemberCall judged the receiver and the arguments.
	case o.call && (o.name == "this" || o.name == "super"):
		// A chained constructor. A platform base class can set fields of the
		// object under construction; the rest is Apex.
		vm.heapBoundOwn(vm.Globals["this"])
	case o.path && !ends:
		// Apex that runs before the receiver is known is part of the path: a
		// property getter or a static initializer. Nothing is written yet.
	case !o.reach && !o.path:
		vm.heapBoundInvalidate("opaque:" + o.name)
		return
	case o.call && len(o.values) != 0 && vm.heapBoundReadOnlyStatic(o.name, o.values):
	case o.call && heapBoundDMLCall(o.name):
		// The same engine as a DML statement (enterHeapDML).
	default:
		vm.heapBoundReach(o.values)
		if owner, _, dotted := strings.Cut(o.name, "."); o.call &&
			(!dotted || strings.EqualFold(owner, "this") || strings.EqualFold(owner, "super")) {
			// An unqualified platform method, such as setMessage in an
			// exception class, runs on this without passing the dispatcher.
			vm.heapBoundReach([]Value{vm.Globals["this"]})
		}
	}
	vm.heapBoundReach(o.wrote)
}

// heapBoundDMLCall reports a Database method that runs the DML engine on its
// first argument.
func heapBoundDMLCall(callee string) bool {
	owner, method, _ := strings.Cut(strings.TrimPrefix(strings.ToLower(callee), "system."), ".")
	if owner != "database" {
		return false
	}
	switch method {
	case "insert", "update", "upsert", "delete", "undelete":
		return true
	}
	return false
}

// heapBoundReadOnlyStatic reports a platform static call that writes none of
// its arguments, beyond the ones that open a section without values. It runs
// only for a call no value answered, so a variable named like the class is not
// in play.
func (vm *VM) heapBoundReadOnlyStatic(callee string, args []Value) bool {
	lower := strings.TrimPrefix(strings.ToLower(callee), "system.")
	switch lower {
	case "debug", "assert", "assertequals", "assertnotequals", "equals", "hashcode":
		return true
	}
	return strings.HasPrefix(lower, "assert.") || vm.heapObservedCall(callee, Value{}, args)
}

// heapBoundWatch notes the size of a List or Set before one of its mutators
// runs. heapBoundWatched then charges growth the hooks did not report from the
// collection itself.
type heapBoundWatch struct {
	ref          uint64
	adds, before int
}

func (vm *VM) heapBoundWatch(ref uint64, size int) heapBoundWatch {
	b := &vm.hb
	previous := heapBoundWatch{ref: b.watchRef, adds: b.watchAdds, before: size}
	b.watchRef, b.watchAdds = ref, 0
	return previous
}

func (vm *VM) heapBoundWatched(watch heapBoundWatch, items []Value, appended bool) {
	b := &vm.hb
	reported := b.watchAdds
	b.watchRef, b.watchAdds = watch.ref, watch.adds
	if !b.valid || len(items)-watch.before <= reported {
		return
	}
	heapBoundStats.note("slice-unreported")
	if appended {
		items = items[watch.before:]
	}
	for i := range items {
		b.bytes += heapSlotSize + b.measure(items[i])
	}
}

// heapBoundStored runs after a mutator stored its receiver. The hooks reported
// the write before that. The path can lead through a property getter, and a
// statement in there that seeds the bound still finds the receiver as it was,
// so the receiver is priced again as it is now. The same goes for an argument
// or a comparator that takes something out of the receiver: the call holds the
// receiver from before and stores it with all it had.
func (vm *VM) heapBoundStored(receiver Value, seeds int) {
	if vm.hb.seeds != seeds {
		vm.heapBoundReach([]Value{receiver})
	}
}

var heapBoundStats heapBoundCounters

// heapBoundStatsOn keeps the counts HeapBoundDump prints. Every VM shares
// them, so a run that prints nothing leaves them alone.
var heapBoundStatsOn = os.Getenv("GLADE_HEAP_BOUND_STATS") != ""

type heapBoundCounters struct {
	mu                               sync.Mutex
	skipped, measured, idle, settled atomic.Int64
	violations                       int
	events                           map[string]int
	first                            []string
}

func (s *heapBoundCounters) count(n *atomic.Int64) {
	if heapBoundStatsOn {
		n.Add(1)
	}
}

func (s *heapBoundCounters) note(event string) {
	if !heapBoundStatsOn {
		return
	}
	s.mu.Lock()
	if s.events == nil {
		s.events = make(map[string]int)
	}
	s.events[event]++
	s.mu.Unlock()
}

func (s *heapBoundCounters) violation(text string) {
	s.mu.Lock()
	s.violations++
	keep := len(s.first) < 40
	if keep {
		s.first = append(s.first, text)
	}
	s.mu.Unlock()
	if !keep {
		return
	}
	if path := os.Getenv("GLADE_HEAP_BOUND_LOG"); path != "" {
		if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			fmt.Fprintln(f, text)
			f.Close()
		}
		return
	}
	fmt.Fprintln(os.Stderr, "heap bound violation:", text)
}

// HeapBoundDump prints the counters when GLADE_HEAP_BOUND_STATS is set.
func HeapBoundDump() {
	boundDump()
	if heapBoundMode == heapBoundOff || !heapBoundStatsOn {
		return
	}
	s := &heapBoundStats
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprintf(os.Stderr, "heap bound: skipped %d, measured %d, idle %d, settled %d, violations %d\n",
		s.skipped.Load(), s.measured.Load(), s.idle.Load(), s.settled.Load(), s.violations)
	for event, n := range s.events {
		fmt.Fprintf(os.Stderr, "  %8d %s\n", n, event)
	}
}

// heapBoundWhere names the running statement for a verify report.
func (vm *VM) heapBoundWhere() string {
	frames := vm.stackFrames()
	if len(frames) == 0 {
		return "top level"
	}
	return fmt.Sprintf("%+v", frames[0])
}
