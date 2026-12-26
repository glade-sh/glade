package vm

import (
	"errors"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/soql"
)

// soqlForLoopBindVariableMessage is the native text a static SOQL for-loop
// reports for a user-mode root field denial when its WHERE clause binds an
// Apex variable.
const soqlForLoopBindVariableMessage = "Variable does not exist: tmpVar1"

// staticSOQLForLoopBindDenial rewrites the user-mode field denial of a static
// SOQL for-loop iterable. The rule holds when all of these are true:
//
//   - the loop iterates a static [SELECT ...] expression (single-record or
//     list loop variable);
//   - the query's WHERE clause compares a field of the root object with an
//     Apex bind (one or two binds were captured);
//   - the query raised the user-mode QueryException for denied root fields:
//     every entry of getInaccessibleFields is under the root object and the
//     message is the missing-column text for one of them;
//   - the method that holds the loop runs at API 50.0 through 68.0;
//   - every Apex frame on the call chain, and an anonymous caller, runs at
//     that same API version. The captures ran caller and loop class at one
//     API; a mixed relay has no row and keeps the missing-column exception.
//
// User mode comes from WITH USER_MODE at any captured API or from the default
// access mode at 67.0 and 68.0. Native then reports "Variable does not exist:
// tmpVar1" with an empty getInaccessibleFields map, at every row count and
// sharing mode, under runAs and from an anonymous caller.
//
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv:2 istest 50.0
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv:4 istest 67.0
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv:5 istest 68.0
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/flow_observer/org.tsv:323 istest 67.0
//
// The same query assigned to a list, without a bind, or through
// Database.query keeps the missing-column exception (same rows). Other
// denials (relationship paths, an unreadable root object, aggregate fields)
// have no capture and keep their existing exception.
func (vm *VM) staticSOQLForLoopBindDenial(expr ir.Expr, err error) error {
	if expr.Kind != ir.ExprSOQL || vm.Org == nil ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		return err
	}
	if !vm.singleAPICallChain() {
		return err
	}
	var thrown *apexThrowError
	if !errors.As(err, &thrown) || thrown.value.Kind != ValueObject || !builtinExceptionTypeMatches(thrown.value.Type, "QueryException") {
		return err
	}
	inaccessible, ok := thrown.value.Fields["__inaccessibleFields"]
	if !ok || inaccessible.Kind != ValueMap || len(inaccessible.Coll.GetMapKeys()) != 1 {
		return err
	}
	var object string
	var fields []Value
	for key, name := range inaccessible.Coll.GetMapKeys() {
		object = name.Text
		fields = inaccessible.Coll.GetMap()[key].Coll.GetSet()
	}
	message := thrown.value.Fields["message"].Text
	named := false
	for _, field := range fields {
		if message == soql.MissingColumnMessage(field.Text, object) {
			named = true
			break
		}
	}
	if !named || !vm.soqlRootWhereBind(expr.Value, object) {
		return err
	}
	exception := Object(thrown.value.Type)
	exception.Fields["message"] = String(soqlForLoopBindVariableMessage)
	return &apexThrowError{value: exception, stack: thrown.stack}
}

// soqlRootWhereBind reports whether the query compares a field of its root
// object with an Apex bind.
func (vm *VM) soqlRootWhereBind(raw, object string) bool {
	columns, err := soql.BindColumns(raw)
	if err != nil {
		return false
	}
	for _, column := range columns {
		root, ok := vm.resolveObjectName(column.Object)
		if ok && strings.EqualFold(root, object) {
			return true
		}
	}
	return false
}

// singleAPICallChain reports whether every frame on the call stack, and the
// anonymous block that started it, runs at the current method's API version.
func (vm *VM) singleAPICallChain() bool {
	for _, frame := range vm.callStack {
		if frame.APIVersion != vm.currentMethod.APIVersion || frame.anonymousOtherAPICaller {
			return false
		}
	}
	return true
}
