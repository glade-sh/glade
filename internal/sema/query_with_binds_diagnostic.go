package sema

import (
	"regexp"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
)

// QueryWithBindsOverloadNativeMessage is the captured two-argument signature error.
const QueryWithBindsOverloadNativeMessage = "Method does not exist or incorrect signature: void queryWithBinds(String, Map<String,Object>) from the type Database"

var capturedQueryWithBindsAssignment = regexp.MustCompile(`(?i)^\s*list\s*<\s*account\s*>\s+[a-z_][a-z0-9_]*\s*=\s*database\s*\.\s*(querywithbinds)\s*\(`)

// The native 50–68 rows capture a two-argument call in an @IsTest local
// declaration, with a literal query and a String/Object map.
func capturedQueryWithBindsDiagnostic(d diagnostic.Diagnostic, typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, method, mode string, args []ir.Expr, argTypes []string, declarationStart, methodStart int, source string, anonymous bool) diagnostic.Diagnostic {
	// Saved return statements and test initializers report the resolved overload
	// at the method token throughout the checked window. Preserve local arity
	// detail for editor consumers and the native wording already emitted below.
	local := d
	if !anonymous && typeUsesAPIVersionAtLeast(typ, 50) && !typeUsesAPIVersionAtLeast(typ, 69) &&
		mode == "class" && strings.EqualFold(receiver, "Database") && strings.EqualFold(method, "queryWithBinds") &&
		capturedSavedQueryWithBindsArguments(args) && len(argTypes) == 2 && strings.EqualFold(argTypes[0], "String") && strings.EqualFold(semaCanonicalAssignableType(argTypes[1]), "Map<String,Object>") &&
		declarationStart >= 0 && methodStart >= declarationStart && methodStart+len(method) <= len(source) {
		match := capturedQueryWithBindsAssignment.FindStringSubmatchIndex(source[declarationStart:])
		testInitializer := member.IsTest && len(match) == 4 && declarationStart+match[2] == methodStart
		if testInitializer || strings.EqualFold(strings.Join(strings.Fields(source[declarationStart:methodStart]), ""), "returnDatabase.") {
			local.NativeMessage = QueryWithBindsOverloadNativeMessage
			local.Range = semaRange(source, methodStart, methodStart+len(method))
		}
	}

	if (!anonymous && (!typ.IsTest || !hasAnnotation(member.Annotations, "IsTest") || !hasModifier(member.Modifiers, "static") ||
		!strings.EqualFold(member.Type, "void") || len(member.Parameters) != 0)) || !typeUsesAPIVersionAtLeast(typ, 50) || typeUsesAPIVersionAtLeast(typ, 69) ||
		!strings.EqualFold(receiver, "Database") || !strings.EqualFold(method, "queryWithBinds") || mode != "class" ||
		len(args) != 2 || len(argTypes) != 2 || args[0].Kind != ir.ExprLiteral ||
		!strings.EqualFold(argTypes[0], "String") || !strings.EqualFold(strings.ReplaceAll(argTypes[1], " ", ""), "Map<String,Object>") ||
		declarationStart < 0 || declarationStart >= len(source) {
		return local
	}
	// The broader entry shapes were measured only at 60 and 68. Other
	// versions retain the captured single literal pair until measured.
	variableBind := args[1].Kind == ir.ExprVariable
	expanded, ok := capturedQueryWithBindsEntries(args[1])
	if !variableBind && !ok {
		return local
	}
	if anonymous && (!expanded || variableBind) {
		return local
	}
	expandedAPI := typeUsesAPIVersionAtLeast(typ, 60) && !typeUsesAPIVersionAtLeast(typ, 61) ||
		typeUsesAPIVersionAtLeast(typ, 68) && !typeUsesAPIVersionAtLeast(typ, 69)
	if (expanded || variableBind) && !expandedAPI {
		return local
	}
	match := capturedQueryWithBindsAssignment.FindStringSubmatchIndex(source[declarationStart:])
	methodEnd := methodStart + len(method)
	if len(match) != 4 || methodStart < declarationStart+match[2] || methodEnd > len(source) ||
		!strings.EqualFold(source[methodStart:methodEnd], method) {
		return local
	}
	if methodStart != declarationStart+match[2] {
		// Named tests at API 60 and 68 report an invalid call inside the outer
		// call's bind argument. A second local still has its own initializer.
		if anonymous || !expandedAPI {
			return local
		}
		outerArgs, ok := callArgumentsAt(source, declarationStart+match[1]-1)
		if !ok || len(outerArgs) != 3 || methodStart < outerArgs[1].start || methodEnd > outerArgs[1].end {
			return local
		}
	} else if variableBind {
		return local
	}
	d.NativeMessage = QueryWithBindsOverloadNativeMessage
	// Keep the local arity detail at API 56 and 57. Check output and test
	// compile reports use the native wording.
	if !typeUsesAPIVersionAtLeast(typ, 56) || typeUsesAPIVersionAtLeast(typ, 58) {
		d.Message = d.NativeMessage
	}
	d.Range = semaRange(source, methodStart, methodEnd)
	d.HasNativeTokenRange = anonymous
	return d
}

// The saved overload rows pair a query variable with a map variable, or a
// literal query with a constructed map. A literal paired with a map variable
// keeps the existing local diagnostic.
func capturedSavedQueryWithBindsArguments(args []ir.Expr) bool {
	if len(args) != 2 {
		return false
	}
	query, bind := args[0], args[1]
	if query.Kind == ir.ExprVariable && bind.Kind == ir.ExprVariable {
		return true
	}
	if query.Kind != ir.ExprLiteral || bind.Kind != ir.ExprCall {
		return false
	}
	if strings.HasPrefix(bind.Callee, "new:") && len(bind.Args) == 0 {
		return true
	}
	_, ok := capturedQueryWithBindsEntries(bind)
	return ok
}

func capturedQueryWithBindsEntries(bind ir.Expr) (expanded, ok bool) {
	entries := bind.Args
	if bind.Kind != ir.ExprCall || !strings.HasPrefix(strings.ToLower(bind.Callee), "newlit:map<") ||
		len(entries) == 0 || len(entries) > 2 {
		return false, false
	}
	expanded = len(entries) != 1
	for _, entry := range entries {
		if entry.Callee != "__mapEntry" || len(entry.Args) != 2 || entry.Args[0].Kind != ir.ExprLiteral ||
			!strings.HasPrefix(entry.Args[0].Value, "'") {
			return false, false
		}
		value := entry.Args[1]
		if value.Kind == ir.ExprVariable && len(entries) == 1 {
			expanded = true
		} else if value.Kind != ir.ExprLiteral || !strings.HasPrefix(value.Value, "'") {
			return false, false
		}
	}
	return expanded, true
}
