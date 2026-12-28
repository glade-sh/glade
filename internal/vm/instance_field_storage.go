package vm

import "strings"

const inheritedInstanceFieldStoragePrefix = "__glade_instance_field:"

func isInheritedInstanceFieldStorage(name string) bool {
	return strings.HasPrefix(name, inheritedInstanceFieldStoragePrefix)
}

func plainInstanceField(field Field) bool {
	// Manually registered properties can carry accessor metadata without the
	// Property flag set. Preserve their existing backing-value behavior too.
	return !field.Static && !field.Property && field.Getter == nil && field.Setter == nil && !field.HasGetter && !field.HasSetter
}

// A retained source property has its own backing value just like a retained
// plain field. Unbound properties preserve their existing aliases.
func sourcePropertyStorageName(field Field, fallback string) string {
	if !field.Static && isInheritedInstanceFieldStorage(field.StorageName) {
		return field.StorageName
	}
	if !field.Static && field.Property && field.SourceUnit != "" && field.StorageName != "" {
		return field.StorageName
	}
	return fallback
}

// ownFieldSlot returns the slot of a field that owner declares under name. The
// platform keeps the text of setMessage and of new X('text') in the slot
// "message" of an exception. A field or property that an exception class
// declares with that name is another variable.
// NATIVE final and other members named message of an exception internal/apextest/testdata/conformance/exception-own-message/org.tsv
func ownFieldSlot(owner, name string) string {
	if strings.EqualFold(name, "message") && owner != "" && isExceptionType(owner) {
		return inheritedInstanceFieldStoragePrefix + owner + ":" + name // spelled as declared
	}
	return name
}

// declaredFieldValue reads the field that owner declares under name for code
// that reflects over the fields of an object, such as JSON. Only the own
// message of an exception class lives in another slot there.
// NATIVE JSON of an exception's own message internal/apextest/testdata/conformance/exception-own-message-json/org.tsv
func declaredFieldValue(object Value, owner string, field Field, name string) (string, Value, bool) {
	if slot := ownFieldSlot(owner, name); !field.Static && slot != name {
		value, ok := object.Fields[slot]
		return field.Name, value, ok
	}
	return objectFieldValue(object, name)
}

// Hidden plain fields retain slots belonging to their declaring class.
func (vm *VM) instanceFieldStorageName(receiverType, owner string, field Field) string {
	name := field.StorageName
	if name == "" {
		name = field.Name
	}
	if !field.Static {
		name = ownFieldSlot(owner, name)
	}
	if !plainInstanceField(field) || owner == "" || name == "" || strings.EqualFold(receiverType, owner) {
		return name
	}
	ctx := vm.typeContextHere()
	if ctx == nil {
		return vm.instanceFieldSlot(receiverType, owner, name)
	}
	slot := fieldSlot{receiverType, owner, name}
	if held, ok := ctx.scope.slots[slot]; ok && !typeContextVerify {
		return held
	}
	return remember(vm, ctx, &ctx.scope.slots, slot, vm.instanceFieldSlot(receiverType, owner, name))
}

// instanceFieldSlot walks from the receiver's class to the owner. A plain field
// of the same name on the way hides the owner's, which then has its own slot.
func (vm *VM) instanceFieldSlot(receiverType, owner, name string) string {
	hidden := false
	for receiverType != "" {
		class, ok := vm.lookupClass(receiverType)
		if !ok {
			break
		}
		if strings.EqualFold(class.runtimeName(), owner) {
			if hidden {
				return inheritedInstanceFieldStoragePrefix + owner + ":" + name
			}
			return name
		}
		// Field names hide each other regardless of capitalization.
		// NATIVE internal/apextest/testdata/conformance/inherited_name_shadowing/org.tsv:86-101,186-189
		if declared, ok := vm.lookupClassField(&class, name, class.Dependency); ok && plainInstanceField(declared) {
			hidden = true
		}
		receiverType = vm.resolvedSuperClassName(class)
	}
	return name
}

// Initialization, reads and writes must choose the same slot. A private
// field can already have a lexical slot when its name is also hidden.
// NATIVE field_and_method_owners/org.tsv:2-9 bothPrivate and fields
func (vm *VM) objectFieldSlot(object Value, owner string, field Field) string {
	name := field.StorageName
	if name == "" {
		name = field.Name
	}
	if lexical := vm.lexicalInstanceFieldStorageName(object, owner, field, name); isLexicalInstanceFieldStorage(lexical) {
		return lexical
	}
	return vm.instanceFieldStorageName(runtimeObjectType(object), owner, field)
}

// Preserve the spelling of an existing alias unless the declaration
// selects its own storage.
func (vm *VM) fieldWriteSlot(object Value, owner string, field Field, alias string) string {
	slot := vm.objectFieldSlot(object, owner, field)
	if isInheritedInstanceFieldStorage(slot) || isLexicalInstanceFieldStorage(slot) || plainInstanceField(field) && slot != field.Name {
		return slot
	}
	return alias
}

func (vm *VM) instanceFieldValue(object Value, owner string, field Field) (string, Value, bool) {
	name := vm.objectFieldSlot(object, owner, field)
	if isInheritedInstanceFieldStorage(name) || isLexicalInstanceFieldStorage(name) {
		if value, ok := object.Fields[name]; ok {
			return name, value, true
		}
		// A declaration's missing slot must not fall back to the more-derived
		// field through case-insensitive or namespace alias lookup.
		return name, defaultValue(field.Type, field.InitialValue), true
	}
	if field.Name != "" && !plainInstanceField(field) {
		name = field.Name
	}
	return objectFieldValue(object, sourcePropertyStorageName(field, name))
}
