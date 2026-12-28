package vm

import (
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/overload"
	"github.com/glade-sh/glade/internal/typesys"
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
	if vm.inTriggerType() && !strings.Contains(callee, ".") {
		t := vm.enclosingTrigger()
		if t == nil {
			return Null, false, nil
		}
		locals = t.LocalMethods
		if len(locals) != 0 {
			if _, ok, _ := vm.resolveInstanceMethodForArgs(vm.currentClass, callee, args); ok {
				return Null, false, nil
			}
		}
	}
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
	method.ClassName = typesys.TriggerOwner(method.Namespace, method.ClassName)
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
// blocks hides with a local of the same name. Trigger methods and this.x
// still see the outer variable.
type triggerHidden struct {
	values map[string]Value
	types  map[string]string
	finals map[string]bool // of finalLocals
}

// hideTriggerVariable is called when a block, a loop or a catch clause starts
// that declares name, which has a value already.
//
// NATIVE topBlockMethod, topLoopMethod internal/apextest/testdata/conformance/trigger-methods/org.tsv istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) hideTriggerVariable(name string, value Value) {
	if !vm.currentMethod.isTrigger {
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

// hideRespelledVariable is called where a local of a trigger is declared. A
// variable of the trigger that differs only in upper and lower case is the same
// name, so it leaves the frame until showRespelledVariable: the frame never has
// two spellings of one name, and the local hides the variable however the trigger
// writes it. Statements in front of the declaration still use the variable.
//
// NATIVE internal/apextest/testdata/conformance/release_review_rows/org.tsv RvwE1, RvwE2 istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) hideRespelledVariable(name string) {
	if !vm.currentMethod.isTrigger {
		return
	}
	if _, same := vm.Globals[name]; same {
		return
	}
	for spelling, value := range vm.Globals {
		if len(spelling) != len(name) || !strings.EqualFold(spelling, name) {
			continue
		}
		hidden := &vm.triggerHidden
		if hidden.values == nil {
			*hidden = triggerHidden{values: make(map[string]Value), types: make(map[string]string)}
		}
		hidden.values[spelling], hidden.types[spelling] = value, vm.VarTypes[spelling]
		if final, declared := vm.finalLocals[spelling]; declared {
			if hidden.finals == nil {
				hidden.finals = make(map[string]bool)
			}
			hidden.finals[spelling] = final
			delete(vm.finalLocals, spelling)
		}
		delete(vm.Globals, spelling)
		delete(vm.VarTypes, spelling)
		return
	}
}

// showRespelledVariable ends hideRespelledVariable, after the local has gone.
func (vm *VM) showRespelledVariable(name string) {
	hidden := &vm.triggerHidden
	if len(hidden.values) == 0 || !vm.currentMethod.isTrigger {
		return
	}
	for spelling, value := range hidden.values {
		if spelling == name || !strings.EqualFold(spelling, name) {
			continue
		}
		vm.Globals[spelling], vm.VarTypes[spelling] = value, hidden.types[spelling]
		if final, declared := hidden.finals[spelling]; declared {
			vm.finalLocals[spelling] = final
			delete(hidden.finals, spelling)
		}
		delete(hidden.values, spelling)
		delete(hidden.types, spelling)
		return
	}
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

// TriggerTypeModifier distinguishes lexical trigger declarations from saved
// classes with discoverable names.
const TriggerTypeModifier = "trigger-type"

// TriggerAccessorKey cannot collide with a source method or overload key.
func TriggerAccessorKey(name, kind string) string {
	return strings.ToLower(name + "." + kind)
}

func (t *Trigger) owner() string { return typesys.TriggerOwner(t.Namespace, t.Name) }

// A type keeps its lexical owner after the trigger returns.
func (vm *VM) inTriggerType() bool {
	_, ok := typesys.TriggerTypeOwner(vm.currentClass)
	return ok
}

func (vm *VM) enclosingTrigger() *Trigger {
	if vm.currentMethod.isTrigger {
		return vm.activeTrigger
	}
	owner := vm.currentClass
	if !vm.currentMethod.isTriggerLocal() {
		var ok bool
		if owner, ok = typesys.TriggerTypeOwner(owner); !ok {
			return nil
		}
	}
	if t := vm.activeTrigger; t != nil && strings.EqualFold(t.owner(), owner) {
		return t
	}
	// Retained instances may run after their trigger has returned.
	if vm.triggerMatchCache == nil {
		vm.triggerMatchCache = newTriggerMatchCache()
	}
	key := strings.ToLower(owner)
	if matches, ok := vm.triggerMatchCache.load(key); ok {
		if len(matches) == 0 {
			return nil
		}
		return &matches[0]
	}
	for _, triggers := range vm.Triggers {
		for i := range triggers {
			if strings.EqualFold(triggers[i].owner(), owner) {
				vm.triggerMatchCache.store(key, triggers[i:i+1:i+1])
				return &triggers[i]
			}
		}
	}
	vm.triggerMatchCache.store(key, nil)
	return nil
}

func triggerDisplayName(key string) string { return typesys.TriggerDisplayName(key) }

// NATIVE types_in_trigger_more/org.tsv retain, queue, direct
func (vm *VM) missingTriggerFrame(name string) bool {
	if !vm.currentMethod.isTriggerLocal() && !vm.inTriggerType() {
		return false
	}
	t := vm.enclosingTrigger()
	if t == nil || t == vm.activeTrigger {
		return false
	}
	root, _, _ := strings.Cut(name, ".")
	if _, local := vm.lookupGlobalName(root); local {
		return false
	}
	if _, _, field := vm.lookupField(vm.currentClass, root); field {
		return false
	}
	return triggerDeclares(t.Program.Instructions, root)
}

func triggerDeclares(instructions []ir.Instruction, name string) bool {
	for _, ins := range instructions {
		if ins.Op == ir.OpDeclare && strings.EqualFold(ins.Name, name) || ins.Op == ir.OpDeclGroup && triggerDeclares(ins.Then, name) {
			return true
		}
	}
	return false
}

// The backing variable lives in the trigger frame. Direct reads and writes
// in its own accessor use the variable. A local can hide it.
// NATIVE propSet, propLazy, propShadow trigger-methods/org.tsv istest
func (vm *VM) triggerAccessor(name, kind string, args []Value) (Value, bool, error) {
	t := vm.activeTrigger
	if t == nil || len(t.LocalMethods) == 0 || strings.Contains(name, ".") || vm.enclosingTrigger() != t {
		return Null, false, nil
	}
	method, found := t.LocalMethods[TriggerAccessorKey(name, kind)]
	if !found {
		return Null, false, nil
	}
	if vm.currentMethod.isTrigger {
		for hidden := range vm.triggerHidden.values {
			if strings.EqualFold(hidden, name) {
				return Null, false, nil
			}
		}
	} else {
		if _, local := vm.lookupGlobalName(name); local {
			return Null, false, nil
		}
		if _, _, _, outer := vm.outerLocal(name); !outer {
			return Null, false, nil
		}
		if vm.currentMethod.isTriggerLocal() && (strings.EqualFold(vm.currentMethod.Name, t.Name+"."+name+".get") || strings.EqualFold(vm.currentMethod.Name, t.Name+"."+name+".set")) {
			return Null, false, nil
		}
	}
	vm.accessorRuns++
	method.triggerLocalMethods = t.LocalMethods
	method.ClassName = t.owner()
	value, err := vm.callMethod(method, args, resultForLookup())
	return value, true, err
}
