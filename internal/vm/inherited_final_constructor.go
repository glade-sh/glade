package vm

import (
	"strings"
)

// finalFieldWrite rejects a second write to a final field or property, from
// any class: in a constructor, an initializer block, a static block, another
// property's accessor, or after a field initializer. A stored null counts as unset. The error escapes Apex
// catch(Exception) like final-local rebinding. Changing an element of a final
// collection stores the same reference back and is not a second write.
// A static field's own initializer is always the first write: native rejects an
// earlier one as a forward reference. An initializer block of a derived class
// runs before the initializer of an inherited field, which is then the second
// write. A property's own accessors write it freely,
// and a write that runs a setter body is a call, not a write to the field.
// NATIVE final field writes testdata/conformance/increment-final-fields/org.tsv
func (vm *VM) finalFieldWrite(field Field, owner string, object, stored, value Value, rebind bool) error {
	if !rebind || !methodHasModifier(field.Modifiers, "final") ||
		stored.Kind == ValueNull || stored.Kind == "" || stored.Ref != 0 && stored.Ref == value.Ref {
		return nil
	}
	if field.Setter != nil || vm.isCurrentGetter(field.Getter) {
		return nil
	}
	if _, target, found := strings.Cut(vm.currentMethod.Name, "field_init>."); found && object.Ref == 0 && strings.EqualFold(target, field.Name) {
		return nil
	}
	if object.Ref == 0 && vm.rerunFinalStatics[finalStaticKey(owner, field)] {
		delete(vm.rerunFinalStatics, finalStaticKey(owner, field))
		return nil
	}
	if vm.runsTwoSourceCopies(object, owner) {
		return nil
	}
	return &RuntimeError{Type: "System.FinalException", Message: "Final variable has already been initialized"}
}

// runsTwoSourceCopies reports whether object, or the class owner for a static
// field, runs the bodies of two source copies on one set of fields. A project
// and its dependency can hold the same class; the copies are merged and both
// run, and each copy of a constructor runs its base constructor again. An org
// holds one copy, so a repeated write there is not one that Salesforce sees.
func (vm *VM) runsTwoSourceCopies(object Value, owner string) bool {
	if object.Ref == 0 {
		class, ok := vm.lookupClass(owner)
		return ok && mixedSourceCopies(class.StaticInitializers)
	}
	seen := map[string]bool{}
	for name := runtimeObjectType(object); name != "" && !seen[name]; {
		seen[name] = true
		class, ok := vm.lookupClass(name)
		if !ok {
			return false
		}
		if mixedSourceCopies(class.Constructors) || mixedSourceCopies(class.InstanceInitializers) {
			return true
		}
		name = vm.resolvedSuperClassName(class)
	}
	return false
}

func mixedSourceCopies(bodies []Method) bool {
	for _, body := range bodies {
		if body.Dependency != bodies[0].Dependency || body.SourceUnit != bodies[0].SourceUnit {
			return true
		}
	}
	return false
}

// storedOwnField returns what owner's own declaration of a field holds. A
// field of the same name in a derived class has its own slot, so a base
// initializer or constructor does not see the derived value.
func (vm *VM) storedOwnField(object Value, owner string, field Field, name string) Value {
	if slot := vm.instanceFieldStorageName(runtimeObjectType(object), owner, field); isInheritedInstanceFieldStorage(slot) {
		return object.Fields[slot]
	}
	_, stored, _ := objectFieldValue(object, name)
	return stored
}

// unsetFinalStatics clears the final static fields that static code fills
// before that code runs. A test transaction can initialize a class again, and
// the values of the earlier run are not a first write of the new one. A
// property with a getter body keeps its value, which the getter may have
// filled; its next write counts as the first. One with a setter body is not
// checked.
func (vm *VM) unsetFinalStatics(class Class) {
	if len(class.StaticInitializers) == 0 {
		return
	}
	owner := runtimeClassName(class)
	for _, name := range orderedFieldNames(class.StaticFields, class.StaticFieldOrder) {
		field := class.StaticFields[name]
		if field.Value.Kind == ValueNull || field.Value.Kind == "" || !methodHasModifier(field.Modifiers, "final") ||
			field.Setter != nil ||
			field.InitialValue.Kind != ValueNull && field.InitialValue.Kind != "" {
			continue
		}
		if field.Getter != nil {
			if vm.rerunFinalStatics == nil {
				vm.rerunFinalStatics = map[string]bool{}
			}
			vm.rerunFinalStatics[finalStaticKey(owner, field)] = true
			continue
		}
		current, ok := vm.classEntry(owner)
		if !ok {
			return
		}
		vm.writeStaticFieldValue(owner, name, current, field, defaultValue(field.Type, field.InitialValue))
	}
}

func finalStaticKey(owner string, field Field) string {
	return strings.ToLower(owner + "." + field.Name)
}
