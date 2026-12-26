package vm

import "strings"

type enclosingStaticKey struct{ class, name string }

// enclosingStatic is what a plain name in the code of a class means, kept for
// each class and name.
type enclosingStatic struct {
	bound     bool // a static of a class around it
	inherited bool // a static, but in front of a method call the member of a base class
}

func (vm *VM) codeClass() string {
	if class := vm.currentMethod.ClassName; class != "" {
		return class
	}
	return vm.currentClass
}

// bindsToEnclosingStatic reports a plain name in an inner class that means a
// static of a class around it. A name is bound where it is written: only a
// field that the inner class itself declares comes first. A field of the same
// name in a subclass, or one inherited from another class, does not. In front
// of a method call the name can mean another one: see callsInheritedField.
//
// NATIVE internal/apextest/testdata/conformance/lexical_inner_name/org.tsv istest, anonymous 50.0, 62.0, 67.0, 68.0
func (vm *VM) bindsToEnclosingStatic(name string) bool {
	return strings.IndexByte(vm.codeClass(), '.') >= 0 && vm.enclosingStatic(name).bound
}

func (vm *VM) enclosingStatic(name string) enclosingStatic {
	key := enclosingStaticKey{vm.codeClass(), name}
	if key.class == "" {
		return enclosingStatic{}
	}
	if known, ok := vm.enclosingStatics[key]; ok {
		return known
	}
	means := enclosingStatic{}
	if class, ok := vm.lookupClass(key.class); ok {
		dependency := vm.currentMethod.Dependency
		_, static := vm.lookupFieldInMapWithOptions(class.StaticFields, name, dependency)
		if class.Nested && !static {
			_, own := vm.lookupFieldInMapWithOptions(class.Fields, name, dependency)
			for _, outer := range lexicalOuterClasses(runtimeClassName(class)) {
				if own || means.bound {
					break
				}
				if around, ok := vm.lookupClass(outer); ok {
					_, means.bound = vm.lookupFieldInMapWithOptions(around.StaticFields, name, dependency)
				}
			}
		}
		means.inherited = (static || means.bound) && vm.inheritsReceiver(class, name)
	}
	if vm.enclosingStatics == nil {
		vm.enclosingStatics = make(map[enclosingStaticKey]enclosingStatic)
	}
	vm.enclosingStatics[key] = means
	return means
}

// hidesInstanceField reports a plain name in the code of class that means a
// static of the class itself or of one around it, although the object can have
// a field of that name from a subclass. A write goes where the read goes.
//
// NATIVE internal/apextest/testdata/conformance/inherited_name_shadowing/org.tsv compound, writeInst, dInstField, dInstWrite, nInstField istest 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/lexical_inner_name/org.tsv WishLexWriteTest istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) hidesInstanceField(class, name string) bool {
	if class != "" {
		if entry, ok := vm.lookupClass(class); ok {
			if _, ok := vm.lookupClassStaticField(&entry, name, vm.currentMethod.Dependency); ok {
				return true
			}
		}
	}
	return vm.bindsToEnclosingStatic(name)
}

// callsInheritedField reports the one place where such a name does not mean the
// static: at the start of what stands before a method call, name.method() or
// name.field.method(), instance code takes the member that its class inherits.
// (name).method(), name?.method(), name[0].method(), name.field and a write take
// the static.
//
// The nearest base class with the name counts, also when the field is private.
// A base class inside the same outer class that does not declare the name sees
// the static itself. An initializer keeps the static, because in Glade the
// fields of the base class have no value yet when it runs.
//
// NATIVE internal/apextest/testdata/conformance/inherited_name_shadowing/org.tsv nInstCall, dInstCall, dInstListCall, r* against nInstField, nInstWhole, nInstWrite, dInstParen, dInstSafeCall, dInstField saved 50.0, 62.0, 67.0, 68.0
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

// startsAtInheritedField asks callsInheritedField about a call as it is written,
// name.method or name.field.method. Name.class and Name.Inner.class are types,
// whatever else has the name.
func (vm *VM) startsAtInheritedField(callee string) bool {
	root, _, dotted := strings.Cut(callee, ".")
	return dotted && lastIndexLower(callee, ".class.") < 0 && vm.callsInheritedField(root)
}

// boundCallee writes this in front of a call that starts at an inherited field.
func (vm *VM) boundCallee(callee string) string {
	root, _, dotted := strings.Cut(callee, ".")
	if !dotted {
		return callee
	}
	if this, instance := vm.Globals["this"]; !instance || this.Kind != ValueObject {
		return callee
	}
	if _, local := vm.lookupGlobalName(root); local || !vm.startsAtInheritedField(callee) {
		return callee
	}
	return "this." + callee
}
