package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/vm"
)

// searchBindExpressionDiagnostics checks the names and the type of a search bind
// with an operator or parentheses. The caller checks a plain name and reports a
// leading name that does not exist.
//
// NATIVE s_soslexp s_soslplus internal/apextest/testdata/conformance/soql_bind_operands/org.tsv saved 50.0, 62.0, 68.0
// NATIVE a_soslbad a_soslbad2 a_soslint a_soslinst internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func (c querySemanticsChecker) searchBindExpressionDiagnostics(ctx queryTextContext, bindings map[string]string, operand string) []diagnostic.Diagnostic {
	if !soql.SearchBindExpression(operand) && !strings.HasPrefix(strings.ToLower(operand), "this.") {
		return nil
	}
	offset := max(strings.Index(ctx.queryText, ":"), 0)
	expr, err := vm.CompileSOQLBindExpression(operand)
	if err != nil {
		return []diagnostic.Diagnostic{ctx.bindProblem(bindSyntaxMessage(ctx, offset, c.anonymousRoute), operand, offset)}
	}
	message := c.soqlBindExpressionProblem(expr, bindings)
	if message == "" {
		typeName, _ := c.queryBindType(operand, bindings)
		if typeName == "" || strings.EqualFold(typeName, "String") {
			return nil
		}
		message = "Specified search expression cannot be converted to string"
	} else if inline := inlineQueryBindDiagnostics(ctx, bindings, c.isKnownType, false); len(inline) != 0 && inline[0].Message == message {
		return nil
	}
	return []diagnostic.Diagnostic{ctx.bindProblem(message, operand, offset)}
}
