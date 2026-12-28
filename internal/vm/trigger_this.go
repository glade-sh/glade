package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

// A longer path starts with the same outer variable as a direct read.
func (vm *VM) triggerPathRoot(parts []string) (Value, bool, error) {
	if !vm.currentMethod.isTrigger || len(parts) < 3 || !strings.EqualFold(parts[0], "this") || vm.dynamicSOQLBindRoute != "" {
		return Null, false, nil
	}
	root, err := vm.lookup("this." + parts[1])
	return root, true, err
}

// NATIVE identity, numericIdentity, viaMethod trigger_field_receiver/org.tsv istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) triggerReceiver() Value {
	if receiver, ok := vm.triggerGlobals["this"]; ok {
		return receiver
	}
	receiver := Object(vm.activeTrigger.Name)
	vm.triggerGlobals["this"] = receiver
	return receiver
}

func (vm *VM) isTriggerReceiver(v Value) bool {
	return vm.activeTrigger != nil && v.Kind == ValueObject && v.Ref != 0 && v.Ref == vm.triggerGlobals["this"].Ref
}

// Only a trigger's own statements can qualify its outer variables with this.
func (vm *VM) qualifiedTriggerVariable(name string) (string, bool) {
	if !vm.currentMethod.isTrigger || vm.activeTrigger == nil || !hasPrefixFold(name, "this.") {
		return "", false
	}
	field := name[len("this."):]
	return field, triggerDeclares(vm.activeTrigger.Program.Instructions, field)
}

// A qualified read leaves the receiver below the field value. A call takes
// the last N operands, so the receiver displaces the earliest argument.
// NATIVE readFirst, readSecond, readThird trigger_field_receiver/org.tsv istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) triggerArgument(args []Value, arg ir.Expr) {
	if arg.Kind != ir.ExprVariable || len(args) == 0 {
		return
	}
	if _, ok := vm.qualifiedTriggerVariable(arg.Name); ok {
		copy(args, args[1:])
		args[len(args)-1] = vm.triggerReceiver()
	}
}

// A qualified write stores the receiver itself. Reading the slot as its
// declared scalar type can then fault.
// NATIVE compareText, compareInt, greaterInt trigger_field_receiver/org.tsv istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) triggerComparisonFault(op string, left, right Value) error {
	if !numericComparison(op) {
		return nil
	}
	if vm.isTriggerReceiver(right) {
		left, right = right, left
	}
	if !vm.isTriggerReceiver(left) {
		return nil
	}
	switch canonicalApexScalarType(left.Static) {
	case "Integer":
		if right.Kind == ValueInt && !isLongIntValue(right) {
			return incrementPlatformFault(-866477885)
		}
	case "String":
		if right.Kind == ValueString && (op == "==" || op == "!=") {
			return incrementPlatformFault(257822803)
		}
	}
	return nil
}
