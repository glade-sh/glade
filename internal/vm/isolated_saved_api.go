package vm

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// isolatedSavedQueueAPI scopes saved-test insert observations to a synchronous
// SeeAllData=false test in an unnamespaced Developer org, run by an
// administrator, where the executing source has the test entry's API.
// The captures include runAs of the same user and of another administrator
// in en_US or de_DE, non-test helper classes with and without runAs, extra
// org features, with sharing and a callback through another API
// (apex_test_queue_route_matrix/org.tsv:2-10).
// Mixed-version executing sources retain the ordinary runtime policy.
func (vm *VM) isolatedSavedQueueAPI() string {
	if vm == nil || !vm.savedFieldOrderContext() || vm.testContext.SeeAllData {
		return ""
	}
	if len(vm.callStack) == 0 || vm.callStack[0].APIVersion != vm.currentMethod.APIVersion {
		return ""
	}
	if !slices.Contains(vm.Org.Features, project.StandardFieldEditionDeveloper) ||
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) != "System Administrator" {
		return ""
	}
	return vm.currentMethod.APIVersion
}

// isolatedSavedInsertAPI scopes saved-only DML observations to the executing
// source and its test entry. The captures ran as the administrator of a default
// Developer org, one with LiveAgent and LiveMessage enabled, with and without
// System.runAs for the same user. SeeAllData and mixed-version calls retain
// the ordinary runtime policy.
func (vm *VM) isolatedSavedInsertAPI() string {
	if len(vm.callStack) == 0 || vm.callStack[0].APIVersion != vm.currentMethod.APIVersion || !vm.currentClassIsTest() ||
		!vm.savedFieldOrderContext() || vm.testContext.SeeAllData || !capturedSavedInsertOrg(vm.Org.Features) ||
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) != "System Administrator" {
		return ""
	}
	return vm.currentMethod.APIVersion
}

// capturedSavedInsertOrg accepts the Developer orgs the saved insert captures
// used: the default org and one with LiveAgent and LiveMessage enabled.
func capturedSavedInsertOrg(features []string) bool {
	if !slices.Contains(features, project.StandardFieldEditionDeveloper) {
		return false
	}
	for _, feature := range features {
		switch feature {
		case project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape,
			"LiveAgent", "LiveAgentEnabled", "LiveMessage", "LiveMessageEnabled":
		default:
			return false
		}
	}
	return true
}

// A relay at a different source API also makes this a mixed-version call.
func (vm *VM) isolatedSavedAPI() string {
	if vm.testExecutionEntry == nil || vm.triggerDepth != 0 || len(vm.callStack) == 0 || !vm.currentClassIsTest() {
		return ""
	}
	for i := range vm.callStack {
		if vm.callStack[i].APIVersion != vm.currentMethod.APIVersion {
			return ""
		}
	}
	return vm.plainDeveloperApexInventoryAPI()
}

// isolatedSavedTerritoryAPI requires matching test entry and executing source
// APIs. A callback can return to the entry API through an older helper.
// NATIVE saved_territory_member_insert/org.tsv:9 istest 68.
func (vm *VM) isolatedSavedTerritoryAPI() string {
	if len(vm.callStack) == 0 || vm.callStack[0].APIVersion != vm.currentMethod.APIVersion {
		return ""
	}
	if vm.currentClassIsTest() {
		if api := vm.plainDeveloperApexInventoryAPI(); api != "" {
			return api
		}
	}
	return vm.isolatedSavedTerritoryRouteAPI()
}

// isolatedSavedTerritoryRouteAPI adds the captured runAs and non-test routes
// at every API from 50 to 68: a test class or a non-test class, with or
// without sharing, at any depth, inside runAs of the running user, of another
// administrator or of nested blocks, or outside runAs. Every frame has the
// test entry's API. APIs below 50, runAs of a Package.Version and other
// principals keep the missing resource, except the Standard User cell below.
// NATIVE territory-type-precedence-routes saved_territory_member_type_routes/org.tsv:2-4 istest 62,67,68.
// NATIVE territory-member-route-edges saved_territory_member_route_edges/org.tsv:2-4 istest 62,67,68.
// NATIVE territory-member-route-adjacent saved_territory_member_route_matrix/org.tsv:2-4 istest 61,63,66.
// NATIVE territory-member-route-matrix saved_territory_member_route_matrix/org.tsv:5-7 istest 62,67,68.
// NATIVE territory-member-route-far saved_territory_member_route_grid/org.tsv:5-7 istest 60,64,65.
// NATIVE territory-member-far-routes saved_territory_member_route_grid/org.tsv:12-14 istest 60,64,65.
// NATIVE territory-member-low-grid saved_territory_member_route_grid/org.tsv:21-22 istest 58,59.
// NATIVE territory-member-below-grid saved_territory_member_route_grid/org.tsv:25-27 istest 50,55,57.
func (vm *VM) isolatedSavedTerritoryRouteAPI() string {
	if vm.testContext == nil || vm.testContext.SeeAllData || vm.testContext.PackageRunAsDepth != 0 || vm.currentClass == "" {
		return ""
	}
	if !(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		return ""
	}
	if _, ok := vm.plainDeveloperSavedDescribeAPI(); !ok && !vm.savedTerritoryStandardUser() {
		return ""
	}
	for i := range vm.callStack {
		if vm.callStack[i].APIVersion != vm.currentMethod.APIVersion {
			return ""
		}
	}
	return vm.currentMethod.APIVersion
}

// savedTerritoryStandardUser is the captured non-administrator cell: at every
// API from 50 to 66, inside runAs of a Standard User in an en_US default
// Developer org, in the test class or a non-test class, with or without
// sharing. At 67 and 68 the same insert throws System.TypeException "DML
// operation INSERT not allowed on ServiceTerritoryMember". Glade grants the
// Standard User create there and no row shows that user's describe, so those
// APIs keep the missing resource. APIs below 50 have no row and keep it too.
// NATIVE territory-member-route-matrix saved_territory_member_route_matrix/org.tsv:5 istest 62.
// NATIVE territory-member-standard-user saved_territory_member_standard_user/org.tsv:2 istest 62.
// NATIVE territory-member-standard-grid saved_territory_member_route_grid/org.tsv:8 istest 62.
// NATIVE territory-member-standard-adjacent saved_territory_member_route_grid/org.tsv:9-11 istest 61,63,66.
// NATIVE territory-member-standard-routes saved_territory_member_route_grid/org.tsv:15-17 istest 61,63,66.
// NATIVE territory-member-standard-far saved_territory_member_route_grid/org.tsv:18-20 istest 60,64,65.
// NATIVE territory-member-standard-low saved_territory_member_route_grid/org.tsv:23-24 istest 58,59.
// NATIVE territory-member-below-grid saved_territory_member_route_grid/org.tsv:25-27 istest 50,55,57.
func (vm *VM) savedTerritoryStandardUser() bool {
	if !(apexversion.Range{Since: 50, Until: 67}).Allows(vm.currentMethod.APIVersion) {
		return false
	}
	return vm.testContext.RunAsDepth > 0 && vm.savedFieldOrderContext() &&
		!vm.currentTrigger && developerFieldDescribeFeatures(vm.Org.Features) &&
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "Standard User" &&
		strings.EqualFold(vm.currentUserInfoField("LocaleSidKey", "en_US"), "en_US") &&
		strings.EqualFold(vm.currentUserInfoField("LanguageLocaleKey", "en_US"), "en_US")
}

// savedSetupRead describes a plain row or COUNT() query for the stock
// inventory. Aggregates, grouping, subqueries, TYPEOF and the USING SCOPE,
// FOR UPDATE, FOR VIEW, FOR REFERENCE and ALL ROWS clauses read more than the
// captured rows show, so they report false.
func savedSetupRead(query soql.Query, api int) (storage.SavedSetupQuery, bool) {
	if query.UsingScope != "" || query.ForUpdate || query.ForView || query.ForReference || query.AllRows {
		return storage.SavedSetupQuery{}, false
	}
	if len(query.ChildQueries) > 0 || len(query.Typeofs) > 0 || len(query.GroupBy) > 0 || query.Having != nil ||
		query.LimitBind != "" || query.HasOffset || query.OffsetBind != "" || !query.Count && len(query.Aggregates) > 0 {
		return storage.SavedSetupQuery{}, false
	}
	read := storage.SavedSetupQuery{API: api}
	if !query.Count {
		read.Fields = append(read.Fields, query.Fields...)
	}
	read.Fields = append(read.Fields, soqlConditionFields(query.Where)...)
	for _, order := range query.Order {
		read.Fields = append(read.Fields, order.Field)
	}
	if query.OrderBy != "" {
		read.Fields = append(read.Fields, query.OrderBy)
	}
	return read, true
}

// isolatedLetterheadInsertAPI scopes the saved letterhead insert check to the
// executing source and its test entry. Decide eligibility before DML
// splits heterogeneous lists. Every captured statement ran with all frames
// at one API (the capture deploys every class at the row API). A statement
// that runs through a frame at another API, or holds a row cleared or
// copied through one, keeps the ordinary insert.
func (vm *VM) isolatedLetterheadInsertAPI(input Value) string {
	if len(vm.callStack) == 0 || vm.callStack[0].APIVersion != vm.currentMethod.APIVersion || !vm.currentClassIsTest() ||
		!vm.letterheadFramesShareAPI() {
		return ""
	}
	if input.Kind == ValueObject && letterheadRowAcrossAPIs(input) || slices.ContainsFunc(input.Coll.GetList(), letterheadRowAcrossAPIs) {
		return ""
	}
	return vm.plainDeveloperApexInventoryAPI()
}

// letterheadRunAsInsertAPI extends the saved letterhead check into one
// System.runAs block of the running user. Other runAs users and nested
// blocks keep the ordinary runtime policy.
func (vm *VM) letterheadRunAsInsertAPI() string {
	if len(vm.callStack) == 0 || !vm.letterheadFramesShareAPI() || !vm.currentClassIsTest() ||
		vm.testContext == nil || vm.testContext.SeeAllData || vm.currentClass == "" ||
		vm.testContext.RunAsDepth != 1 || vm.userRunAsDepth() != 1 || vm.permRunnerUserID == "" ||
		!storage.IDsEqual(storage.ID(vm.currentUserID()), storage.ID(vm.permRunnerUserID)) {
		return ""
	}
	if _, captured := vm.plainDeveloperSavedDescribeAPI(); !captured {
		return ""
	}
	return vm.currentMethod.APIVersion
}

// Values of sobjectClearedCopyField: the form of copy made from a loaded
// record that clear() emptied.
const (
	clearedShallowClone  = "shallow"
	clearedDeepClone     = "deep"
	clearedListDeepClone = "list"
	// clearedDeepCloneAcrossAPIs and clearedShallowCloneAcrossAPIs are
	// SObject.clone copies made, or of a record cleared, while a frame at
	// another API was on the call stack.
	clearedDeepCloneAcrossAPIs    = "deep-across-apis"
	clearedShallowCloneAcrossAPIs = "shallow-across-apis"
)

// Values of sobjectClearedLoadedField other than true: a record that clear()
// emptied while a frame at another API was on the call stack, and one
// cleared after Name and LetterheadHeader were set (the interview probes).
const (
	clearedAcrossAPIs = "across-apis"
	clearedWithHeader = "with-header"
)

func (vm *VM) letterheadClearMark(row Value) Value {
	explicit := row.Fields[sobjectExplicitFieldsField].Coll.GetMap()
	if !vm.letterheadFramesShareAPI() {
		return String(clearedAcrossAPIs)
	}
	if strings.EqualFold(row.Type, "EnhancedLetterhead") && len(explicit) == 2 && explicit["string:name"].Bool && explicit["string:letterheadheader"].Bool {
		_, header, ok := objectFieldValue(row, "LetterheadHeader")
		if ok && header.Kind != ValueNull {
			return String(clearedWithHeader)
		}
	}
	return Bool(true)
}

// savedLoadedOrigin reports the newSObject(null, true) provenance of an
// insert row. A clone that clear() has not emptied since has none, except a
// copy of a cleared record.
func savedLoadedOrigin(target *Value) storage.SavedLoadedOrigin {
	if !target.schemaLoadedConstructor {
		return storage.SavedLoadedNone
	}
	switch target.Fields[sobjectClearedCopyField].Text {
	case clearedShallowClone:
		return storage.SavedLoadedClearedCopy
	case clearedDeepClone:
		return storage.SavedLoadedClearedDeepClone
	case clearedListDeepClone:
		// Inside the saved check List.deepClone itself fails; a copy made
		// outside it keeps the ordinary insert.
		return storage.SavedLoadedNone
	}
	if _, cloned := target.Fields[sobjectCloneMarkerField]; cloned {
		return storage.SavedLoadedNone
	}
	if _, cleared := target.Fields[sobjectClearedLoadedField]; cleared {
		return storage.SavedLoadedCleared
	}
	return storage.SavedLoadedRecord
}

// savedLetterheadListDeepCloneMessage is the native failure of List.deepClone
// over a cleared loaded letterhead in a saved test.
const savedLetterheadListDeepCloneMessage = `Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null`

// savedLetterheadDeepCloneFault fails List.deepClone in a saved test when an
// element is a loaded EnhancedLetterhead that clear() emptied and that has a
// Name but no header or footer. Salesforce raises an uncatchable
// System.UnexpectedException from the clone itself. savedLetterheadDeepCloneAPI
// scopes the call chain.
func (vm *VM) savedLetterheadDeepCloneFault(list Value, args []Value) error {
	for i, element := range list.Coll.GetList() {
		if element.Kind != ValueObject || !element.schemaLoadedConstructor ||
			!strings.EqualFold(vm.canonicalSObjectValueType(element), "EnhancedLetterhead") {
			continue
		}
		if _, cleared := element.Fields[sobjectClearedLoadedField]; !cleared || !letterheadNameOnly(element) || letterheadRowAcrossAPIs(element) {
			continue
		}
		if vm.savedLetterheadDeepCloneAPI() == "" || vm.flowActionOrigin != "" && !vm.letterheadInterviewCopy(list, args, i) {
			return nil
		}
		return &RuntimeError{
			Type: "System.UnexpectedException", Message: savedLetterheadListDeepCloneMessage,
			PlatformFault: true, reportPlatformFaultType: true,
			interviewStartApexFault: vm.flowActionOrigin != "",
		}
	}
	return nil
}

// savedLetterheadDeepCloneAPI scopes the List.deepClone fault to synchronous
// code in a saved test run, outside triggers and runAs, where every frame has
// the test entry's API. The caller may be a test class or a non-test helper
// (letterhead_statement_copies/org.tsv:11-13, rvhelper). Anonymous Apex, a
// relay through another API and runAs keep the ordinary copy.
//
// Inside an invocable Apex action only the captured route faults: an action
// at API 68.0 in the top frame of a Flow.Interview.start interview of an API
// 68.0 Flow (letterhead_copy_matrix/org.tsv:36). A record-triggered,
// event-triggered or subflow action, and other APIs, keep the ordinary copy.
func (vm *VM) savedLetterheadDeepCloneAPI() string {
	if len(vm.callStack) == 0 || vm.triggerDepth != 0 || !vm.letterheadFramesShareAPI() {
		return ""
	}
	if vm.flowActionOrigin != "" && (!letterheadFlowActionAPI.Allows(vm.flowActionOrigin) || !letterheadFlowActionAPI.Allows(vm.currentMethod.APIVersion)) {
		return ""
	}
	return vm.plainDeveloperApexInventoryAPI()
}

// letterheadFlowActionAPI is the one API at which a Flow.Interview.start
// action was captured.
var letterheadFlowActionAPI = apexversion.Range{Since: 68, Until: 69}

// flowActionOtherRoute is flowActionOrigin for an invocable action on any
// route but the top frame of a Flow.Interview.start interview.
const flowActionOtherRoute = "other"

// letterheadFramesShareAPI reports that every frame of the call stack has the
// executing method's API. Mixed statements have a separate admission check.
func (vm *VM) letterheadFramesShareAPI() bool {
	for i := range vm.callStack {
		if vm.callStack[i].APIVersion != vm.currentMethod.APIVersion {
			return false
		}
	}
	return true
}

// letterheadRowAcrossAPIs reports a row that clear() emptied, or that was
// copied from a cleared row, while a frame at another API was on the call
// stack. The capture tool deploys every class of a case at the row API, so
// no native row covers these rows; their inserts and copies keep ordinary
// behavior.
func letterheadRowAcrossAPIs(row Value) bool {
	if row.Fields[sobjectClearedLoadedField].Text == clearedAcrossAPIs {
		return true
	}
	switch row.Fields[sobjectClearedCopyField].Text {
	case clearedDeepCloneAcrossAPIs, clearedShallowCloneAcrossAPIs:
		return true
	}
	return false
}

// NATIVE letterhead-copy-interviews internal/apextest/testdata/conformance/letterhead_copy_interviews/org.tsv:2-9 istest 68.0
// index is the first cleared, name-only letterhead. The multi-entry
// interviews repeated one instance or prefixed it with a single Account.
func (vm *VM) letterheadInterviewCopy(list Value, args []Value, index int) bool {
	row := list.Coll.GetList()[index]
	ordinary := len(args) == 3 && !args[0].Bool && !args[1].Bool && !args[2].Bool
	header := row.Fields[sobjectClearedLoadedField].Text == clearedWithHeader
	explicit := row.Fields[sobjectExplicitFieldsField].Coll.GetMap()
	if !header && row.Fields[sobjectLoadedClearedField].Text != loadedClearUnwritten {
		return false
	}
	if !explicit["string:name"].Bool || len(explicit) != 1 && !(len(explicit) == 2 && explicit["string:letterheadheader"].Bool) {
		return false
	}
	if len(list.Coll.GetList()) == 1 {
		if !header || len(explicit) == 2 {
			return list.listOrigin == allocatedSObjectList && ordinary && len(vm.callStack) == 2
		}
		if list.listOrigin != allocatedSObjectList {
			return strings.EqualFold(listSObjectTypeName(list), "EnhancedLetterhead") && ordinary && len(vm.callStack) == 2
		}
		if len(vm.callStack) == 3 || len(vm.callStack) == 4 {
			return ordinary
		}
		return len(vm.callStack) == 2 && (ordinary || len(args) == 0 || len(args) == 3 && args[0].Bool && args[1].Bool && args[2].Bool)
	}
	if list.listOrigin != allocatedSObjectList || !ordinary || !header || len(explicit) != 1 || len(vm.callStack) != 2 {
		return false
	}
	if len(list.Coll.GetList()) == 2 && index == 1 {
		account := list.Coll.GetList()[0]
		return strings.EqualFold(account.Type, "Account") && !account.schemaLoadedConstructor && letterheadNameOnly(account)
	}
	if index != 0 || len(list.Coll.GetList()) != 2 && len(list.Coll.GetList()) != 4 {
		return false
	}
	for _, other := range list.Coll.GetList()[1:] {
		if row.Ref == 0 || row.Ref != other.Ref {
			return false
		}
	}
	return true
}

// letterheadNameOnly reports a Name with no header or footer content.
func letterheadNameOnly(record Value) bool {
	present := func(field string) bool {
		_, value, ok := objectFieldValue(record, field)
		return ok && value.Kind != ValueNull
	}
	return present("Name") && !present("LetterheadHeader") && !present("LetterheadFooter")
}

// Check the original statement before DML splits a heterogeneous list into
// batches. The saved parent inserts used untouched, default-loaded records.
// Scan summaries cleared after an explicit write faulted instead. One
// List.deepClone() copy of a scan summary given put('OrgMetricId', null) and
// then cleared raised an UnexpectedException. Every other copied list, any
// other cleared row, and lists that mix copies and originals keep ordinary
// DML.
func (vm *VM) isolatedLoadedInsertAPI(list Value) (api string, cleared, deepCloned bool) {
	if vm.testContext == nil || list.listOrigin != allocatedSObjectList || len(list.Coll.GetList()) == 0 || len(vm.callStack) == 0 || vm.triggerDepth != 0 {
		return "", false, false
	}
	object := list.Coll.GetList()[0].Type
	clearedRows, copiedRows := 0, 0
	for i := range list.Coll.GetList() {
		row := &list.Coll.GetList()[i]
		if !row.schemaLoadedConstructor || row.Type != object || len(row.Fields[sobjectExplicitFieldsField].Coll.GetMap()) != 0 {
			return "", false, false
		}
		if _, cloned := row.Fields[sobjectCloneMarkerField]; cloned {
			return "", false, false
		}
		shape, rowCleared := row.Fields[sobjectLoadedClearedField]
		if rowCleared {
			if shape.Text == loadedClearUnwritten || !strings.EqualFold(row.Type, "OrgMetricScanSummary") {
				return "", false, false
			}
			clearedRows++
		}
		if route, copied := row.Fields[sobjectLoadedDeepCloneField]; copied {
			// Only the captured copy: one row, written by put('OrgMetricId',
			// null), in the list a no-argument List.deepClone() returned.
			if route.Text != loadedDeepCloneList || shape.Text != loadedClearPutNullMetric || len(list.Coll.GetList()) != 1 {
				return "", false, false
			}
			if _, whole := list.Fields[listLoadedDeepCloneField]; !whole {
				return "", false, false
			}
			copiedRows++
		}
	}
	if clearedRows != 0 && clearedRows != len(list.Coll.GetList()) || copiedRows != 0 && copiedRows != len(list.Coll.GetList()) {
		return "", false, false
	}
	// A relay can change the source API even when both endpoints match.
	for _, frame := range vm.callStack {
		if frame.APIVersion != vm.currentMethod.APIVersion {
			return "", false, false
		}
	}
	if !vm.currentClassIsTest() || vm.currentSharingMode() != "without sharing" {
		return "", false, false
	}
	return vm.plainDeveloperApexInventoryAPI(), clearedRows != 0, clearedRows != 0 && copiedRows != 0
}

// Shapes recorded when a default-loaded record is cleared.
const (
	loadedClearUnwritten     = "unwritten"
	loadedClearWritten       = "written"
	loadedClearPutNullMetric = "putNullOrgMetricId"
)

// Deep-copy routes. Only a no-argument List.deepClone() of an original was
// captured; options, a copy of a copy and Map.deepClone() are recorded apart.
const (
	loadedDeepCloneList    = "List"
	loadedDeepCloneOptions = "ListOptions"
	loadedDeepCloneChain   = "Chain"
)

// listLoadedDeepCloneField marks the list a no-argument List.deepClone()
// returned.
const listLoadedDeepCloneField = "__glade_loaded_deep_clone_list"

func listDeepCloneRoute(args int) string {
	if args == 0 {
		return loadedDeepCloneList
	}
	return loadedDeepCloneOptions
}

// markLoadedDynamicPut records the fields a default-loaded record received
// through SObject.put, so clear() can tell the captured write from others.
// The marker is priced like any other field, so the heap account sees each
// change of its text.
func (vm *VM) markLoadedDynamicPut(row *Value, field string) {
	if row.Kind != ValueObject || !row.schemaLoadedConstructor || row.Fields == nil {
		return
	}
	name := strings.ToLower(field)
	previous, ok := row.Fields[sobjectLoadedPutField]
	if ok && previous.Text != name {
		name = "*"
	}
	if ok && previous.Text == name {
		return
	}
	marker := String(name)
	vm.heapFieldChange(*row, sobjectLoadedPutField, marker)
	row.Fields[sobjectLoadedPutField] = marker
}

// setLoadedMarkField writes an internal loaded-record mark through the heap
// account, like any other field write on a tracked record.
func (vm *VM) setLoadedMarkField(row *Value, key string, value Value) {
	if vm != nil {
		vm.heapFieldChange(*row, key, value)
	}
	row.Fields[key] = value
}

// loadedClearShape classifies the writes a record had before clear(). The
// captured deep-copy row had exactly put('OrgMetricId', null).
func loadedClearShape(row Value) string {
	explicit := row.Fields[sobjectExplicitFieldsField].Coll.GetMap()
	if len(explicit) == 0 {
		return loadedClearUnwritten
	}
	if len(explicit) == 1 && row.Fields[sobjectLoadedPutField].Text == "orgmetricid" {
		if _, ok := explicit["string:orgmetricid"]; ok {
			if _, value, found := objectFieldValue(row, "OrgMetricId"); !found || value.Kind == ValueNull {
				return loadedClearPutNullMetric
			}
		}
	}
	return loadedClearWritten
}

// A deep-cloned copy of a cleared default-loaded record keeps the clear. The
// collection route is recorded because only List.deepClone() was captured.
func markLoadedClearedDeepClone(row *Value, route string) {
	if row.Kind != ValueObject || !row.schemaLoadedConstructor {
		return
	}
	if _, cleared := row.Fields[sobjectLoadedClearedField]; cleared {
		if _, copied := row.Fields[sobjectLoadedDeepCloneField]; copied {
			route = loadedDeepCloneChain
		}
		row.Fields[sobjectLoadedDeepCloneField] = String(route)
	}
}

// markLoadedDeepCloneList marks the list a no-argument List.deepClone()
// returned when it holds a cleared copy. List.clone() drops the mark.
func markLoadedDeepCloneList(list *Value, args int) {
	if args != 0 {
		return
	}
	for i := range list.Coll.GetList() {
		if _, copied := list.Coll.GetList()[i].Fields[sobjectLoadedDeepCloneField]; copied {
			if list.Fields == nil {
				list.Fields = make(map[string]Value)
			}
			list.Fields[listLoadedDeepCloneField] = Bool(true)
			return
		}
	}
}

// The saved test ends at the insert. The DmlException handler does not run.
func savedClearedInsertFault() error {
	return NewUncatchablePlatformFault(fmt.Sprintf("Internal Salesforce Error: %d-%d (1709832719) (1709832719)",
		rand.Int32(), 1+rand.Int32N(9_999_999)))
}

// The copy's insert ends the saved test. A DmlException handler does not
// catch it; Glade keeps UnexpectedException uncatchable by default.
func savedClearedDeepCloneInsertException() error {
	return &RuntimeError{
		Type:    "System.UnexpectedException",
		Message: `Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null`,
	}
}
