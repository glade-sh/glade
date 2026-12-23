package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
)

// businessHoursDMLDenial returns the refusal of one write to BusinessHours.
// Salesforce refuses every write by every user. Under user access a runAs user
// without Customize Application reads the operation in the text of an insert or
// update, and a DmlException for an upsert.
//
// NATIVE business_hours_writes internal/apextest/testdata/conformance/business_hours_writes/org.tsv istest 50.0-68.0, anonymous 50.0,62.0,67.0,68.0
func (vm *VM) businessHoursDMLDenial(op, mode string) (exceptionType, message string) {
	exceptionType, message = "TypeException", businessHoursInsertDMLMessage
	limited := mode == "USER_MODE" && vm.explicitRunAsDMLContext() && !vm.currentUserHasAnyPermission("PermissionsCustomizeApplication")
	switch {
	case op == "delete":
		message = "DML operation DELETE not allowed on BusinessHours"
	case limited && op == "upsert":
		return "DmlException", "Operation failed due to fields being inaccessible on Sobject BusinessHours, check errors on Exception or Result! "
	case limited:
		message = "DML operation " + strings.ToUpper(op) + " not allowed on BusinessHours"
	}
	// Only an explicit user mode reaches here before API 67. The rows put
	// the change of the type at 58.
	if mode == "USER_MODE" && apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 58) {
		exceptionType = "SecurityException"
	}
	return exceptionType, message
}

// businessHoursDMLRefusal refuses the BusinessHours records of a DML call. An
// all-or-none call throws, and so does a partial call with a single record, an
// Id or a list of their Ids outside user access. Any other partial call returns the
// failed rows in input positions and their number; the remaining rows are still
// to be saved. An undelete fails the row in every partial call.
func (vm *VM) businessHoursDMLRefusal(op string, value Value, allOrNone, ids bool, mode string) ([]*dml.Result, int, error) {
	switch op {
	case "insert", "update", "upsert", "delete", "undelete":
	default:
		return nil, 0, nil
	}
	if vm == nil {
		return nil, 0, nil
	}
	records := dmlAccessRecords(value)
	refused := func(record Value) bool {
		return record.Kind == ValueObject && strings.EqualFold(vm.canonicalSObjectValueType(record), "BusinessHours")
	}
	if !slices.ContainsFunc(records, refused) {
		return nil, 0, nil
	}
	if op == "undelete" {
		return vm.businessHoursUndeleteRefusal(records, refused, allOrNone, mode)
	}
	exceptionType, message := vm.businessHoursDMLDenial(op, mode)
	// Ids of business hours alone answer like one record; Ids of several
	// objects answer like a List<SObject>.
	named := value.Kind != ValueList || ids && !slices.ContainsFunc(records, func(record Value) bool { return !refused(record) })
	if allOrNone || named && mode != "USER_MODE" {
		if err := vm.chargeDMLStatement(len(records)); err != nil {
			return nil, 0, err
		}
		return nil, 0, newExceptionError(exceptionType, message)
	}
	failure := dml.Result{StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", Error: message}
	if op == "delete" {
		failure.StatusCode = "DELETE_FAILED"
	}
	failures, denied := make([]*dml.Result, len(records)), 0
	for i, record := range records {
		if refused(record) {
			failures[i] = &failure
			denied++
		}
	}
	return failures, denied, nil
}

// businessHoursUndeleteRefusal fails the BusinessHours rows of an undelete. An
// all-or-none call throws them, under user access before API 58 as a
// SecurityException.
func (vm *VM) businessHoursUndeleteRefusal(records []Value, refused func(Value) bool, allOrNone bool, mode string) ([]*dml.Result, int, error) {
	if slices.ContainsFunc(records, func(record Value) bool { return stringField(record, "Id") == "" }) {
		return nil, 0, nil // the missing Id is its own error
	}
	failures, denied := make([]*dml.Result, len(records)), 0
	results, objects := make([]dml.Result, len(records)), make([]string, len(records))
	for i, record := range records {
		objects[i] = vm.canonicalSObjectValueType(record)
		if results[i].Success = !refused(record); !results[i].Success {
			results[i] = undeleteGrantFailure(sObjectIDFromFields(record.Fields))
			failures[i] = &results[i]
			denied++
		}
	}
	if !allOrNone {
		return failures, denied, nil
	}
	if err := vm.chargeDMLStatement(len(records)); err != nil {
		return nil, 0, err
	}
	err := statementDMLException("undelete", results, objects)
	if mode == "USER_MODE" && apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 58) {
		return nil, 0, legacyUserModeSecurityException(err, "SecurityException")
	}
	return nil, 0, err
}
