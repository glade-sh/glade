package sema

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// This file gives a saved class's "Method does not exist or incorrect
// signature" errors the position and company they have in a deployment. The
// compiler reports the error at the method's name, once per call, and only when
// it could type the receiver and every argument: an error inside them is
// reported alone.
//
// NATIVE unknown methods testdata/conformance/unknown_methods/org.tsv:2-3060 deploy 50.0-68.0

const missingMethodPrefix = "Method does not exist or incorrect signature: void "

// savedCallToken returns the offsets of the method name that a call error is
// about, and whether the error has the compiler's text for a missing method.
func savedCallToken(d diagnostic.Diagnostic, source string) (start, end int, native bool) {
	if d.Severity != diagnostic.Error || d.Range == nil {
		return 0, 0, false
	}
	text := d.NativeMessage
	if text == "" {
		text = d.Message
	}
	method := ""
	if rest, ok := strings.CutPrefix(text, missingMethodPrefix); ok {
		method, _, native = strings.Cut(rest, "(")
	} else if d.NativeMessage == "" && (d.Code == "GLADESEMA008" || d.Code == "GLADESEMA009" || d.Code == "GLADESEMA023") {
		if from, to := d.Range.Start.Offset, d.Range.End.Offset; from >= 0 && from < to && to <= len(source) {
			written := source[from:to]
			method = strings.TrimSpace(written[strings.LastIndexByte(written, '.')+1:])
		}
	}
	if method == "" {
		return 0, 0, false
	}
	for _, end := range []int{d.CallTokenEnd, d.Range.End.Offset, d.Range.Start.Offset + len(method)} {
		if end > 0 && semaCallTokenEnd(source, end-len(method), method) == end {
			return end - len(method), end, native
		}
	}
	return 0, 0, native
}

// savedCallDiagnostics keeps one error per call and moves it to the method's
// name. With uncertain set, a loaded source dependency may later turn errors
// into warnings (downgradeSourceDependencySemanticDiagnostics), so an error
// only hides one that keeps or loses its severity together with it. The
// constructor of new X(..) is a call too.
//
// NATIVE GqRecv GqArgs GqStmt testdata/conformance/unknown_methods/org.tsv:2-3060 deploy 50.0-68.0
func savedCallDiagnostics(diagnostics []diagnostic.Diagnostic, source string, uncertain bool) []diagnostic.Diagnostic {
	diagnostics = dropRepeatedInvalidType(diagnostics)
	hides := func(code, hidden string) bool {
		return !uncertain || localResolutionCode(code) && localResolutionCode(hidden)
	}
	tokens := make(map[int]string) // method name offset -> code of its error
	calls := false
	for _, d := range diagnostics {
		start, end, native := savedCallToken(d, source)
		calls = calls || end != 0 || savedConstructorError(d)
		if native && end != 0 {
			if code, ok := tokens[start]; !ok || !localResolutionCode(code) {
				tokens[start] = d.Code
			}
		}
	}
	if !calls {
		return diagnostics
	}
	masked := maskSavedSource(source)
	type place struct {
		at          int
		code        string
		constructor bool
	}
	errorsAt := make([]place, 0, len(diagnostics))
	for _, d := range diagnostics {
		if d.Severity != diagnostic.Error || d.Range == nil {
			continue
		}
		at := d.Range.Start.Offset
		if start, end, _ := savedCallToken(d, source); end != 0 {
			at = start
		} else if d.NativePosition != nil {
			at = d.NativePosition.Offset
		}
		errorsAt = append(errorsAt, place{at, d.Code, savedConstructorError(d)})
	}
	reported := make(map[int]bool)
	out := make([]diagnostic.Diagnostic, 0, len(diagnostics))
	for _, d := range diagnostics {
		start, end, native := savedCallToken(d, source)
		if savedConstructorError(d) {
			start = d.NativePosition.Offset
			end = savedConstructedTypeEnd(masked, start)
		}
		if end == 0 {
			out = append(out, d)
			continue
		}
		from, open, to := savedCallExtent(masked, start, end)
		if savedConstructorError(d) {
			from = start
		}
		untyped := slices.ContainsFunc(errorsAt, func(p place) bool {
			at := p.at
			if !hides(p.code, d.Code) {
				return false
			}
			if _, call := tokens[at]; !call && !p.constructor && at == from {
				return false // The same error, with the range of the whole call.
			}
			return at >= from && at < start || at > open && at < to
		})
		if untyped {
			continue
		}
		if _, known := tokens[start]; !known {
			out = append(out, d)
			continue
		}
		if !native || reported[start] || !hides(d.Code, tokens[start]) {
			// Another error of the same call is the reported one.
			if !hides(tokens[start], d.Code) {
				out = append(out, d)
			}
			continue
		}
		reported[start] = true
		position := semaPosition(source, start)
		if d.NativePosition != nil && d.Code == "GLADESEMA008" {
			// A check that located the caret itself also moves the range.
			d.Range = semaRange(source, start, start+d.Range.End.Offset-d.Range.Start.Offset)
		}
		d.NativePosition = &position
		out = append(out, d)
	}
	return out
}

// savedConstructorError reports whether d is about the constructor call new
// X(..) at its caret.
func savedConstructorError(d diagnostic.Diagnostic) bool {
	return d.Severity == diagnostic.Error && d.Code == "GLADESEMA011" && d.Range != nil && d.NativePosition != nil
}

// savedConstructedTypeEnd returns where the type of the new at start ends, or
// 0 when no argument list follows it.
func savedConstructedTypeEnd(masked []byte, start int) int {
	for at := start; at < len(masked); at++ {
		switch c := masked[at]; {
		case c == '(':
			return at
		case !isApexIdentifierChar(c) && !isWhitespace(c) && strings.IndexByte(".,<>", c) < 0:
			return 0
		}
	}
	return 0
}

// dropRepeatedInvalidType drops Glade's own explanation of a type that the
// compiler's "Invalid type" already reports at the same place.
//
// NATIVE df-filter internal/apextest/testdata/conformance/symbol_reference_65_66/org.tsv:2 istest 65.0
func dropRepeatedInvalidType(diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	type token struct {
		offset int
		name   string
	}
	invalid := make(map[token]bool)
	for _, d := range diagnostics {
		text := d.NativeMessage
		if text == "" {
			text = d.Message
		}
		if name, ok := strings.CutPrefix(text, "Invalid type: "); ok && d.Range != nil {
			invalid[token{d.Range.Start.Offset, normalizeName(name)}] = true
		}
	}
	if len(invalid) == 0 {
		return diagnostics
	}
	return slices.DeleteFunc(slices.Clone(diagnostics), func(d diagnostic.Diagnostic) bool {
		_, name, ok := strings.Cut(d.Message, " uses unsupported local feature \"")
		return ok && d.NativeMessage == "" && d.Range != nil && invalid[token{d.Range.Start.Offset, normalizeName(strings.TrimSuffix(name, "\""))}]
	})
}

// savedPlatformReceiverText is the compiler's name of a platform class that is
// written without its namespace, or "" when no row covers it (FmPlat).
func savedPlatformReceiverText(model *semaTypeMemberView, receiver string) string {
	if strings.Contains(receiver, ".") {
		return ""
	}
	name := semaCanonicalPlatformAlias(receiver)
	switch normalizeName(name) {
	case "system", "database", "messaging":
		return name
	case "string", "integer", "long", "double", "decimal", "boolean", "id", "date", "datetime", "time", "blob", "object":
		return name
	}
	if name = savedSystemTypeName(model, name); name == "" {
		return ""
	}
	return "System." + name
}

// dropRepeatedMissingMethods keeps one missing-method error per place: the
// absent-type pass reports a file's calls again. The check of a static method
// and that of its query binds both report this.
func dropRepeatedMissingMethods(diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	type place struct {
		file, text   string
		line, column int
		severity     diagnostic.Severity
	}
	seen := make(map[place]bool)
	repeated := func(d diagnostic.Diagnostic) bool {
		text := d.NativeMessage
		if text == "" {
			text = d.Message
		}
		if d.Range == nil || !strings.HasPrefix(text, missingMethodPrefix) && text != staticThisMessage {
			return false
		}
		at := d.Range.Start
		if d.NativePosition != nil {
			at = *d.NativePosition
		}
		key := place{d.File, text, at.Line, at.Column, d.Severity}
		if seen[key] {
			return true
		}
		seen[key] = true
		return false
	}
	return slices.DeleteFunc(diagnostics, repeated)
}

// maskSavedSource blanks comments and string literals and keeps offsets.
func maskSavedSource(source string) []byte {
	masked := []byte(source)
	for i := 0; i < len(source); i++ {
		end := i
		if source[i] == '\'' {
			end = skipSemaString(source, i)
		} else if at, comment := skipSemaComment(source, i); comment {
			end = at
		} else {
			continue
		}
		for j := i; j <= end && j < len(masked); j++ {
			if masked[j] != '\n' {
				masked[j] = ' '
			}
		}
		if source[i] == '\'' {
			masked[i] = '0' // A literal is an operand.
		}
		i = end
	}
	return masked
}

var savedNewGenericType = regexp.MustCompile(`(?i)\bnew\s+[a-z_0-9.]+$`)

// savedNewTypeArgumentsStart returns where the type arguments of new T<..>
// start, given the > that ends them, or the offset after it when it is a
// comparison.
func savedNewTypeArgumentsStart(masked []byte, end int) int {
	depth := 0
	for at := end; at >= 0; at-- {
		switch c := masked[at]; {
		case c == '>':
			depth++
		case c == '<':
			if depth--; depth == 0 {
				if savedNewGenericType.Match(masked[max(0, at-300):at]) {
					return at
				}
				return end + 1
			}
		case !isApexIdentifierChar(c) && !isWhitespace(c) && c != ',' && c != '.':
			return end + 1
		}
	}
	return end + 1
}

// savedCallExtent returns where the receiver of the call starts, and its
// parentheses.
func savedCallExtent(masked []byte, start, end int) (from, open, to int) {
	space := func(at int) bool { return isWhitespace(masked[at]) }
	open = end
	for open < len(masked) && space(open) {
		open++
	}
	to = open
	for depth := 0; to < len(masked); to++ {
		if strings.IndexByte("([{", masked[to]) >= 0 {
			depth++
		} else if strings.IndexByte(")]}", masked[to]) >= 0 {
			if depth--; depth == 0 {
				break
			}
		}
	}
	from = start
	for {
		at := from - 1
		for at >= 0 && space(at) {
			at--
		}
		if at < 0 || masked[at] != '.' {
			break
		}
		at--
		if at >= 0 && masked[at] == '?' {
			at--
		}
		for at >= 0 && space(at) {
			at--
		}
		// One receiver segment: a name with any type arguments and any call or
		// index after it.
		for at >= 0 && strings.IndexByte(")]}", masked[at]) >= 0 {
			depth := 0
			for ; at >= 0; at-- {
				if strings.IndexByte(")]}", masked[at]) >= 0 {
					depth++
				} else if strings.IndexByte("([{", masked[at]) >= 0 {
					if depth--; depth == 0 {
						at--
						break
					}
				}
			}
			for at >= 0 && space(at) {
				at--
			}
		}
		if at >= 0 && masked[at] == '>' {
			at = savedNewTypeArgumentsStart(masked, at) - 1
		}
		for at >= 0 && isApexIdentifierChar(masked[at]) {
			at--
		}
		if at+1 >= from {
			break
		}
		from = at + 1
	}
	// The receiver new X(..) starts at new: an error of its constructor or type
	// leaves the call unreported.
	//
	// NATIVE GqRecv GqStmt testdata/conformance/unknown_methods/org.tsv:2-3060 deploy 50.0-68.0
	at := from - 1
	for at >= 0 && space(at) {
		at--
	}
	if at >= 2 && at != from-1 && strings.EqualFold(string(masked[at-2:at+1]), "new") && (at == 2 || !isApexIdentifierChar(masked[at-3])) {
		from = at - 2
	}
	return from, open, to
}

// savedSourceReceiverMissingMethod reports a call of a method that no class in
// the receiver's hierarchy declares, when that hierarchy is project source. An
// abstract class does not have the interface methods it leaves open (GmAbs).
// A receiver that shares its name with a platform type that is written without
// a namespace, a platform parent and Object's methods are left to the other
// checks, and semaMayReadSObject excludes a value that may be an SObject.
//
// NATIVE b01 to b14 b18 b19 b24 internal/apextest/testdata/conformance/anonymous_missing_methods/org.tsv 50.0, 62.0, 68.0
func (a *Analyzer) savedSourceReceiverMissingMethod(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, receiverType, method string, scope irSemaScope, from, bodyOffset int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	checked := scope.anonymous || savedApexType(typ) || member.Kind == apexast.DeclarationTrigger && !skipProjectDiagnosticType(typ)
	if !checked || len(expr.NamedArgs) != 0 || strings.ContainsAny(method, ".:") || semaObjectMethodName(method) {
		return diagnostic.Diagnostic{}, false
	}
	receiver, ok := model.lookupName(receiverType)
	if !ok || semaKnownFluentHelperMethod(method) || savedNameNeedsNoNamespace(model, semaShortTypeKey(receiver.name)) || !savedSourceHierarchyWithout(model, receiver, method, make(map[string]bool)) ||
		a.semaCallMayReadSObject(expr, scope, model, typ.Name) {
		return diagnostic.Diagnostic{}, false
	}
	if name, _, qualified := splitSemaMethodPath(expr.Callee); qualified && !strings.Contains(name, ".") {
		if _, static := semaPlatformMethodSignatureForMode(model, name, method, "class"); static {
			return diagnostic.Diagnostic{}, false // Test.isRunningTest() beside a field named Test
		}
	}
	for _, outer := range semaEnclosingTypeNames(receiver.name) {
		if members, known := model.lookupName(outer); !known || len(members.methods[normalizeName(method)]) != 0 {
			// A static method of the outer class is found and gets another
			// error (GmOuter.In).
			return diagnostic.Diagnostic{}, false
		}
	}
	start := bodyOffset + expr.Pos
	end := semaCallTokenEnd(source, start, method)
	if end == 0 {
		return diagnostic.Diagnostic{}, false
	}
	argTypes := irCallArgTypes(a, expr.Args, scope, model, typ.Name)
	if semaArgTypesContainUnknown(argTypes) {
		return diagnostic.Diagnostic{}, false
	}
	d := unknownCallDiagnostic(typ, member, expr.Callee, from, max(end, from+1), source)
	d.NativeMessage = fmt.Sprintf("%s%s(%s) from the type %s", missingMethodPrefix, source[start:end], savedArgumentTexts(model, argTypes), receiver.name)
	d.CallTokenEnd = end
	if scope.anonymous {
		position := semaPosition(source, start)
		d.NativePosition = &position
	}
	return d, true
}

// savedNameNeedsNoNamespace reports a platform type that code can write by this
// name alone. compression.Helper is no such type: Helper is the project's.
func savedNameNeedsNoNamespace(model *semaTypeMemberView, name string) bool {
	return slices.ContainsFunc(semaPlatformTypesNamed(model, name), func(platform typeMembers) bool {
		return platform.namespace == "" || strings.EqualFold(platform.namespace, "System") || strings.EqualFold(platform.namespace, "Schema")
	})
}

// missingMethodText is the compiler's text for a call that matches no method, or
// "" when an argument has an error of its own.
func missingMethodText(model *semaTypeMemberView, method string, argTypes []string, receiver string) string {
	if semaArgTypesContainUnknown(argTypes) {
		return ""
	}
	return missingMethodPrefix + method + "(" + savedArgumentTexts(model, argTypes) + ") from the type " + receiver
}

func savedArgumentTexts(model *semaTypeMemberView, argTypes []string) string {
	texts := make([]string, len(argTypes))
	for i, argType := range argTypes {
		if texts[i] = savedReturnTypeText(model, argType); strings.EqualFold(argType, "null") {
			texts[i] = "NULL"
		}
	}
	return strings.Join(texts, ", ")
}

func savedSourceHierarchyWithout(model *semaTypeMemberView, members typeMembers, method string, seen map[string]bool) bool {
	if members.platform || members.dependency || members.sobject || members.dataWeaveScriptResource || members.namespace != "" ||
		members.kind != apexast.DeclarationClass && members.kind != apexast.DeclarationInterface ||
		hasModifier(members.modifiers, vm.AnonymousClassModifier) || len(members.methods[normalizeName(method)]) != 0 {
		return false
	}
	if seen[normalizeName(members.name)] {
		return true
	}
	seen[normalizeName(members.name)] = true
	var parents []string
	if members.superClass != "" {
		parents = append(parents, members.superClass)
	}
	if members.kind == apexast.DeclarationInterface {
		parents = append(parents, members.interfaces...)
	}
	for _, name := range parents {
		parent, ok := model.lookupName(resolveNestedTypeName(model, members.name, name))
		if !ok || !savedSourceHierarchyWithout(model, parent, method, seen) {
			return false
		}
	}
	return true
}
