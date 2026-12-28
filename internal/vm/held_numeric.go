package vm

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

// Reading the value of ++ or -- on a class field reached through an index or a
// call (l[0].count, m.get(k).count) confuses the native interpreter's stack.
// The numeric slot that receives the value holds the receiver object instead,
// and a postfix form also damages the field. Which of these happens depends on
// the field's position among the object's instance fields. This file models the
// three kinds of value that result:
//
//   - a held object: the receiver itself, whose Static is the slot's numeric type;
//   - an overwritten Integer, Long or Double field: the text java/lang/T;
//   - a broken Decimal field: still a number, but no longer displayable.
//
// Every consumer below follows a native row; the fault numbers identify the
// failing interpreter operation. Separate native runs can report other numbers.
//
// NATIVE field positions testdata/conformance/increment-field-positions/org.tsv
// NATIVE consumers of each value testdata/conformance/increment-held-values/org.tsv

const overwrittenNumberPrefix = "java/lang/"

type numericSlotFaults struct {
	use     int32 // the value is used as its own type, or widened to Long or Double
	decimal int32 // the value is widened to Decimal; zero reports Illegal arguments
}

var numericSlots = map[string]numericSlotFaults{
	"Integer": {use: -585252652},
	"Long":    {use: 1725407226, decimal: 308452842},
	"Double":  {use: -336072401, decimal: -1945708838},
	"Decimal": {},
}

// numericSlotRank orders the types by widening.
var numericSlotRank = map[string]int{"Integer": 1, "Long": 2, "Double": 3, "Decimal": 4}

// numericSlotType names the numeric type of a slot that holds no number, or "".
func numericSlotType(value Value) string {
	switch value.Kind {
	case ValueObject:
		if value.Static == "" || strings.EqualFold(value.Static, value.Type) {
			return ""
		}
		typ := canonicalApexScalarType(value.Static)
		if _, ok := numericSlotRank[typ]; ok {
			return typ
		}
	case ValueString:
		if value.numericOrigin == overwrittenNumberOrigin && canonicalApexScalarType(value.Static) != "Object" {
			return strings.TrimPrefix(value.Text, overwrittenNumberPrefix)
		}
	}
	return ""
}

// numericSlotStandIn is a number of the slot's declared type. Overload lookup
// uses it, because the held object only fails once the call is chosen.
func numericSlotStandIn(slot string) Value {
	value := Int(0)
	if slot == "Double" || slot == "Decimal" {
		value = Decimal(0)
	}
	value.Static, value.Runtime = slot, slot
	return value
}

func brokenDecimal(value Value) bool {
	return value.Kind == ValueDecimal && value.numericOrigin == brokenDecimalOrigin
}

func numericOperandType(value Value) string {
	switch {
	case value.Kind == ValueInt && isLongIntValue(value):
		return "Long"
	case value.Kind == ValueInt:
		return "Integer"
	case value.Kind == ValueDecimal && isFloatBackedDecimal(value):
		return "Double"
	case value.Kind == ValueDecimal:
		return "Decimal"
	}
	return numericSlotType(value)
}

// numericSlotFault is an interpreter fault. SOAP reports only its category.
func numericSlotFault(cause int32) error {
	fault := incrementPlatformFault(cause).(*RuntimeError)
	category := "Internal Salesforce.com Error"
	fault.exceptionMessage = &category
	return fault
}

func decimalSlotError(cause int32) error {
	return newExceptionError("System.UnexpectedException", fmt.Sprintf("Salesforce System Error: %d-%d (%d) (%d)", rand.Int32(), 1+rand.Int32N(9_999_999), cause, cause))
}

func numericSlotIllegalArguments() error {
	return newExceptionError("System.UnexpectedException", "Illegal arguments")
}

// numericSlotUseError is the failure of reading an Integer, Long or Double
// slot as a value of the wanted type.
func numericSlotUseError(slot, want string) error {
	if want != "Decimal" {
		return numericSlotFault(numericSlots[slot].use)
	}
	if cause := numericSlots[slot].decimal; cause != 0 {
		return numericSlotFault(cause)
	}
	return numericSlotIllegalArguments()
}

var decimalSlotOperators = map[string]int32{"+": -1946161702, "-": -2071925150, "*": 66964814, "/": -1964181747}

func numericComparison(op string) bool {
	switch op {
	case "==", "!=", "<", ">", "<=", ">=":
		return true
	}
	return false
}

func numericSlotBinary(op string, left, right Value) (Value, bool, error) {
	if brokenDecimal(right) && numericComparison(op) && numericOperandType(left) != "" {
		return Null, true, incrementPlatformFault(-1899426822)
	}
	leftSlot, rightSlot := numericSlotType(left), numericSlotType(right)
	if leftSlot == "" && rightSlot == "" {
		return Null, false, nil
	}
	if canonicalApexScalarType(left.Static) == "Object" || canonicalApexScalarType(right.Static) == "Object" {
		return Null, false, nil
	}
	leftType, rightType := numericOperandType(left), numericOperandType(right)
	if leftType == "" || rightType == "" {
		return Null, false, nil
	}
	want := leftType
	if numericSlotRank[rightType] > numericSlotRank[want] {
		want = rightType
	}
	comparison := numericComparison(op)
	switch op {
	case "==", "!=", "<", ">", "<=", ">=", "+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>", ">>>":
	default:
		return Null, false, nil
	}
	for _, slot := range []string{leftSlot, rightSlot} {
		if slot != "" && slot != "Decimal" && (want == "Decimal" || !comparison || op != "==" && op != "!=" || want != "Double") {
			return Null, true, numericSlotUseError(slot, want)
		}
	}
	if want == "Decimal" {
		if !comparison {
			return Null, true, decimalSlotError(decimalSlotOperators[op])
		}
		if rightSlot == "Decimal" {
			return Null, true, numericSlotIllegalArguments()
		}
		return Null, true, decimalSlotError(-1299811289)
	}
	// Double equality compares the held references.
	same := leftSlot != "" && leftSlot == rightSlot && left.Kind == right.Kind && left.Ref == right.Ref
	return Bool(same == (op == "==")), true, nil
}

func numericSlotUnary(op string, value Value) (bool, error) {
	slot := numericSlotType(value)
	switch {
	case slot == "" || op == "!":
		return false, nil
	case slot == "Decimal":
		return true, decimalSlotError(1771679988)
	}
	return true, numericSlotFault(numericSlots[slot].use)
}

// localConstantIncrementFault covers i = i + 1, i += 1 and i++ on an Integer
// local: one interpreter instruction, with its own failure.
func (vm *VM) localConstantIncrementFault(inst ir.Instruction) error {
	expr := inst.Expr
	if expr.Kind != ir.ExprBinary || expr.Operator != "+" || expr.Left.Kind != ir.ExprVariable || expr.Right.Kind != ir.ExprLiteral || !strings.EqualFold(expr.Left.Name, inst.Name) {
		return nil
	}
	name, ok := vm.lookupGlobalName(inst.Name)
	if !ok || numericSlotType(vm.Globals[name]) != "Integer" {
		return nil
	}
	if constant, err := parseLiteral(expr.Right.Value); err != nil || numericOperandType(constant) != "Integer" {
		return nil
	}
	return numericSlotFault(1139494793)
}

// coerceNumericSlot converts a slot's value for a target of another type.
func (vm *VM) coerceNumericSlot(typeName string, value Value) (Value, bool, error) {
	slot := numericSlotType(value)
	if slot == "" {
		return value, false, nil
	}
	switch target := canonicalApexScalarType(vm.resolveAssignableTargetType(typeName)); target {
	case slot:
		return value, true, nil
	case "Object":
		value.Static = target
		return value, true, nil
	default:
		if numericSlotRank[target] > numericSlotRank[slot] {
			return Null, true, numericSlotUseError(slot, target)
		}
	}
	return value, false, nil
}

var decimalSlotMethods = map[string]int32{
	"abs": -920558170, "divide": -1964181747, "doublevalue": 991525258, "format": -968427352, "intvalue": 402088358,
	"longvalue": 376797351, "pow": 874334909, "precision": 1591887954, "round": -1192345597, "scale": 2077832711,
	"setscale": -49771608, "striptrailingzeros": -946134900, "toplainstring": -201054509,
}

func numericSlotMember(receiver Value, method string) (bool, error) {
	switch slot := numericSlotType(receiver); slot {
	case "":
		return false, nil
	case "Decimal":
		if cause, ok := decimalSlotMethods[strings.ToLower(method)]; ok {
			return true, decimalSlotError(cause)
		}
	}
	return true, numericSlotIllegalArguments()
}

var decimalSlotMath = map[string]int32{"Math.max": 1067325155, "Math.min": -1370574131, "Math.abs": 739597823}

// brokenDecimalCastError is the failure of hashing, comparing or displaying a
// broken Decimal as an Object.
func brokenDecimalCastError() error {
	const holder = "common.apex.runtime.bytecode.SFDCApexBasicInterpretableClass$BigDecimalByteCodeObjectInstance"
	return newExceptionError("System.UnexpectedException", fmt.Sprintf("class %s cannot be cast to class java.lang.Long (%s is in unnamed module of loader org.eclipse.osgi.internal.loader.EquinoxClassLoader @54dcbb9f; java.lang.Long is in module java.base of loader 'bootstrap')", holder, holder))
}

var brokenDecimalCalls = map[string]int32{
	"System.assertEquals": -1542390046, "System.assertNotEquals": -1542390046, "Assert.areEqual": -1542390046, "Assert.areNotEqual": -1542390046,
	"System.hashCode": -1542390046, "Double.valueOf": -1899426822, "JSON.serialize": 1376239059,
}

// numericSlotStaticCall fails the platform calls that cannot read a slot or a
// broken Decimal. Math functions return an intact Decimal for a broken one.
func numericSlotStaticCall(callee string, args []Value) (bool, error) {
	math := strings.HasPrefix(callee, "Math.")
	for i, arg := range args {
		if brokenDecimal(arg) {
			if cause, ok := brokenDecimalCalls[callee]; ok {
				return true, incrementPlatformFault(cause)
			}
			if math {
				args[i].numericOrigin = 0
			}
		}
		if callee == "String.format" && arg.Kind == ValueList && containsBrokenDecimal(arg.Coll.GetList()) {
			return true, brokenDecimalCastError()
		}
		slot := numericSlotType(arg)
		if slot == "" || !math && callee != "String.valueOf" {
			continue
		}
		if cause, ok := decimalSlotMath[callee]; ok && slot == "Decimal" {
			return true, decimalSlotError(cause)
		}
		return true, numericSlotIllegalArguments()
	}
	return false, nil
}

func containsBrokenDecimal(values []Value) bool {
	return slices.ContainsFunc(values, brokenDecimal)
}

// heldNumericObject reports a held object. Every list and map write asks, so
// it comes before anything that reads the collection's type arguments.
func heldNumericObject(value Value) bool {
	return value.Kind == ValueObject && numericSlotType(value) != ""
}

// numericSlotStore fails a held object on its way into a collection member of
// a numeric type.
func (vm *VM) numericSlotStore(memberType string, value Value, refused func() error) error {
	slot := numericSlotType(value)
	target := canonicalApexScalarType(memberType)
	if slot == "" || value.Kind != ValueObject || numericSlotRank[target] == 0 {
		return nil
	}
	if numericSlotRank[target] > numericSlotRank[slot] {
		return numericSlotUseError(slot, target)
	}
	return refused()
}

func numericSlotConversionError(value Value) func() error {
	return func() error {
		return newExceptionError("System.TypeException", "Invalid conversion from runtime type "+runtimeValueTypeName(value)+" to "+numericSlotType(value))
	}
}

func (vm *VM) numericSlotMapStore(mapType string, key, value Value) error {
	if !heldNumericObject(key) && !heldNumericObject(value) {
		return nil
	}
	keyType, valueType, ok := mapTypeArgs(mapType)
	if !ok {
		return nil
	}
	if err := vm.numericSlotStore(keyType, key, numericSlotConversionError(key)); err != nil {
		return err
	}
	return vm.numericSlotStore(valueType, value, func() error {
		return newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception putting %s into %s", runtimeValueTypeName(value), vm.typeDisplayName(typeExceptionAnyName(mapType))))
	})
}

func (vm *VM) numericSlotCollectionAdd(collectionType string, value Value) error {
	if collectionBase(collectionType) == "Set" && brokenDecimal(value) {
		return brokenDecimalCastError()
	}
	if !heldNumericObject(value) {
		return nil
	}
	elementType, ok := collectionElementType(collectionType)
	if !ok || numericSlotRank[canonicalApexScalarType(elementType)] == 0 {
		return nil
	}
	return vm.collectionStoreException(collectionType, value)
}

func (vm *VM) numericSlotCollectionLiteral(typeName string, args []Value) error {
	for _, arg := range args {
		var err error
		if isMapType(typeName) {
			if arg.Kind == ValueObject {
				err = vm.numericSlotMapStore(typeName, arg.Fields["__key"], arg.Fields["__value"])
			}
		} else {
			err = vm.numericSlotCollectionAdd(typeName, arg)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// numericSlotIndexStore is list[i] = value, which names the declared type where
// List.set names the list.
func (vm *VM) numericSlotIndexStore(receiver Value, args []Value) error {
	if receiver.Kind == ValueList && len(args) == 2 && args[0].Kind == ValueNull {
		// NATIVE IncT.nullIndex internal/apextest/testdata/conformance/increment_of_a_list_element/org.tsv istest 50.0, 62.0, 67.0, 68.0
		return newNullDereferenceError("list index")
	}
	if len(args) != 2 || !heldNumericObject(args[1]) {
		return nil
	}
	elementType, ok := collectionElementType(receiver.Type)
	if !ok {
		return nil
	}
	return vm.numericSlotStore(elementType, args[1], numericSlotConversionError(args[1]))
}

func (vm *VM) numericSlotCollectionCall(receiver Value, method string, args []Value) error {
	if len(args) == 0 {
		return nil
	}
	last := args[len(args)-1]
	switch receiver.Kind {
	case ValueList, ValueSet:
		switch method {
		case "add":
			return vm.numericSlotCollectionAdd(madeCollectionType(receiver), last)
		case "set":
			if !heldNumericObject(last) {
				return nil
			}
			if elementType, ok := collectionElementType(receiver.Type); ok {
				return vm.numericSlotStore(elementType, last, func() error { return vm.collectionStoreException(receiver.Type, last) })
			}
		case "contains", "indexOf":
			if brokenDecimal(last) || containsBrokenDecimal(receiver.Coll.GetList()) {
				return brokenDecimalCastError()
			}
		}
	case ValueMap:
		if method == "put" && len(args) == 2 {
			return vm.numericSlotMapStore(receiver.Type, args[0], last)
		}
	}
	return nil
}

// numericSlotFieldStore puts a held object into an SObject number field. The
// field keeps the object unless the value has to be widened first.
func (vm *VM) numericSlotFieldStore(objectType, fieldName string, value Value) (bool, error) {
	if brokenDecimal(value) {
		return true, incrementPlatformFault(1941503665)
	}
	slot := numericSlotType(value)
	if slot == "" {
		return false, nil
	}
	_, field, ok := vm.sObjectFieldDefinition(objectType, fieldName)
	if ok && field.Type == storage.FieldDecimal && slot != "Decimal" {
		return true, numericSlotUseError(slot, "Decimal")
	}
	return ok, nil
}

// consumedReceiverFieldIncrement is the native answer when anything reads the
// value of ++ or -- on a field reached through an index or a call. An SObject
// field always crashes the interpreter. A class field yields its receiver when
// it is the first field, or one of the first five for a Decimal; later fields
// crash. A postfix form also overwrites the field: a first Integer, Long or
// Double becomes its type's name, and a Decimal at position 0, 1 or 3 breaks.
func (vm *VM) consumedReceiverFieldIncrement(callee, fieldName string, receiver Value) (Value, error) {
	if vm.isSObjectLikeType(receiver.Type) {
		if class, owned := vm.lookupClass(receiver.Type); !owned || class.PlatformType {
			return Null, incrementPlatformFault(-299373306)
		}
	}
	field, owner, ok := vm.lookupReceiverField(receiver.Type, fieldName)
	if !ok {
		return Null, incrementPlatformFault(-563181901)
	}
	slot := canonicalApexScalarType(vm.resolveTypeNameInClass(owner, field.Type))
	position := vm.instanceFieldPosition(receiver.Type, owner, field)
	if position > 4 || position > 0 && slot != "Decimal" {
		return Null, incrementPlatformFault(-563181901)
	}
	if strings.HasPrefix(callee, "__postfix:") {
		name := sourcePropertyStorageName(field, field.Name)
		if storage := vm.objectFieldSlot(receiver, owner, field); isInheritedInstanceFieldStorage(storage) || isLexicalInstanceFieldStorage(storage) {
			name = storage
		}
		if stored, current, found := objectFieldValue(receiver, name); found {
			if slot != "Decimal" {
				current = String(overwrittenNumberPrefix + slot)
				current.Static = slot
				current.numericOrigin = overwrittenNumberOrigin
				vm.setObjectFieldValue(&receiver, stored, current)
			} else if position != 2 && position != 4 {
				current.numericOrigin = brokenDecimalOrigin
				vm.setObjectFieldValue(&receiver, stored, current)
			}
		}
	}
	receiver.Static = slot
	return receiver, nil
}

// consumedFieldPathIncrementFault is the same read through a longer path, such
// as l[0].inner.count. Nothing survives it. The failure depends on where the
// first field of the path sits in its object and on the type of the last one.
// At the positions where native closes the connection without a result (0, and
// also 2 and 3 for a Decimal) this reports the fault of the other positions.
//
// NATIVE paths of two and three fields testdata/conformance/increment-field-paths/org.tsv
func (vm *VM) consumedFieldPathIncrementFault(callee string, path []string, first, receiver Value) error {
	null := newExceptionError("System.NullPointerException", "Attempt to de-reference a null object")
	record := func(value Value) bool {
		return value.Kind == ValueObject && !value.projectClass && vm.isSObjectLikeType(value.Type)
	}
	if record(receiver) {
		parent := first
		if len(path) > 2 {
			parent, _ = vm.lookupPath(first, path[:len(path)-2])
		}
		switch {
		case !record(parent):
			return incrementPlatformFault(-299373306)
		case !record(first) && !strings.HasPrefix(callee, "__postfix:"):
			return null
		}
		return incrementPlatformFault(-151950343)
	}
	if field, owner, ok := vm.lookupReceiverField(receiver.Type, path[len(path)-1]); ok && canonicalApexScalarType(vm.resolveTypeNameInClass(owner, field.Type)) == "Decimal" {
		if hop, owner, ok := vm.lookupReceiverField(first.Type, path[0]); ok {
			if position := vm.instanceFieldPosition(first.Type, owner, hop); position == 1 || position == 4 {
				return null
			}
		}
	}
	return incrementPlatformFault(803832293)
}

// instanceFieldPosition counts superclass fields first, then the owner's own
// in byte order. Properties count; static fields do not.
func (vm *VM) instanceFieldPosition(typeName, owner string, field Field) int {
	position, found := 0, false
	for typeName != "" {
		class, ok := vm.lookupClass(typeName)
		if !ok {
			break
		}
		if found {
			position += len(class.Fields)
		} else if strings.EqualFold(runtimeClassName(class), owner) {
			found = true
			names := make([]string, 0, len(class.Fields))
			for _, declared := range class.Fields {
				names = append(names, declared.Name)
			}
			sort.Strings(names)
			position = sort.SearchStrings(names, field.Name)
		}
		typeName = vm.resolvedSuperClassName(class)
	}
	return position
}

// brokenDecimalDisplayError is the failure of printing a broken Decimal, or a
// class value that holds one, on its own or inside a collection.
func (vm *VM) brokenDecimalDisplayError(value Value) error {
	holder := func(value Value, field, property int32) error {
		if value.Kind != ValueObject || !value.projectClass {
			return nil
		}
		for _, name := range slices.Sorted(maps.Keys(value.Fields)) {
			stored := value.Fields[name]
			if !brokenDecimal(stored) {
				if stored.Kind == ValueObject && stored.projectClass && slices.ContainsFunc(slices.Collect(maps.Values(stored.Fields)), brokenDecimal) {
					return decimalSlotError(2042408183)
				}
				continue
			}
			if declared, _, ok := vm.lookupField(value.Type, name); ok && declared.Property {
				return decimalSlotError(property)
			}
			return decimalSlotError(field)
		}
		return nil
	}
	switch value.Kind {
	case ValueDecimal:
		if brokenDecimal(value) {
			return incrementPlatformFault(-1899426822)
		}
	case ValueObject:
		return holder(value, 377946704, 876787160)
	case ValueList:
		if element, ok := collectionElementType(value.Type); ok && strings.EqualFold(element, "Object") && containsBrokenDecimal(value.Coll.GetList()) {
			return brokenDecimalCastError()
		}
		for _, item := range value.Coll.GetList() {
			if err := holder(item, 1050820554, 1438013171); err != nil {
				return err
			}
		}
	case ValueSet:
		for _, item := range value.Coll.GetSet() {
			if err := holder(item, -1605372483, 591112708); err != nil {
				return err
			}
		}
	case ValueMap:
		for _, key := range slices.Sorted(maps.Keys(value.Coll.GetMap())) {
			item := value.Coll.GetMap()[key]
			for _, entry := range []Value{mapStoredKey(value, key), item} {
				if err := holder(entry, 431221466, -1361408369); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func overwrittenNumberJSONError() error {
	return newExceptionError("System.JSONException", "Type unsupported in JSON: common.apex.runtime.bytecode.SFDCApexBasicInterpretableClass$SFDCUnderlyingTypeObjectInstance")
}
