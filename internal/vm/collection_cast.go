package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

// A collection keeps the type it was made with. A variable of a wider type
// holds the same collection, so a cast makes no new one: the keys of a Map and
// the members of a Set need the same type, the values of a Map may only be seen
// as something wider, and what is stored has to fit the type it was made with.

// madeCollectionType is the type a collection was made with, also when it is
// seen as a wider one.
func madeCollectionType(value Value) string {
	switch {
	case value.Kind == ValueMap && isMapType(value.Runtime),
		value.Kind == ValueList && collectionBase(value.Runtime) == "List",
		value.Kind == ValueSet && collectionBase(value.Runtime) == "Set":
		return value.Runtime
	}
	return value.Type
}

// keepMadeMapType notes the type of a Map that is about to be held as one of
// wider values, a Map<Id, Contract> as a Map<Id, SObject>. A List does the same
// where it is assigned.
func (v *Value) keepMadeMapType(heldKey, heldValue string) {
	if v.Runtime != "" || !strings.EqualFold(heldValue, "SObject") && !strings.EqualFold(heldValue, "Object") {
		return
	}
	if key, value, ok := mapTypeArgs(v.Type); ok && strings.EqualFold(key, heldKey) && !strings.EqualFold(value, heldValue) {
		v.Runtime = v.Type
	}
}

// madeTypeName is the name of a made type in the text of an exception. A map that
// Type.forName made has the name of its record with the Schema prefix, which the
// text leaves out.
func (vm *VM) madeTypeName(typeName string) string {
	if record, ok := vm.explicitSchemaRecordType(typeName); ok {
		return vm.sObjectTypeDisplayName(record)
	}
	base := collectionBase(typeName)
	if isMapType(typeName) {
		base = "Map"
	}
	args, ok := genericTypeArgs(typeName)
	if !ok || base == "" {
		return vm.madeClassName(typeName)
	}
	for i, arg := range args {
		args[i] = vm.madeTypeName(typeExceptionAnyName(arg))
	}
	return base + "<" + strings.Join(args, ",") + ">"
}

// madeClassName is the full name of a class or enum that a made type names as the
// code that made it did, without its outer class.
//
// NATIVE internal/apextest/testdata/conformance/map_key_instanceof/org.tsv MkiSetT, MkiMapT istest 50.0, 65.0, 67.0, 68.0
func (vm *VM) madeClassName(typeName string) string {
	nested := vm.resolveNestedTypeNameInCurrentExecutionContext(typeName)
	if nested == "" && !strings.Contains(typeName, ".") && !vm.inTopLevelAnonymousSource() {
		if _, top := vm.lookupClass(typeName); !top {
			nested, _ = vm.resolveUniqueNestedTypeName(typeName)
		}
	}
	if class, ok := vm.lookupClass(nested); ok && nested != "" && !class.PlatformType {
		return vm.classTypeToken(class)
	}
	return vm.typeExceptionSourceName(typeName)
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
func (vm *VM) collectionCastError(typeName string, value Value, operand *ir.Expr) error {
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

// listStoreError refuses a value that add, set or an assignment to an index
// writes through a wider view of a List. mutationType is the type of the List
// that the write asks.
func (vm *VM) listStoreError(mutationType string, receiver, value Value) error {
	if mutationType == receiver.Type {
		return nil
	}
	made, _ := collectionElementType(mutationType)
	view, _ := collectionElementType(receiver.Type)
	if !vm.wrongForMade(made, view, value) {
		return nil
	}
	return vm.collectionStoreException(mutationType, value)
}

// listMadeItem is value as the type a List was made with has it.
func (vm *VM) listMadeItem(mutationType string, receiver, value Value) (Value, error) {
	item, err := vm.coerceCollectionElement(mutationType, value)
	if err == nil {
		return item, nil
	}
	made, _ := collectionElementType(mutationType)
	view, _ := collectionElementType(receiver.Type)
	if canonicalApexScalarType(made) == "Id" && canonicalApexScalarType(view) == "String" {
		// The text is read as an Id, as the list was made for them.
		// NATIVE internal/apextest/testdata/conformance/one_collection_many_holders/org.tsv HolListIdAsTextWrongT.run istest 45.0, 50.0, 62.0, 67.0, 68.0
		return Null, err
	}
	return Null, vm.collectionStoreException(mutationType, value)
}

// mapStoreError refuses a value put through a wider view of a Map, also of a
// clone and of a Map that became wider without a cast.
//
// NATIVE internal/apextest/testdata/conformance/widened_collection_copies/org.tsv WccMapTest istest 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/collections_seen_through_another_type/org.tsv CollectionT.mapPutContact, mapPutText istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) mapStoreError(receiver, value Value) error {
	made := madeCollectionType(receiver)
	// Nearly every put ends here, without taking the type apart.
	if value.Kind != ValueObject || value.classInstance {
		if made == receiver.Type {
			return nil
		}
	} else if comma := strings.LastIndexByte(made, ','); comma >= 0 && strings.HasSuffix(made, ">") {
		last := strings.TrimSpace(made[comma+1 : len(made)-1])
		if strings.EqualFold(last, "SObject") || strings.EqualFold(last, runtimeObjectType(value)) {
			return nil
		}
	}
	_, madeValue, ok := mapTypeArgs(made)
	if !ok {
		return nil
	}
	_, viewValue, _ := mapTypeArgs(receiver.Type)
	if !vm.wrongForMade(madeValue, viewValue, value) {
		return nil
	}
	return newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception putting %s into %s", runtimeValueTypeName(value), vm.typeDisplayName(typeExceptionAnyName(made))))
}

// addAllError refuses a List as a whole when one of its values does not fit the
// type the receiver was made with. Of the types of the added list only those are
// listed that a captured row has; the others keep the answer for one value.
//
// NATIVE internal/apextest/testdata/conformance/widened_collection_copies/org.tsv WccListTest, WccMoreTest istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) addAllError(mutationType string, receiver, added Value) error {
	to, _ := collectionElementType(mutationType)
	view, _ := collectionElementType(receiver.Type)
	from, ok := collectionElementType(madeCollectionType(added))
	if !ok || receiver.Kind != ValueList || added.Kind != ValueList {
		return nil
	}
	switch from, to := canonicalApexScalarType(from), canonicalApexScalarType(to); {
	case from == "Long" && to == "Integer", from == "Object" && to == "String",
		strings.EqualFold(from, "SObject") && vm.concreteRecordElement(to):
	default:
		return nil
	}
	for _, value := range added.Coll.GetList() {
		if _, err := vm.coerceCollectionElement(mutationType, value); err != nil || vm.wrongForMade(to, view, value) {
			return newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception adding all %s to %s", vm.madeTypeName(madeCollectionType(added)), vm.typeDisplayName(typeExceptionAnyName(mutationType))))
		}
	}
	return nil
}

// putAllError refuses a Map of any record that is put into a Map that is seen as
// one, but that was made for one type of record. It asks the types of the two,
// not the records. Every other Map is refused as a whole when one of its values
// does not fit.
//
// NATIVE internal/apextest/testdata/conformance/widened_collection_copies/org.tsv WccMapTest.putAll, WccMapTest.putAllAccounts, WccMoreTest.putAllNarrow istest 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/collections_seen_through_another_type/org.tsv CollectionT.mapPutAll istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) putAllError(receiver, added Value) error {
	made, from := madeCollectionType(receiver), madeCollectionType(added)
	_, to, ok := mapTypeArgs(made)
	_, fromValue, fromOK := mapTypeArgs(from)
	if !ok || !fromOK || len(added.Coll.GetMap()) == 0 || strings.EqualFold(fromValue, to) {
		return nil
	}
	// A variable of a wider type can hold the Map under the type it was made with.
	seen := receiver.Type
	if seen == made && isMapType(receiver.Static) {
		seen = receiver.Static
	}
	_, view, _ := mapTypeArgs(seen)
	if strings.EqualFold(view, to) {
		return nil
	}
	refused := strings.EqualFold(canonicalRuntimePlatformType(fromValue), "SObject") && vm.concreteRecordElement(to)
	for _, value := range added.Coll.GetMap() {
		if refused {
			break
		}
		refused = vm.wrongForMade(to, view, value)
	}
	if !refused {
		return nil
	}
	return newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception putting all %s into %s", vm.madeTypeName(from), vm.typeDisplayName(typeExceptionAnyName(made))))
}

// textListSeenAsIDs reports a List<String> that a cast shows as a List<Id>. Its
// texts are not checked.
//
// NATIVE internal/apextest/testdata/conformance/one_collection_many_holders/org.tsv HolListNoIdAsIdT.run istest 45.0, 50.0, 62.0, 67.0, 68.0
func (vm *VM) textListSeenAsIDs(typeName string, value Value) bool {
	made, target := madeCollectionType(value), vm.resolveAssignableTargetType(typeName)
	from, fromOK := collectionElementType(made)
	to, toOK := collectionElementType(target)
	return value.Kind == ValueList && collectionBase(made) == "List" && collectionBase(target) == "List" && fromOK && toOK &&
		canonicalApexScalarType(from) == "String" && canonicalApexScalarType(to) == "Id"
}

// seenAs is the same collection under another type.
func seenAs(typeName string, value Value) Value {
	if value.Runtime == "" {
		value.Runtime = value.Type
	}
	value.Type = typeName
	return value
}
