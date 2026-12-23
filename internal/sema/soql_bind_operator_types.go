package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

// soqlBindOperatorProblem reports a binary operator with an operand that a
// literal or a declaration gives a type the operator does not take. Other
// operand types are not known for certain here.
//
// NATIVE a_idint a_nidint a_idstr a_iddec a_idbool a_idmix a_instnot a_shlstr a_shldec a_shrbool a_shlright a_bitstr a_bitdec a_bitmix a_mulstr a_andint a_cmpmix a_cmplt a_eq_id a_ne_id a_eq_date a_eq_dttm a_eq_long a_eq_dbl a_eq_time a_eq_blob internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func (c querySemanticsChecker) soqlBindOperatorProblem(expr ir.Expr, bindings map[string]string) string {
	if expr.Kind != ir.ExprBinary || expr.Left == nil || expr.Right == nil {
		return ""
	}
	left := c.certainBindOperandType(*expr.Left, bindings)
	if expr.Operator == "instanceof" {
		return c.bindInstanceofProblem(left, strings.TrimSpace(expr.Right.Name))
	}
	right := c.certainBindOperandType(*expr.Right, bindings)
	either := func(wrong func(string) bool) bool { return left != "" && wrong(left) || right != "" && wrong(right) }
	switch expr.Operator {
	case "*", "/":
		if either(func(typeName string) bool { return !ir.IsNumericType(typeName) }) {
			return "Arithmetic expressions must use numeric arguments"
		}
	case "&&", "||":
		if either(func(typeName string) bool { return typeName != "Boolean" }) {
			return "Logical operator can only be applied to Boolean"
		}
	case "&", "|", "^":
		if either(func(typeName string) bool { return !ir.IsIntegralType(typeName) && typeName != "Boolean" }) ||
			left != "" && right != "" && ir.IsIntegralType(left) != ir.IsIntegralType(right) {
			return expr.Operator + " operator can only be applied to Boolean expressions or to Integer or Long expressions"
		}
	case "<<", ">>", ">>>":
		if either(func(typeName string) bool { return !ir.IsIntegralType(typeName) }) {
			return expr.Operator + " operation can only be applied to Integer or Long types"
		}
	case "==", "!=", "<", ">", "<=", ">=", "===", "!==":
		if left != "" && right != "" && ir.IsNumericType(left) != ir.IsNumericType(right) {
			return "Comparison arguments must be compatible types: " + left + ", " + right
		}
		if len(expr.Operator) == 3 && left != "" && right != "" {
			return "Exact equality operator only allowed for reference types: " + left
		}
	}
	return ""
}

func (c querySemanticsChecker) bindInstanceofProblem(left, tested string) string {
	root, _, _ := strings.Cut(strings.ToLower(tested), ".")
	root, _, _ = strings.Cut(root, "<")
	if root = strings.TrimSpace(root); !c.isKnownType(root) {
		if _, object := c.object(root); !object {
			return "Invalid type: " + tested
		}
	}
	if left == "" || strings.EqualFold(tested, "Object") || bindPrimitiveType(tested) != "" {
		return ""
	}
	return "Operation instanceof is always false since an instance of " + left + " is never an instance of " + tested
}

// certainBindOperandType gives the primitive type of a literal or of a declared
// variable, and "" for every other operand.
func (c querySemanticsChecker) certainBindOperandType(expr ir.Expr, bindings map[string]string) string {
	switch expr.Kind {
	case ir.ExprLiteral:
		return bindPrimitiveType(inferSemaArgType(expr.Value, bindings))
	case ir.ExprVariable:
		typeName := strings.TrimSpace(bindings[strings.ToLower(expr.Name)])
		if _, project := c.projectBindType(typeName, ""); !project {
			return bindPrimitiveType(typeName)
		}
	}
	return ""
}

func bindPrimitiveType(typeName string) string {
	primitives := []string{"Integer", "Long", "Decimal", "Double", "String", "Boolean", "Id", "Date", "Datetime", "Time", "Blob"}
	if i := slices.IndexFunc(primitives, func(name string) bool { return strings.EqualFold(name, typeName) }); i >= 0 {
		return primitives[i]
	}
	return ""
}
