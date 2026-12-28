package sema

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
)

const staticThisMessage = "This cannot be referenced in a static context"

var semaThisWord = regexp.MustCompile(`(?i)\bthis\b`)

// bindThis is what this means at a query: nothing in static code, else an
// object of the class owner, when the index knows that class.
type bindThis struct {
	instance      bool
	triggerFields map[string]typesys.MemberSymbol
	owner         typesys.TypeSymbol
	resolver      *semaBindingResolver
}

// thisAt describes this in an instance member or the statements of a trigger.
// A trigger method is static even when it omits the modifier.
//
// NATIVE a_thisids a_thisfldc a_thisself a_thisnm a_thisbody s_thisstat s_thisstatc internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func (r *semaBindingResolver) thisAt(offset int) bindThis {
	// SplitTrigger blanks methods and nested declarations at their original offsets.
	if offset < len(r.triggerStatements) && r.triggerStatements[offset] == r.source[offset] {
		return bindThis{instance: true, triggerFields: r.triggerFields}
	}
	typeStart := -1
	if location, ok := r.methodAt(offset); ok {
		typeStart = location.typeStart
	} else {
		typeStart, _ = semaEnclosingTypeRange(r.source, semaOpenBraces(r.source, 0, offset, r.spans), r.spans)
	}
	if typeStart < 0 {
		return bindThis{}
	}
	header := strings.Fields(r.declarations[semaHeaderStart(r.source, typeStart, r.spans):typeStart])
	if len(header) != 0 && strings.EqualFold(header[0], "trigger") {
		return bindThis{}
	}
	start, end := r.memberHeader(typeStart, offset)
	if semaBindingStaticHeader(r.declarations[start:end]) {
		return bindThis{}
	}
	owner, _ := r.bindingTypeAt(typeStart)
	return bindThis{instance: true, owner: owner, resolver: r}
}

// lacks reports that neither the class nor a class it extends declares the
// member. It is false when one of them is not source of this project.
func (b bindThis) lacks(matches func(typesys.MemberSymbol) bool) bool {
	if b.owner.Kind != apexast.DeclarationClass {
		return false
	}
	seen := make(map[string]bool)
	for typ := b.owner; ; {
		if typ.Dependency || !typ.HasSourceSnapshot() || seen[typ.File+"\x00"+typ.Name] || slices.ContainsFunc(typ.Members, matches) {
			return false
		}
		seen[typ.File+"\x00"+typ.Name] = true
		if typ.SuperClass == "" {
			return true
		}
		parent, ok := b.resolver.bindingSuperType(typ)
		if !ok || parent.File != typ.File && parent.NestingDepth != 0 && !strings.Contains(typ.SuperClass, ".") {
			return false // Only its short name matches a class inside another one.
		}
		typ = parent
	}
}

// soqlBindThisProblem reports a variable or a call through this in code that has
// none, and a first member that the class does not have.
//
// NATIVE a_thisnope a_thisnofld a_thisbody s_thisnope s_thisnofld s_thisnofldc s_thisstat s_thisstatc internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func (c querySemanticsChecker) soqlBindThisProblem(expr ir.Expr, bindings map[string]string) string {
	path, call := expr.Name, false
	if expr.Kind == ir.ExprCall && expr.Left == nil {
		path, call = expr.Callee, true
	} else if expr.Kind != ir.ExprVariable {
		return ""
	}
	root, rest, dotted := strings.Cut(path, ".")
	if !strings.EqualFold(root, "this") {
		return ""
	}
	if c.this.triggerFields != nil {
		suffix := path[len(root):]
		if call {
			suffix += "("
		}
		if !semaTriggerOwnThis(suffix, c.this.triggerFields) {
			return staticThisMessage
		}
		return ""
	}
	if !c.this.instance {
		return staticThisMessage
	}
	name, _, longer := strings.Cut(rest, ".")
	switch {
	case !dotted:
		return ""
	case call && !longer:
		if semaObjectMethodName(name) || !c.this.lacks(func(member typesys.MemberSymbol) bool {
			return member.Kind == apexast.DeclarationMethod && strings.EqualFold(member.Name, name) && len(member.Parameters) == len(expr.Args)
		}) {
			return ""
		}
		types := make([]string, len(expr.Args))
		for i, arg := range expr.Args {
			types[i] = cmp.Or(c.soqlBindExpressionType(arg, bindings), "Object")
		}
		return missingMethodPrefix + name + "(" + strings.Join(types, ", ") + ") from the type " + c.this.owner.Name
	case c.this.lacks(func(member typesys.MemberSymbol) bool {
		return (member.Kind == apexast.DeclarationField || member.Kind == apexast.DeclarationProperty) && strings.EqualFold(member.Name, name)
	}):
		return "Variable does not exist: " + name
	}
	return ""
}

// soqlBindNameProblem reports a problem that stops the query compiler before it
// resolves the columns of the query.
func soqlBindNameProblem(message string) bool {
	return strings.HasPrefix(message, "Variable does not exist: ") || strings.HasPrefix(message, missingMethodPrefix) || message == staticThisMessage
}

// bindProblem reports a problem of the bind at a colon, and a this without a
// value at the word itself, where the check of a static method reports it too.
func (ctx queryTextContext) bindProblem(message, operand string, offset int) diagnostic.Diagnostic {
	if message == staticThisMessage {
		if this := semaThisWord.FindStringIndex(ctx.queryText[offset:]); this != nil {
			return ctx.diagnostic("GLADESEMA_QUERY_BIND", message, "this", offset+this[0])
		}
	}
	return ctx.diagnostic("GLADESEMA_QUERY_BIND", message, ":"+operand, offset)
}
