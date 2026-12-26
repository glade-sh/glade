package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
)

// CL001-006/011-031/036-039/041/043/044/061/063, both routes at
// API 62/67/68: the captured explicit List-to-record casts reject their lists.
// Keep singleton SOQL assignment in coerceAssignable, outside this cast path.
func (vm *VM) listSObjectCastError(typeName string, value Value) error {
	sourceType := runtimeValueTypeName(value)
	// A query list can retain List<Account> behind a List<SObject> view
	// (CL061/063). Name its runtime collection, not its current list view.
	if collectionBase(value.Runtime) == "List" {
		sourceType = value.Runtime
	}
	targetType := vm.resolveAssignableTargetType(typeName)
	if canonical, ok := vm.resolveObjectName(targetType); ok {
		targetType = canonical
	}
	return newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", vm.typeExceptionSourceName(sourceType), vm.typeExceptionDisplayName(targetType)))
}

// A record list retains its allocated type through wider list and Object views.
// Nested lists cannot supply a record by unwrapping each level in turn.
func (vm *VM) recordListValue(value Value) bool {
	source := madeCollectionType(value)
	for collectionBase(source) == "List" {
		element, ok := collectionElementType(source)
		if !ok {
			return false
		}
		source = element
	}
	return vm.isSObjectLikeType(source)
}

// Explicit casts check the list type before cardinality, including empty
// lists. Scalar lists and maps have separate conversion rules.
func (vm *VM) listSObjectCastRejectsRecord(typeName string, value Value) bool {
	if value.Kind != ValueList && value.Kind != ValueMap {
		return false
	}
	targetType := vm.resolveAssignableTargetType(typeName)
	if !vm.isSObjectLikeType(targetType) {
		return false
	}
	if value.Kind == ValueList && vm.recordListValue(value) {
		return !value.singletonExpression()
	}
	sourceType := madeCollectionType(value)
	if value.Kind == ValueMap {
		// CL008 and MAP_1: explicit Map<String,Integer>-to-Account is
		// not JSON construction. The singleton twin is captured via Object
		// at API 62/67/68; retain other cardinalities and views.
		key, element, ok := mapTypeArgs(sourceType)
		capturedSize := len(value.Coll.GetMap()) == 0 || (len(value.Coll.GetMap()) == 1 && strings.EqualFold(value.Static, "Object") && apexversion.AtLeast(vm.currentMethod.APIVersion, 62))
		return ok && capturedSize && strings.EqualFold(key, "String") && strings.EqualFold(element, "Integer") && strings.EqualFold(targetType, "Account")
	}
	element, ok := collectionElementType(sourceType)
	return ok && collectionBase(sourceType) == "List" && (strings.EqualFold(element, "Object") || apexPrimitiveTypeName(element) != "")
}

// Object-element lists do not become String or Integer lists by inspecting
// their elements. Typed lists viewed through Object-element parameters retain
// their original runtime element type, and SObject list views stay separate.
func (vm *VM) listSObjectCastRejectsObjectElements(typeName string, value Value) bool {
	if value.Kind != ValueList {
		return false
	}
	if !strings.EqualFold(value.Static, "Object") {
		staticElement, ok := collectionElementType(value.Static)
		if !vm.collectionCastReflectionEnabled() || collectionBase(value.Static) != "List" || !ok || !strings.EqualFold(staticElement, "Object") {
			return false
		}
	}
	sourceType := value.Runtime
	if collectionBase(sourceType) != "List" {
		sourceType = value.Type
	}
	sourceElement, sourceOK := collectionElementType(sourceType)
	targetType := vm.resolveAssignableTargetType(typeName)
	targetElement, targetOK := collectionElementType(targetType)
	if collectionBase(targetType) != "List" || !sourceOK || !targetOK || !strings.EqualFold(sourceElement, "Object") {
		return false
	}
	return strings.EqualFold(targetElement, "String") || strings.EqualFold(targetElement, "Integer")
}
