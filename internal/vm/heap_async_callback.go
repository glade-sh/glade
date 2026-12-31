package vm

import (
	"math"
	"math/big"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

// Heap of batch and scheduled callbacks that a saved test delivers, and of the
// platform classes its transaction loads. Every size here is a native reading
// from internal/apextest/testdata/conformance/async_callback_heap/org.tsv, equal
// at API 50.0 through 68.0.
const (
	// The job, its BatchableContext and the scope's element type.
	savedBatchContextSize  = 70
	savedBatchStatefulSize = 18
	// A QueryLocator's execute keeps one slot for the cursor.
	savedBatchCursorSize         = 4
	savedSchedulableContextSize  = 21
	heapSharingFrameMinAPI       = 50
	heapDecimalScopeSize         = 36
	heapDatetimeScopeSize        = 104
	heapIDScopeSize              = 22
	heapScalarScopeSize          = 8
	heapDecimalScopeWordBits     = 32
	heapDecimalScopeWordSize     = 4
	heapSObjectScopeTypeBaseSize = 13
	// An Integer, Boolean, Date or Datetime record field, and a Decimal one
	// before its words.
	heapRecordScalarSize  = 4
	heapRecordDecimalSize = 32
	// What the first instance call holds, a call from anonymous Apex into a class,
	// and each constructor frame from API 67.0.
	heapInstanceCallSize     = 6
	heapAnonymousCallSize    = 5
	heapConstructorFrameSize = 9
)

// NATIVE async_callback_heap/org.tsv:1170-1181,1222-1251. Fitted
// class cost, rounded once to a word. Only properties declared by this
// class participate. Accessor code changes the shared table overhead.
func savedPropertyBytes(class *Class) int {
	if class.Nested || class.PlatformType || class.Dependency || class.IsTest {
		return 0
	}
	size, accessors := 0, 0
	for _, fields := range []map[string]Field{class.Fields, class.StaticFields} {
		for _, field := range fields {
			if !field.Property || !field.HasGetter {
				continue
			}
			size += 15 + 2*len(field.Name)
			switch {
			case field.Getter != nil && field.Setter != nil:
				accessors = max(accessors, 4)
			case field.Getter != nil || field.Setter != nil:
				accessors = 5
			}
		}
	}
	if size == 0 {
		return 0
	}
	return (59 + size + accessors + heapSlotSize - 1) / heapSlotSize * heapSlotSize
}

// loadHeapLibrary records the first use of a platform class.
func (vm *VM) loadHeapLibrary(name string) {
	entry := vm.testExecutionEntry
	if vm.anonymousEntry {
		switch name {
		case "pattern":
			vm.anonymousHeap.patternLoaded = true
		case "matcher":
			vm.anonymousHeap.matcherLoaded = true
		}
	}
	if entry != nil && entry.heapSampleAccess && name == "accesslevel" {
		entry.heapSampleAccess = false
		entry.heapSampleExtra -= heapPrices[name].once
		entry.heapBase += heapPrices[name].once
		return
	}
	if entry == nil || entry.heapLibraries[name] || entry.heapClass == "" && name != "pattern" {
		return
	}
	if entry.heapLibraries == nil {
		entry.heapLibraries = make(map[string]bool)
	}
	entry.heapLibraries[name] = true
	entry.noteHeldPrice(name)
	// Explicit caps still need the delegate price, without a class load.
	if entry.heapClass == "" {
		return
	}
	// Where the saved transaction prices what a call returns, that rule counts
	// Pattern and Matcher (heap_regex_steps).
	if (name == "pattern" || name == "matcher") && vm.heapMaySample && vm.samplesSavedObjects() {
		return
	}
	// Transfer a prior class-literal charge to the normal library base.
	// The statement checkpoint still sees exactly the original Type load.
	if name == "type" && entry.heapLibraries["Type"] {
		entry.heapSampleExtra -= heapPrices["Type"].once
	}
	// NATIVE async_callback_heap/org.tsv:167-168,176-177,185-186.
	// The first load in the callback's own instance method adds 15 above
	// UserInfo. A test adds 21, and so does a static helper that the callback
	// calls (batch_limit_c09/heap.tsv, scheduled_limit_c09/heap.tsv).
	if vm.heapMaySample && name == "timezone" && vm.inOwnCallbackMethod() {
		entry.heapSampleExtra += heapPrices["timezone.callback"].once - heapPrices[name].once
		entry.heapBase += heapPrices[name].once
		return
	}
	entry.heapBase += heapPrices[name].once
}

// loadHeapLibraryCall records the platform classes a static call uses. The
// callee has already failed to name a project class.
func (vm *VM) loadHeapLibraryCall(callee string) {
	entry := vm.testExecutionEntry
	if entry == nil && !vm.anonymousEntry {
		return
	}
	callee = strings.TrimPrefix(callee, "System.")
	className, method, ok := strings.Cut(callee, ".")
	if !ok || strings.Contains(method, ".") {
		return
	}
	if (vm.anonymousEntry || entry.heapClass == "") && !strings.EqualFold(className, "pattern") {
		return
	}
	name := strings.ToLower(className)
	method = strings.ToLower(method)
	if vm.heapMaySample && vm.samplesSavedObjects() {
		switch {
		case name == "crypto" && method == "getrandomlong":
			vm.sampleLoad("crypto.getRandomLong")
		case name == "pattern" && method == "matches":
			vm.sampleLoad("Pattern")
			vm.sampleLoad("Matcher")
		}
	}
	switch name {
	case "pattern":
		if method != "compile" && method != "matches" {
			return
		}
		// Compiling the expression also makes the first instance call. After
		// another one it costs 6 bytes less, as in the job of these rows.
		// NATIVE regex_heap/org.tsv:2-9 direct 54, inJob 48
		if entry != nil {
			entry.heapImplicitCall = true // for readings only
		}
		if method == "matches" {
			vm.loadHeapLibrary("matcher")
		}
	case "matcher":
		return
	case "json":
		switch method {
		case "serialize", "serializepretty", "deserializeuntyped":
		case "deserialize", "deserializestrict":
			vm.loadHeapLibrary("type")
		default:
			return
		}
	case "test":
		if method == "calculatepermissionsetgroup" {
			vm.loadTestHeap()
		}
		return
	case "type":
		if method != "forname" {
			return
		}
	case "userinfo":
		if method == "gettimezone" {
			vm.loadHeapLibrary("timezone")
		}
	default:
		if heapPrices[name].once == 0 {
			return
		}
	}
	vm.loadHeapLibrary(name)
}

func (vm *VM) loadHeapDMLMode(mode ir.DMLMode) {
	if mode != ir.DMLModeDefault {
		vm.loadHeapLibrary("accesslevel")
	}
}

// savedBatchHeap is what the platform holds for a batch callback besides the
// receiver. scope is the list handed to execute, as the platform built it.
type savedBatchHeap struct {
	context        int
	scheduling     int
	packedIntegers bool
	nested         string
	scope          Value
}

func (vm *VM) savedBatchContext(job AsyncJob, stateful bool) savedBatchHeap {
	if entry := vm.testExecutionEntry; entry == nil || entry.heapClass == "" {
		return savedBatchHeap{}
	}
	item := vm.databaseBatchableItemType(job.Object)
	batch := savedBatchHeap{
		context:        savedBatchContextSize + batchScopeTypeSize(item),
		packedIntegers: !stateful && strings.EqualFold(item, "Integer"),
	}
	// NATIVE async_callback_heap/org.tsv:47,217,868. A scheduled
	// batch still holds the scheduling context in start and execute.
	if vm.heapMaySample && (job.Kind == "ScheduledBatch" || job.fromSchedule) && batch.packedIntegers {
		batch.scheduling = heapPrices["ScheduledBatch.context"].held
	}
	if vm.heapMaySample && !stateful && job.Kind == "BatchApex" && job.BatchSize == 200 {
		batch.nested = nestedScopePrice(item, ".scope")
	}
	if stateful {
		batch.context += savedBatchStatefulSize
	}
	return batch
}

// inSavedCallback reports any frame of a callback a saved test delivered.
func (vm *VM) inSavedCallback() bool {
	entry := vm.testExecutionEntry
	return entry != nil && entry.heapClass != "" && entry.asyncHeap != nil
}

// inOwnCallbackMethod reports the instance method that the platform calls, and
// no method that it calls in turn.
func (vm *VM) inOwnCallbackMethod() bool {
	return vm.inSavedCallback() && !vm.currentMethod.IsStatic && len(vm.callStack) == vm.testExecutionEntry.asyncHeap.depth
}

// callbackRecordFields prices a record's fields as a callback holds them: those
// Apex assigned, the Id an insert returned, or the non-null fields a query
// selected. Glade's own markers and defaults are not on the native heap.
func callbackRecordFields(record Value, seen *heapVisitSet) int {
	// NATIVE trigger_heap_contexts/org.tsv:1198-1261. After a before
	// trigger, the retained list costs its handle and eight bytes per
	// original row. Walk the current elements and their explicit fields
	// on every sample, including assignments made after an exception.
	origin := triggerRowList(record)
	active := seen.trigger.activation(origin) != nil
	if origin != 0 && !active {
		// Always follow explicit fields now. Only the original fields
		// depend on whether any path reaches the list.
		seen.deferredRows = append(seen.deferredRows, record)
	}
	return sampledRecordFields(record, seen, active, false)
}

func sampledRecordFields(record Value, seen *heapVisitSet, active, originals bool) int {
	_, queried := record.Fields[sobjectQueriedFieldsField]
	inserted := dmlAccessibleSObject(record)
	deferred := !active && triggerRowList(record) != 0
	total, first := 0, len(seen.queue)
	for key, item := range record.Fields {
		switch {
		case isInternalSObjectField(key) || isDefaultedSObjectField(record, key):
			continue
		case deferred && isExplicitSObjectField(record, key) == originals:
			continue
		case inserted:
			if !strings.EqualFold(key, "Id") && !isExplicitSObjectField(record, key) {
				continue
			}
		case queried:
			if p := record.soqlProjection; p != nil && !seen.enforcing && !active && seen.trigger == nil && !record.Fields[sobjectModifiedSinceQueryField].Bool {
				if key == p.heapLookupOnly && isParentProjectionSObject(item) && !isExplicitSObjectField(record, key) {
					continue
				}
				if key == p.heapChildList && item.Kind == ValueList && item.Fields[jsonQueriedChildRelationshipField].Bool {
					if len(item.Coll.GetList()) == 0 {
						continue
					}
					// Each child retains a back-reference. The list handle
					// is already included by the ordinary collection visitor.
					total -= heapHandleSize
					for range item.Coll.GetList() {
						total += heapHandleSize + heapSlotSize + len("Id") + heapRecordIDSize
					}
				}
			}
			if item.Kind == ValueNull || !heapContainerField(item) && !strings.EqualFold(key, "Id") && !isExplicitSObjectField(record, key) &&
				!queriedSObjectFieldsMapIncludes(record.Fields[sobjectQueriedFieldsField], key) {
				continue
			}
		}
		total += recordHeapField(record, key, item, seen, active)
		seen.nameQueued(key)
	}
	seen.sortQueued(first)
	return total
}

func recordHeapField(record Value, key string, item Value, seen *heapVisitSet, ownText bool) int {
	size := heapSlotSize + len(key)
	if text, ok := idValueText(item); ok && (heapIDHandle(item) || strings.EqualFold(key, "Id") || isReferenceFieldName(key) && storage.ValidateID(storage.ID(text)) == nil) {
		// Every record holds its own copy of an Id, unless a counted String
		// was made from it.
		if display := seen.savedIDs[record.Ref]; display != "" && strings.EqualFold(key, "Id") && seen.countedString(display) {
			return size
		}
		if p := record.soqlProjection; p != nil && p.heapRoute == heapInlineQuery {
			if display := seen.queryIDTexts[item.Ref]; display != "" && seen.countedString(display) {
				return size
			}
		}
		if seen.countedString(text) {
			return size + heapRecordIDSize - len(text)
		}
		return size + heapRecordIDSize
	}
	return size + recordFieldSize(heapFieldValue(record, item), seen, ownText)
}

func isReferenceFieldName(key string) bool {
	return hasSuffixFold(key, "Id") || hasSuffixFold(key, "__c")
}

func heapContainerField(v Value) bool {
	return heapContainerKind(v.Kind) && !platformScalarObject(v.Type)
}

func recordFieldSize(v Value, seen *heapVisitSet, ownText bool) int {
	switch {
	case v.Kind == ValueBool, v.Kind == ValueInt && v.Type != "Long":
		return heapRecordScalarSize
	case v.Kind == ValueDecimal && !isFloatBackedDecimal(v):
		return heapRecordDecimalSize + heapDecimalScopeWordSize*decimalWords(v)
	case v.Kind == ValueObject && !v.classInstance && (strings.EqualFold(v.Type, "Date") || strings.EqualFold(v.Type, "Datetime")):
		return heapRecordScalarSize
	case v.Kind == ValueString && !heapIDHandle(v) && seen.nativeValues:
		// A trigger row owns its text even when a handler parameter holds
		// the source String (TestHeapTriggerServiceAndHandler). Other records
		// share text counted earlier without making later copies free.
		if !ownText && (seen.countedString(v.Text) || v.optionalChecked == &literalMarker && seen.literals[v.Text]) {
			return 0
		}
		seen.recordText += len(v.Text)
		return len(v.Text)
	}
	return approxValueSizeSeen(v, seen)
}

// retainFinishedTestHeap keeps a saved test's transaction heap for callbacks
// delivered after its method returned. No frame of theirs is the test's own.
func (vm *VM) retainFinishedTestHeap() func() {
	finished := vm.finishedTestEntry
	if finished == nil || finished.heapClass == "" || vm.testExecutionEntry != nil {
		return func() {}
	}
	entry := *finished
	entry.depth, entry.asyncHeap = math.MaxInt32, nil
	vm.testExecutionEntry = &entry
	return func() { vm.testExecutionEntry = nil }
}

// batchScopeTypeSize is the scope's element type as the batch retains it.
func batchScopeTypeSize(itemType string) int {
	itemType = canonicalRuntimePlatformType(itemType)
	switch strings.ToLower(itemType) {
	case "string", "double", "object":
		return 3
	case "integer", "boolean":
		return 4
	case "long", "datetime":
		return 5
	case "decimal", "id":
		return 7
	case "date":
		return 22
	}
	return heapSObjectScopeTypeBaseSize + len(itemType)
}

// batchScopeHeap prices the scope before the roots are walked. The platform's
// own list stores its scalars apart from the Apex heap's strings and slots. The
// first change normally makes it an ordinary Apex list.
func (vm *VM) batchScopeHeap(seen *heapVisitSet) int {
	entry := vm.testExecutionEntry
	scope := vm.savedBatch.scope
	if vm.heapLoops.trigger != nil || entry == nil || entry.asyncHeap == nil || scope.Ref == 0 {
		return 0
	}
	current := scope
	for _, frame := range [...]map[string]Value{vm.Globals, entry.asyncHeap.frame} {
		if v, ok := heapListWithRef(frame, scope.Ref); ok {
			current = v
			break
		}
	}
	// NATIVE async_callback_heap/org.tsv:702,707,718-719. An
	// expanded Integer scope still holds its scalars without list slots.
	original, items := scope.Coll.GetList(), current.Coll.GetList()
	expanded := vm.savedBatch.packedIntegers && len(original) > 0 && len(items) > len(original) && sameScopeElements(original, items[:len(original)]) && integerScopeMembers(items)
	if !expanded && !sameScopeElements(scope.Coll.GetList(), current.Coll.GetList()) {
		return approxValueSizeSeen(current, seen)
	}
	if seen.visited(current, heapListBit) {
		return 0
	}
	if price := vm.savedBatch.nested; price != "" {
		if n, ok := nestedScopeSize(price, items, seen); ok {
			return heapHandleSize + n
		}
	}
	total := heapHandleSize
	for _, item := range current.Coll.GetList() {
		total += batchScopeElementSize(item, seen)
	}
	return total
}

func heapListWithRef(frame map[string]Value, ref uint64) (Value, bool) {
	for _, v := range frame {
		if v.Kind == ValueList && v.Ref == ref {
			return v, true
		}
	}
	return Value{}, false
}

func sameScopeElements(a, b []Value) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Kind != b[i].Kind || a[i].Type != b[i].Type {
			return false
		}
		if a[i].Ref != 0 || b[i].Ref != 0 {
			if a[i].Ref != b[i].Ref {
				return false
			}
		} else if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

func batchScopeElementSize(item Value, seen *heapVisitSet) int {
	switch item.Kind {
	case ValueNull:
		return 0
	case ValueInt, ValueBool:
		return heapScalarScopeSize
	case ValueString:
		if heapIDHandle(item) {
			seen.visitID(item)
			return heapIDScopeSize
		}
		if item.Text != "" {
			seen.visitString(item.Text)
		}
		return heapHandleSize + len(item.Text)
	case ValueDecimal:
		if isFloatBackedDecimal(item) {
			return heapScalarScopeSize
		}
		return heapDecimalScopeSize + heapDecimalScopeWordSize*decimalWords(item)
	case ValueObject:
		if item.classInstance {
			break
		}
		size := 0
		switch strings.ToLower(item.Type) {
		case "date":
			size = heapScalarScopeSize
		case "datetime":
			size = heapDatetimeScopeSize
		case "id":
			size = heapIDScopeSize
		}
		if size != 0 {
			if item.Ref != 0 {
				seen.visitRef(item.Ref, heapObjectBit)
			}
			return size
		}
	}
	return heapSlotSize + approxValueSizeSeen(item, seen)
}

// decimalWords counts the 32-bit words of a Decimal's unscaled value.
func decimalWords(v Value) int {
	digits := strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, v.String())
	unscaled, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return 1
	}
	return (unscaled.BitLen() + heapDecimalScopeWordBits - 1) / heapDecimalScopeWordBits
}

// declaresSharing reports a class whose own declaration names a sharing mode.
func declaresSharing(class *Class) bool {
	return methodHasModifier(class.Modifiers, "with sharing") ||
		methodHasModifier(class.Modifiers, "without sharing") ||
		methodHasModifier(class.Modifiers, "inherited sharing")
}

// methodHeapFrameCost is one call frame. From API 67.0 every frame holds its
// sharing mode; before that only frames of a class that declares one do.
func methodHeapFrameCost(method *Method) int {
	if method.declaredSharing && (apexversion.Range{Since: heapSharingFrameMinAPI, Until: heapFrameMinAPI}).Allows(method.APIVersion) {
		return heapFrameSize
	}
	return heapFrameCost(method.APIVersion)
}

// NATIVE async_callback_heap/org.tsv:1150-1153, anonymous.tsv:52-55.
// An implicit derived constructor keeps a frame while its explicit
// superclass constructor runs. No second constructor payload is live.
func (vm *VM) implicitSuperFrame(class *Class) int {
	if class.PlatformType || class.Dependency || class.Nested || class.APIVersion != vm.currentMethod.APIVersion ||
		!vm.limitCaps.nativeDefaults || vm.currentTrigger || vm.currentAsyncKind != "" || vm.heapLoops.trigger != nil ||
		!vm.inHeapSampleEntry() || !(apexversion.Range{Since: 67, Until: 69}).Allows(class.APIVersion) {
		return 0
	}
	return heapFrameSize
}

// NATIVE async_callback_heap/org.tsv:1186-1221, and heap_strip_access/
// org.tsv:38-39 for an object of the test class itself. The first implicit
// construction leaves the same invocation footprint as an explicit one,
// even when the caller drops its result. It has no active method frame.
func (vm *VM) noteImplicitConstruction(class *Class) {
	vm.noteHeapMock(class)
	if entry := vm.testExecutionEntry; entry != nil && entry.heapClass != "" &&
		len(vm.callStack) == entry.depth && vm.tracksSavedTestHeapOperands() &&
		!class.PlatformType && !class.Dependency && !class.Nested && (!class.IsTest || strings.EqualFold(class.Name, entry.className) && (vm.testContext == nil || vm.testContext.RunAsDepth == 0)) &&
		class.APIVersion == vm.currentMethod.APIVersion && class.SuperClass == "" {
		entry.heapImplicitCall = true
	}
}

// heapInstanceFrameOf counts one call as an instance frame, and as a constructor
// frame that holds its own footprint.
func heapInstanceFrameOf(method *Method, receiver Value) (instance, constructor int) {
	if method.IsStatic || receiver.Kind != ValueObject {
		return 0, 0
	}
	if method.IsConstructor && methodHeapFrameCost(method) != 0 && explicitConstructorChain(*method) != "this" {
		return 1, 1
	}
	return 1, 0
}

// heapIDHandle reports an Id value, a four-byte handle on the Apex heap.
func heapIDHandle(v Value) bool {
	return v.Type == "Id" && !v.classInstance && (v.Kind == ValueObject || v.Kind == ValueString && v.Text != "")
}

// heapIDKeyOf identifies an Id made from text apart from the text itself.
func heapIDKeyOf(text string) heapStringKey {
	return heapStringKey{ptr: heapStringKeyOf(text).ptr, n: -1}
}

// visitID reports whether a sample already counted this Id value.
func (s *heapVisitSet) visitID(v Value) bool {
	if !s.enforcing && v.optionalChecked != nil && v.optionalChecked != &literalMarker && s.nativeValues && s.trigger == nil {
		return s.sharedScalar(v)
	}
	if v.Kind == ValueObject && v.Ref == 0 {
		return false
	}
	if s.account != nil && s.accounted(heapPartOf(v)) {
		return true
	}
	if v.Kind == ValueString {
		return s.visitStringKey(heapIDKeyOf(v.Text))
	}
	return s.visitRef(v.Ref, heapObjectBit)
}

// heapFieldValue is a record field as the heap holds it. A record keeps an Id as
// text; reading it into an Id variable makes the four-byte value.
func heapFieldValue(owner, v Value) Value {
	if owner.classInstance || !heapIDHandle(v) {
		return v
	}
	if v.Kind == ValueString {
		return String(v.Text)
	}
	if text, ok := v.Fields["value"]; ok && text.Kind == ValueString {
		return text
	}
	return v
}

// NATIVE heap_batch_launch and heap_scheduled_batch. A stateful
// receiver or one with fields has a different submission payload.
func (vm *VM) sampleBatchSubmission(v Value) bool {
	return vm.samplesSavedObjects() && vm.inHeapSampleEntry() && len(v.Fields) == 0 &&
		strings.EqualFold(vm.databaseBatchableItemType(v), "Integer") && !vm.isStatefulBatchObject(v)
}

func integerScopeMembers(items []Value) bool {
	for _, item := range items {
		if item.Kind != ValueInt || isLongIntValue(item) {
			return false
		}
	}
	return true
}

func nestedScopePrice(item, suffix string) string {
	switch strings.ToLower(strings.ReplaceAll(item, " ", "")) {
	case "list<integer>":
		return "List<Integer>" + suffix
	case "map<string,integer>":
		return "Map<String,Integer>" + suffix
	}
	return ""
}

// NATIVE heap_batch_scopes. Validate the full payload before marking
// anything visited. An ordinary list must still see all of its members.
func nestedScopeSize(name string, items []Value, seen *heapVisitSet) (int, bool) {
	lists := name == "List<Integer>.scope"
	for _, item := range items {
		if lists {
			if item.Kind != ValueList || !integerScopeMembers(item.Coll.GetList()) {
				return 0, false
			}
			continue
		}
		if item.Kind != ValueMap {
			return 0, false
		}
		for raw, v := range item.Coll.GetMap() {
			k := mapStoredKey(item, raw)
			if k.Kind != ValueString || heapIDHandle(k) || v.Kind != ValueInt || isLongIntValue(v) {
				return 0, false
			}
		}
	}
	price := heapPrices[name]
	total := price.once
	for _, item := range items {
		if lists {
			if !seen.visited(item, heapListBit) {
				total += price.held + heapIntegerSize*len(item.Coll.GetList())
			}
		} else if !seen.visited(item, heapMapBit) {
			total += price.held
			for raw := range item.Coll.GetMap() {
				total += heapIntegerSize + len(mapStoredKey(item, raw).Text)
			}
		}
	}
	return total, true
}
