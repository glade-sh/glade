package vm

import (
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/overload"
)

// TriggerMethodKey is the key in Trigger.LocalMethods of overload n, counted
// from 0, of a method that the trigger declares.
func TriggerMethodKey(name string, n int) string {
	key := strings.ToLower(name)
	if n > 0 {
		key += "#" + strconv.Itoa(n)
	}
	return key
}

// triggerMethodsNamed lists the overloads of a method that a trigger declares.
func triggerMethodsNamed(locals map[string]Method, name string) []Method {
	if len(locals) == 0 || strings.Contains(name, ".") {
		return nil
	}
	var named []Method
	for {
		method, declared := locals[TriggerMethodKey(name, len(named))]
		if !declared {
			return named
		}
		named = append(named, method)
	}
}

// callTriggerLocalMethod calls a method that the running trigger declares. It
// hides every other method of the name, and its frame is the trigger's.
//
// NATIVE rows sameNameStd, sameNameClass, overCount internal/apextest/testdata/conformance/trigger-methods/org.tsv istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) callTriggerLocalMethod(callee string, args []Value, namedArgs map[string]Value, result *Result) (Value, bool, error) {
	locals := vm.currentMethod.triggerLocalMethods
	candidates := triggerMethodsNamed(locals, callee)
	if len(candidates) == 0 {
		return Null, false, nil
	}
	var method Method
	var ok bool
	if choice := vm.declaredChoice(overloadCall{Kind: overload.Plain, Type: vm.currentClass, Name: callee, InStatic: true}, args); choice != nil {
		method, ok = *choice.Method, true
	} else {
		method, ok, _ = vm.matchMethodByArgs(candidates, args)
	}
	if !ok || len(namedArgs) != 0 {
		return Null, true, unsupportedCallError("trigger-local method " + callee)
	}
	if methodHasModifier(method.Modifiers, "future") {
		// NATIVE future internal/apextest/testdata/conformance/trigger-methods/org.tsv istest 50.0, 62.0, 67.0, 68.0
		return Null, true, newExceptionError("System.AsyncException", "No enclosing class for method: "+apexMethodMemberName(method.Name))
	}
	vm.markRootCollectionRefsEscaped(args...)
	method.SavedAPIVersion = vm.currentMethod.SavedAPIVersion
	method.triggerLocalMethods = locals
	value, err := vm.callMethod(method, args, result)
	return value, true, err
}

// isTriggerLocal reports a method that a trigger declares.
func (m *Method) isTriggerLocal() bool { return len(m.triggerLocalMethods) != 0 && !m.isTrigger }

// declareTriggerVariables gives the outermost variables of a trigger that has
// methods the value null before its first statement runs: a method may read or
// write one whose declaration comes later.
//
// NATIVE readLater, writeLater, writeLaterInit internal/apextest/testdata/conformance/trigger-methods/org.tsv istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) declareTriggerVariables(instructions []ir.Instruction) {
	for _, instruction := range instructions {
		switch {
		case instruction.Op == ir.OpDeclGroup:
			vm.declareTriggerVariables(instruction.Then)
		case instruction.Op == ir.OpDeclare && instruction.Name != "":
			value := Null
			value.Static = instruction.Type
			vm.Globals[instruction.Name], vm.VarTypes[instruction.Name] = value, instruction.Type
		}
	}
}

// triggerHidden holds the variables of the running trigger that one of its
// blocks hides with a local of the same name. The methods of the trigger still
// see the variable.
type triggerHidden struct {
	values map[string]Value
	types  map[string]string
}

// hideTriggerVariable is called when a block, a loop or a catch clause starts
// that declares name, which has a value already.
//
// NATIVE topBlockMethod, topLoopMethod internal/apextest/testdata/conformance/trigger-methods/org.tsv istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) hideTriggerVariable(name string, value Value) {
	if !vm.currentMethod.isTrigger || len(vm.currentMethod.triggerLocalMethods) == 0 {
		return
	}
	if _, hidden := vm.triggerHidden.values[name]; hidden {
		return
	}
	if vm.triggerHidden.values == nil {
		vm.triggerHidden = triggerHidden{values: make(map[string]Value), types: make(map[string]string)}
	}
	vm.triggerHidden.values[name], vm.triggerHidden.types[name] = value, vm.VarTypes[name]
}

// shownTriggerVariable ends hideTriggerVariable. It returns the value the
// variable has now.
func (vm *VM) shownTriggerVariable(name string, previous Value) Value {
	if len(vm.triggerHidden.values) == 0 || !vm.currentMethod.isTrigger {
		return previous
	}
	if value, hidden := vm.triggerHidden.values[name]; hidden {
		delete(vm.triggerHidden.values, name)
		delete(vm.triggerHidden.types, name)
		return value
	}
	return previous
}
