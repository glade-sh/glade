package ir

import "strings"

// BinaryResultType reports the static type of a binary expression from its operand types.
func BinaryResultType(op, leftType, rightType string) string {
	switch op {
	case "&&", "||":
		if strings.EqualFold(leftType, "Boolean") && strings.EqualFold(rightType, "Boolean") {
			return "Boolean"
		}
	case "==", "!=", "===", "!==", "<=", ">=", "<", ">":
		return "Boolean"
	case "+", "-":
		if op == "+" && (strings.EqualFold(leftType, "String") || strings.EqualFold(rightType, "String")) {
			return "String"
		}
		integerDays := strings.EqualFold(rightType, "Integer")
		if strings.EqualFold(leftType, "Date") && integerDays {
			return "Date"
		}
		if strings.EqualFold(leftType, "Datetime") &&
			(integerDays || strings.EqualFold(rightType, "Double") || strings.EqualFold(rightType, "Decimal")) {
			return "Datetime"
		}
		return NumericResultType(leftType, rightType)
	case "*", "/", "%":
		return NumericResultType(leftType, rightType)
	case "&", "|", "^":
		if strings.EqualFold(leftType, "Boolean") && strings.EqualFold(rightType, "Boolean") {
			return "Boolean"
		}
		return IntegralResultType(leftType, rightType)
	case "<<", ">>", ">>>":
		if IsIntegralType(leftType) && IsIntegralType(rightType) {
			return leftType
		}
	}
	return ""
}

// IntegralResultType reports the promoted type of two integral operands.
func IntegralResultType(leftType, rightType string) string {
	if !IsIntegralType(leftType) || !IsIntegralType(rightType) {
		return ""
	}
	if strings.EqualFold(leftType, "Long") || strings.EqualFold(rightType, "Long") {
		return "Long"
	}
	return "Integer"
}

// NumericResultType reports the promoted type of two numeric operands.
func NumericResultType(leftType, rightType string) string {
	for _, typ := range []string{"Decimal", "Double", "Long", "Integer"} {
		if strings.EqualFold(leftType, typ) || strings.EqualFold(rightType, typ) {
			if IsNumericType(leftType) && IsNumericType(rightType) {
				return typ
			}
		}
	}
	return ""
}

// IsNumericType reports whether a type is a primitive numeric type.
func IsNumericType(typeName string) bool {
	return strings.EqualFold(typeName, "Integer") || strings.EqualFold(typeName, "Long") || strings.EqualFold(typeName, "Decimal") || strings.EqualFold(typeName, "Double")
}

// IsIntegralType reports whether a type is a primitive integral type.
func IsIntegralType(typeName string) bool {
	return strings.EqualFold(typeName, "Integer") || strings.EqualFold(typeName, "Long")
}
