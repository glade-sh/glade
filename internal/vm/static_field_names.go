package vm

import (
	"maps"
	"strings"
)

// staticFieldNames holds the folded "namespace\x00name" of every static field
// of a class table. A call on a lower-case name that nothing else resolves
// asks each class of the current namespace for a static field of that name.
// In a project of thousands of classes almost every such search is in vain,
// and this set ends it at once. It may name a field that is gone; the search
// decides then. It must not miss one, so every write that can add a field to a
// class reports it here.
//
// It also holds "\x01name" for every property with a getter, static or not. A
// namespace never starts with that byte. Lazy classes are not listed: they are
// platform classes, whose properties run no Apex.
type staticFieldNames map[string]struct{}

// verifyStaticFieldNames, set by the package tests, repeats the search after
// every answer of the set.
var verifyStaticFieldNames bool

func staticFieldNameKey(namespace, name string) string {
	return strings.ToLower(namespace) + "\x00" + strings.ToLower(strings.TrimSpace(name))
}

func (names staticFieldNames) add(class Class) {
	for key, field := range class.StaticFields {
		names[staticFieldNameKey(class.Namespace, key)] = struct{}{}
		if field.Name != "" && field.Name != key {
			names[staticFieldNameKey(class.Namespace, field.Name)] = struct{}{}
		}
	}
	for _, fields := range []map[string]Field{class.StaticFields, class.Fields} {
		for key, field := range fields {
			if field.Getter == nil {
				continue
			}
			names["\x01"+strings.ToLower(key)] = struct{}{}
			if field.Name != "" && field.Name != key {
				names["\x01"+strings.ToLower(field.Name)] = struct{}{}
			}
		}
	}
}

func hasGetter(fields map[string]Field) bool {
	for _, field := range fields {
		if field.Getter != nil {
			return true
		}
	}
	return false
}

// hasGetterNamed tells whether a class may have a property of this name with a
// getter.
func (vm *VM) hasGetterNamed(name string) bool {
	if vm.staticNames == nil {
		vm.staticNames = vm.listStaticFieldNames()
	}
	var buffer [64]byte
	key := append(buffer[:0], 1)
	for i := range len(name) {
		c := name[i]
		if c >= 0x80 {
			return true
		}
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		key = append(key, c)
	}
	_, ok := vm.staticNames[string(key)]
	if !ok {
		_, ok = vm.staticNamesAdded[string(key)]
	}
	if !ok && verifyStaticFieldNames && !vm.getterNameChecked(string(key)) {
		for _, class := range vm.classEntriesNoLazy() {
			for _, fields := range []map[string]Field{class.StaticFields, class.Fields} {
				if field, found := vm.lookupFieldInMapWithOptions(fields, name, false); found && field.Getter != nil {
					panic("static field names: getter " + class.Name + "." + name + " is not listed")
				}
			}
		}
	}
	return ok
}

// getterNameChecked keeps the verification to one look at the classes for each
// name, until one is added. A loop over a list asks for the same names again.
func (vm *VM) getterNameChecked(key string) bool {
	if vm.getterNamesChecked == nil || vm.getterNamesClasses != len(vm.Classes) {
		vm.getterNamesChecked, vm.getterNamesClasses = make(map[string]struct{}), len(vm.Classes)
	}
	_, done := vm.getterNamesChecked[key]
	vm.getterNamesChecked[key] = struct{}{}
	return done
}

// noteStaticFieldNames records the fields of a class written after the set was
// taken, or after the class table was frozen for clones that share one.
func (vm *VM) noteStaticFieldNames(class Class) {
	vm.getterNamesChecked = nil
	if len(class.StaticFields) == 0 && !hasGetter(class.Fields) || vm.staticNames == nil && vm.frozenClassLookup == nil {
		return // The set is still to be built and will list the class.
	}
	added := staticFieldNames{}
	added.add(class)
	for key := range added {
		_, known := vm.staticNames[key]
		if !known {
			_, known = vm.staticNamesAdded[key]
		}
		if known {
			delete(added, key)
		}
	}
	if len(added) == 0 {
		return
	}
	// Clones share the map, so a new one takes its place.
	maps.Copy(added, vm.staticNamesAdded)
	vm.staticNamesAdded = added
}

// resetStaticFieldNames forgets the set when the class table is frozen again.
func (vm *VM) resetStaticFieldNames() { vm.staticNames, vm.staticNamesAdded = nil, nil }

// lacksNamespaceStaticField reports that no class of a namespace has a static
// field of this name.
func (vm *VM) lacksNamespaceStaticField(namespace, fieldName string) bool {
	for i := range len(fieldName) {
		if fieldName[i] >= 0x80 {
			return false // The search folds more than ToLower does.
		}
	}
	if vm.staticNames == nil {
		vm.staticNames = vm.listStaticFieldNames()
	}
	key := staticFieldNameKey(namespace, fieldName)
	if _, ok := vm.staticNames[key]; ok {
		return false
	}
	_, ok := vm.staticNamesAdded[key]
	return !ok
}

// listStaticFieldNames returns the set of this class table. Clones of a frozen
// table share one. The machine that builds it may hold classes of its own,
// which only adds names.
func (vm *VM) listStaticFieldNames() staticFieldNames {
	frozen := vm.frozenClassLookup
	if frozen != nil {
		if names := frozen.staticNames.Load(); names != nil {
			return *names
		}
	}
	names := staticFieldNames{}
	for _, class := range vm.classEntriesNoLazy() {
		names.add(class)
	}
	if frozen != nil && !frozen.staticNames.CompareAndSwap(nil, &names) {
		return *frozen.staticNames.Load()
	}
	return names
}
