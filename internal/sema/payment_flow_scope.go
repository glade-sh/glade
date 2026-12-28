package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Give only captured method bodies a private view of these interface edges.
// The shared platform table and hydration cache remain at their base shape.
func semaPaymentFlowView(model *semaTypeMemberView) *semaTypeMemberView {
	result := *model
	result.current = make(map[string]typeMembers, len(model.current)+4)
	for key, value := range model.current {
		result.current[key] = value
	}
	result.methodFamilies = nil
	result.lastMethodFamilyValid = false
	result.answers, result.inference = &semaNameAnswers{}, nil
	for _, name := range []string{"commercepayments.SaleRequest", "commercepayments.AuthorizationReversalRequest", "commercepayments.SaleResponse", "commercepayments.AuthorizationReversalResponse"} {
		key := normalizeName(name)
		members, ok := model.lookup(key)
		if !ok || !members.platform {
			continue
		}
		edge := typesys.PaymentAdapterInterface(name)
		target, ok := model.lookup(normalizeName(edge))
		if !ok || !target.platform {
			continue
		}
		members.interfaces = append(append([]string(nil), members.interfaces...), edge)
		result.current[key] = members
	}
	return &result
}

func semaPaymentFlowRoute(typ typesys.TypeSymbol, member typesys.MemberSymbol, model *semaTypeMemberView) bool {
	return (model.anonymous || typ.IsTest && member.IsTest) && typesys.PaymentFlowCapturedVersion(typ.EffectiveAPIVersion)
}

func semaPaymentFlowInterfaceAssignment(typ typesys.TypeSymbol, member typesys.MemberSymbol, model *semaTypeMemberView, target, value string) bool {
	if !(model.anonymous || typ.IsTest) || target == "" || !strings.EqualFold(typesys.PaymentFlowCapturedInterface(value, typ.EffectiveAPIVersion), target) {
		return false
	}
	if strings.EqualFold(target, "commercepayments.PaymentGatewayRequest") &&
		!(model.anonymous && !model.anonymousLocalMethod || typ.IsTest && member.IsTest) {
		return false
	}
	targetMembers, ok := model.lookup(normalizeName(target))
	if !ok || !targetMembers.platform {
		return false
	}
	valueMembers, ok := model.lookup(normalizeName(value))
	return ok && valueMembers.platform
}

func (a *Analyzer) semaPaymentFlowContextInitializer(typ typesys.TypeSymbol, member typesys.MemberSymbol, targetType string, inst ir.Instruction, scope irSemaScope, model *semaTypeMemberView) bool {
	const context = "commercepayments.PaymentGatewayContext"
	expr := inst.Expr
	if !strings.EqualFold(targetType, context) ||
		expr.Kind != ir.ExprCall || !strings.EqualFold(expr.Callee, "new:"+context) ||
		len(expr.Args) != 2 || len(expr.NamedArgs) != 0 || expr.Args[1].Kind != ir.ExprVariable ||
		!semaPaymentFlowRoute(typ, member, model) {
		return false
	}
	args := irCallArgTypes(a, expr.Args, scope, model, typ.Name)
	request := strings.ToLower(args[0])
	expected := ""
	switch request {
	case "commercepayments.salerequest":
		expected = "commercepayments.RequestType.Sale"
	case "commercepayments.authorizationreversalrequest":
		expected = "commercepayments.RequestType.AuthorizationReversal"
	default:
		return false
	}
	if !strings.EqualFold(expr.Args[1].Name, expected) {
		if model.anonymous {
			if model.anonymousLocalMethod || request != "commercepayments.salerequest" ||
				!strings.EqualFold(expr.Args[1].Name, "commercepayments.RequestType.AuthorizationReversal") {
				return false
			}
		} else if !scope.hasNonFieldBinding(expr.Args[0].Name) ||
			!vm.SavedSaleContextWithReversalType(inst.Op, expr, request, typ.EffectiveAPIVersion) {
			return false
		}
	}
	target, ok := model.lookup(normalizeName(context))
	if !ok || !target.platform {
		return false
	}
	requestType, ok := model.lookup(normalizeName(args[0]))
	return ok && requestType.platform
}

// Payment request constructors take Double amounts. The reversal overload was
// introduced in API 51. A Decimal argument fails overload resolution first.
// NATIVE dependent_columns/org.tsv:287,347-348 and g2p_payment_anon/org.tsv:22-25
func semaPaymentRequestConstructorMessage(typ typesys.TypeSymbol, model *semaTypeMemberView, name string, args []string, named int) string {
	if named != 0 || len(args) == 0 {
		return ""
	}
	// Before 50.0 the earlier, narrower check remains.
	if !newRefusals(typ) && (!(model.anonymous || typ.IsTest) || !typesys.PaymentFlowCapturedVersion(typ.EffectiveAPIVersion) ||
		strings.EqualFold(name, "commercepayments.postauthorizationrequest")) {
		return ""
	}
	canonical := ""
	arity := 1
	switch strings.ToLower(name) {
	case "commercepayments.authorizationrequest":
		canonical = "commercepayments.AuthorizationRequest"
	case "commercepayments.postauthorizationrequest":
		canonical = "commercepayments.PostAuthorizationRequest"
	case "commercepayments.salerequest":
		canonical = "commercepayments.SaleRequest"
	case "commercepayments.capturerequest":
		canonical, arity = "commercepayments.CaptureRequest", 2
	case "commercepayments.referencedrefundrequest":
		canonical, arity = "commercepayments.ReferencedRefundRequest", 2
	case "commercepayments.authorizationreversalrequest":
		canonical, arity = "commercepayments.AuthorizationReversalRequest", 2
	default:
		return ""
	}
	if len(args) != arity || (arity == 2 && !strings.EqualFold(args[1], "String") && !strings.EqualFold(args[1], "Id")) {
		return ""
	}
	target, ok := model.lookup(normalizeName(name))
	if !ok || !target.platform {
		return ""
	}
	if !strings.EqualFold(args[0], "Decimal") {
		return ""
	}
	return "Constructor not defined: [" + canonical + "].<Constructor>(" + strings.Join(args, ", ") + ")"
}

// The adapter receives and returns interface views of concrete payment DTOs.
func semaPaymentAdapterInterface(target, value string, model *semaTypeMemberView) bool {
	if target == "" || !strings.EqualFold(typesys.PaymentAdapterInterface(value), target) {
		return false
	}
	source, ok := model.lookup(normalizeName(value))
	destination, found := model.lookup(normalizeName(target))
	return ok && found && source.platform && destination.platform
}

// Returning a concrete response exposes it through the gateway interface;
// ordinary assignments still follow the scoped payment flow rules.
func semaReturnAssignableToType(target, value string, model *semaTypeMemberView) bool {
	return semaAssignableToType(target, value, model) ||
		(strings.EqualFold(target, "commercepayments.GatewayResponse") && semaPaymentAdapterInterface(target, value, model))
}
