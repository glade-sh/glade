package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
)

// semaAbsentQualifierSourceType reports a spelling Q.T or Q.T.U, written in
// a named class body at API 50.0-68.0, whose qualifier Q names no namespace,
// type or variable the body knows while T (or T.U) names an unnamespaced
// source type. Native deployment receipts (packaged_reference_errors/org.tsv,
// identical 50.0-68.0) reject such a reference and place its errors on the
// written tokens. Anonymous Apex, triggers, other APIs and a remainder that
// names no source type keep their existing rules.
// The reference has minSegments to maxSegments segments.
func (a *Analyzer) semaAbsentQualifierSourceType(typ typesys.TypeSymbol, member typesys.MemberSymbol, spelling string, minSegments, maxSegments int, scope irSemaScope, model *semaTypeMemberView) bool {
	if a == nil || model == nil || scope.anonymous || model.anonymous ||
		typ.Kind == apexast.DeclarationTrigger || member.Kind == apexast.DeclarationTrigger ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(typ.RequestedAPIVersion) {
		return false
	}
	parts := strings.Split(strings.TrimSpace(spelling), ".")
	if len(parts) < minSegments || len(parts) > maxSegments {
		return false
	}
	for _, part := range parts {
		if !semaIsPlainIdentifier(part) {
			return false
		}
	}
	root := parts[0]
	if _, scoped := scope.lookup(root); scoped || strings.Contains(root, "__") ||
		semaQualifierNamesKnownNamespace(a, root) || semaQualifierNamesProjectSource(a, root) {
		return false
	}
	if _, known := model.lookupName(root); known {
		return false
	}
	target, known := model.lookupName(strings.Join(parts[1:], "."))
	if !known || target.platform || target.dependency || target.sobject || target.namespace != "" {
		return false
	}
	return a.qualifiedTypeMissRejected(typ.Name, spelling, model, false)
}

// semaAbsentQualifierReceiverCaret moves the caret of a static call Q.T.m(...)
// that reports "Variable does not exist: Q.T" to Q, where native places it
// wherever the call sits in its statement (P_N05-P_N11, P_N19, P_N21,
// P_R05-P_R11, P_R19, P_R21, PrfOwnProbeT0 m_a04).
func (a *Analyzer) semaAbsentQualifierReceiverCaret(d *diagnostic.Diagnostic, typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, receiver string, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) {
	if expr.Left != nil || expr.NamePos <= 0 || d.NativeMessage != "Variable does not exist: "+receiver {
		return
	}
	if !a.semaAbsentQualifierSourceType(typ, member, receiver, 2, 2, scope, model) {
		return
	}
	start, end, found := semaIRNameSpan(source, bodyOffset+int(expr.NamePos), receiver)
	if !found {
		return
	}
	position := semaPosition(source, start)
	d.NativePosition = &position
	// A deployment reports the native wording at the receiver token, not the
	// call: the diagnostic then presents the native message and caret.
	d.Range = semaRange(source, start, end)
	d.HasNativeTokenRange = true
}

// semaAbsentQualifierConstructorReported reports whether the IR check already
// placed "Invalid type: ref" on the new token directly before typeStart in a
// named class body. The text constructor scan then adds no second error for
// the same expression (P_R01, P_R16 report it once).
func semaAbsentQualifierConstructorReported(irDiagnostics []diagnostic.Diagnostic, model *semaTypeMemberView, ref string, typeStart int, source string) bool {
	if model == nil || model.anonymous || typeStart > len(source) {
		return false
	}
	for _, d := range irDiagnostics {
		if d.Code != "GLADESEMA006" || !d.HasNativeTokenRange || d.NativeMessage != "Invalid type: "+ref || d.Range == nil {
			continue
		}
		start, end := d.Range.Start.Offset, d.Range.End.Offset
		if end-start != len("new") || end > typeStart || !strings.EqualFold(source[start:end], "new") {
			continue
		}
		if strings.TrimSpace(source[end:typeStart]) == "" {
			return true
		}
	}
	return false
}

func semaIsPlainIdentifier(text string) bool {
	for i := 0; i < len(text); i++ {
		if !isApexIdentifierChar(text[i]) {
			return false
		}
	}
	return text != ""
}

// absentQualifierSpelling returns the written type of a local whose
// declaration semaAbsentQualifierSourceType rejected.
func (s irSemaScope) absentQualifierSpelling(name string) string {
	binding, ok := s.binding(name)
	if !ok || binding.origin != irSemaOriginLocal && binding.origin != irSemaOriginFinalLocal {
		return ""
	}
	return binding.absentQualifierSpelling
}

// semaAbsentQualifierFollowOn reports the native errors for later uses of a
// local whose declared type Q.T or Q.T.U was rejected: v.m(...) reports
// "Variable does not exist: v" at v, and String.valueOf(e) for an enum local
// reports the unresolved valueOf signature at valueOf.
func (a *Analyzer) semaAbsentQualifierFollowOn(typ typesys.TypeSymbol, expr ir.Expr, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	receiver, method, qualified := splitSemaMethodPath(expr.Callee)
	if expr.Left != nil {
		if expr.Left.Kind != ir.ExprVariable || strings.Contains(expr.Left.Name, ".") {
			return diagnostic.Diagnostic{}, false
		}
		receiver, qualified = expr.Left.Name, true
	}
	if !qualified || receiver == "" || strings.Contains(receiver, ".") || strings.HasPrefix(method, "__") {
		return diagnostic.Diagnostic{}, false
	}
	if scope.absentQualifierSpelling(receiver) != "" {
		start := semaIRReceiverTokenStart(expr, bodyOffset, source)
		message := "Variable does not exist: " + receiver
		return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File,
			Range: semaRange(source, start, start+len(receiver)), HasNativeTokenRange: true}, true
	}
	if !strings.EqualFold(receiver, "String") || !strings.EqualFold(method, "valueOf") || len(expr.Args) != 1 || len(expr.NamedArgs) != 0 ||
		expr.Args[0].Kind != ir.ExprVariable || semaProjectTypeShadowsPlatform(model, "String") {
		return diagnostic.Diagnostic{}, false
	}
	if _, scoped := scope.lookup("String"); scoped {
		return diagnostic.Diagnostic{}, false
	}
	spelling := scope.absentQualifierSpelling(expr.Args[0].Name)
	if spelling == "" {
		return diagnostic.Diagnostic{}, false
	}
	_, rest, _ := strings.Cut(spelling, ".")
	if target, known := model.lookupName(rest); !known || target.kind != apexast.DeclarationEnum {
		return diagnostic.Diagnostic{}, false
	}
	start := bodyOffset + expr.Pos
	message := "Method does not exist or incorrect signature: void " + method + "(" + spelling + ") from the type " + receiver
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA008", Message: message, NativeMessage: message, File: typ.File,
		Range: semaRange(source, start, start+len(method)), HasNativeTokenRange: true}, true
}

// semaAbsentQualifierAssignment reports T.U w = v, where v is a local whose
// declared type Q.T.U was rejected and T.U names the same source type: native
// reports the illegal assignment from the written type at w.
func (a *Analyzer) semaAbsentQualifierAssignment(typ typesys.TypeSymbol, inst ir.Instruction, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	if inst.Expr.Kind != ir.ExprVariable || strings.Contains(inst.Expr.Name, ".") {
		return diagnostic.Diagnostic{}, false
	}
	spelling := scope.absentQualifierSpelling(inst.Expr.Name)
	if spelling == "" || strings.Count(spelling, ".") != 2 {
		return diagnostic.Diagnostic{}, false
	}
	_, rest, _ := strings.Cut(spelling, ".")
	declared, declaredKnown := model.lookupName(resolveNestedTypeReference(model, typ.Name, inst.Type))
	target, targetKnown := model.lookupName(rest)
	if !declaredKnown || !targetKnown || !strings.EqualFold(declared.name, target.name) || !strings.EqualFold(inst.Type, rest) {
		return diagnostic.Diagnostic{}, false
	}
	start, end, found := semaIRNameSpan(source, bodyOffset+inst.Pos+len(inst.Type), inst.Name)
	if !found {
		return diagnostic.Diagnostic{}, false
	}
	message := "Illegal assignment from " + spelling + " to " + inst.Type
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA018", Message: message, NativeMessage: message, File: typ.File,
		Range: semaRange(source, start, end), HasNativeTokenRange: true}, true
}
