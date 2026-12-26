package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
)

// This file places the errors of a saved class at the token the compiler
// reports. The class and every class that depends on it have this position
// (compile_gate.go). The token follows from the kind of the rejected
// expression, not from the type it names: the method name of a call, new of a
// construction, the last name of a field read or write, and the first name of
// a type reference.
//
// NATIVE dependent positions testdata/conformance/dependent_columns/org.tsv:2-356 deploy 50.0-68.0

// atNativeToken records the compiler's position at offset. Range keeps the
// span that ordering and de-duplication use. An anonymous body and an error
// that already has a native position keep theirs.
func atNativeToken(typ typesys.TypeSymbol, d diagnostic.Diagnostic, source string, offset int) diagnostic.Diagnostic {
	if d.NativePosition != nil || d.HasNativeTokenRange || offset < 0 || offset >= len(source) || !savedApexType(typ) {
		return d
	}
	position := semaPosition(source, offset)
	if stripped := savedCommentPosition(source, position); stripped != nil {
		position = *stripped
	}
	d.NativePosition = &position
	return d
}

// atExpressionToken places an error of an expression of a body at the token pos
// that the parser recorded for its kind (ir.Expr.Pos). Zero means none.
func atExpressionToken(typ typesys.TypeSymbol, d diagnostic.Diagnostic, source string, bodyOffset, pos int) diagnostic.Diagnostic {
	if pos <= 0 {
		return d
	}
	return atNativeToken(typ, d, source, bodyOffset+pos)
}

// atAssignedMember places an error of the assignment target name, whose
// statement starts at offset, at the last name of the target.
func atAssignedMember(typ typesys.TypeSymbol, d diagnostic.Diagnostic, source string, offset int, name string) diagnostic.Diagnostic {
	_, end, found := semaIRNameSpan(source, offset, name)
	if !found {
		return d
	}
	return atNativeToken(typ, d, source, end-len(name[strings.LastIndexByte(name, '.')+1:]))
}

// hiddenPlatformType names a platform type that exists and that the org does
// not let a class use at this API version.
func hiddenPlatformType(version, reference string, model *semaTypeMemberView) string {
	reference = strings.TrimSpace(reference)
	name, hidden := strings.CutPrefix(paymentNotificationVisibilityMessage(version, reference), "Type is not visible: ")
	if !hidden {
		name = semaHTTPInvisibleType(reference)
	}
	if !strings.EqualFold(name, reference) || semaProjectTypeShadowsPlatform(model, reference) {
		return "" // also for a name behind a hidden type, which has no capture
	}
	// A project class named like the namespace hides it: Functions.Function is
	// then the inner class. No capture covers this, so it is no error of its own.
	if namespace, _, _ := strings.Cut(reference, "."); model != nil {
		if members, known := model.lookupName(namespace); known && !members.platform && !members.sobject {
			return ""
		}
	}
	return name
}

// hiddenByDeclaringClass reports a member of another class with a hidden platform
// type. That class has the error, and typ is only a dependent of it
// (dependent_columns/org.tsv Ag11D*), so the use has no error of its own.
func hiddenByDeclaringClass(model *semaTypeMemberView, typ typesys.TypeSymbol, declaring, typeText string) bool {
	return !strings.EqualFold(topLevelTypeName(typ.Name), topLevelTypeName(declaring)) && hiddenPlatformType(typ.EffectiveAPIVersion, typeText, model) != ""
}

// namesHiddenPlatformType reports whether a type text has a hidden platform
// type in it.
func namesHiddenPlatformType(version, typeText string, model *semaTypeMemberView) bool {
	return slices.ContainsFunc(extractTypeNames(typeText), func(name string) bool {
		return hiddenPlatformType(version, name, model) != ""
	})
}

// withoutPlatformInitializerErrors drops the errors of a field initializer about
// a hidden platform type. Glade does not reject them yet (Ag11RXmInitFn).
func withoutPlatformInitializerErrors(rows []diagnostic.Diagnostic, version string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	return slices.DeleteFunc(rows, func(d diagnostic.Diagnostic) bool {
		return d.Code == nestedTypeVisibilityCode && namesHiddenPlatformType(version, hiddenTypeName(d.NativeMessage), model)
	})
}

// uncapturedPlatformLiteral reports a class literal of a hidden platform type
// that Glade accepts: every one but those semaHTTPInvisibleType names and the
// captured list in a method body.
//
// NATIVE Ag11RXClsList testdata/conformance/dependent_columns/org.tsv:297 deploy 50.0-68.0
func uncapturedPlatformLiteral(typ typesys.TypeSymbol, member typesys.MemberSymbol, typeText string, model *semaTypeMemberView) bool {
	if model.anonymous || !savedApexType(typ) || semaHTTPInvisibleType(typeText) != "" || !namesHiddenPlatformType(typ.EffectiveAPIVersion, typeText, model) {
		return false
	}
	accessor := strings.Contains(member.Name, ".")
	return member.Kind != apexast.DeclarationMethod || accessor || !strings.EqualFold(strings.Join(strings.Fields(typeText), ""), "List<functions.Function>")
}

// hiddenLiteralElement gives the message for a collection literal with elements
// of a hidden project type. Glade does not reject a hidden platform type there
// yet: only the empty construction has a row (Ag11RFnNewList).
func (a *Analyzer) hiddenLiteralElement(model *semaTypeMemberView, typ typesys.TypeSymbol, typeText string) (string, bool) {
	_, displays, _ := a.nestedTypeVisibility(model, typ, typeText)
	for _, display := range displays {
		if hiddenPlatformType(typ.EffectiveAPIVersion, display, model) == "" {
			return "Type is not visible: " + display, true
		}
	}
	return "", false
}

// ownerIsSavedType reports whether owner names a class of the project. The body
// of a trigger has an owner that is no type (semaTriggerOwner).
func ownerIsSavedType(model *semaTypeMemberView, owner string) bool {
	if strings.HasPrefix(owner, semaTriggerOwner("")) {
		return false // The model may know the methods of the trigger.
	}
	members, known := model.lookupName(owner)
	return known && !members.platform && !members.sobject && !members.dependency
}

// hiddenPlatformReference rejects an expression of a saved class that starts
// with a hidden platform type: the receiver of a static call or a class
// literal. namePos locates the type in the body. The caller asks its scope
// first: a variable named like the namespace hides the type of a receiver. An
// inner class or enum of that name, own or inherited, hides it as well.
func (a *Analyzer) hiddenPlatformReference(typ typesys.TypeSymbol, reference string, namePos, bodyOffset int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	if model.anonymous || !savedApexType(typ) {
		return diagnostic.Diagnostic{}, false
	}
	name := hiddenPlatformType(typ.EffectiveAPIVersion, reference, model)
	if name == "" {
		return diagnostic.Diagnostic{}, false
	}
	namespace, _, _ := strings.Cut(reference, ".")
	if members, known := model.lookupName(resolveNestedTypeName(model, typ.Name, namespace)); known && !members.platform && !members.sobject {
		return diagnostic.Diagnostic{}, false
	}
	start := bodyOffset + namePos
	return nestedTypeVisibilityDiagnostic(typ, "Type is not visible: "+name, semaRange(source, start, start+len(reference))), true
}

// savedHiddenFieldRead reports a read of a platform field the class may not
// use. The compiler gives that read no type, so an operator around it has no
// error of its own (dependent_columns/org.tsv Ag11RHaState2).
func savedHiddenFieldRead(typ typesys.TypeSymbol, expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) bool {
	dot := strings.LastIndexByte(expr.Name, '.')
	if expr.Kind != ir.ExprVariable || dot <= 0 || model.anonymous || !savedApexType(typ) {
		return false
	}
	receiver, scoped := scope.lookup(expr.Name[:dot])
	path := receiver + expr.Name[dot:]
	return scoped && semaHTTPFieldName(path, false) != "" && !semaProjectTypeShadowsPlatform(model, receiver) &&
		(semaAPI67RejectedPlatformField(path) || semaPlatformFieldPathUnavailable(typ.EffectiveAPIVersion, path))
}

// orderHiddenByStatement puts the errors of a body with a hidden type or field
// in the order of its statements, as the compiler lists them. The checks of a
// body run one after the other, so an error of a later statement can come first
// and a dependent class would name it. Errors of one statement keep their
// order, and an error outside the body, such as a missing return, comes last.
//
// NATIVE Ag11RXuOther testdata/conformance/dependent_columns/org.tsv:355-356 deploy 50.0-68.0
func orderHiddenByStatement(diagnostics []diagnostic.Diagnostic, version, source string, start, end int, model *semaTypeMemberView) {
	if len(diagnostics) < 2 || start < 0 || end > len(source) || !slices.ContainsFunc(diagnostics, func(d diagnostic.Diagnostic) bool {
		if name, caught := strings.CutPrefix(semaNativeDiagnosticText(d), "Catch block variable must be of type exception: "); caught {
			return hiddenPlatformType(version, name, model) != ""
		}
		return d.Code == nestedTypeVisibilityCode || strings.HasPrefix(d.Message, hiddenFieldPrefix+"System.")
	}) {
		return
	}
	ends := statementBoundaries(maskSavedSource(source[start:end]))
	statement := func(d diagnostic.Diagnostic) int {
		if d.Range == nil {
			return len(ends) + 1
		}
		at := d.Range.Start.Offset
		if d.NativePosition != nil {
			at = d.NativePosition.Offset
		}
		if at < start || at >= end {
			return len(ends) + 1
		}
		index, _ := slices.BinarySearch(ends, at-start)
		return index
	}
	slices.SortStableFunc(diagnostics, func(left, right diagnostic.Diagnostic) int { return statement(left) - statement(right) })
}

// statementBoundaries lists the offsets of the semicolons and braces that end
// or open a statement: not those of a for header or of a collection.
func statementBoundaries(masked []byte) []int {
	var ends []int
	var open []byte // brackets around the offset that belong to an expression
	last := byte(0)
	for at, c := range masked {
		switch c {
		case '(', '[':
			open = append(open, c)
		case ')', ']':
			if len(open) > 0 {
				open = open[:len(open)-1]
			}
		case '{':
			if len(open) > 0 || last == '>' || last == ']' {
				open = append(open, c)
			} else {
				ends = append(ends, at)
			}
		case '}':
			if len(open) > 0 {
				open = open[:len(open)-1]
			} else {
				ends = append(ends, at)
			}
		case ';':
			if len(open) == 0 {
				ends = append(ends, at)
			}
		}
		if !isWhitespace(c) {
			last = c
		}
	}
	return ends
}
