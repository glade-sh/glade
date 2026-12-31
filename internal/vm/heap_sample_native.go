package vm

import (
	"cmp"
	"slices"
	"strings"
	"unsafe"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// What Limits.getHeapSize() reports for records, describe results and locals of
// finished blocks. Every size is a native reading from
// internal/apextest/testdata/conformance/heap_sample_values/org.tsv, equal at
// API 50.0 through 68.0.
const (
	heapUserLicenseSize = 21
	// A DescribeSObjectResult holds its label and plural label. The first call
	// of each Boolean member keeps its answer in the result.
	heapSObjectDescribeSize = 32
	heapDescribeMemberSize  = 8
	heapFieldDescribeSize   = 52
	heapDescribeMapSlotSize = 4
	heapFinallySlotSize     = 4
	heapRunAsSlotSize       = 12
	heapRecordIDSize        = 18
)

// heapDepartedSite names a declaration or statement whose value a frame keeps
// after the block that ran it ended.
type heapDepartedSite struct {
	pos  int
	name string
}

type heapDepartedValue struct {
	site  heapDepartedSite
	value Value
	bytes int
}

// The header of a project shell has no source. Resolve those shells before
// executing the first statement. The class and its reader bit are published
// together once, even when multiple test machines share the same shell.
func (vm *VM) resolveHeapReaders() {
	for _, shell := range vm.heapLazyReaders {
		if vm.heapMaySample {
			break
		}
		// Even a replaced shell keeps its registered methods (releaseReplacedLazy).
		vm.heapMaySample = shell.builtClass().readsHeap
	}
	vm.heapLazyReaders = nil
}

func (vm *VM) noteHeapReader(source string) {
	if !vm.heapMaySample {
		vm.heapMaySample = hasHeapCall(source)
	}
}

type heapSourceReads struct {
	source string // keeps the text the map key points into
	reads  bool
}

// readsHeap reports a frame whose values a sample can meet: its body calls
// getHeapSize, or it is the test entry on a path to a reader.
// Only such a frame pays for the values its finished blocks leave behind.
func (vm *VM) readsHeap(source string) bool {
	return vm.heapMaySample && (vm.sourceReadsHeap(source) || vm.testClassReadsHeap())
}

func (vm *VM) testClassReadsHeap() bool {
	entry := vm.testExecutionEntry
	if !vm.heapMaySample || entry == nil || entry.className == "" || len(vm.callStack) != entry.depth {
		return false
	}
	return true
}

// A comment or quoted example in a relay must not change the lifetime
// of its block locals. The current source is checked once per execution.
func hasHeapCall(source string) bool {
	if !containsFoldASCII(source, "getheapsize") {
		return false
	}
	tokens, _ := lex(source)
	for i, tok := range tokens {
		if i >= 2 && i+1 < len(tokens) && tok.kind == tokenIdent && strings.EqualFold(tok.text, "getHeapSize") &&
			tokens[i-1].text == "." && strings.EqualFold(tokens[i-2].text, "Limits") && tokens[i+1].text == "(" {
			return true
		}
	}
	return false
}

func (vm *VM) sourceReadsHeap(source string) bool {
	key := heapStringKeyOf(source)
	if key == vm.heapReader {
		return vm.heapReaderReads
	}
	entry, ok := vm.heapReaders[key]
	if !ok {
		entry = heapSourceReads{source, hasHeapCall(source)}
		if vm.heapReaders == nil {
			vm.heapReaders = make(map[heapStringKey]heapSourceReads)
		}
		vm.heapReaders[key] = entry
	}
	vm.heapReader, vm.heapReaderReads = key, entry.reads
	return entry.reads
}

// samplesNativeValues reports a frame whose samples hold what native readings
// cover: a saved test's transaction and an Execute Anonymous request, with the
// classes either calls.
func (vm *VM) samplesNativeValues() bool {
	return vm.heapLoops.trigger != nil || vm.inSavedCallback() || vm.tracksSavedTestHeapOperands() ||
		vm.samplesAnonymousHeap()
}

// samplesAnonymousHeap reports Execute Anonymous source or a class it called.
func (vm *VM) samplesAnonymousHeap() bool {
	return vm.testContext == nil && vm.anonymousEntryBytes() != 0 &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion)
}

// keepsDepartedLocals reports a frame of a saved test, or of an Execute Anonymous
// request, that can sample the heap after a block ended.
func (vm *VM) keepsDepartedLocals(source string) bool {
	return vm.heapMaySample && vm.limitCaps.nativeDefaults && vm.samplesOwnFrame(source)
}

func (vm *VM) samplesOwnFrame(source string) bool {
	return vm.readsHeap(source) && !vm.currentTrigger && vm.currentAsyncKind == "" &&
		(vm.inTopLevelAnonymousSource() || vm.samplesAnonymousHeap() || vm.tracksSavedTestHeapOperands()) &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion)
}

// NATIVE heap_sample_values/org.tsv:763-764,775-776 and
// heap_anonymous_classes/org.tsv:152-156,177-181. A static relay
// keeps the text of a completed branch for a later nested sample.
func (vm *VM) keepsRelayText() bool {
	if vm.limits.heapSampleCount == 0 || !vm.limitCaps.nativeDefaults || !vm.currentMethod.IsStatic ||
		vm.currentTrigger || vm.currentAsyncKind != "" || vm.heapLoops.trigger != nil || vm.heapLoops.depth != 0 {
		return false
	}
	entry := vm.testExecutionEntry
	return entry != nil && entry.heapClass != "" && len(vm.callStack) > entry.depth && vm.tracksSavedTestHeapOperands() ||
		vm.samplesAnonymousHeap() && !vm.inTopLevelAnonymousSource()
}

// suspendedHeapFrames returns the locals of the frames below the running one, the
// direct caller last, back to the test method or the anonymous source.
//
// NATIVE suspended frames internal/apextest/testdata/conformance/heap_anonymous_classes/org.tsv:137-181 anonymous 50.0,62.0,66.0-68.0
func (vm *VM) suspendedHeapFrames() []map[string]Value {
	if h := vm.heapLoops.trigger; h != nil {
		// The trigger has its own stack of locals. Walk its live frames
		// with the same visitor as the handler arguments and statics.
		if len(vm.scopeStack) <= h.scope {
			return nil
		}
		return vm.suspendedScopes()[h.scope:]
	}
	if vm.samplesAnonymousHeap() {
		return vm.suspendedScopes()
	}
	if !vm.limitCaps.nativeDefaults || !vm.tracksSavedTestHeapOperands() {
		return nil
	}
	n := len(vm.callStack) - vm.testExecutionEntry.depth
	if n <= 0 || n > len(vm.scopeStack) {
		return nil
	}
	return vm.suspendedScopes()[len(vm.scopeStack)-n:]
}

// suspendedHeapSize prices the direct caller a sample counts and the frames below
// it.
func (vm *VM) suspendedHeapSize(caller map[string]Value, seen *heapVisitSet) int {
	total := vm.heapFrameSize(caller, vm.heapLoops.callerOrder, seen)
	if caller != nil {
		frames := vm.suspendedHeapFrames()
		for i := len(frames) - 2; i >= 0; i-- {
			total += vm.heapFrameSize(frames[i], nil, seen)
		}
	}
	return total
}

// keepDeparted holds a value until its frame returns or its site runs again.
func (vm *VM) keepDeparted(pos int, name string, value Value, bytes int) {
	vm.dropDeparted(pos, name)
	vm.heapLoops.departed = append(vm.heapLoops.departed, heapDepartedValue{site: heapDepartedSite{pos, name}, value: value, bytes: bytes})
}

// dropDeparted ends the kept value of a declaration that runs again.
func (vm *VM) dropDeparted(pos int, name string) {
	site := heapDepartedSite{pos, name}
	for i, kept := range vm.heapLoops.departed {
		if kept.site == site {
			vm.heapLoops.departed = slices.Delete(vm.heapLoops.departed, i, i+1)
			return
		}
	}
}

// departedHeapSize prices the kept values and pending operands of the sampling
// frame, and the kept values of the suspended test method when the sample counts
// its locals. It follows the live roots, so an alias of theirs is free, and it
// meets the newest view of a collection first.
func (vm *VM) departedHeapSize(caller bool, seen *heapVisitSet) int {
	// Discovery can retain an entry's locals for a different class. None
	// of those roots or pending expressions belong to a limit checkpoint.
	if seen.enforcing {
		return 0
	}
	total := 0
	// NATIVE heap_check_timing/org.tsv:89,183,277,371. The append adds
	// 500000 bytes and a slot, but the pending label shrinks by two.
	// The same operand stays in an anonymous caller while a helper runs
	// (heap_anonymous_classes/org.tsv:132-136). A trigger drops that
	// caller (trigger_heap_calls_writes/org.tsv:690-697).
	if vm.samplesPendingHeap() {
		total += keptHeapSize(vm.heapPending, seen)
	}
	total += keptHeapSize(vm.heapLoops.departed, seen)
	if caller {
		total += keptHeapSize(vm.heapLoops.caller, seen)
	}
	return total
}

func keptHeapSize(values []heapDepartedValue, seen *heapVisitSet) int {
	total := 0
	for i := len(values) - 1; i >= 0; i-- {
		total += values[i].bytes + approxValueSizeSeen(values[i].value, seen)
	}
	return total
}

func (vm *VM) samplesPendingHeap() bool {
	entry := vm.testExecutionEntry
	return entry != nil && len(vm.callStack) == entry.depth || vm.samplesAnonymousHeap()
}

func (vm *VM) hasDepartedHeap(caller bool) bool {
	return len(vm.heapPending) != 0 && vm.samplesPendingHeap() || len(vm.heapLoops.departed) != 0 || caller && len(vm.heapLoops.caller) != 0
}

// heapDescribeRead is a member a held describe result has answered.
type heapDescribeRead struct {
	previous *heapDescribeRead
	ref      uint64
	member   string
	size     int
	list     Value
	text     string // kept by the result, and shared with a String made from it
}

func (vm *VM) rememberHeapDescribeRead(callee string, answer Value) {
	if !vm.heapMaySample {
		return
	}
	root, member, ok := strings.Cut(callee, ".")
	if !ok || strings.Contains(member, ".") || !vm.readsHeap(vm.currentSource) {
		return
	}
	name, _ := vm.lookupGlobalName(root)
	describe := vm.Globals[name]
	object := describe.Type == "Schema.DescribeSObjectResult"
	if describe.Ref == 0 || describe.classInstance || !object && describe.Type != "Schema.DescribeFieldResult" {
		return
	}
	size, text := 0, ""
	switch member = strings.ToLower(member); {
	case answer.Kind == ValueBool:
		size = heapDescribeMemberSize
	case object && (member == "getname" || member == "getlabelplural"):
		size, text = heapSlotSize, answer.Text
	// NATIVE heap_sample_values/org.tsv:219-220,286-293. The result
	// already owns these texts. A local holding the returned text
	// shares that payload. A discarded answer leaves a separate copy.
	case object && (member == "getlabel" || member == "getkeyprefix") && answer.Kind == ValueString &&
		answer.Text != "" && vm.samplesSavedTestOperandSizes() && vm.inHeapSampleEntry():
		size, text = heapSlotSize, answer.Text
	case object && member == "getrecordtypeinfos" && answer.Kind == ValueList && vm.samplesSavedObjects():
		size = heapSlotSize
	case object && member == "getsobjecttype":
		size = heapSlotSize
	default:
		return
	}
	for read := vm.limits.heapDescribeReads; read != nil; read = read.previous {
		if read.ref == describe.Ref && read.member == member {
			return
		}
	}
	read := &heapDescribeRead{previous: vm.limits.heapDescribeReads, ref: describe.Ref, member: member, size: size, text: text}
	if member == "getrecordtypeinfos" {
		read.list = answer
	}
	vm.limits.heapDescribeReads = read
}

// nativeDescribeSize prices a describe value. Object and field tokens are not
// on the Apex heap.
func nativeDescribeSize(value Value, seen *heapVisitSet) (int, bool) {
	text := func(name string) int { return len(value.Fields[name].Text) }
	optional := func(name string) int {
		if n := text(name); n != 0 {
			return heapSlotSize + n
		}
		return 0
	}
	reads := func() int {
		total := 0
		for read := seen.describeReads; read != nil; read = read.previous {
			if read.ref == value.Ref {
				total += read.size
				if read.list.Kind == ValueList {
					total += approxValueSizeSeen(read.list, seen)
				}
				if read.text != "" {
					if !seen.countedString(read.text) {
						total += len(read.text)
					} else if read.member == "getlabel" || read.member == "getkeyprefix" {
						total -= len(read.text)
					}
				}
			}
		}
		return total
	}
	switch value.Type {
	case "Schema.SObjectType", "Schema.SObjectField":
		return 0, true
	case "Schema.DescribeSObjectResult":
		// NATIVE describe_object_identity/org.tsv: the result keeps its labels,
		// key prefix and associate names, and nothing else that varies.
		return heapSObjectDescribeSize + text("label") + text("labelPlural") + text("keyPrefix") +
			text("associateEntityType") + text("associateParentEntity") + text("implementsInterfaces") + reads(), true
	case "Schema.DescribeFieldResult":
		base := heapFieldDescribeSize
		owner, name := value.Fields["sObjectType"].Fields["object"].Text, value.Fields["name"].Text
		if seen.savedEntry && seen.trigger == nil && owner != "" && name != "" {
			key := [2]string{owner, name}
			if seen.describedFields == nil {
				seen.describedFields = make(map[[2]string]bool)
			}
			if seen.describedFields[key] {
				base = heapPrices[value.Type].held
			}
			seen.describedFields[key] = true
		}
		return base + text("name") + text("label") + optional("relationshipName") + optional("compoundFieldName") + reads(), true
	case "Schema.PicklistEntry":
		return heapHandleSize + text("label") + text("value"), true
	}
	return 0, false
}

// nativeDescribeMap reports the map getGlobalDescribe() or fields.getMap()
// returned. An entry holds its key and one slot.
func nativeDescribeMap(value Value) bool {
	return isGlobalDescribeMap(value) || value.Type == globalDescribeMapType || value.Fields["__sobject_field_getmap"].Bool
}

type heapParentKey struct {
	query int
	id    string
}

// rememberHeapQueryRow records what a sample needs to know about a query row:
// the query it came from, whose rows share their parents, and the lookups the
// query followed whose fields the row does not show.
func (vm *VM) rememberHeapQueryRow(value *Value, record storage.Record, query soql.Query, route heapQueryRoute, parents [][]string) {
	if route.dynamic() && !measuredLoopPage(query, route) && (len(parents) == 0 || route == heapPlainParent && vm.currentMethod.APIVersion != "50.0" || vm.currentMethod.APIVersion == "66.0" || !measuredParentProjection(query, parents)) {
		route = 0
	}
	reads := vm.readsHeap(vm.currentSource)
	if value.Type == "AggregateResult" || !reads && !route.dynamic() {
		return
	}
	bytes := 0
	followed := map[string]bool{}
	follow := func(path string) {
		parts := splitSOQLRelationshipFieldPath(path)
		if len(parts) < 2 || strings.Contains(path, "(") || followed[strings.ToLower(parts[0])] || vm.soqlFieldQualifierMatchesObject(record.Object, parts[0]) {
			return
		}
		followed[strings.ToLower(parts[0])] = true
		lookup, ok := vm.parentRelationshipField(record.Object, parts[0])
		if !ok {
			return
		}
		if _, shown, ok := objectFieldValue(*value, lookup); ok && shown.Kind != ValueNull && vm.queriedSObjectFieldsIncludes(*value, lookup) {
			return
		}
		raw, ok := record.GetField(lookup)
		if !ok {
			if _, stored, found := vm.lookupStoredRecord(record); found {
				raw, ok = stored.GetField(lookup)
			}
		}
		if ok && storageValueIDText(raw) != "" {
			bytes += heapSlotSize + len(lookup) + heapRecordIDSize
		}
	}
	var where func(*soql.Condition)
	where = func(c *soql.Condition) {
		if c == nil {
			return
		}
		follow(c.Field)
		for i := range c.And {
			where(&c.And[i])
		}
		for i := range c.Or {
			where(&c.Or[i])
		}
	}
	// A helper that only returns the rows needs the projection identities
	// for its caller, without changing its existing hidden lookup charges.
	if reads {
		for _, field := range query.Fields {
			follow(field)
		}
		where(query.Where)
	}
	projection := soqlProjectionMetadata{}
	if value.soqlProjection != nil {
		projection = *value.soqlProjection
	}
	projection.heapQuery, projection.heapLookupBytes = vm.heapQuerySequence, bytes
	projection.heapRoute = route
	projection.heapLoopPage = route != 0 && measuredLoopPage(query, route)
	if route.dynamic() {
		projection.rememberParentPaths(*value, parents)
		if !reads && projection.heapParentRef == 0 {
			return
		}
	} else if route == heapInlineQuery {
		projection.rememberInlineProjection(*value, query)
	}
	value.soqlProjection = &projection
}

// nativeRecordSize prices a record. A parent that another row of its query holds
// costs nothing more.
func nativeRecordSize(record Value, seen *heapVisitSet) int {
	if seen.queriedParentVisited(record) {
		return 0
	}
	total := heapHandleSize
	if projection := record.soqlProjection; projection != nil && projection.heapQuery != 0 {
		outer := seen.heapQuery
		seen.heapQuery = projection.heapQuery
		defer func() { seen.heapQuery = outer }()
		total += projection.heapLookupBytes
	}
	if strings.EqualFold(record.Type, "UserLicense") {
		total += heapUserLicenseSize
	}
	return total + callbackRecordFields(record, seen)
}

// keepHeapQueryLoop holds what a finished SOQL for loop leaves in its frame, and
// what the transaction's first one leaves on the heap.
func (vm *VM) keepHeapQueryLoop(pos int) {
	vm.keepDeparted(pos, "query", Null, heapPrices["SOQL.loop"].held)
	vm.limits.heapQueryLoopUsed = true
}

// lookupStoredRecord finds the stored row behind a projected one.
func (vm *VM) lookupStoredRecord(record storage.Record) (storage.ID, storage.Record, bool) {
	name, ok := vm.resolveObjectName(record.Object)
	if !ok || record.ID == "" {
		return "", storage.Record{}, false
	}
	return storage.LookupRecordByID(vm.Org.Objects[name].Records, record.ID)
}

// queriedParentVisited reports a parent record another row of the same query
// already holds.
func (s *heapVisitSet) queriedParentVisited(parent Value) bool {
	if s == nil || s.heapQuery == 0 || !parent.Fields[sobjectParentProjectionField].Bool {
		return false
	}
	id := sObjectIDFromFields(parent.Fields)
	if id == "" {
		return false
	}
	key := heapParentKey{s.heapQuery, string(id)}
	if s.parents[key] {
		return true
	}
	if s.parents == nil {
		s.parents = make(map[heapParentKey]bool)
	}
	s.parents[key] = true
	return false
}

// holdHeapOperand keeps a value the test method has evaluated for a call that
// has not started, priced only when the rest of the call samples the heap.
func (vm *VM) holdHeapOperand(value Value, bytes int) {
	entry := vm.testExecutionEntry
	if vm.heapMaySample && entry != nil && len(vm.callStack) == entry.depth && (heapScalarKind(value.Kind) || bytes != 0) && vm.samplesOwnFrame(vm.currentSource) {
		vm.heapPending = append(vm.heapPending, heapDepartedValue{value: value, bytes: bytes})
	}
}

// noteHeapDeclaration records where a local of a sampling source was declared.
func (vm *VM) noteHeapDeclaration(pos int, name string) {
	if len(vm.heapLoops.departed) != 0 {
		vm.dropDeparted(pos, name)
	}
	if !vm.readsHeap(vm.currentSource) {
		return
	}
	if vm.heapLoops.order == nil {
		vm.heapLoops.order = make(map[string]int)
	}
	vm.heapLoops.order[name] = pos
}

// heapQueued is a collection or object a native sample has still to price.
type heapQueued struct {
	value Value
	query int
	name  string
	pos   int
}

// heapFrameSize prices a frame's locals. A native sample counts its Strings
// first and then its objects in the order of their declarations.
func (vm *VM) heapFrameSize(locals map[string]Value, order map[string]int, seen *heapVisitSet) int {
	if !seen.nativeValues {
		return heapLocalSize(locals, seen)
	}
	total, first := 0, len(seen.queue)
	for name, value := range locals {
		total += approxValueSizeSeen(value, seen)
		if last := len(seen.queue) - 1; last >= first && seen.queue[last].name == "" {
			seen.queue[last].name, seen.queue[last].pos = name, order[name]
		}
	}
	seen.sortQueued(first)
	return total
}

// nameQueued names the value just queued, so that siblings are met in a fixed
// order.
func (s *heapVisitSet) nameQueued(name string) {
	if s == nil {
		return
	}
	if last := len(s.queue) - 1; last >= 0 && s.queue[last].name == "" {
		s.queue[last].name = name
	}
}

func (s *heapVisitSet) sortQueued(first int) {
	if s == nil || len(s.queue)-first < 2 || !s.sortAll && s.orderFree(first) {
		return
	}
	slices.SortStableFunc(s.queue[first:], func(a, b heapQueued) int {
		return cmp.Or(cmp.Compare(a.pos, b.pos), strings.Compare(a.name, b.name))
	})
}

// orderFree reports that the values queued from first on cost the same in any
// order. The order matters to a value that counts a text or queues a value,
// because a later one can then get that text or value for free, and to a value
// that asks whether something was counted. A kind has to be listed here with the
// reason why it does neither; every other value is priced in the fixed order.
func (s *heapVisitSet) orderFree(first int) bool {
	for i := first; i < len(s.queue); i++ {
		value := &s.queue[i].value
		if value.Kind != ValueObject || value.classInstance {
			return false
		}
		switch value.Type {
		case "Schema.SObjectType", "Schema.SObjectField":
			// A token is not on the Apex heap and costs nothing.
		case "Schema.PicklistEntry":
			// It costs the lengths of its own label and value, whoever else
			// holds these texts.
		case "Schema.DescribeSObjectResult", "Schema.DescribeFieldResult":
			// So does a result, by its labels and names. Only the text of an
			// answer it has given can be free when a String holds it.
			if s.describeReads != nil {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// drainQueue prices the queued values level by level. A record reads the
// texts counted before it. Map literal operands follow the ordinary roots.
func (s *heapVisitSet) drainQueue() int {
	total := 0
	for i := 0; i < len(s.queue); i++ {
		next := s.queue[i]
		s.heapQuery = next.query
		total += approxHeapContainer(next.value, s)
	}
	s.heapQuery = 0
	clear(s.queue)
	s.queue = s.queue[:0]
	return total
}

// Resolve retention only after every root and its children had a chance
// to reach the list. A local alias can precede a static or nested list.
func (s *heapVisitSet) drain() int {
	total := s.drainQueue()
	for i := 0; i < len(s.deferredRows); i++ {
		record := s.deferredRows[i]
		origin := triggerRowList(record)
		if s.hasRef(origin, heapListBit) || s.accounted(heapPart{kind: ValueList, ref: origin}) {
			continue
		}
		total += sampledRecordFields(record, s, false, true) + s.drainQueue()
	}
	clear(s.deferredRows)
	s.deferredRows = s.deferredRows[:0]
	return total + s.queryNameAdjustment()
}

// countedString reports a text that was counted, without counting it.
func (s *heapVisitSet) countedString(text string) bool {
	if s.recordAccount != nil && text != "" {
		s.recordAccount.noteRecordText(text)
	}
	if s.accounted(heapPart{data: unsafe.StringData(text), size: len(text)}) {
		return true
	}
	key := heapStringKeyOf(text)
	if _, ok := s.staticStrings[key]; ok {
		return true
	}
	_, ok := s.strings[key]
	return ok
}

// mapKeySize prices a map key. A native sample counts a String key's text once,
// however many maps hold it.
func (s *heapVisitSet) mapKeySize(owner Value, key string) int {
	k := owner.Coll.GetMapKeys()[key]
	if heapObjectKey(k) {
		size := approxValueSizeSeen(k, s)
		s.nameQueued(key)
		return size
	}
	if s != nil && s.nativeValues && k.Kind == ValueString && k.Text != "" && s.visitText(k) {
		return 0
	}
	return heapMapKeySize(key)
}

// These constructors have controls only in saved entry methods before
// API 67. Do not charge the VM's default storage as Apex data. Keep the
// ordinary visitor for every populated or project-defined object.
// NATIVE async_callback_heap/org.tsv:899,915,927-929,999.
func emptyServiceBytes(v Value) (int, bool) {
	f := v.Fields
	switch v.Type {
	case "Http":
		return 0, len(f) == 0
	case "Dom.Document":
		return 0, len(f) == 1 && f["root"].Kind == ValueNull
	case "HttpRequest", "HttpResponse":
		headers := f["headers"]
		if !v.platformHTTPDTO || headers.Kind != ValueMap || len(headers.Coll.GetMap()) != 0 || f["body"].Kind != ValueNull {
			return 0, false
		}
		if v.Type == "HttpResponse" {
			return heapHandleSize, len(f) == 4 && f["status"].Kind == ValueNull && f["statusCode"].Kind == ValueInt && f["statusCode"].Int == 0
		}
		return 0, len(f) == 6 && f["endpoint"].Kind == ValueNull && f["method"].Kind == ValueNull &&
			f["compressed"].Kind == ValueBool && !f["compressed"].Bool && f["timeout"].Int == defaultHttpTimeoutMillis
	case "XmlStreamWriter":
		stack, scopes := f["stack"], f["namespaceStack"]
		return 0, len(f) == 7 && stack.Kind == ValueList && len(stack.Coll.GetList()) == 0 &&
			scopes.Kind == ValueList && len(scopes.Coll.GetList()) == 0 && f["xml"].Text == "" &&
			f["defaultNamespace"].Text == "" && !f["openStart"].Bool && !f["emptyStart"].Bool && !f["closed"].Bool
	}
	return 0, false
}

func (vm *VM) samplesAccessLevelConstants() bool {
	entry := vm.testExecutionEntry
	return entry != nil && entry.heapClass != "" && vm.tracksSavedTestHeapOperands() &&
		heapFrameCost(vm.currentMethod.APIVersion) == 0
}

// sampleNativeValues prices what seen meets as native readings do, where they
// cover the sampling frame.
func (vm *VM) sampleNativeValues(seen *heapVisitSet) {
	seen.enforcing = vm.heapEnforcing
	if vm.samplesNativeValues() {
		seen.nativeValues, seen.describeSize = true, vm.describeMapKeySize
		if !seen.enforcing {
			seen.describeReads = vm.limits.heapDescribeReads
		}
		seen.savedEntry = !seen.enforcing && vm.inHeapSampleEntry() && vm.samplesSavedTestOperandSizes()
		if seen.savedEntry {
			seen.loads = vm.testExecutionEntry.heapLibraries
			if seen.loads["AccessType"] {
				// name() gives the text that the enum itself holds.
				for _, name := range accessTypeNames {
					seen.visitStringKey(heapStringKeyOf(name))
				}
			}
			seen.savedIDs = vm.testExecutionEntry.heapSavedIDs
			seen.emptyServices = vm.testExecutionEntry.heapClass != "" && heapFrameCost(vm.currentMethod.APIVersion) == 0
		}
		seen.sortAll = vm.heapReadAnew
		seen.trigger = vm.heapLoops.trigger
		// The two constants are in the library cost, including when
		// a live local still points to one of them.
		if !seen.enforcing && vm.samplesAccessLevelConstants() && vm.testExecutionEntry.heapLibraries["accesslevel"] {
			for _, ref := range accessLevelConstantRefs {
				seen.visitRef(ref, heapObjectBit)
			}
		}
		if !seen.enforcing && seen.trigger == nil && vm.tracksSavedTestHeapOperands() {
			seen.queryIDTexts = vm.testExecutionEntry.heapQueryIDTexts
		}
	}
}

// globalDescribeKeySizeMemo is the size of the keys of one global describe map.
// It holds both maps, so no other map can take their place in memory.
type globalDescribeKeySizeMemo struct {
	backing, keys map[string]Value
	size          int
}

// describeMapKeySize prices the keys of a platform describe map. The global
// describe names every object, thousands of them, and a program that holds it
// pays for them at each heap reading. A shared backing map is detached before
// any write, so the same backing with the same key texts keeps its size.
func (vm *VM) describeMapKeySize(value Value) int {
	memo := &vm.globalDescribeKeySize
	keep := isGlobalDescribeMap(value) && value.mapBackingShared && len(value.Coll.GetMap()) != 0
	if vm.heapReadAnew {
		keep = false
	}
	if keep && sameMapBacking(memo.backing, value.Coll.GetMap()) && sameMapBacking(memo.keys, value.Coll.GetMapKeys()) {
		return memo.size
	}
	size := 0
	for _, key := range vm.describeMapKeys(value) {
		size += heapDescribeMapSlotSize + len(key.Text)
	}
	if keep {
		*memo = globalDescribeKeySizeMemo{backing: value.Coll.GetMap(), keys: value.Coll.GetMapKeys(), size: size}
	}
	return size
}

// describeMapKeys lists the keys keySet() shows; the map also holds aliases.
func (vm *VM) describeMapKeys(value Value) []Value {
	if isGlobalDescribeMap(value) {
		return globalDescribeKeySetMembers(value, nil)
	}
	if keys, ok := vm.sObjectFieldMapCanonicalKeySet(value); ok {
		return keys.Coll.GetSet()
	}
	keys := make([]Value, 0, len(value.Coll.GetMap()))
	for key := range value.Coll.GetMap() {
		keys = append(keys, mapStoredKey(value, key))
	}
	return keys
}

// The static root walk already sees folded literals before their class
// starts. Restore the growth at first use if a reading preceded the load.
// NATIVE trigger_heap_contexts/org.tsv:462-493,590-621: first list read
// grows by 20 without a Boolean and 25 with one. heap_inside_trigger/
// org.tsv:2-17,130-165: two folded Booleans add ten, even without DML and
// for a class that starts before the trigger. trigger_heap_calls_writes has
// the same ten in anonymous code.
func (vm *VM) heapStaticInitializationBytes(class *Class) int {
	if !vm.limitCaps.nativeDefaults || vm.limits.heapSampleCount == 0 || class.PlatformType || class.Dependency {
		return 0
	}
	size := 0
	for _, field := range class.StaticFields {
		if field.Static && !field.Property && field.InitialValue.Kind == ValueBool &&
			(strings.EqualFold(field.Type, "Boolean") || strings.EqualFold(field.Type, "System.Boolean")) &&
			!methodHasModifier(field.Modifiers, "final") {
			size += heapBooleanSize
		}
	}
	return size
}

// NATIVE async_callback_heap/sources-12q.txt:35. Only an eager Integer
// overwritten directly by its class initializer is dormant. Build this
// index on the first reading, separately from the shared statement roots.
func (vm *VM) dormantIntegerBytes() map[string]int {
	if vm.heapFoldedIntegers != nil {
		return vm.heapFoldedIntegers
	}
	result := make(map[string]int)
	for name, c := range vm.Classes {
		if overlay, ok := vm.classValueOverlay[name]; ok {
			c = overlay
		}
		if c.lazy != nil || c.PlatformType || c.Dependency || len(c.StaticInitializers) == 0 {
			continue
		}
		owner := c.runtimeName()
		if owner == "" {
			owner = name
		}
		if _, ok := result[owner]; ok {
			continue
		}
		for _, f := range c.StaticFields {
			if !f.Static || f.Property || f.InitializerLine != 0 || f.InitialValue.Kind != ValueInt || !strings.EqualFold(f.Type, "Integer") || methodHasModifier(f.Modifiers, "final") {
				continue
			}
			if directlyOverwritesInteger(c, f.Name) {
				result[owner] += heapIntegerSize
			}
		}
	}
	vm.heapFoldedIntegers = result
	return result
}

func directlyOverwritesInteger(c Class, name string) bool {
	for _, block := range c.StaticInitializers {
		for _, stmt := range block.Program.Instructions {
			if stmt.Op == ir.OpDeclare && strings.EqualFold(stmt.Name, name) {
				break
			}
			if stmt.Op != ir.OpAssign || stmt.Expr.Kind != ir.ExprLiteral || !strings.EqualFold(stmt.Name, name) {
				continue
			}
			v, err := parseLiteral(stmt.Expr.Value)
			if err == nil && v.Kind == ValueInt && !isLongIntValue(v) {
				return true
			}
		}
	}
	return false
}
