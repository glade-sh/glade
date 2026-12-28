package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// Only saved synchronous queries have the parent projection and child list
// measurements. Locator pages, callbacks and subqueries keep their own rules.
type heapQueryRoute uint8

const (
	heapInlineQuery heapQueryRoute = iota + 1
	heapPlainParent
	heapSystemParent
)

func (r heapQueryRoute) dynamic() bool {
	return r == heapPlainParent || r == heapSystemParent
}

func (vm *VM) sampledQueryRoute(options soqlExecutionOptions, mode string) heapQueryRoute {
	if !vm.heapMaySample || !vm.limitCaps.nativeDefaults || !vm.samplesSavedTestOperandSizes() || vm.heapLoops.trigger != nil || vm.inSavedCallback() ||
		vm.testContext != nil && vm.testContext.RunAsDepth != 0 {
		return 0
	}
	// A secure default at later APIs is part of the capture. Explicit
	// sharing declarations have no corresponding query measurements.
	if class, ok := vm.lookupClass(vm.currentMethod.ClassName); ok &&
		(methodHasModifier(class.Modifiers, "with sharing") || methodHasModifier(class.Modifiers, "without sharing") ||
			methodHasModifier(class.Modifiers, "inherited sharing")) {
		return 0
	}
	if options.queryRoute == soqlInlineQuery {
		return heapInlineQuery
	}
	if options.queryRoute != soqlDynamicQuery {
		return 0
	}
	switch vm.currentMethod.APIVersion {
	case "50.0", "62.0", "66.0", "67.0", "68.0":
		if !options.directAccessLevel {
			return heapPlainParent
		}
		if mode == "SYSTEM_MODE" {
			return heapSystemParent
		}
	}
	return 0
}

// A row page and its current binding are aliases. A list binding already
// holds the page. The extra frame storage ends at loop exit.
// NATIVE heap_query_loops rowsIdName3, pageId2XXXX and heap_dynamic_loops.
func (vm *VM) sampleQueryLoop(inst ir.Instruction, rows []Value, chunked bool, page *[]Value) func() {
	if !vm.keepsDepartedLocals(vm.currentSource) {
		return nil
	}
	if inst.Expr.Kind == ir.ExprSOQL {
		if len(rows) == 0 || !vm.samplesSavedObjects() {
			return func() { vm.keepHeapQueryLoop(inst.Pos) }
		}
		for _, row := range rows {
			p := row.soqlProjection
			if p == nil || !p.heapLoopPage {
				return func() { vm.keepHeapQueryLoop(inst.Pos) }
			}
		}
		vm.limits.heapSampleLoopUsed = true
		if chunked {
			vm.sampleLoad("SOQL.page")
			vm.keepDeparted(inst.Pos, "query", Null, heapPrices["SOQL.page"].held)
		} else {
			*page = rows
		}
		return func() { vm.keepHeapQueryLoop(inst.Pos) }
	}
	if !databaseQueryCall(inst.Expr) || chunked || len(rows) == 0 || !vm.samplesSavedObjects() {
		return nil
	}
	var route heapQueryRoute
	var refs []uint64
	var query int
	for _, row := range rows {
		p := row.soqlProjection
		if p == nil || !p.heapRoute.dynamic() || route != 0 && route != p.heapRoute {
			return nil
		}
		route = p.heapRoute
		query = p.heapQuery
		if p.heapParentRef != 0 {
			refs = append(refs, row.Ref)
		} else if !p.heapLoopPage {
			return nil
		}
	}
	if len(refs) > 0 {
		if len(refs) != len(rows) {
			return nil
		}
		return func() { vm.keepParentProjection(inst.Pos, query, route, refs) }
	}
	return func() {
		vm.keepDeparted(inst.Pos, "query", Null, heapPrices["SOQL.loop"].held)
		vm.limits.heapSampleLoopUsed = true
		vm.sampleLoopMode(route)
	}
}

func (vm *VM) sampleLoopMode(route heapQueryRoute) {
	e := vm.testExecutionEntry
	if route == heapSystemParent && !e.heapLibraries["SYSTEM_MODE"] {
		vm.sampleLoad("SYSTEM_MODE")
		if e.heapLibraries["accesslevel"] {
			e.heapSampleExtra -= heapPrices["accesslevel"].once
		}
	}
}

// The caller keeps a handle to a retained projection after the loop frame
// goes away. Defer recognition until the visitor sees all the rows.
type heapParentLoop struct {
	refs []uint64
	mode heapQueryRoute
}

func (vm *VM) keepParentProjection(pos, query int, route heapQueryRoute, refs []uint64) {
	e := vm.testExecutionEntry
	if e.heapParentLoops == nil {
		e.heapParentLoops = make(map[int]heapParentLoop)
	}
	e.heapParentLoops[query] = heapParentLoop{refs, route}
	vm.keepDeparted(pos, "query", Null, 0)
	if vm.heapLoops.queries == nil {
		vm.heapLoops.queries = make(map[int]bool)
	}
	vm.heapLoops.queries[query] = true
}

func (vm *VM) retainedProjectionSize(s *heapVisitSet) int {
	e := vm.testExecutionEntry
	if s.enforcing || e == nil || len(e.heapParentLoops) == 0 || !vm.tracksSavedTestHeapOperands() || vm.heapLoops.trigger != nil {
		return 0
	}
	loaded, mode := vm.limits.heapQueryLoopUsed || vm.limits.heapSampleLoopUsed, e.heapLibraries["SYSTEM_MODE"]
	total := 0
	for query, loop := range e.heapParentLoops {
		held := true
		for _, ref := range loop.refs {
			if !s.hasRef(ref, heapObjectBit) {
				held = false
				break
			}
		}
		if !held {
			continue
		}
		if !loaded {
			total += heapPrices["SOQL.loop"].once
			loaded = true
		}
		if loop.mode == heapSystemParent && !mode {
			total += heapPrices["SYSTEM_MODE"].once - heapPrices["accesslevel"].once
			mode = true
		}
		total += heapHandleSize
		if vm.heapLoops.queries[query] {
			total += heapSlotSize
		}
	}
	return total
}

// Only the inline Id and Id,Name projections and dynamic Id projections
// have page readings. A parent projection is a separate route.
func measuredLoopPage(q soql.Query, route heapQueryRoute) bool {
	if len(q.ChildQueries) != 0 || len(q.Fields) == 0 {
		return false
	}
	id := false
	for _, field := range q.Fields {
		if strings.EqualFold(field, "Id") {
			id = true
			continue
		}
		if route != heapInlineQuery || !strings.EqualFold(field, "Name") {
			return false
		}
	}
	return id
}

// parent_query_heap: a direct Name, optionally with the same owner
// projection or a translated picklist and a direct custom detail.
func measuredParentProjection(q soql.Query, paths [][]string) bool {
	if len(q.ChildQueries) != 0 || len(q.Typeofs) != 0 || len(paths) == 0 {
		return false
	}
	var label, relationship string
	var translated bool
	var id, named, ownerID, ownerName, detail bool
	for _, field := range q.Fields {
		if strings.EqualFold(field, "Id") {
			id = true
			continue
		}
		if strings.Contains(field, "(") {
			projected, ok := parseSelectedFunctionAlias(field)
			if !ok || projected.Func != "TOLABEL" || label != "" || !strings.HasSuffix(strings.ToLower(projected.Field), "__c") {
				return false
			}
			parent, fieldName, dotted := strings.Cut(projected.Field, ".")
			if !dotted || strings.Contains(fieldName, ".") {
				return false
			}
			relationship, label = parent, projected.Alias
		} else if !strings.Contains(field, ".") {
			return false
		}
	}
	for _, path := range paths {
		if len(path) != 2 {
			return false
		}
		if strings.EqualFold(path[0], "Owner") {
			if !strings.EqualFold(path[1], "Name") || ownerName {
				return false
			}
			ownerName = true
			continue
		}
		if relationship != "" && !strings.EqualFold(relationship, path[0]) {
			return false
		}
		relationship = path[0]
		switch {
		case strings.EqualFold(path[1], "Name") && !named:
			named = true
		case strings.EqualFold(path[1], "OwnerId") && !ownerID:
			ownerID = true
		case label != "" && !translated && strings.EqualFold(path[1], label):
			// The row plan substitutes the alias for the selected picklist.
			translated = true
		case strings.HasSuffix(strings.ToLower(path[1]), "__c") && !detail:
			detail = true
		default:
			return false
		}
	}
	return named && ownerID == ownerName && translated == (label != "") &&
		!(ownerName && translated) && (!detail || ownerName || translated) && (!id || ownerName)
}

// NATIVE heap_dynamic_owner/org.tsv:22-61. A root and its child keep
// both Owner fields. Only a fully populated parent projection can use
// the shared lookup and name table. Decide before publishing any row.
func finishHeapParentProjection(rows []Value) {
	for _, row := range rows {
		p := row.soqlProjection
		if p != nil && (p.heapLoopPage || p.heapParentRef != 0) {
			continue
		}
		for _, other := range rows {
			view := other.soqlProjection
			if view == nil || !view.heapRoute.dynamic() {
				continue
			}
			if view.heapParentRef != 0 {
				for _, parent := range other.Fields {
					if parent.Ref == view.heapParentRef && parent.soqlProjection != nil {
						parent.soqlProjection.heapRoute = 0
					}
				}
			}
			view.heapRoute, view.heapParentRef, view.heapLookupOnly = 0, 0, ""
		}
		return
	}
}

// A complete list of populated field names can share storage with the
// projected row it describes. Keep the source on the returned keys so a
// literal with the same spelling or a different query cannot claim it.
func markHeapQueryNames(record, fields Value) {
	p := record.soqlProjection
	if p == nil || !p.heapRoute.dynamic() || record.Ref == 0 || record.Fields[sobjectModifiedSinceQueryField].Bool {
		return
	}
	origin := soqlProjectionMetadata{
		heapQuery: p.heapQuery, heapParentRef: p.heapParentRef,
		heapNameOwner: record.Ref, heapNameCount: len(fields.Coll.GetMapKeys()),
	}
	if p.heapParentRef == 0 {
		origin.heapSharedNames = len("Id") + len("Name")
	} else {
		for key, item := range record.Fields {
			if item.Ref == p.heapParentRef && item.Kind == ValueObject {
				origin.heapSharedNames = len("Id") + len(key)
				break
			}
		}
	}
	for key, name := range fields.Coll.GetMapKeys() {
		name.soqlProjection = &origin
		fields.Coll.GetMapKeys()[key] = name
	}
}

type heapRetainedNames struct {
	parent uint64
	query  int
	text   int
	shared int
}

// Use the ordinary text visitor even for a complete list. Only its actual
// charges can be replaced, and only once both records are found.
func (s *heapVisitSet) queryNameList(items []Value) int {
	p := items[0].soqlProjection
	complete := len(items) == p.heapNameCount
	distinct := make(map[string]struct{}, len(items))
	total := 0
	for _, item := range items {
		total += approxValueSizeSeen(item, s)
		if complete {
			complete = item.Kind == ValueString && item.soqlProjection == p
			distinct[item.Text] = struct{}{}
		}
	}
	if complete && len(distinct) == len(items) {
		if s.queryNames == nil {
			s.queryNames = make(map[uint64]heapRetainedNames)
		}
		held := s.queryNames[p.heapNameOwner]
		held.query, held.parent = p.heapQuery, p.heapParentRef
		held.text += total
		// Id and the direct relationship name (or the parent Name)
		// have already been charged as field names on this record.
		held.shared = p.heapSharedNames
		s.queryNames[p.heapNameOwner] = held
	}
	return total
}

// NATIVE parent_query_heap/org.tsv:8-19,224-235,278-289.
// Count the shared name table once. A detached list keeps its own text.
func (s *heapVisitSet) queryNameAdjustment() int {
	if len(s.queryNames) == 0 {
		return 0
	}
	queries := make(map[int]bool)
	parents := make(map[uint64]bool)
	total := 0
	for ref, row := range s.queryNames {
		parent, ok := s.queryNames[row.parent]
		if !ok || row.query != parent.query || !s.hasRef(ref, heapObjectBit) || !s.hasRef(row.parent, heapObjectBit) {
			continue
		}
		if !queries[row.query] {
			total += heapPrices["SOQL.names"].once
			queries[row.query] = true
		}
		total -= row.text + row.shared
		if !parents[row.parent] {
			total -= parent.text + parent.shared
			parents[row.parent] = true
		}
	}
	return total
}

// NATIVE parent_query_heap/org.tsv:326-343,434-451,596-613.
// With a named parent and its OwnerId, a direct Owner.Name for the
// same identity adds only the lookup. A wider Owner path is unmeasured.
func (p *soqlProjectionMetadata) rememberParentPaths(row Value, paths [][]string) {
	var owner, parent Value
	var ownerKey, parentKey string
	var widerOwner, parentName, parentOwner bool
	for _, path := range paths {
		key, value, ok := objectFieldValue(row, path[0])
		if !ok || !isParentProjectionSObject(value) {
			continue
		}
		if strings.EqualFold(key, "Owner") {
			ownerKey, owner = key, value
			widerOwner = widerOwner || len(path) != 2 || !strings.EqualFold(path[1], "Name")
			continue
		}
		if parent.Ref != 0 && value.Ref != parent.Ref {
			return
		}
		parentKey, parent = key, value
		if len(path) == 2 {
			switch {
			case strings.EqualFold(path[1], "Name"):
				parentName = true
			case strings.EqualFold(path[1], "OwnerId"):
				parentOwner = true
			}
		}
	}
	if !parentName || parent.Ref == 0 {
		return
	}
	p.heapParentRef = parent.Ref
	// getSObject can return this view before the root row is visited.
	// Retain the query identity without changing the shared parent fields.
	view := soqlProjectionMetadata{}
	if parent.soqlProjection != nil {
		view = *parent.soqlProjection
	}
	view.heapRoute, view.heapQuery = p.heapRoute, p.heapQuery
	parent.soqlProjection = &view
	row.Fields[parentKey] = parent
	if !parentOwner || widerOwner || ownerKey == "" {
		return
	}
	_, lookup, _ := objectFieldValue(parent, "OwnerId")
	if id, ok := idValueText(lookup); ok && id != "" && storage.IDsEqual(storage.ID(id), sObjectIDFromFields(owner.Fields)) {
		p.heapLookupOnly = ownerKey
	}
}

// NATIVE heap_sample_values/org.tsv:178-181,510-519. The display form
// of an Id belongs to the queried field. Converting a short stored Id on
// every read would allocate a new checksum string each time. Reuse the
// display backing by Id handle, never by the spelling of its contents.
func (vm *VM) queryIDString(value Value, raw string) Value {
	p := value.soqlProjection
	if p == nil || p.heapRoute != heapInlineQuery || value.Ref == 0 || vm.heapLoops.trigger != nil || !vm.tracksSavedTestHeapOperands() {
		return String(displayIDText(raw))
	}
	entry := vm.testExecutionEntry
	if text, ok := entry.heapQueryIDTexts[value.Ref]; ok {
		return String(text)
	}
	text := displayIDText(raw)
	if text != raw {
		if entry.heapQueryIDTexts == nil {
			entry.heapQueryIDTexts = make(map[uint64]string)
		}
		entry.heapQueryIDTexts[value.Ref] = text
	}
	return String(text)
}

// NATIVE heap_permission_license/org.tsv:62-81 and heap_sample_values
// T6Sa.c8. The row retains Id and the two followed lookup ids. The
// License view itself adds nothing. Unfiltered results have no such
// isolated measurement.
func profileLicenseProjection(q soql.Query) bool {
	w := q.Where
	if !strings.EqualFold(q.Object, "PermissionSet") || len(q.Fields) != 2 || len(q.ChildQueries) != 0 || len(q.Typeofs) != 0 ||
		q.HasLimit || q.HasOffset || q.AllRows || q.ForUpdate || q.OrderBy != "" || len(q.Order) != 0 ||
		w == nil || w.Not || len(w.And) != 0 || len(w.Or) != 0 || !strings.EqualFold(w.Field, "Profile.Name") ||
		w.Op != "=" || w.Value.Kind != storage.ValueString || w.Value.String == "" {
		return false
	}
	a, b := q.Fields[0], q.Fields[1]
	return strings.EqualFold(a, "Id") && strings.EqualFold(b, "License.Name") ||
		strings.EqualFold(b, "Id") && strings.EqualFold(a, "License.Name")
}

// NATIVE heap_sample_values/org.tsv:162-167. An empty child projection
// costs the same as omitting it. A populated one holds a parent identity
// (24 bytes) in addition to its field, list and rows. Only Id projections
// on both sides were measured.
func (p *soqlProjectionMetadata) rememberInlineProjection(row Value, query soql.Query) {
	if profileLicenseProjection(query) {
		if key, license, ok := objectFieldValue(row, "License"); ok && isParentProjectionSObject(license) && strings.EqualFold(license.Type, "UserLicense") {
			if _, name, found := objectFieldValue(license, "Name"); found && name.Kind == ValueString {
				p.heapLookupOnly = key
			}
		}
	}
	if len(query.ChildQueries) == 1 && len(query.Fields) == 1 && strings.EqualFold(query.Fields[0], "Id") {
		child := query.ChildQueries[0]
		if len(child.Query.Fields) == 1 && strings.EqualFold(child.Query.Fields[0], "Id") && len(child.Query.ChildQueries) == 0 {
			p.heapChildList, _, _ = objectFieldValue(row, child.Relationship)
		}
	}
}
