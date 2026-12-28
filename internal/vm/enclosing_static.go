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
// the static itself. This also applies to an initializer. Whether
// the inherited field has a value depends on constructor order.
//
// NATIVE internal/apextest/testdata/conformance/inherited_name_shadowing/org.tsv nInstCall, dInstCall, dInstListCall, r* against nInstField, nInstWhole, nInstWrite, dInstParen, dInstSafeCall, dInstField saved 50.0, 62.0, 67.0, 68.0
func (vm *VM) callsInheritedField(name string) bool {
	return vm.enclosingStatic(name).inherited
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
	if strings.EqualFold(root, "System") {
		if canonical, ok := canonicalBuiltinStaticCall(callee); ok && strings.HasPrefix(canonical, "System.assert") {
			return false
		}
	}
	return dotted && lastIndexLower(callee, ".class.") < 0 && vm.callsInheritedField(root)
}

// A bare platform call can name a field of the class that wrote it. A field
// without that method leaves the platform call alone.
func (vm *VM) callsOwnField(className, callee string, arity int) bool {
	root, member, dotted := strings.Cut(callee, ".")
	if !dotted || strings.Contains(member, ".") {
		return false
	}
	switch strings.ToLower(root) {
	case "json", "math", "encodingutil", "type":
	default:
		return false
	}
	class, ok := vm.classEntry(className)
	if !ok {
		return false
	}
	field, ok := vm.lookupClassField(&class, root, vm.currentMethod.Dependency)
	if !ok || field.Static {
		return false
	}
	if _, builtin := canonicalBuiltinStaticCall(callee); !builtin {
		return false
	}
	receiver := vm.resolveTypeNameInClass(className, field.Type)
	_, found, overloaded := vm.resolveInstanceMethodByArity(receiver, member, arity)
	return found || overloaded
}

// boundCallee makes the receiver explicit before static call normalization.
func (vm *VM) boundCallee(callee string, arity int) string {
	root, _, dotted := strings.Cut(callee, ".")
	if !dotted {
		return callee
	}
	if this, instance := vm.Globals["this"]; !instance || this.Kind != ValueObject {
		return callee
	}
	if !vm.startsAtInheritedField(callee) && !vm.callsOwnField(vm.codeClass(), callee, arity) {
		return callee
	}
	if _, local := vm.lookupGlobalName(root); local {
		return callee
	}
	return "this." + callee
}

// A nested class can see a static inherited by an enclosing class.
func (vm *VM) inheritedStaticOwner(owner string) bool {
	context := vm.codeClass()
	if owner == "" || strings.EqualFold(context, owner) {
		return false
	}
	for ; context != ""; context = dottedOuterName(context) {
		if !strings.EqualFold(owner, context) && vm.isSubclass(context, owner) {
			return true
		}
	}
	return false
}

// A call in an instance method uses the variable inherited by that class.
// Static code and a nested caller can still name the type.
// NATIVE qualified_members/org.tsv:2-5 and inherited-static-names-type/org.tsv.
func (vm *VM) callsTypeBeforeInheritedStatic(owner string) bool {
	return vm.inheritedStaticOwner(owner) &&
		(vm.currentMethod.IsStatic || !vm.isSubclass(vm.codeClass(), owner))
}

// Reads, writes and collection access must pick the same root. A qualified
// class field or schema token wins over an inherited static variable.
// NATIVE inherited-static-names-type/org.tsv:142-157,190-229 and schema_paths/org.tsv:2-21.
func (vm *VM) staticPathRoot(parts []string) (Field, string, bool) {
	field, owner, found := vm.lookupStaticFieldForReceiver(vm.currentClass, parts[0], vm.currentMethod.Dependency)
	if !found || len(parts) < 2 || !vm.inheritedStaticOwner(owner) {
		return field, owner, found
	}
	if vm.lexicalSourceClass(parts[0]) {
		if _, _, ok := vm.lookupStaticFieldForReceiver(parts[0], parts[1], vm.currentMethod.Dependency); ok {
			return Field{}, "", false
		}
	} else if vm.inheritedSchemaPath(parts, owner) {
		return Field{}, "", false
	}
	return field, owner, true
}

// A dotted receiver of a call made from instance code starts at the inherited
// field even where the same path, read, starts at a type.
func (vm *VM) staticPathRootFor(parts []string, call bool) (Field, string, bool) {
	field, owner, ok := vm.staticPathRoot(parts)
	if ok || !call || vm.currentMethod.IsStatic || vm.currentClass == "" {
		return field, owner, ok
	}
	inherited, declaring, found := vm.lookupStaticFieldForReceiver(vm.currentClass, parts[0], vm.currentMethod.Dependency)
	if found && vm.isSubclass(vm.codeClass(), declaring) {
		return inherited, declaring, true
	}
	return field, owner, false
}

// An explicit field holder also names a token in instance code. A bare
// relationship path can still be a read through the inherited variable.
func (vm *VM) inheritedSchemaPath(parts []string, owner string) bool {
	if _, ok := vm.lookupSObjectTypeToken(parts[:2]); ok {
		return true
	}
	if len(parts) == 2 {
		if !vm.callsTypeBeforeInheritedStatic(owner) {
			return false
		}
	} else if !strings.EqualFold(parts[1], "Fields") && !strings.EqualFold(parts[1], "Field") {
		return false
	}
	_, ok := vm.lookupSObjectFieldToken(parts)
	return ok
}

// A superclass static does not hide a type used in a qualified read or
// write. A call from instance code still uses the inherited receiver.
// A nested class sees its enclosing class's own statics, not inherited ones.
// NATIVE inherited-static-names-type/org.tsv InhStatCall, RooConst, RooNestCall, UpWrite
func (vm *VM) typeBeforeInheritedStatic(name, owner string, call bool) bool {
	class := vm.codeClass()
	if class == "" || strings.EqualFold(class, owner) {
		return false
	}
	if vm.isSubclass(class, owner) {
		if call && !vm.currentMethod.IsStatic {
			return false
		}
	} else {
		inherited := false
		for _, outer := range lexicalOuterClasses(class) {
			if strings.EqualFold(outer, owner) {
				return false
			}
			if vm.isSubclass(outer, owner) {
				inherited = true
				break
			}
		}
		if !inherited {
			return false
		}
	}
	_, known := vm.lookupClass(name)
	_, system := canonicalSystemNamespaceType(name)
	return known || system || vm.isSObjectType(name) || isBuiltinTypeName(name)
}
