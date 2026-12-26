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
		return vm.typeExceptionSourceName(typeName)
	}
	for i, arg := range args {
		args[i] = vm.madeTypeName(typeExceptionAnyName(arg))
	}
	return base + "<" + strings.Join(args, ",") + ">"
}

// differentCastKeys are the captured pairs of key and member types that no cast
// brings together, in either direction where both were asked.
//
// NATIVE internal/apextest/testdata/conformance/collection_after_a_cast/org.tsv istest 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/one_collection_many_holders/org.tsv HolSet* istest 45.0, 50.0, 62.0, 67.0, 68.0
var differentCastKeys = map[[2]string]bool{
	{"Id", "String"}:      true,
	{"String", "Id"}:      true,
	{"Integer", "Long"}:   true,
	{"Integer", "Object"}: true,
	{"String", "Object"}:  true,
}

func (vm *VM) differentCastKey(from, to string) bool {
	return differentCastKeys[[2]string{canonicalApexScalarType(vm.resolveAssignableTargetType(from)), canonicalApexScalarType(vm.resolveAssignableTargetType(to))}]
}

// collectionCastError refuses the captured casts of a Map or Set to a type that
// is not a wider view of the one it was made with. Other pairs keep the
// conversion they had, and so do other keys when the operand is declared as a
// Map or Set itself: Salesforce refuses that when the class is saved, and no
// answer at run time is its own.
//
// NATIVE internal/apextest/testdata/conformance/collection_conversions/org.tsv castSet, castMap, castValueRecordAccount anonymous 50.0, 62.0, 67.0, 68.0
func (vm *VM) collectionCastError(typeName string, value Value, operand *ir.Expr) error {
	made, keys, values := madeCollectionType(value), false, false
	switch {
	case value.Kind == ValueSet && collectionBase(typeName) == "Set" && collectionBase(made) == "Set":
		from, fromOK := collectionElementType(made)
		to, toOK := collectionElementType(typeName)
		keys = fromOK && toOK && vm.differentCastKey(from, to)
	case value.Kind == ValueMap && isMapType(typeName) && isMapType(made):
		fromKey, fromValue, fromOK := mapTypeArgs(made)
		toKey, toValue, toOK := mapTypeArgs(typeName)
		keys = fromOK && toOK && vm.differentCastKey(fromKey, toKey)
		values = fromOK && toOK && vm.narrowerCastValue(fromValue, toValue)
	}
	if !keys && !values || keys && operand != nil && vm.declaredAsMapOrSet(operand) {
		return nil
	}
	return newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", vm.madeTypeName(made), vm.typeExceptionDisplayName(typeName)))
}

func (vm *VM) declaredAsMapOrSet(operand *ir.Expr) bool {
	declared := vm.declaredType(operand, runningLocals{vm})
	return isMapType(declared) || collectionBase(declared) == "Set"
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
	refused := wrongValueForMadeType(madeValue, viewValue, value) || vm.recordOfAnotherType(madeValue, value) ||
		value.Kind == ValueString && !strings.EqualFold(value.Type, "Id") && strings.EqualFold(viewValue, "Object") && vm.concreteRecordElement(madeValue)
	if !refused {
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
		if _, err := vm.coerceCollectionElement(mutationType, value); err != nil || wrongValueForMadeType(to, view, value) {
			return newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception adding all %s to %s", vm.madeTypeName(madeCollectionType(added)), vm.typeDisplayName(typeExceptionAnyName(mutationType))))
		}
	}
	return nil
}

// putAllError refuses a Map of any record that is put into a Map a cast shows as
// one, but that was made for one type of record. It asks the types of the two,
// not the records. A Map of Objects is refused as a whole when one of its values
// is a record of another type.
//
// NATIVE internal/apextest/testdata/conformance/widened_collection_copies/org.tsv WccMapTest.putAll, WccMapTest.putAllAccounts, WccMoreTest.putAllNarrow istest 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/collections_seen_through_another_type/org.tsv CollectionT.mapPutAll istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) putAllError(receiver, added Value) error {
	_, to, ok := mapTypeArgs(receiver.Runtime)
	from := madeCollectionType(added)
	_, fromValue, fromOK := mapTypeArgs(from)
	if !ok || !fromOK || len(added.Coll.GetMap()) == 0 || !vm.concreteRecordElement(to) {
		return nil
	}
	refused := strings.EqualFold(canonicalRuntimePlatformType(fromValue), "SObject")
	if !refused && strings.EqualFold(fromValue, "Object") {
		for _, value := range added.Coll.GetMap() {
			refused = refused || vm.recordOfAnotherType(to, value)
		}
	}
	if !refused {
		return nil
	}
	return newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception putting all %s into %s", vm.madeTypeName(from), vm.typeDisplayName(typeExceptionAnyName(receiver.Runtime))))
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
