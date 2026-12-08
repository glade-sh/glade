package vm

import "strings"

// A concrete sObject action parameter represents the input record itself.
// Request-wrapper inputs instead map parameter names onto wrapper fields.
func (vm *VM) invocableRecordInput(elementType, parameterName, inputName string, value Value) (Value, bool) {
	if inputName != parameterName || value.Kind != ValueObject || value.classInstance {
		return Null, false
	}
	declared, ok := vm.invocableRecordInputType(elementType)
	if !ok {
		return Null, false
	}
	actual, ok := vm.resolveObjectName(value.Type)
	if !ok || actual != declared {
		return Null, false
	}
	return value, true
}

func (vm *VM) invocableRecordInputType(elementType string) (string, bool) {
	if _, class := vm.lookupClass(elementType); class {
		return "", false
	}
	return vm.resolveObjectName(elementType)
}

// Bind a generic record list through the declared record-list field. The
// concrete view is observable even when the list contains no records.
func (vm *VM) invocableRequestRecordListInput(requestType, name string, value Value) (Value, error) {
	if value.Kind != ValueList || !strings.EqualFold(value.Type, "List<SObject>") ||
		(value.Runtime != "" && !strings.EqualFold(value.Runtime, value.Type)) {
		return value, nil
	}
	field, _, found := vm.lookupField(requestType, name)
	if !found || !methodHasModifier(field.Modifiers, "InvocableVariable") || collectionBase(field.Type) != "List" {
		return value, nil
	}
	elementType, _ := collectionElementType(field.Type)
	if _, record := vm.invocableRecordInputType(elementType); !record {
		return value, nil
	}
	return vm.coerceAssignable(field.Type, value)
}
