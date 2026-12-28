package vm

import (
	"fmt"
	"math"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
)

// One adjustment per activation. The surrounding heapLoopFrame restores
// the previous activation on return, including a throw. Methods share it.
type triggerHeap struct {
	discount, offset int
	scope            int
	newList          uint64
	parent           *triggerHeap
	text             int // original record text still excluded from the reading
	// hold counts checks left to the exact reading, backoff is its last length.
	hold, backoff int
}

// Fitted bases exclude transaction bytes, statics and caller frames.
// NATIVE heap_inside_trigger/org.tsv:50-61,170-181 at API 50 and 62.
//   - insert1Same:50 and insert200Same:58 cancel 18 argument bytes
//     against 18 static bytes. 143 - 8 = 1735 - 200*8 = 135.
//   - The two recorder lists grow by 18 or 20 between activations.
//     189 - 18 - 26 = 5365 - 20 - 200*26 = 145.
//   - update1Same:170 and update200Same:178 give 218 - 56 =
//     11362 - 200*56 = 232 - 18 - 52 = 10582 - 20 - 200*52 = 162.
//
// heap_inside_trigger/org.tsv:50-53: 143 at 50/62, 133 at 67/68.
// heap_anonymous_classes/org.tsv:137-146 pins the step between 66 and
// 67: d1 adds five per call, d2 adds ten for two. See heapFrameCost.
// heap_inside_trigger/org.tsv:62-81,182-193 repeats the batch bases.
const (
	triggerRowSize      = heapHandleSize + heapSlotSize
	triggerSavedRowSize = triggerRowSize + heapRecordIDSize
	triggerNewBase      = 135
	triggerSavedBase    = 145
	triggerPairBase     = 162
)

func (vm *VM) listTriggerHeap(trigger Trigger, rows int, listType string) *triggerHeap {
	api := trigger.APIVersion
	element, ok := collectionElementType(listType)
	if !ok || !strings.EqualFold(element, trigger.Object) || !vm.limitCaps.nativeDefaults ||
		!triggerHeapVersion(api, trigger.SavedAPIVersion) || !triggerHeapVersion(vm.currentMethod.APIVersion, vm.currentMethod.SavedAPIVersion) {
		return nil
	}
	if vm.dmlEntryKind != dmlEntryStatement && !(trigger.Operation == "insert" &&
		(vm.dmlEntryKind == dmlEntryDatabasePartial || vm.dmlEntryKind == dmlEntryDatabase)) {
		return nil
	}
	offset, ok := vm.triggerCallerHeap(trigger)
	if !ok {
		return nil
	}
	before := trigger.Timing == triggerTimingBefore
	var bytes int
	switch {
	case trigger.Operation == "insert" && before:
		bytes = triggerNewBase + rows*triggerRowSize
	case trigger.Operation == "insert" || trigger.Operation == "delete" || trigger.Operation == "undelete":
		// NATIVE trigger_heap_contexts/org.tsv:274-337. Remove and
		// restore have one saved side, just like after insert.
		bytes = triggerSavedBase + rows*triggerSavedRowSize
	case trigger.Operation == "update":
		// NATIVE trigger_heap_contexts/org.tsv:494-525,654-781.
		// Removing the retained String leaves the same intercept for
		// omitted, null, changed text and numeric inputs. Before costs
		// four more per pair even without a change (also calls_writes:596).
		bytes = triggerPairBase + rows*2*triggerSavedRowSize
		if before {
			bytes += rows * heapSlotSize
		}
	default:
		return nil
	}
	return &triggerHeap{discount: -bytes - offset, offset: offset, parent: vm.heapLoops.writes}
}

// No rows cover source whose version was remapped for execution.
// Each component has its own version. A save does not recompile its callers.
func triggerHeapVersion(api, saved string) bool {
	return (apexversion.Range{Since: 50, Until: 69}).Allows(api) && savedSourceAPIVersion(saved, api) == api
}

// The byte just above the entry sample ordinals marks an Integer whose
// optionalChecked identifies a trigger reading. An equal number or a later
// reading has a different identity. Arithmetic produces a fresh, ordinary
// Integer.
const triggerReadingOrigin = heapSampleOrigin + numericValueOrigin(maxTrackedHeapSamples)

// NATIVE trigger_heap_contexts/org.tsv:942-1005,1070-1133,1198-1261.
// A list slot and a local can point at the same Integer. Remember that
// identity on the first visit, regardless of which activation created it.
func triggerReading(v Value) bool {
	return v.numericOrigin == triggerReadingOrigin && v.Kind == ValueInt && v.optionalChecked != nil && !isLongIntValue(v)
}

func (s *heapVisitSet) visitTriggerReading(v Value) bool {
	if s.account != nil && s.account.nodes[heapPartOf(v)] != nil || s.triggerReads[v.optionalChecked] {
		return true
	}
	if s.triggerReads == nil {
		s.triggerReads = make(map[*bool]bool)
	}
	s.triggerReads[v.optionalChecked] = true
	return false
}

// NATIVE trigger_heap_contexts/org.tsv:1006-1013 and 1278-1285.
// Both mineinsert1none and the first anonymous save show 189. Removing
// the one-row activation (143) and static growth (66 pre minus the 25
// byte list, with one local Integer replaced by one static) leaves 5.
const triggerDirectSize = 5

// The caller's arguments, receiver, local list and method frames disappear
// together. The transaction (including loaded classes and libraries) stays.
// NATIVE trigger_heap_calls_writes/org.tsv:34-161. Relative to staticCall
// (98-129), twoDeep loses another Integer, sharingCall loses a sharing
// frame and instanceCall loses the four-byte receiver. Its invocation
// charge survives on both sides of the comparison.
// NATIVE mixed_version_trigger_heap/org.tsv:4-21 and the HitMixed controls
// in trigger_heap_contexts/org.tsv. Each suspended frame loses its own frame
// charge. Both 62/67 and 67/62 lose five, 67/67 loses ten, 62/62 none.
// The trigger's API contributes no frame to the activation.
func (vm *VM) triggerCallerHeap(trigger Trigger) (int, bool) {
	insert := trigger.Operation == "insert"
	statement := vm.dmlEntryKind == dmlEntryStatement
	if vm.triggerDepth > 1 {
		// A nested insert replaces the enclosing before-insert activation.
		// No measurements for re-entry on the same object or other events.
		// NATIVE trigger_heap_contexts/org.tsv:430-461.
		outer := vm.heapLoops.trigger
		if outer == nil || !insert || !statement || len(vm.triggerActivations) < 2 {
			return 0, false
		}
		parent := vm.triggerActivations[len(vm.triggerActivations)-2]
		if parent.operation != "insert" || parent.timing != triggerTimingBefore || strings.EqualFold(parent.object, trigger.Object) {
			return 0, false
		}
		return outer.offset, true
	}
	if vm.anonymousEntry && vm.testContext == nil && vm.currentAsyncKind == "" && statement {
		if !triggerHeapVersion(vm.anonymousHeap.api, vm.AnonymousSavedAPIVersion) {
			return 0, false
		}
		if len(vm.callStack) == 0 {
			if !insert && trigger.Operation != "update" {
				return 0, false
			}
			return triggerDirectSize + vm.triggerFrameStrings(vm.Globals), true
		}
		if !insert || len(vm.scopeStack) == 0 {
			return 0, false
		}
		// NATIVE trigger_heap_calls_writes/org.tsv:690-697. Relative
		// to the helper's sample, remove its arguments, call and pending
		// label. The residual is 137 - (143+31-12-5-17). The pending
		// Integer cancels: getHeapSize adds it to both readings.
		const anonymousHelperOffset = -3
		offset := vm.triggerFrameStrings(vm.suspendedScopes()[0]) + anonymousHelperOffset
		if vm.heapInstanceFrames != 0 {
			offset += heapInstanceCallSize
		}
		return offset, true
	}
	entry := vm.testExecutionEntry
	if entry == nil || entry.heapClass == "" || vm.testContext == nil || entry.depth < 1 || entry.depth > len(vm.callStack) {
		return 0, false
	}
	if vm.currentAsyncKind != "" {
		if !insert || !statement || entry.asyncHeap == nil {
			return 0, false
		}
		// NATIVE trigger_heap_contexts/org.tsv:2-65. The callback
		// context stays. The receiver and the whole batch scope,
		// including its element type, belong to suspended frames.
		// Queue gives 158 - 143 - 46 static growth + 24 receiver = -7.
		// Batch gives the same fitted residual after removing the scope
		// and type. Both routes already remove their API frame charge.
		const callbackOffset = -7
		switch vm.currentAsyncKind {
		case "Queueable":
			return savedQueueableContextSize + callbackOffset, true
		case "BatchApex":
			return savedBatchContextSize + callbackOffset, true
		}
		return 0, false
	}
	// NATIVE trigger_heap_contexts/org.tsv:82-273,338-401. UserInfo and
	// Test are already in heapBase. Only same-user insert has runAs rows.
	if vm.testContext.RunAsDepth != 0 && (!statement || !insert || vm.testContext.PackageRunAsDepth != 0 ||
		vm.permRunnerUserID == "" || vm.currentUserID() != vm.permRunnerUserID) {
		return 0, false
	}
	offset := 0
	if len(vm.callStack) == entry.depth {
		offset += triggerDirectSize
	}
	if entry.heapInstanceCalled {
		offset += heapInstanceCallSize
	}
	return offset, true
}

// NATIVE trigger_heap_contexts/org.tsv:1278-1309. Active text survives
// the save. Completed blocks (including each previous list) do not.
func (vm *VM) triggerFrameStrings(scope map[string]Value) int {
	live := 0
	seen := vm.heapSeenScratch()
	defer vm.releaseHeapSeen(seen)
	seen.sampleStrings = true
	for _, v := range scope {
		if v.Kind == ValueString && !heapIDHandle(v) {
			live += approxValueSizeSeen(v, seen)
		}
	}
	return live
}

// At entry the frame contains just the platform roots. The normal sample
// visitor counts their aliases once. Fold the saving stack and the trigger
// frame into the same adjustment so later calls and loop slots cost their
// usual amounts.
func (vm *VM) startTriggerHeap(h *triggerHeap, frame map[string]Value) {
	vm.heapLoops.writes = h
	h.scope = len(vm.scopeStack)
	if frame["Trigger.isBefore"].Bool {
		list := frame["Trigger.new"]
		h.newList = list.Ref
		for _, row := range list.Coll.GetList() {
			// The internal trigger marker follows the record through all
			// aliases. Its identity distinguishes an earlier save's rows.
			// It is a number: with a Ref of its own the marker would pass
			// for the list where aliases are replaced.
			marker := row.Fields[sobjectTriggerField]
			marker.Int = int64(list.Ref)
			row.Fields[sobjectTriggerField] = marker
		}
	}
	seen := vm.heapSeenScratch()
	defer vm.releaseHeapSeen(seen)
	seen.sampleStrings = true
	vm.sampleNativeValues(seen)
	seen.enforcing = true // The initial discount also enters the limit check.
	h.discount += vm.heapFrameTotal + vm.heapFrameSize(frame, nil, seen) + seen.drain()
	h.text = seen.recordText
}

// triggerContext allocates the list after its rows. A clone has a
// newer identity even if it copied the original's internal marker.
func triggerRowList(row Value) uint64 {
	ref := uint64(row.Fields[sobjectTriggerField].Int)
	if row.Ref >= ref {
		return 0
	}
	return ref
}

func (h *triggerHeap) activation(ref uint64) *triggerHeap {
	for ; h != nil && ref != 0; h = h.parent {
		if h.newList == ref {
			return h
		}
	}
	return nil
}

// NATIVE trigger_heap_calls_writes/org.tsv:242-433,466-657. A first
// overwrite costs the new field in full. Both put and typed assignment
// mark it explicit after heapFieldChange. Clear removes every field.
func (vm *VM) retireTriggerField(row Value, name string) {
	h := vm.heapLoops.writes.activation(triggerRowList(row))
	old, present := row.Fields[name]
	if h == nil || !present || isInternalSObjectField(name) || isExplicitSObjectField(row, name) || isDefaultedSObjectField(row, name) {
		return
	}
	seen := vm.heapSeenScratch()
	defer vm.releaseHeapSeen(seen)
	// The writer can be an unadjusted inner trigger. Use the owner's
	// native record pricing, not the current frame's sampling mode.
	seen.sampleStrings, seen.nativeValues, seen.trigger = true, true, h
	size := recordHeapField(row, name, old, seen, true) + seen.drain()
	h.discount -= size
	h.text -= seen.recordText
	if vm.hb.valid {
		vm.hb.bytes += size // A frame can still use the overhead of its last bound.
	}
}

// NATIVE trigger_heap_calls_writes/org.tsv:274-305,434-465,498-529,658-689.
// At 52,400,000 bytes, two sides of 200 independent 100-byte fields
// exhaust the heap. Count their text once per original field until the
// first write. The reading itself already includes every replacement.
func (vm *VM) triggerHeapForLimit(h *triggerHeap) int {
	return vm.heapForLimit() + h.text
}

// The exact reading of a trigger visits everything its handlers hold. A
// statement check needs it only when the heap can be near its limit, which
// heapBound decides here too. Its figure prices the values of the running frame
// and of the statics as statement checks do. A reading differs in three ways:
//
//   - the frames that wait in the handler count. heapBoundWaiting adds them.
//   - a value can cost more. No kind costs triggerBoundTimes as much: the
//     widest step is an Id in a field, 24 bytes against 10.
//   - a row of the trigger owns its text. h.text has the original texts, and
//     heapBound counts each new one (heapVisitSet.ownTexts).
//
// triggerBoundSlack covers the fixed charges of the platform.
const (
	triggerBoundTimes = 4
	triggerBoundSlack = 1 << 16
)

func (vm *VM) triggerHeapBound(h *triggerHeap, raw, waiting int) int {
	overhead := vm.heapOverhead()
	total := overhead + triggerBoundTimes*(raw-overhead+waiting) + triggerBoundSlack
	total += (heapIntegerSize+heapSlotSize)*len(vm.heapLoops.integers) + vm.heapBoundPlatform()
	for ; h != nil; h = h.parent {
		total += 2 * h.text
	}
	return total
}

// heapBoundPlatform is what the platform holds for the enums and objects that a
// transaction used. Both lists only grow at their heads.
func (vm *VM) heapBoundPlatform() int {
	b, l := &vm.hb, &vm.limits
	if b.enums != l.heapEnums || b.objects != l.heapPlatformObjects {
		b.enums, b.objects, b.platform = l.heapEnums, l.heapPlatformObjects, 0
		for enum := l.heapEnums; enum != nil; enum = enum.previous {
			b.platform += enum.size
		}
		for object := l.heapPlatformObjects; object != nil; object = object.previous {
			b.platform += object.size
		}
	}
	return b.platform + l.heapPlatformBytes
}

// heapBoundLiteral prices the map literals whose entries are being evaluated.
func (vm *VM) heapBoundLiteral() int {
	total := 0
	price := func(v Value) {
		if total += heapMapEntrySize; heapContainerKind(v.Kind) {
			total += vm.hb.root(v)
		} else {
			total += approxValueSizeSeen(v, nil)
		}
	}
	for literal := vm.heapMapLiteral; literal != nil; literal = literal.outer {
		price(literal.key)
		for _, entry := range literal.entries {
			price(entry.Fields["__key"])
			price(entry.Fields["__value"])
		}
	}
	return total
}

func (vm *VM) triggerHeapEstimate(h *triggerHeap) int {
	b := &vm.hb
	if !b.valid {
		vm.heapBoundSeed()
	}
	waiting := vm.heapBoundWaiting(h) + vm.heapBoundLiteral()
	raw := vm.heapBoundEstimate()
	if raw == math.MaxInt {
		return raw
	}
	return vm.triggerHeapBound(h, raw, waiting)
}

// triggerHeapSkips is heapBoundFastCheck for a trigger.
func (vm *VM) triggerHeapSkips(h *triggerHeap) bool {
	b := &vm.hb
	if vm.hasDebugHooks || heapStatementPlansOff {
		return false
	}
	if h.hold > 0 {
		h.hold--
		return false
	}
	est := vm.triggerHeapEstimate(h)
	if vm.limitCaps.HeapSize >= 0 && est > vm.heapBoundCeiling() {
		if est != math.MaxInt && b.skips != 0 {
			b.valid = false
			est = vm.triggerHeapEstimate(h)
		}
		if est > vm.heapBoundCeiling() {
			h.backoff = min(max(2*h.backoff, heapBoundHoldMin), heapBoundHoldMax)
			h.hold = h.backoff
			return false
		}
	}
	vm.skipTriggerHeap(h, est)
	return true
}

// skipTriggerHeap leaves limits.HeapSize to heapBoundSettle.
func (vm *VM) skipTriggerHeap(h *triggerHeap, est int) {
	b := &vm.hb
	b.skips++
	if b.skips == heapBoundHoldMin {
		h.backoff = 0
	}
	b.estimate = est
	b.pending, b.scope, b.trigger = true, vm.Globals, h
	b.overhead, b.entryRecords = vm.heapOverhead()+h.discount, false
	if vm.heapCheck.valid {
		vm.invalidateHeapCheckLocals()
	}
	vm.heapCheck.statics = nil
	if vm.heapAccount != nil {
		vm.heapUntrack()
	}
	heapBoundStats.count(&heapBoundStats.skipped)
	heapBoundStats.note("trigger skipped")
}

// verifyTriggerHeap compares the bound with the exact figure of a statement.
func (vm *VM) verifyTriggerHeap(h *triggerHeap, total int) {
	est := vm.triggerHeapEstimate(h)
	if est < total {
		text := fmt.Sprintf("heap bound of a trigger %d < exact %d (bytes %d, skips %d) at %s", est, total, vm.hb.bytes, vm.hb.skips, vm.heapBoundWhere())
		if heapBoundMode != heapBoundVerify {
			panic(verificationFault(text))
		}
		heapBoundStats.violation(text)
		vm.heapBoundInvalidate("violation")
		return
	}
	vm.hb.skips++
	if heapBoundStatsOn && est != math.MaxInt {
		heapBoundStats.note("trigger compared")
		if spare := est - triggerBoundSlack - total; spare < (est-vm.heapOverhead())/2 {
			heapBoundStats.note("trigger above half")
		}
	}
	if est != math.MaxInt && vm.limitCaps.HeapSize >= 0 && est > vm.heapBoundCeiling() {
		vm.hb.valid = false
	}
}

// Use the same native field visitor at attachment and after a write. A
// flat row holds its own field values. Projected parents and nested
// values need the ordered walk to resolve the other owners.
func (a *heapAccount) priceTriggerRecord(n *heapAllocation, row Value) {
	n.slots = len(row.Fields)
	seen := heapVisitSet{nativeValues: true, sampleStrings: true, trigger: a.trigger, recordAccount: a}
	size := nativeRecordSize(row, &seen)
	if len(seen.deferredRows) != 0 {
		// The cached charge is for explicit fields only. The graph must
		// still have the list when we use it, regardless of attach order.
		if a.retainedLists == nil {
			a.retainedLists = make(map[uint64]struct{})
		}
		a.retainedLists[triggerRowList(row)] = struct{}{}
	}
	if row.soqlProjection != nil || len(seen.queue) != 0 {
		a.records = true
	}
	a.charge(n, size-n.bytes)
}

// Writes arrive before the field and its explicit marker have changed.
// Reprice just that row at the next reconciliation of the account.
func (a *heapAccount) invalidateTriggerRecord(n *heapAllocation, row Value) bool {
	if a.trigger == nil || row.Kind != ValueObject || row.classInstance || !sObjectValueType(row.Type) {
		return false
	}
	if a.dirtyRows == nil {
		a.dirtyRows = make(map[*heapAllocation]Value)
	}
	a.dirtyRows[n] = row
	return true
}

// A record that asks whether a String was visited needs the ordered walk
// only if some other allocation actually owns that span. The account
// checks both attachment orders, as it does for map keys.
func (a *heapAccount) noteRecordText(text string) {
	key := heapStringKeyOf(text)
	if _, ok := a.keyTexts[key.ptr]; ok || a.nodes[heapPartOf(String(text))] != nil {
		a.records = true
	}
	if a.recordTexts == nil {
		a.recordTexts = make(map[heapStringKey]struct{})
	}
	a.recordTexts[key] = struct{}{}
}
