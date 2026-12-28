package vm

import "strings"

// contains and remove convert a single argument to the same lookup key.
// NATIVE collection_id_members/org.tsv:2-13,66-73
func (vm *VM) setLookupNeedle(set Value, needle Value) (Value, error) {
	element, typed := collectionElementType(set.Type)
	if !typed {
		return needle, nil
	}
	element = canonicalRuntimePlatformType(element)
	_, id := typedIDValueText(needle)
	if strings.EqualFold(element, "Id") && needle.Kind == ValueString ||
		strings.EqualFold(element, "String") && id {
		return vm.coerceAssignable(element, needle)
	}
	// E23N001-031 preserve Decimal scale and widen Integer arguments.
	if needle.Kind == ValueInt && needle.Type != "" && !strings.EqualFold(needle.Type, "Integer") {
		return needle, nil
	}
	switch canonicalApexScalarType(element) {
	case "Decimal", "Long":
		if needle.Kind == ValueInt {
			return coerceAssignable(element, needle)
		}
	case "Double":
		if needle.Kind == ValueInt || needle.Kind == ValueDecimal {
			return coerceAssignable(element, needle)
		}
	}
	return needle, nil
}
