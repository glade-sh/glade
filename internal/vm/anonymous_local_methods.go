package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

// anonymousLocalClass is the type that owns an anonymous block's local
// methods. Native reports it as "anon" (anonymous_local_methods_c4 duplicate:
// "Method already defined: d Integer anon.d() from the type anon").
const anonymousLocalClass = "anon"

type anonymousLocalScope struct {
	savedOwner bool
	names      map[string]bool
	frame      map[string]Value
	types      map[string]string
	finals     map[string]bool
}

// registerAnonymousLocalMethods registers the block's methods as static
// methods of anon. Their bodies read and write the block's top-level frame
// when a name is not local to the method (anonymous_local_methods_c4
// outer_var, counter, var_after, static_outer_var).
func (vm *VM) registerAnonymousLocalMethods(program ir.Program) (func(), error) {
	previousScope := vm.anonymousLocal
	_, hadClass := vm.Classes[anonymousLocalClass]
	scope := &anonymousLocalScope{savedOwner: vm.hasSavedAnonymousOwner(), names: map[string]bool{}, frame: vm.Globals, types: vm.VarTypes}
	class := Class{Name: anonymousLocalClass, APIVersion: program.APIVersion, Methods: map[string]Method{}}
	var methods []Method
	for _, local := range program.LocalMethods {
		params := make([]Param, 0, len(local.Params))
		for _, param := range local.Params {
			params = append(params, Param{Name: param.Name, Type: param.Type})
		}
		method := Method{
			Name:           anonymousLocalClass + "." + local.Name,
			ReturnType:     local.ReturnType,
			Params:         params,
			Program:        ir.Program{Instructions: local.Body, Source: program.Source, APIVersion: program.APIVersion},
			ClassName:      anonymousLocalClass,
			IsStatic:       true,
			Access:         "public",
			Modifiers:      append([]string{"static"}, local.Modifiers...),
			APIVersion:     program.APIVersion,
			anonymousLocal: true,
		}
		methods = append(methods, method)
		key := local.Name + "#"
		for _, param := range params {
			key += param.Type + ";"
		}
		class.Methods[key] = method
		scope.names[strings.ToLower(local.Name)] = true
	}
	if !hadClass {
		if err := vm.RegisterClass(class); err != nil {
			return nil, err
		}
	}
	for _, method := range methods {
		if err := vm.RegisterMethod(method); err != nil {
			return nil, err
		}
	}
	vm.anonymousLocal = scope
	return func() {
		for _, method := range methods {
			vm.unregisterMethod(method)
		}
		if !hadClass {
			delete(vm.Classes, anonymousLocalClass)
			vm.rebuildClassLookup()
		}
		vm.anonymousLocal = previousScope
	}, nil
}

// anonymousLocalCallee maps an unqualified call in the anonymous block to its
// local method.
func (vm *VM) anonymousLocalCallee(callee string) (string, bool) {
	if vm.anonymousLocal == nil || strings.Contains(callee, ".") || !vm.anonymousLocal.names[strings.ToLower(callee)] {
		return "", false
	}
	if vm.currentClass != "" && !strings.EqualFold(vm.currentClass, anonymousLocalClass) {
		return "", false
	}
	return anonymousLocalClass + "." + callee, true
}

// outerLocal finds a variable of the enclosing block from inside a method
// declared in it: a local method of an anonymous block or a method declared
// in a trigger. A class method never sees a variable of its caller.
// NATIVE caller scope internal/apextest/testdata/conformance/caller-scope/org.tsv istest, anonymous 50.0,62.0,67.0,68.0
func (vm *VM) outerLocal(name string) (map[string]Value, map[string]string, string, bool) {
	var frame map[string]Value
	var types map[string]string
	switch {
	case vm.currentMethod.isTriggerLocal() || vm.inTriggerType():
		if vm.activeTrigger == nil || vm.enclosingTrigger() != vm.activeTrigger {
			return nil, nil, "", false
		}
		if vm.inTriggerType() {
			if _, _, ok := vm.lookupField(vm.currentClass, name); ok {
				return nil, nil, "", false
			}
		}
		if vm.dynamicSOQLBindRoute != "" {
			// A bind of a dynamic query sees the locals of the method only.
			// NATIVE soqlDyn internal/apextest/testdata/conformance/trigger-methods/org.tsv istest 50.0, 62.0, 67.0, 68.0
			return nil, nil, "", false
		}
		frame, types = vm.triggerGlobals, vm.triggerTypes
		for hidden := range vm.triggerHidden.values {
			if strings.EqualFold(hidden, name) {
				frame, types = vm.triggerHidden.values, vm.triggerHidden.types
			}
		}
	case vm.anonymousLocal != nil && strings.EqualFold(vm.currentClass, anonymousLocalClass):
		frame, types = vm.anonymousLocal.frame, vm.anonymousLocal.types
	default:
		return nil, nil, "", false
	}
	if strings.Contains(name, ".") {
		return nil, nil, "", false
	}
	if _, ok := frame[name]; ok {
		return frame, types, name, true
	}
	for candidate := range frame {
		if strings.EqualFold(candidate, name) {
			return frame, types, candidate, true
		}
	}
	return nil, nil, "", false
}
