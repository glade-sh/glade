package ir

import "testing"

// Apex Developer Guide, Expression Operators and Rules of Conversion.
// https://developer.salesforce.com/docs/platform/apex-dev/references/apex-dev/langcon-apex-expressions-operators-understanding.html
// https://developer.salesforce.com/docs/platform/apex-dev/references/apex-dev/langcon-apex-rules-of-conversion.html
// The native datetime_fractional_days fixture returns List<Datetime> for
// Integer, Double, and Decimal operands.
func TestBinaryResultTypeApexOperators(t *testing.T) {
	for _, tc := range []struct {
		name, op, left, right, want string
	}{
		{"boolean AND", "&&", "Boolean", "Boolean", "Boolean"},
		{"logical OR requires Booleans", "||", "Boolean", "Integer", ""},
		{"case-insensitive string equality", "==", "String", "String", "Boolean"},
		{"exact reference equality", "===", "Account", "Account", "Boolean"},
		{"exact reference inequality", "!==", "Account", "Account", "Boolean"},
		{"string concatenation", "+", "String", "Id", "String"},
		{"double promotion", "+", "Integer", "Double", "Double"},
		{"double multiplication", "*", "Double", "Integer", "Double"},
		{"nonnumeric multiplication", "*", "Boolean", "Double", ""},
		{"date plus days", "+", "Date", "Integer", "Date"},
		{"datetime minus fractional days", "-", "Datetime", "Double", "Datetime"},
		{"datetime plus decimal days", "+", "Datetime", "Decimal", "Datetime"},
		{"integer XOR", "^", "Integer", "Integer", "Integer"},
		{"bitwise AND requires integral operands", "&", "Integer", "String", ""},
		{"unsigned shift keeps the left operand width", ">>>", "Long", "Integer", "Long"},
		{"shift requires integral operands", "<<", "Integer", "Double", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := BinaryResultType(tc.op, tc.left, tc.right); got != tc.want {
				t.Errorf("%s %s %s result type = %q, want %q", tc.left, tc.op, tc.right, got, tc.want)
			}
		})
	}
}
