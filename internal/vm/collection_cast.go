package vm

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/overload"
)

// A collection keeps the type it was made with. A variable of a wider type
// holds the same collection, so a cast makes no new one: the keys of a Map and
// the members of a Set need the same type, the values of a Map may only be seen
// as something wider, and what is stored has to fit the type it was made with.

// madeCollectionType is the type a collection was made with, also when it is
// seen as a wider one.
func madeCollectionType(value Value) string {
	if notesMadeType(value) {
		return value.Runtime
	}
	return value.Type
}

// notesMadeType reports a collection whose Runtime is the type it was made
// with. Any other Runtime of a collection names the platform source it reads.
func notesMadeType(value Value) bool {
	switch value.Kind {
	case ValueMap:
		return isMapType(value.Runtime)
	case ValueList:
		return collectionBase(value.Runtime) == "List"
	case ValueSet:
		return collectionBase(value.Runtime) == "Set"
	}
	return false
}

// readsPlatformSource reports a collection that answers from a platform source.
// One that only notes its made type is as ordinary as any other.
func readsPlatformSource(value Value) bool {
	return value.Runtime != "" && !notesMadeType(value)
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

// A cast changes the view, even if the collection has no entries to inspect.
// NATIVE internal/apextest/testdata/conformance/collection_conversions/org.tsv:510-717 anonymous 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/map_key_instanceof/org.tsv:2-17 anonymous, istest 50.0, 65.0, 67.0, 68.0
func (vm *VM) collectionCastError(typeName string, value Value, operand *ir.Expr) error {
	if !vm.newRefusals() {
		return vm.earlierCollectionCastError(typeName, value, operand)
	}
	switch value.Kind {
	case ValueMap:
		if !isMapType(typeName) {
			return nil
		}
	case ValueList:
		if collectionBase(typeName) != "List" {
			return nil
		}
	case ValueSet:
		if collectionBase(typeName) != "Set" {
			return nil
		}
	default:
		return nil
	}
	made := madeCollectionType(value)
	if !vm.refusedCollection(made, typeName, overload.RuntimeCast) {
		// Raw and platform Map arguments may be unknown to the nominal
		// checker. Keep the existing unrelated-type check for those Maps.
		if value.Kind != ValueMap || !isMapType(made) || vm.typeAssignableTo(made, typeName) || vm.typeAssignableTo(typeName, made) {
			return nil
		}
	} else if value.Kind == ValueList {
		// An untyped list can still supply JSON objects to a typed list.
		// The ordinary conversion checks each object.
		from, _ := collectionElementType(made)
		to, _ := collectionElementType(typeName)
		if strings.EqualFold(from, "Object") && !overload.Primitive(to) && vm.isJSONTypedObjectTarget(to) {
			return nil
		}
	}
	return newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", vm.madeTypeName(made), vm.typeExceptionDisplayName(typeName)))
}

// Test the payload before converting it. Assignment alone does not prove a
// store exception. Unobserved pairs keep the ordinary conversion.
// NATIVE collection_after_a_cast/org.tsv:30-41,54-61 istest 50,62,67,68
// NATIVE widened_collection_copies/org.tsv:2-13 istest 50,62,67,68
// NATIVE collections_seen_through_another_type/org.tsv:2-37 istest 50,62,67,68
func (vm *VM) storeConflict(made, view string, value Value) bool {
	if value.Kind == ValueNull || made == "" || strings.EqualFold(made, "Object") {
		return false
	}
	switch {
	case strings.EqualFold(made, "Integer"):
		return isLongIntValue(value) || value.Kind == ValueDecimal && !isFloatBackedDecimal(value) || value.Kind == ValueString && value.Type == ""
	case strings.EqualFold(made, "String"):
		return value.Kind == ValueInt && !isLongIntValue(value)
	case strings.ContainsAny(made, "<[") || !vm.concreteRecordElement(made):
		return false
	}
	if value.Kind == ValueList && vm.isSObjectLikeType(view) {
		row, err := vm.coerceAssignable(view, value)
		if err != nil || row.Kind == ValueNull {
			return false
		}
		value = row
	}
	if value.Kind != ValueObject {
		return true
	}
	from := runtimeObjectType(value)
	if vm.concreteRecordElement(from) && !value.classInstance {
		return !sObjectTypeNamespaceEquivalent(from, made) && !vm.typeAssignableTo(from, made)
	}
	return strings.EqualFold(view, "Object") && from != "" && !strings.EqualFold(from, "SObject") && !vm.typeAssignableTo(from, made)
}

// A nested receiver can have a declared view without changing its Type.
func collectionViewType(v Value) string {
	if v.Static != "" {
		if v.Kind == ValueMap {
			if _, _, ok := mapTypeArgs(v.Static); ok {
				return v.Static
			}
		} else if _, ok := collectionElementType(v.Static); ok {
			return v.Static
		}
	}
	return v.Type
}

func collectionMemberType(kind ValueKind, typ string) string {
	if kind == ValueMap {
		_, member, _ := mapTypeArgs(typ)
		return member
	}
	member, _ := collectionElementType(typ)
	return member
}

func (vm *VM) collectionReadType(receiver Value) string {
	member := collectionMemberType(receiver.Kind, collectionViewType(receiver))
	if member == "" {
		return ""
	}
	return vm.resolveTypeNameInClass(vm.currentClass, member)
}

func (vm *VM) collectionReadValue(receiver, value Value) Value {
	return readMember(vm.collectionReadType(receiver), value, expressionRead)
}

// A list or iterator converts text on read. A loop binds its own variable.
// NATIVE collection_id_members/org.tsv:50-65,78-101
func (vm *VM) readSequenceMember(member string, value Value) (Value, error) {
	if value.Kind == ValueString && strings.EqualFold(member, "Id") {
		id, err := vm.coerceStringToID(value)
		if err != nil {
			return Null, err
		}
		value = id
	} else if strings.EqualFold(member, "String") {
		if text, ok := typedIDValueText(value); ok {
			value = String(displayIDText(text))
		}
	}
	return readMember(member, value, expressionRead), nil
}

// An Integer assignment yields the operand even when the slot widens it.
// NATIVE collection_views_last/org.tsv:546-553,562-569,578-585,594-601 istest 50,62,67,68
func indexedAssignmentResult(receiver Value, args []Value) Value {
	stored := receiver.Coll.GetList()[int(args[0].Int)]
	rhs := args[1]
	if rhs.Kind == ValueInt && !isLongIntValue(rhs) && stored.Kind == ValueDecimal && !isFloatBackedDecimal(stored) {
		return rhs
	}
	return stored
}

type memberRead uint8

const (
	expressionRead memberRead = iota
	bindingRead
)

// Promote the returned copy, never the shared slot. A bulk transfer
// reads the slot in the destination type. In particular addAll into
// List<Object> preserves an Integer that d[0] would widen to Decimal.
// NATIVE collection_views/org.tsv:106-113,202-209 istest 50,62,67,68
// NATIVE collection_views_more/org.tsv:954-969,986-1177,1186-1193 istest 50,62,67,68
func readMember(member string, value Value, use memberRead) Value {
	if use == expressionRead {
		value.keepList()
	}
	if member == "" {
		return value
	}
	if value.numericOrigin == 0 {
		switch value.Kind {
		case ValueInt:
			switch {
			case strings.EqualFold(member, "Long"):
				value.Type = "Long"
			case strings.EqualFold(member, "Decimal"):
				n := value.Int
				value = Value{Kind: ValueDecimal, Decimal: float64(n), Runtime: "Decimal"}
				// A Long may exceed the exact integer range of float64.
				if n > 1<<53 || n < -(1<<53) {
					value.Text = strconv.FormatInt(n, 10)
				}
			case strings.EqualFold(member, "Double"):
				value = Value{Kind: ValueDecimal, Decimal: float64(value.Int), Runtime: "Double"}
			}
		case ValueDecimal:
			if strings.EqualFold(member, "Double") && !isFloatBackedDecimal(value) {
				value = decimalAsDouble(value)
			} else if strings.EqualFold(member, "Decimal") && isFloatBackedDecimal(value) {
				if decimal, err := decimalFromDouble(value.Decimal); err == nil {
					value = decimal
				}
			}
		}
	}
	// A loop variable or parameter supplies its own declaration. Keeping
	// the source declaration would hide a wider view of a nested list.
	if use == expressionRead {
		value.Static = member
		if value.Kind == ValueNull {
			value.Type = member
		}
	}
	return value
}

// The declaration may belong to an outer collection. Keep it separate from
// the allocation, even when the receiver has never been assigned to a local.
type memberWrite struct {
	kind                    ValueKind
	made, member, view, key string
}

func writeTo(receiver Value) memberWrite {
	made, seen := madeCollectionType(receiver), collectionViewType(receiver)
	w := memberWrite{kind: receiver.Kind, made: made}
	if receiver.Kind == ValueMap {
		w.key, w.member, _ = mapTypeArgs(made)
	} else {
		w.member, _ = collectionElementType(made)
	}
	w.view = w.member
	if !strings.EqualFold(seen, made) {
		if view := collectionMemberType(receiver.Kind, seen); view != "" {
			w.view = view
		}
	}
	return w
}

type writeMode uint8

const (
	singleWrite writeMode = iota
	bulkWrite
	initialWrite
	reorderWrite
)

// prepare is the only conversion before publication. A sort merely moves
// existing slots. A constructor has no prior allocation to check.
func (w memberWrite) prepare(vm *VM, value Value, mode writeMode, source *Value) (Value, error) {
	if w.member == "" || mode == reorderWrite {
		return value, nil
	}
	// A single text write converts to the allocated Id before publication.
	// A Map bulk copy still uses the view's value type.
	// NATIVE collection_views/org.tsv:450-457,466-481,498-513,522-537 istest 50,62,67,68
	if mode == singleWrite && (w.kind == ValueList || w.kind == ValueMap) &&
		strings.EqualFold(w.member, "Id") && strings.EqualFold(runtimeValueTypeName(value), "String") {
		return vm.coerceAssignable(w.member, value)
	}
	widened := !strings.EqualFold(w.member, w.view)
	target := w.member
	if mode != initialWrite {
		check := widened || w.kind == ValueMap && value.Kind == ValueObject && !value.classInstance
		if mode == bulkWrite && w.kind == ValueList && source.Kind != ValueList {
			check = false
		}
		if check && vm.storeConflict(w.member, w.view, value) && (vm.newRefusals() || vm.wrongForMade(w.member, w.view, value)) {
			return Null, w.refusal(vm, value, source)
		}
		if w.kind == ValueMap && widened {
			// Keep the view's conversion for unobserved pairs.
			target = w.view
			if isNumeric(value) {
				from := valueTypeName(value)
				if strings.EqualFold(from, w.member) || numericView(from, w.member) {
					target = w.member
				}
			}
		}
	}
	// A literal converts every Double. Single writes accept NaN, and
	// addAll copies non-finite Doubles without a scalar conversion.
	// NATIVE collection_views_last/org.tsv:258-337,346-545 istest 50,62,67,68
	if isFloatBackedDecimal(value) && value.numericOrigin == 0 && strings.EqualFold(target, "Decimal") {
		nan := math.IsNaN(value.Decimal)
		if mode == singleWrite && (w.kind == ValueList || w.kind == ValueMap) && nan {
			return value, nil
		}
		if mode == bulkWrite && w.kind == ValueList && source.Kind == ValueList && (nan || math.IsInf(value.Decimal, 0)) {
			return value, nil
		}
		return decimalFromDouble(value.Decimal)
	}
	if (mode == bulkWrite || mode == initialWrite) && isNumeric(value) && value.numericOrigin == 0 &&
		numericView(numericOperandType(value), target) {
		return readMember(target, value, bindingRead), nil
	}
	if w.kind == ValueMap && strings.EqualFold(target, "String") && strings.EqualFold(value.Type, "Id") {
		if text, ok := typedIDValueText(value); ok {
			return String(displayIDText(text)), nil
		}
	}
	if w.kind == ValueList && vm.iteratorObjectImplementationCast(target, value) {
		value.Static = target
		return value, nil
	}
	item, err := vm.coerceAssignable(target, value)
	if err == nil || mode == initialWrite || w.kind != ValueList {
		return item, err
	}
	// Singleton conversion fails before a slot can be written.
	// NATIVE collection_views_more/org.tsv:1202-1297 istest 50,62,67,68
	if isApexException(err, "QueryException") {
		return Null, err
	}
	// NATIVE one_collection_many_holders/org.tsv:37-41 istest 45,50,62,67,68
	if strings.EqualFold(w.member, "Id") && strings.EqualFold(w.view, "String") {
		return Null, err
	}
	return Null, w.refusal(vm, value, source)
}

func (w memberWrite) refusal(vm *VM, value Value, source *Value) error {
	if source != nil && (source.Kind == ValueList || source.Kind == ValueMap) {
		from := vm.madeTypeName(madeCollectionType(*source))
		if w.kind == ValueMap {
			return newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception putting all %s into %s", from, vm.typeDisplayName(typeExceptionAnyName(w.made))))
		}
		return newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception adding all %s to %s", from, vm.madeTypeName(w.made)))
	}
	if w.kind == ValueMap {
		return newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception putting %s into %s", runtimeValueTypeName(value), vm.typeDisplayName(typeExceptionAnyName(w.made))))
	}
	return vm.collectionStoreException(w.made, value)
}

func (w memberWrite) items(vm *VM, values []Value, mode writeMode, source *Value) ([]Value, error) {
	pending := make([]Value, len(values))
	if mode == bulkWrite && w.kind == ValueList && len(values) > 0 && source.Kind == ValueList {
		from, _ := collectionElementType(madeCollectionType(*source))
		// A typed text source is validated in full before the copy.
		// NATIVE collection_id_members/org.tsv:14-29,50-65
		toID := strings.EqualFold(w.member, "Id")
		if toID && strings.EqualFold(from, "String") {
			for _, value := range values {
				if _, err := vm.coerceAssignable("Id", value); err != nil {
					return nil, err
				}
			}
			copy(pending, values)
			return pending, nil
		}
		// The first generic slot checks compatibility. A boxed string
		// already fits an Id list, even when its text is not a valid Id.
		// NATIVE collection_edits/org.tsv:18-21,70-81,94-97,106-113
		// NATIVE collection_member_identity/org.tsv:2-17
		// NATIVE collection_id_members/org.tsv:14-29,58-65,78-89
		if !strings.EqualFold(w.member, w.view) &&
			(strings.EqualFold(from, "Object") || strings.EqualFold(from, "SObject")) {
			if !toID || values[0].Kind != ValueString {
				if _, err := w.prepare(vm, values[0], mode, source); err != nil {
					return nil, err
				}
			}
			copy(pending, values)
			return pending, nil
		}
	}
	for i, v := range values {
		item, err := w.prepare(vm, v, mode, source)
		if err != nil {
			return nil, err
		}
		pending[i] = item
	}
	return pending, nil
}

func (w memberWrite) entry(vm *VM, key, value Value, mode writeMode, source *Value) (Value, Value, error) {
	if w.key == "" {
		return key, value, nil
	}
	k, err := vm.coerceAssignable(w.key, key)
	if err != nil {
		return Null, Null, fmt.Errorf("key: %w", err)
	}
	item, err := w.prepare(vm, value, mode, source)
	if err != nil {
		return Null, Null, err
	}
	return k, item, nil
}

// putAll checks the source allocation before copying even an empty map.
// NATIVE widened_collection_copies/org.tsv:2-9 and collection_edits/org.tsv:82-97,114-117
func (w memberWrite) checkSource(vm *VM, source Value) error {
	// Before 50.0 an empty Map is put as it is.
	if !strings.EqualFold(w.view, w.member) && (len(source.Coll.GetMap()) != 0 || vm.newRefusals()) {
		_, from, _ := mapTypeArgs(madeCollectionType(source))
		from = canonicalRuntimePlatformType(from)
		if strings.EqualFold(from, "Object") && !strings.EqualFold(w.member, "Object") && vm.newRefusals() ||
			strings.EqualFold(from, "SObject") && vm.concreteRecordElement(w.member) {
			return w.refusal(vm, Null, &source)
		}
	}
	return nil
}

// The values form a new List with the Map's allocated value type.
// NATIVE internal/apextest/testdata/conformance/widened_collection_copies/org.tsv:14-17 istest 50,62,67,68
func mapValuesList(receiver Value) Value {
	out := List()
	for _, key := range orderedValueMapKeys(receiver) {
		out.SetList(append(out.Coll.GetList(), receiver.Coll.GetMap()[key]))
	}
	if _, valueType, ok := mapTypeArgs(madeCollectionType(receiver)); ok {
		out.Type = "List<" + valueType + ">"
		if strings.EqualFold(valueType, "SObject") {
			out.listOrigin = genericMapValues
		}
		if _, view, ok := mapTypeArgs(collectionViewType(receiver)); ok && !strings.EqualFold(valueType, view) {
			out = seenAs("List<"+view+">", out)
		}
	}
	return out
}

// textListSeenAsIDs reports a List<String> that a cast shows as a List<Id>. Its
// texts are checked when read as Ids.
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
