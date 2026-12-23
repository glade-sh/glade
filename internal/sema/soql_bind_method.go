package sema

import (
	"regexp"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/vm"
)

// anonymousBindMethodDiagnostics reports a bind that calls a method the
// anonymous block does not declare. Like an unknown variable, native reports it
// before the names and clauses of the query.
// NATIVE soql_access_mode_order/org.tsv bMethod anonymous 50.0-68.0
func anonymousBindMethodDiagnostics(ctx queryTextContext, source string, bindings map[string]string) []diagnostic.Diagnostic {
	operands, err := soql.InlineBindExpressions(ctx.queryText)
	if err != nil {
		return nil
	}
	var diagnostics []diagnostic.Diagnostic
	for _, operand := range operands {
		expr, err := vm.CompileSOQLBindExpression(operand.Text)
		if err != nil || expr.Kind != ir.ExprCall || expr.Left != nil || !semaBindName(expr.Callee) || strings.HasPrefix(expr.Callee, "__") {
			continue
		}
		declared, err := regexp.Compile(`(?i)\b` + regexp.QuoteMeta(expr.Callee) + `\s*\([^()]*\)\s*\{`)
		if err != nil || declared.MatchString(maskInlineQueryComments(source)) {
			continue
		}
		types := make([]string, len(expr.Args))
		known := true
		for i, arg := range expr.Args {
			if arg.Kind == ir.ExprVariable {
				types[i] = bindings[strings.ToLower(arg.Name)]
			}
			known = known && types[i] != ""
		}
		if !known {
			continue // The runtime reports the call.
		}
		message := "Method does not exist or incorrect signature: void " + expr.Callee + "(" + strings.Join(types, ", ") + ") from the type anon"
		item := ctx.diagnostic("GLADESEMA_QUERY_BIND", message, operand.Text, operand.Offset)
		item.NativeMessage = message
		diagnostics = append(diagnostics, item)
	}
	return diagnostics
}
