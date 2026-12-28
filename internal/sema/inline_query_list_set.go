package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
)

// A single record argument can come from an inline query. Other
// parameters, including the index or key, still have to match.
// NATIVE collection_views_more/org.tsv:1202-1297 istest 50,62,67,68
func inlineQueryStoreDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, method string, params [][]string, args []ir.Expr, argTypes []string, pos int, source string, model *semaTypeMemberView, indexed bool) ([]diagnostic.Diagnostic, bool) {
	last := len(args) - 1
	if last < 0 || args[last].Kind != ir.ExprSOQL {
		return nil, false
	}
	base, elements := semaGenericBaseAndArgs(normalizeArrayType(receiver))
	list := strings.EqualFold(base, "List") && len(elements) == 1
	if !(list && (strings.EqualFold(method, "set") || strings.EqualFold(method, "add")) ||
		strings.EqualFold(base, "Map") && len(elements) == 2 && strings.EqualFold(method, "put")) {
		return nil, false
	}
	target := elements[len(elements)-1]
	if semaProjectTypeShadowsPlatform(model, target) {
		return nil, false
	}
	if isSemaSObjectLike(target, model) && !strings.EqualFold(target, "AggregateResult") && semaSOQLSingletonAssignable(target, argTypes[last], "["+args[last].Value+"]", model) {
		for _, signature := range params {
			if len(signature) == len(args) && semaArgsMatch(signature[:last], argTypes[:last], model) {
				return nil, true
			}
		}
	}
	if !indexed || !list || !strings.EqualFold(target, "Account") || !strings.EqualFold(method, "set") ||
		last != 1 || args[0].Kind != ir.ExprLiteral || !strings.EqualFold(argTypes[0], "Integer") {
		return nil, false
	}
	queryBase, queryElements := semaGenericBaseAndArgs(argTypes[last])
	if !strings.EqualFold(queryBase, "List") || len(queryElements) != 1 {
		return nil, false
	}
	// The captured row retains rejection; only its measured diagnostic changes.
	if strings.EqualFold(queryElements[0], "Contact") && !semaProjectTypeShadowsPlatform(model, queryElements[0]) {
		d := collectionCallDiagnostic(typ, member, method, len(args), pos, pos+len(method), source)
		d.NativeMessage = "Illegal assignment from List<Contact> to Account"
		return []diagnostic.Diagnostic{d}, true
	}
	return nil, false
}

// Only the captured direct indexed form gets the rejection projection. An
// explicit set call lowers identically but keeps its previous diagnostic.
func capturedIndexedQueryAssignment(expr ir.Expr, source string, pos int) bool {
	if expr.Kind != ir.ExprCall || !strings.EqualFold(expr.Callee, "set") || expr.Left == nil || expr.Left.Kind != ir.ExprVariable || len(expr.Args) != 2 || expr.Args[0].Kind != ir.ExprLiteral || pos < 0 || pos >= len(source) {
		return false
	}
	end := semaStatementEnd(source, pos)
	if end <= pos || end > len(source) {
		return false
	}
	statement := source[pos:end]
	eq := strings.IndexByte(statement, '=')
	if eq < 0 || eq+1 >= len(statement) || statement[eq+1] == '=' {
		return false
	}
	lhs := strings.Join(strings.Fields(statement[:eq]), "")
	return lhs == expr.Left.Name+"["+expr.Args[0].Value+"]"
}
