package vm

import (
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

// earlierFieldName is the local field that a prefixed name of a record write or
// read means before API 50.
func (vm *VM) earlierFieldName(typeName, field string) string {
	if vm.newRefusals() || vm.Org == nil || !storage.IsNamespacedCustomFieldName(field) {
		return field
	}
	if _, definition, ok := vm.sObjectDefinitionForRead(typeName); ok {
		if name, found := storage.ResolveFieldName(definition.ForEarlierCallers(), vm.Org.Namespace, field); found {
			return name
		}
	}
	return field
}

// earlierQueriedFieldsInclude reports a query before API 50 that asked for
// field under a declared package's prefix: it read the local one.
func (vm *VM) earlierQueriedFieldsInclude(selected Value, definition storage.ObjectDefinition, field string) bool {
	if vm.newRefusals() {
		return false
	}
	return slices.ContainsFunc(vm.Org.Metadata.DeclaredPackages, func(prefix string) bool {
		name := prefix + "__" + field
		// A field of the package itself is another field.
		for declared := range definition.Fields {
			if strings.EqualFold(declared, name) {
				return false
			}
		}
		return queriedSObjectFieldsMapIncludes(selected, name)
	})
}

// The collection refusals of Glade 0.5.4, for code saved before API 50.

// newRefusals reports whether a refusal added after Glade 0.5.4 applies to the
// code that is running.
func (vm *VM) newRefusals() bool {
	return apexversion.NewRefusalsApply(savedSourceAPIVersion(vm.currentMethod.SavedAPIVersion, vm.currentMethod.APIVersion))
}

// childNameVersion is the version in the key of a kept child relationship. Code
// saved before API 50 runs as 50.0 but keeps the names of Glade 0.5.4.
func (vm *VM) childNameVersion() string {
	if vm.newRefusals() {
		return vm.currentSourceAPIVersion()
	}
	return vm.currentSourceAPIVersion() + " earlier"
}

// differentCastKeys are the captured pairs of other key and member types that no
// cast brings together, in either direction where both were asked.
//
// NATIVE internal/apextest/testdata/conformance/collection_after_a_cast/org.tsv istest 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/one_collection_many_holders/org.tsv HolSet* istest 45.0, 50.0, 62.0, 67.0, 68.0
var differentCastKeys = map[[2]string]bool{
	{"Id", "String"}:    true,
	{"String", "Id"}:    true,
	{"Integer", "Long"}: true,
}

// differentCastKey reports keys of a Map or members of a Set that no cast brings
// together. Unlike values they never widen to Object, and a record's type does
// not widen to SObject.
//
// NATIVE internal/apextest/testdata/conformance/map_key_instanceof/org.tsv istest, anonymous 50.0, 65.0, 67.0, 68.0
func (vm *VM) differentCastKey(from, to string) bool {
	from = canonicalApexScalarType(vm.resolveAssignableTargetType(from))
	to = canonicalApexScalarType(vm.resolveAssignableTargetType(to))
	switch {
	case to == "Object":
		return from != "Object"
	case strings.EqualFold(to, "SObject") && vm.concreteRecordElement(from):
		return true
	}
	return differentCastKeys[[2]string{from, to}] || vm.differentClasses(from, to)
}

// differentClasses reports two classes or enums of the project. A type that was
// noted elsewhere has no name of its outer class, so equal last names say nothing.
//
// NATIVE internal/apextest/testdata/conformance/collection_conversions/org.tsv castObjectSetSub anonymous 50.0, 62.0, 67.0, 68.0
func (vm *VM) differentClasses(from, to string) bool {
	if strings.EqualFold(from[strings.LastIndexByte(from, '.')+1:], to[strings.LastIndexByte(to, '.')+1:]) {
		return false
	}
	for _, name := range [2]string{from, to} {
		if resolved := vm.resolveTypeNameInCurrentExecutionContext(name); resolved != "" {
			name = resolved
		}
		if class, ok := vm.lookupClass(name); !ok || class.PlatformType {
			return false
		}
	}
	return true
}

// differentNestedType reports collections inside a collection that no cast brings
// together: their keys and members differ, or Object is seen as something else.
//
// NATIVE internal/apextest/testdata/conformance/collection_conversions/org.tsv castObjectNestedSet, castObjectNestedObject anonymous 50.0, 62.0, 67.0, 68.0
func (vm *VM) differentNestedType(from, to string) bool {
	if isMapType(from) && isMapType(to) {
		fromKey, fromValue, fromOK := mapTypeArgs(from)
		toKey, toValue, toOK := mapTypeArgs(to)
		return fromOK && toOK && (vm.differentCastKey(fromKey, toKey) || vm.narrowerCastValue(fromValue, toValue) || vm.differentNestedType(fromValue, toValue))
	}
	base := collectionBase(from)
	if base != collectionBase(to) || base != "Set" && base != "List" {
		return false
	}
	fromMember, fromOK := collectionElementType(from)
	toMember, toOK := collectionElementType(to)
	if !fromOK || !toOK {
		return false
	}
	if base == "Set" && vm.differentCastKey(fromMember, toMember) {
		return true
	}
	return canonicalApexScalarType(fromMember) == "Object" && canonicalApexScalarType(toMember) != "Object" || vm.differentNestedType(fromMember, toMember)
}

// collectionCastError refuses the captured casts of a collection to a type that
// is not a wider view of the one it was made with. Other pairs keep the
// conversion they had, and so do other keys when the operand is declared as a
// collection itself: Salesforce refuses that when the class is saved, and no
// answer at run time is its own.
//
// NATIVE internal/apextest/testdata/conformance/collection_conversions/org.tsv castSet, castMap, castValueRecordAccount anonymous 50.0, 62.0, 67.0, 68.0
func (vm *VM) earlierCollectionCastError(typeName string, value Value, operand *ir.Expr) error {
	// 0.5.4 refused a List<Object> made as such cast to String or Integer
	// elements, also in code saved before 50, which it ran at 50.
	if value.Kind == ValueList && collectionBase(value.Type) == "List" && collectionBase(typeName) == "List" && runtimeValueTypeName(value) == "List<ANY>" {
		source, _ := collectionElementType(value.Type)
		made, known := collectionElementType(value.Runtime)
		target, _ := collectionElementType(typeName)
		if strings.EqualFold(source, "Object") && (!known || strings.EqualFold(made, "Object")) && (strings.EqualFold(target, "String") || strings.EqualFold(target, "Integer")) {
			return newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type List<ANY> to %s", vm.typeExceptionDisplayName(typeName)))
		}
	}
	made, keys, values := madeCollectionType(value), false, false
	switch {
	case value.Kind == ValueSet && collectionBase(typeName) == "Set" && collectionBase(made) == "Set":
		from, fromOK := collectionElementType(made)
		to, toOK := collectionElementType(typeName)
		keys = fromOK && toOK && (vm.differentCastKey(from, to) || vm.differentNestedType(from, to))
	case value.Kind == ValueList && collectionBase(typeName) == "List" && collectionBase(made) == "List":
		from, fromOK := collectionElementType(made)
		to, toOK := collectionElementType(typeName)
		keys = fromOK && toOK && vm.differentNestedType(from, to)
	case value.Kind == ValueMap && isMapType(typeName) && isMapType(made):
		fromKey, fromValue, fromOK := mapTypeArgs(made)
		toKey, toValue, toOK := mapTypeArgs(typeName)
		keys = fromOK && toOK && (vm.differentCastKey(fromKey, toKey) || vm.differentNestedType(fromValue, toValue))
		values = fromOK && toOK && vm.narrowerCastValue(fromValue, toValue)
	}
	if !keys && !values || keys && operand != nil && vm.declaredAsCollection(operand) {
		return nil
	}
	return newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", vm.madeTypeName(made), vm.typeExceptionDisplayName(typeName)))
}

func (vm *VM) declaredAsCollection(operand *ir.Expr) bool {
	declared := vm.declaredType(operand, runningLocals{vm})
	return isMapType(declared) || collectionBase(declared) == "Set" || collectionBase(declared) == "List"
}

func (vm *VM) narrowerCastValue(from, to string) bool {
	from, to = vm.resolveAssignableTargetType(from), vm.resolveAssignableTargetType(to)
	if canonicalApexScalarType(from) == "Object" {
		return canonicalApexScalarType(to) == "Integer"
	}
	return strings.EqualFold(canonicalRuntimePlatformType(from), "SObject") && vm.concreteRecordElement(to)
}

// wrongValueForMadeType reports a value that a wider view takes and the type
// the collection was made with does not.
func wrongValueForMadeType(made, view string, value Value) bool {
	if canonicalApexScalarType(made) != "Integer" {
		return false
	}
	switch canonicalApexScalarType(view) {
	case "Long":
		return value.Kind == ValueInt && isLongIntValue(value)
	case "Object":
		return value.Kind == ValueString
	}
	return false
}

// recordOfAnotherType reports a record that a collection made for one type of
// record does not hold.
func (vm *VM) recordOfAnotherType(made string, value Value) bool {
	if value.Kind != ValueObject || value.classInstance || !vm.concreteRecordElement(made) {
		return false
	}
	record := runtimeObjectType(value)
	return vm.concreteRecordElement(record) && !sObjectTypeNamespaceEquivalent(record, made) && !vm.typeAssignableTo(record, made)
}

// wrongForMade is the one check of every way to write into a List or Map that is
// seen as a wider type: it reports a value that the view takes and the type the
// collection was made with does not. The view converts first: the only row of a
// query is a record there. A conversion that fails is no answer of this check,
// the write runs it again and reports the error as its own.
//
// NATIVE internal/apextest/testdata/conformance/release_review_rows/org.tsv RvwC1*, RvwC2*, RvwC3* istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) wrongForMade(made, view string, value Value) bool {
	if wrongValueForMadeType(made, view, value) {
		return true
	}
	if value.Kind == ValueNull || !vm.concreteRecordElement(made) {
		return false
	}
	if value.Kind == ValueList && vm.isSObjectLikeType(view) {
		row, err := vm.coerceAssignable(view, value)
		if err != nil {
			return false
		}
		value = row
	}
	if value.Kind != ValueObject {
		return true
	}
	if vm.recordOfAnotherType(made, value) {
		return true
	}
	// Only a view as Object takes something that is no record.
	name := runtimeObjectType(value)
	return strings.EqualFold(view, "Object") && name != "" && !strings.EqualFold(name, "SObject") &&
		(value.classInstance || !vm.isSObjectLikeType(name)) && !vm.typeAssignableTo(name, made)
}
