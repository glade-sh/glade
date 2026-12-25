package vm

import (
	"strings"
)

// classNames holds what registration works out once about the names of a class.
// Every copy of the class shares it.
type classNames struct {
	// runtime is runtimeClassName of name and namespace. A class that was
	// renamed since does not use it.
	name, namespace, runtime string
	// instance and static find the declared fields by name in any case. They
	// hold map keys only, never a field's value: static values change, and a
	// VM that writes one gives the class a map of its own with the same keys.
	instance, static fieldNames
}

// fieldNames is nil-keyed when a name is not ASCII. Such a class, and a map
// whose size no longer is count, is walked.
type fieldNames struct {
	count int
	keys  map[string]fieldKey
}

type fieldKey struct {
	key string
	// several: more than one entry answers to the name, and the walk has to
	// choose between them.
	several bool
}

func newClassNames(class *Class) *classNames {
	return &classNames{
		name: class.Name, namespace: class.Namespace, runtime: runtimeClassName(*class),
		instance: newFieldNames(class.Fields), static: newFieldNames(class.StaticFields),
	}
}

// runtimeName is runtimeClassName(*class) without the copy and the look-up.
func (class *Class) runtimeName() string {
	if names := class.names; names != nil && names.name == class.Name && names.namespace == class.Namespace {
		return names.runtime
	}
	return runtimeClassName(*class)
}

func newFieldNames(fields map[string]Field) fieldNames {
	names := fieldNames{count: len(fields), keys: make(map[string]fieldKey, len(fields))}
	add := func(name, key string) {
		name = asciiLower(name)
		if held, ok := names.keys[name]; ok && held.key != key {
			names.keys[name] = fieldKey{several: true}
			return
		}
		names.keys[name] = fieldKey{key: key}
	}
	for key := range fields {
		name := strings.TrimSpace(fields[key].Name)
		if !isASCII(key) || !isASCII(name) {
			return fieldNames{}
		}
		add(key, key)
		add(name, key)
	}
	return names
}

func (vm *VM) lookupClassField(class *Class, fieldName string, preferDependency bool) (Field, bool) {
	if class.names == nil {
		return vm.lookupFieldInMapWithOptions(class.Fields, fieldName, preferDependency)
	}
	return vm.lookupNamedField(&class.names.instance, class.Fields, fieldName, preferDependency)
}

func (vm *VM) lookupClassStaticField(class *Class, fieldName string, preferDependency bool) (Field, bool) {
	if class.names == nil {
		return vm.lookupFieldInMapWithOptions(class.StaticFields, fieldName, preferDependency)
	}
	return vm.lookupNamedField(&class.names.static, class.StaticFields, fieldName, preferDependency)
}

// lookupNamedField answers as lookupFieldInMapWithOptions does. The walk
// copies every field of the class on its way; this copies the one it returns.
func (vm *VM) lookupNamedField(names *fieldNames, fields map[string]Field, fieldName string, preferDependency bool) (Field, bool) {
	requested := strings.TrimSpace(fieldName)
	var buf asciiLowerBuffer
	if names.keys == nil || names.count != len(fields) || len(requested) > len(buf) || !isASCII(requested) {
		return vm.lookupFieldInMapWithOptions(fields, fieldName, preferDependency)
	}
	held, known := names.keys[string(asciiLowerInto(buf[:0], requested))]
	if known && held.several {
		return vm.lookupFieldInMapWithOptions(fields, fieldName, preferDependency)
	}
	field, found := Field{}, false
	if known {
		field, found = fields[held.key]
		if !found { // Another key took the place of this one.
			return vm.lookupFieldInMapWithOptions(fields, fieldName, preferDependency)
		}
		if field.Name == "" {
			field.Name = held.key
		}
		field.StorageName = held.key
	}
	if typeContextVerify {
		again, ok := vm.lookupFieldInMapWithOptions(fields, fieldName, preferDependency)
		if ok != found || again.Name != field.Name || again.StorageName != field.StorageName {
			panic(verificationFault("field names: " + requested + " is " + again.StorageName + ", was " + field.StorageName))
		}
	}
	return field, found
}
