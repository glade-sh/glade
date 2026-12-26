package vm

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

// dmlEntryKind names the Apex DML form that is running.
type dmlEntryKind uint8

const (
	dmlEntryNone dmlEntryKind = iota
	dmlEntryStatement
	dmlEntryStatementSystem
	dmlEntryStatementUser
	dmlEntryDatabase
	dmlEntryDatabasePartial
)

func dmlStatementEntry(mode ir.DMLMode) dmlEntryKind {
	switch mode {
	case ir.DMLModeSystem:
		return dmlEntryStatementSystem
	case ir.DMLModeUser:
		return dmlEntryStatementUser
	}
	return dmlEntryStatement
}

// workCapacityCaller names the captured places a multi-row insert ran from.
type workCapacityCaller uint8

const (
	workCapacityCallerNone workCapacityCaller = iota
	// A without sharing class called by a saved test.
	workCapacityCallerHelper
	// A with sharing class called by a saved test.
	workCapacityCallerWithSharing
	// A without sharing class inside one System.runAs block for the user
	// who runs the test.
	workCapacityCallerRunAsRunner
	// A without sharing class called by a trigger the test's DML fired.
	workCapacityCallerTrigger
	// A without sharing class called by anonymous Apex.
	workCapacityCallerAnonymous
	// The saved test method itself.
	workCapacityCallerTest
)

// workCapacityCell is one captured combination. Row compositions name each
// row's ServiceTerritoryId: N is an explicit null, O is an omitted field, and
// A, B are live ServiceTerritory records in order of first use.
type workCapacityCell struct {
	caller workCapacityCaller
	entry  dmlEntryKind
	// since is the first source API with a native fault, when it is later
	// than the object's.
	since int
	rows  []string
}

type workCapacityFault struct {
	since int
	// code is the code the key probe reports in a saved test. It depends on
	// the calling stack; other saved callers report other codes and the
	// captures prove only the message shape there.
	code int64
	// anonymousCode is the code of every captured anonymous failure.
	anonymousCode int64
	cells         []workCapacityCell
}

// savedWorkCapacityFaults lists, per object, the captured inserts that
// Salesforce ends with an internal error in an org without Work Capacity.
// Paths are under internal/apextest/testdata/conformance.
//
// NATIVE work-capacity-multirow-shapes work_capacity_insert_contexts/org.tsv:2-6 istest 55.0,58.0,62.0,67.0,68.0
// NATIVE work-capacity-multirow-context work_capacity_insert_contexts/org.tsv:7-11 istest 55.0,58.0,62.0,67.0,68.0
// NATIVE work-capacity-multirow-anonymous work_capacity_insert_contexts/org.tsv:17-24 anonymous 58.0,62.0,67.0,68.0
// NATIVE work-capacity-user-mode-security work_capacity_anonymous_floors/org.tsv:2-4 istest 55.0-57.0
// NATIVE work-capacity-user-mode-fault work_capacity_anonymous_floors/org.tsv:5-15 istest 58.0-68.0
// NATIVE work-capacity-anonymous-limit-absent work_capacity_anonymous_floors/org.tsv:35-39 anonymous 50.0-54.0
// NATIVE work-capacity-anonymous-limit-fault work_capacity_anonymous_floors/org.tsv:40-53 anonymous 55.0-68.0
// NATIVE work-capacity-anonymous-limit-fault work_capacity_anonymous_floors/org.tsv:59-72 anonymous 55.0-68.0
// NATIVE work-capacity-anonymous-availability-absent work_capacity_anonymous_floors/org.tsv:73-80 anonymous 50.0-57.0
// NATIVE work-capacity-anonymous-availability-fault work_capacity_anonymous_floors/org.tsv:81-91 anonymous 58.0-68.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:2-15 istest 55.0-68.0
// NATIVE work-capacity-multirow-limit-fault work_capacity_multirow_fault/grid.tsv:18 istest 55.0
// NATIVE work-capacity-multirow-availability-fault work_capacity_multirow_fault/grid.tsv:26 istest 58.0
var savedWorkCapacityFaults = map[string]workCapacityFault{
	"WorkCapacityLimit": {since: 55, code: 997052683, anonymousCode: 1935307439, cells: []workCapacityCell{
		{caller: workCapacityCallerHelper, entry: dmlEntryStatement, rows: []string{"NA", "NAB", "AN", "NO", "OAB", "NAA", "NN", "NABA"}},
		{caller: workCapacityCallerHelper, entry: dmlEntryStatementSystem, rows: []string{"NAB"}},
		{caller: workCapacityCallerHelper, entry: dmlEntryDatabasePartial, rows: []string{"NAB"}},
		// APIs 55-57 raise System.SecurityException instead, which this
		// rule does not model.
		{caller: workCapacityCallerTest, entry: dmlEntryStatementUser, since: 58, rows: []string{"NAB"}},
		{caller: workCapacityCallerWithSharing, entry: dmlEntryStatement, rows: []string{"NAB"}},
		{caller: workCapacityCallerRunAsRunner, entry: dmlEntryStatement, rows: []string{"NAB"}},
		{caller: workCapacityCallerTrigger, entry: dmlEntryStatement, rows: []string{"NAB"}},
		{caller: workCapacityCallerAnonymous, entry: dmlEntryStatement, rows: []string{"NA", "NAB"}},
	}},
	"WorkCapacityAvailability": {since: 58, code: 232921043, anonymousCode: 2064883996, cells: []workCapacityCell{
		{caller: workCapacityCallerHelper, entry: dmlEntryStatement, rows: []string{"NA", "NAB", "AN", "NAA"}},
		{caller: workCapacityCallerHelper, entry: dmlEntryStatementSystem, rows: []string{"NAB"}},
		{caller: workCapacityCallerHelper, entry: dmlEntryDatabasePartial, rows: []string{"NAB"}},
		{caller: workCapacityCallerAnonymous, entry: dmlEntryStatement, rows: []string{"NAB"}},
	}},
}

// savedWorkCapacityInsertFault reports the internal error that ends a saved
// test, or fails an anonymous run, when it inserts captured rows in a
// default Developer org without Work Capacity. Every condition is a captured
// fact:
//   - the administrator's synchronous SeeAllData=false test, or anonymous
//     Apex, where every frame has one source API;
//   - a list insert whose caller, DML form and row composition form one
//     listed cell at a source API the cell covers;
//   - every row built by SObjectType.newSObject(null, true).
//
// API 67 and later resolve a plain statement's default access level to user
// mode; it still faults (steps.tsv:7-8, 14-15). Typed construction, other
// users, nested triggers, undeclared and inherited sharing, mixed source
// APIs, Database.insert(rows) and every unlisted combination have no native
// row and keep the ordinary insert.
func (vm *VM) savedWorkCapacityInsertFault(value Value, records []storage.Record) error {
	if value.Kind != ValueList || len(value.Coll.GetList()) != len(records) || len(records) < 2 || vm.Org == nil {
		return nil
	}
	object := records[0].Object
	var fault workCapacityFault
	listed := false
	for name, entry := range savedWorkCapacityFaults {
		if strings.EqualFold(name, object) {
			fault, listed = entry, true
		}
	}
	if !listed || vm.Org.HasFeature("WorkCapacity") {
		return nil
	}
	caller, api := vm.workCapacityInsertCaller()
	major, ok := apexversion.Major(api)
	if caller == workCapacityCallerNone || !ok || major < fault.since {
		return nil
	}
	for i := range vm.callStack {
		if vm.callStack[i].APIVersion != api {
			return nil
		}
	}
	composition, ok := vm.workCapacityRowComposition(value, records, object)
	if !ok {
		return nil
	}
	for _, cell := range fault.cells {
		if cell.caller != caller || cell.entry != vm.dmlEntryKind || major < cell.since || !slices.Contains(cell.rows, composition) {
			continue
		}
		if caller == workCapacityCallerAnonymous {
			return NewUncatchablePlatformFault(fmt.Sprintf(
				"UNKNOWN_EXCEPTION: An unexpected error occurred. Please include this ErrorId if you contact support: %d-%d (%d)",
				rand.Int32(), 1+rand.Int32N(9_999_999), fault.anonymousCode))
		}
		return NewUncatchablePlatformFault(fmt.Sprintf("Internal Salesforce Error: %d-%d (%d) (%d)",
			rand.Int32(), 1+rand.Int32N(9_999_999), fault.code, fault.code))
	}
	return nil
}

// workCapacityInsertCaller classifies the frame that runs the insert and
// returns its source API. Combined origins, such as a trigger inside runAs,
// have no native row.
func (vm *VM) workCapacityInsertCaller() (workCapacityCaller, string) {
	api := vm.currentMethod.APIVersion
	if entry := vm.testExecutionEntry; entry != nil && strings.EqualFold(vm.currentClass, entry.className) && len(vm.callStack) == entry.depth {
		if _, captured := vm.plainDeveloperTestInventoryAPI(); captured && vm.triggerDepth == 0 {
			return workCapacityCallerTest, api
		}
		return workCapacityCallerNone, ""
	}
	declared, ok := vm.classSharingMode(vm.currentClass)
	if !ok || vm.currentSharingMode() != declared {
		return workCapacityCallerNone, ""
	}
	if vm.testContext == nil {
		if vm.anonymousEntry && declared == "without sharing" && vm.triggerDepth == 0 &&
			vm.anonymousWorkCapacityOrg() && vm.currentMethod.ClassName != "" {
			return workCapacityCallerAnonymous, api
		}
		return workCapacityCallerNone, ""
	}
	if _, captured := vm.plainDeveloperSavedDescribeAPI(); !captured || vm.currentClass == "" || vm.testContext.SeeAllData {
		return workCapacityCallerNone, ""
	}
	runAs, trigger := vm.testContext.RunAsDepth, vm.triggerDepth
	switch {
	case declared == "without sharing" && runAs == 0 && trigger == 0:
		return workCapacityCallerHelper, api
	case declared == "with sharing" && runAs == 0 && trigger == 0:
		return workCapacityCallerWithSharing, api
	case declared == "without sharing" && runAs == 1 && trigger == 0 && vm.runAsTestRunner():
		return workCapacityCallerRunAsRunner, api
	case declared == "without sharing" && runAs == 0 && trigger == 1:
		return workCapacityCallerTrigger, api
	}
	return workCapacityCallerNone, ""
}

// anonymousWorkCapacityOrg reports the anonymous captures' context: the
// administrator of a default Developer org, in a synchronous unmanaged
// class.
func (vm *VM) anonymousWorkCapacityOrg() bool {
	return vm.testContext == nil && vm.Org != nil && vm.Org.Namespace == "" && vm.currentMethod.Namespace == "" &&
		vm.currentAsyncKind == "" && !vm.currentTrigger && vm.defaultDeveloperFieldOrg()
}

// runAsTestRunner reports a runAs block for the user who runs the test.
func (vm *VM) runAsTestRunner() bool {
	runner := stringField(vm.executionUser, "Id")
	if runner == "" {
		runner = vm.currentUserInfoField("Id", "")
	}
	return runner != "" && strings.EqualFold(vm.currentUserID(), runner)
}

// workCapacityRowComposition spells the rows' ServiceTerritoryId values as
// the cell table does. It fails for a row that newSObject(null, true) did
// not build, and for a value that is not a live reference target.
func (vm *VM) workCapacityRowComposition(value Value, records []storage.Record, object string) (string, bool) {
	const field = "ServiceTerritoryId"
	var composition strings.Builder
	var seen []storage.ID
	for index, record := range records {
		row := value.Coll.GetList()[index]
		if row.Kind != ValueObject || !row.schemaLoadedConstructor || !strings.EqualFold(record.Object, object) {
			return "", false
		}
		stored, present := record.GetField(field)
		switch {
		case record.HasExplicitNull(field):
			composition.WriteByte('N')
			continue
		case !present || stored.Kind == storage.ValueNull:
			composition.WriteByte('O')
			continue
		}
		id := stored.ID
		if stored.Kind == storage.ValueString {
			id = storage.ID(stored.String)
		}
		if (stored.Kind != storage.ValueID && stored.Kind != storage.ValueString) ||
			!dml.LiveReferenceTarget(vm.Org, object, field, id) {
			return "", false
		}
		position := slices.Index(seen, id)
		if position < 0 {
			position = len(seen)
			seen = append(seen, id)
		}
		composition.WriteByte(byte('A' + position))
	}
	return composition.String(), true
}
