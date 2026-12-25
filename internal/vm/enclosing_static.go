package vm

import "strings"

type enclosingStaticKey struct{ class, name string }

// enclosingStatic is what a plain name in an inner class means, kept for each
// class and name.
type enclosingStatic struct {
	bound     bool // a static of a class around it
	inherited bool // but the member of a base class in front of a method call
}

// bindsToEnclosingStatic reports a plain name in an inner class that means a
// static of a class around it. A name is bound where it is written: only a
// field that the inner class itself declares comes first. A field of the same
// name in a subclass, or one inherited from another class, does not. In front
// of a method call the name can mean another one: see callsInheritedField.
//
// NATIVE internal/apextest/testdata/conformance/lexical_inner_name/org.tsv istest, anonymous 50.0, 62.0, 67.0, 68.0
func (vm *VM) bindsToEnclosingStatic(name string) bool {
	return vm.enclosingStatic(name).bound
}

func (vm *VM) enclosingStatic(name string) enclosingStatic {
	className := vm.currentMethod.ClassName
	if className == "" {
		className = vm.currentClass
	}
	if strings.IndexByte(className, '.') < 0 {
		return enclosingStatic{}
	}
	key := enclosingStaticKey{className, name}
	if known, ok := vm.enclosingStatics[key]; ok {
		return known
	}
	bound, inherited := false, false
	if class, ok := vm.lookupClass(className); ok && class.Nested {
		dependency := vm.currentMethod.Dependency
		_, own := vm.lookupFieldInMapWithOptions(class.Fields, name, dependency)
		if !own {
			_, own = vm.lookupFieldInMapWithOptions(class.StaticFields, name, dependency)
		}
		for _, outer := range lexicalOuterClasses(runtimeClassName(class)) {
			if own || bound {
				break
			}
			if around, ok := vm.lookupClass(outer); ok {
				_, bound = vm.lookupFieldInMapWithOptions(around.StaticFields, name, dependency)
			}
		}
		inherited = bound && vm.inheritsReceiver(class, name)
	}
	if vm.enclosingStatics == nil {
		vm.enclosingStatics = make(map[enclosingStaticKey]enclosingStatic)
	}
	vm.enclosingStatics[key] = enclosingStatic{bound, inherited}
	return vm.enclosingStatics[key]
}

// callsInheritedField reports the one place where such a name does not mean the
// static: at the start of what stands before a method call, name.method() or
// name.field.method(), instance code takes the member that the inner class
// inherits. (name).method(), name?.method(), name[0].method(), name.field and a
// write take the static.
//
// The nearest base class with the name counts, also when the field is private.
// A base class inside the same outer class that does not declare the name sees
// the static itself. An initializer keeps the static, because in Glade the
// fields of the base class have no value yet when it runs.
//
// NATIVE internal/apextest/testdata/conformance/inherited_name_shadowing/org.tsv nInstCall, r* against nInstField, nInstWhole, nInstWrite saved 50.0, 62.0, 67.0, 68.0
func (vm *VM) callsInheritedField(name string) bool {
	return !vm.currentMethod.isInstanceInitializer && vm.enclosingStatic(name).inherited
}

func (vm *VM) inheritsReceiver(class Class, name string) bool {
	outer := enclosingClassName(class)
	for range 100 { // no end where classes extend each other
		above := vm.resolvedSuperClassName(class)
		if above == "" {
			return false
		}
		var ok bool
		if class, ok = vm.lookupClass(above); !ok {
			return false
		}
		inside := class.Nested && strings.EqualFold(enclosingClassName(class), outer)
		if _, found := vm.lookupFieldInMapWithOptions(class.Fields, name, vm.currentMethod.Dependency); found {
			return true // Where it is private and elsewhere, the access check refuses it.
		}
		if _, found := vm.lookupFieldInMapWithOptions(class.StaticFields, name, vm.currentMethod.Dependency); found || inside {
			return false // An inherited static is found as before.
		}
	}
	return false
}

func enclosingClassName(class Class) string {
	name := runtimeClassName(class)
	return name[:max(strings.LastIndexByte(name, '.'), 0)]
}

// boundCallee writes this in front of a call that starts at an inherited field.
func (vm *VM) boundCallee(callee string) string {
	if strings.IndexByte(vm.currentMethod.ClassName, '.') < 0 {
		return callee
	}
	root, _, dotted := strings.Cut(callee, ".")
	if !dotted {
		return callee
	}
	if this, instance := vm.Globals["this"]; !instance || this.Kind != ValueObject || !vm.callsInheritedField(root) {
		return callee
	}
	if _, local := vm.lookupGlobalName(root); local {
		return callee
	}
	return "this." + callee
}
