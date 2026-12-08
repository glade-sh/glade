package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
)

const databaseAsyncLocatorField = "__glade_database_async_locator"

// The Account-list callback observations cover named tests and top-level
// Execute Anonymous at APIs 50–68. API 60 validates generic lists before DML
// is counted.
func (vm *VM) capturedAccountAsyncInsert(op string, args []Value, callback Value) (Value, bool, error) {
	if vm == nil || vm.Org == nil || vm.Org.Namespace != "" || vm.currentMethod.Namespace != "" ||
		vm.currentTrigger || op != "insert" || len(args) != 3 || callback.Kind == ValueNull || !isDatabaseAccessLevelValue(args[2]) {
		return Null, false, nil
	}
	anonymous := vm.inTopLevelAnonymousSource()
	if !anonymous && (vm.testContext == nil || vm.testContext.Stopped || vm.testContext.RunAsDepth != 0) {
		return Null, false, nil
	}
	version, ok := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
	if !ok || version < 50 || version > 68 {
		return Null, false, nil
	}
	mode := databaseAccessLevelSecurityMode(args[2])
	// Anonymous SYSTEM_MODE follows the existing access-level rejection.
	if mode != "USER_MODE" && (anonymous || mode != "SYSTEM_MODE") {
		return Null, false, nil
	}
	if version < 59 && ((!anonymous && vm.currentMethod.ClassName == "") || !vm.defaultDeveloperFieldOrg()) {
		return Null, false, nil
	}
	input := args[0]
	element, closed := collectionElementType(runtimeObjectType(input))
	concreteAccount := strings.EqualFold(element, "Account")
	if input.Kind != ValueList || len(input.List) != 1 || !closed || (!strings.EqualFold(element, "SObject") && !concreteAccount) {
		return Null, false, nil
	}
	record := input.List[0]
	if record.Kind != ValueObject || record.classInstance || record.projectClass || sObjectIDFromFields(record.Fields) != "" {
		return Null, false, nil
	}
	name, known := vm.resolveObjectName(runtimeObjectType(record))
	if !known || name != "Account" {
		return Null, false, nil
	}
	if version < 60 {
		if err := vm.incrementLimit("dmlStatements", 1); err != nil {
			return Null, true, err
		}
		if err := vm.incrementLimit("dmlRows", 1); err != nil {
			return Null, true, err
		}
	} else if !concreteAccount {
		return Null, true, newExceptionError("System.TypeException", "Invalid entity type in input for this operation")
	}
	if concreteAccount && mode == "SYSTEM_MODE" {
		return Null, true, newExceptionError("System.TypeException", "Asynchronous DML not allowed on Account")
	}
	failure := dmlFailure("", "Asynchronous DML not allowed on Account", "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil)
	value := fieldKeyDMLResultsValue("insert", input, []dml.Result{failure})
	for _, row := range value.List {
		// Native serialization omits absent identity and internal error summaries.
		delete(row.Fields, "id")
		delete(row.Fields, "error")
		errors := row.Fields["errors"]
		for _, detail := range errors.List {
			delete(detail.Fields, "extendedErrorDetails")
		}
		row.Fields[databaseAsyncLocatorField] = Null
	}
	return value, true, nil
}
