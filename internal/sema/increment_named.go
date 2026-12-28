package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
)

// checkIRNestedIncrement applies the class rule to an increment inside a
// larger expression: a ternary branch, an argument, an operand or a return.
func (a *Analyzer) checkIRNestedIncrement(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope *irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) ([]diagnostic.Diagnostic, bool) {
	if scope.anonymous {
		// A saved property keeps its setter visibility in Execute Anonymous.
		// NATIVE testdata/member_expression_routes/org.tsv:6-9,26-29
		target, ok := a.semaNamedIncrementTarget(*expr.Left, typ, member, *scope, model, bodyOffset+pos, source)
		if ok && target.private != nil {
			return []diagnostic.Diagnostic{*target.private}, true
		}
		return nil, false
	}
	target, operand, ok := a.semaCapturedIncrement(typ, member, ir.Instruction{Op: ir.OpReturn, Expr: expr, Pos: pos}, *scope, bodyOffset, source, model)
	if !ok {
		return nil, false
	}
	return semaIncrementDiagnostics(typ, member, expr.Callee, target, operand, bodyOffset+pos, source), true
}

// semaNamedIncrementTarget resolves the operand of ++ or -- in class code.
// Every operator takes a variable, a field, a property or a list element,
// whatever expression holds it and whoever reads the result. A call result and
// a safe navigation are values, not targets. An operand it cannot resolve
// keeps the ordinary check.
// NATIVE class increments internal/apextest/testdata/conformance/increment-receivers/org.tsv
func (a *Analyzer) semaNamedIncrementTarget(node ir.Expr, typ typesys.TypeSymbol, member typesys.MemberSymbol, scope irSemaScope, model *semaTypeMemberView, start int, source string) (semaIncrementTarget, bool) {
	if message, hidden := a.hiddenOperand(node, scope, model); hidden && (node.Kind == ir.ExprCall || strings.Contains(node.Name, ".") || strings.HasPrefix(message, hiddenFieldPrefix)) {
		// The ordinary check places the error at the name.
		return semaIncrementTarget{}, false
	}
	if target, blocked := a.semaNamedIncrementReceiver(node, typ, member, scope, model, start, source); blocked {
		return target, true
	}
	switch node.Kind {
	case ir.ExprLiteral:
		return semaIncrementTarget{shape: "()"}, true
	case ir.ExprVariable:
		dot := strings.LastIndexByte(node.Name, '.')
		if dot >= 0 {
			receiver, receiverType := node.Name[:dot], ""
			if strings.Contains(receiver, ".") {
				receiverType = a.inferIRExprType(ir.Expr{Kind: ir.ExprVariable, Name: receiver}, scope, model, typ.Name)
			}
			if receiverType == "" {
				receiverType = semaIRReceiverType(receiver, scope, model, typ.Name)
			}
			reader := semaBehindValue
			if semaReceiverExprLooksLikeType(receiver, scope, model) {
				reader = semaBehindType
			}
			return semaNamedIncrementField(receiverType, node.Name[dot+1:], reader, typ, member, model, start, source)
		}
		if binding, ok := scope.binding(node.Name); ok && binding.origin != irSemaOriginField {
			return semaIncrementTarget{}, binding.origin != irSemaOriginFinalLocal
		}
		if _, visible, declared := semaUnqualifiedWriteTarget(model, typ, member, node.Name); declared && !visible {
			d := typeContractNativeDiagnostic(typ, "Variable does not exist: "+node.Name, start, start+1, source)
			return semaIncrementTarget{private: &d}, true
		}
		// An inner class also names the static members of its outer class.
		for owner := typ.Name; owner != ""; {
			if target, ok := semaNamedIncrementField(owner, node.Name, semaBareName, typ, member, model, start, source); ok {
				return target, true
			}
			owner = owner[:max(strings.LastIndexByte(owner, '.'), 0)]
		}
	case ir.ExprCall:
		switch {
		case node.Operator == "[]" && node.Callee == "get" && node.Left != nil:
			base, _ := semaGenericBaseAndArgs(a.inferIRExprType(*node.Left, scope, model, typ.Name))
			return semaIncrementTarget{}, strings.EqualFold(base, "List")
		case strings.HasPrefix(node.Callee, "__field:") && node.Left != nil:
			return semaNamedIncrementField(a.inferIRExprType(*node.Left, scope, model, typ.Name), strings.TrimPrefix(node.Callee, "__field:"), semaBehindValue, typ, member, model, start, source)
		case !strings.HasPrefix(node.Callee, "__"):
			return semaIncrementTarget{shape: "()"}, true
		}
	}
	return semaIncrementTarget{}, false
}

// semaNamedIncrementReceiver reports what stops the write before its last step:
// a safe navigation anywhere in the chain, or a receiver field the caller may
// not read.
// NATIVE internal/apextest/testdata/conformance/collection_increment.json C122-C160 even
func (a *Analyzer) semaNamedIncrementReceiver(node ir.Expr, typ typesys.TypeSymbol, member typesys.MemberSymbol, scope irSemaScope, model *semaTypeMemberView, start int, source string) (semaIncrementTarget, bool) {
	hidden := func(receiverType, field string, reader semaFieldReader) (semaIncrementTarget, bool) {
		if receiverType == "" || isSemaSObjectLike(receiverType, model) {
			return semaIncrementTarget{}, false
		}
		target := semaHiddenIncrementField(receiverType, field, reader, typ, member, model, start, source)
		return target, target.private != nil
	}
	switch node.Kind {
	case ir.ExprVariable:
		if strings.Contains(node.Name, "?") {
			return semaIncrementTarget{shape: "?"}, true
		}
		first := strings.IndexByte(node.Name, '.')
		for dot := first; dot >= 0; {
			next := strings.IndexByte(node.Name[dot+1:], '.')
			if next < 0 {
				break
			}
			next += dot + 1
			receiver := a.inferIRExprType(ir.Expr{Kind: ir.ExprVariable, Name: node.Name[:dot]}, scope, model, typ.Name)
			if dot == first && receiver == "" {
				receiver = semaIRReceiverType(node.Name[:dot], scope, model, typ.Name)
			}
			reader := semaBehindValue
			if dot == first && semaReceiverExprLooksLikeType(node.Name[:dot], scope, model) {
				reader = semaBehindType
			}
			if target, blocked := hidden(receiver, node.Name[dot+1:next], reader); blocked {
				return target, true
			}
			dot = next
		}
	case ir.ExprCall:
		if strings.HasPrefix(node.Callee, "__safe_") {
			return semaIncrementTarget{shape: "?"}, true
		}
		if node.Left == nil {
			return semaIncrementTarget{}, false
		}
		if target, blocked := a.semaNamedIncrementReceiver(*node.Left, typ, member, scope, model, start, source); blocked {
			return target, true
		}
		if field, ok := strings.CutPrefix(node.Left.Callee, "__field:"); ok && node.Left.Left != nil {
			return hidden(a.inferIRExprType(*node.Left.Left, scope, model, typ.Name), field, semaBehindValue)
		}
	}
	return semaIncrementTarget{}, false
}

// semaNamedIncrementField resolves one field or property as a target and
// records why the caller may not write it.
func semaNamedIncrementField(receiverType, field string, reader semaFieldReader, typ typesys.TypeSymbol, member typesys.MemberSymbol, model *semaTypeMemberView, start int, source string) (semaIncrementTarget, bool) {
	var target semaIncrementTarget
	if receiverType == "" {
		return target, false
	}
	resolved, ok := semaResolveFieldPathFor(model, receiverType, field, reader)
	if !ok {
		return target, false
	}
	if isSemaSObjectLike(receiverType, model) {
		_, ok := semaIncrementFieldStep(".", receiverType, field, false, typ, member, model, start, source, &target)
		return target, ok
	}
	if hidden := semaHiddenIncrementField(receiverType, field, reader, typ, member, model, start, source); hidden.private != nil {
		return hidden, true
	}
	switch resolved.member.Kind {
	case apexast.DeclarationProperty:
		// NATIVE testdata/member_expressions/org.tsv:154-173,178-181,230-245
		if !typeContractPropertyHasAccessor(resolved.member, "set") ||
			!typeContractPropertyAssignmentAllowed(typ, member, resolved, reader == semaBareName, reader == semaBehindType, model) {
			d := typeContractNativeDiagnostic(typ, "Variable is not visible: "+resolved.owner+"."+resolved.member.Name, start, start+1, source)
			target.private = &d
			return target, true
		}
		if !typeContractPropertyHasAccessor(resolved.member, "get") {
			return target, false
		}
	case apexast.DeclarationField:
	default:
		return target, false
	}
	if _, blocked := semaFinalMemberAssignmentDiagnostic(typ, member, resolved, start, start+1, source); blocked {
		target.final = &resolved
	}
	return target, true
}

// semaHiddenIncrementField records a field of a class the caller may not see.
func semaHiddenIncrementField(receiverType, field string, reader semaFieldReader, typ typesys.TypeSymbol, member typesys.MemberSymbol, model *semaTypeMemberView, start int, source string) semaIncrementTarget {
	resolved, ok := semaResolveFieldPathFor(model, receiverType, field, reader)
	if !ok {
		return semaIncrementTarget{}
	}
	d, blocked := checkSemaMemberAccess(typ, member, field, resolved, start, start+1, source, model)
	if !blocked {
		return semaIncrementTarget{}
	}
	d.NativeMessage = "Variable is not visible: " + resolved.owner + "." + resolved.member.Name
	return semaIncrementTarget{private: &d}
}
