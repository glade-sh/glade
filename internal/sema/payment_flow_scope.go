package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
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

func semaPaymentFlowResponseAssignment(typ typesys.TypeSymbol, model *semaTypeMemberView, target, value string) bool {
	if !(model.anonymous || typ.IsTest) || !strings.EqualFold(target, "commercepayments.GatewayResponse") || !strings.EqualFold(typesys.PaymentFlowCapturedInterface(value, typ.EffectiveAPIVersion), target) {
		return false
	}
	targetMembers, ok := model.lookup(normalizeName(target))
	if !ok || !targetMembers.platform {
		return false
	}
	valueMembers, ok := model.lookup(normalizeName(value))
	return ok && valueMembers.platform
}

func (a *Analyzer) semaPaymentFlowContextInitializer(typ typesys.TypeSymbol, member typesys.MemberSymbol, targetType string, expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) bool {
	const context = "commercepayments.PaymentGatewayContext"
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
		return false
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
func semaPaymentRequestConstructorMessage(typ typesys.TypeSymbol, model *semaTypeMemberView, name string, args []string, named int) string {
	if !(model.anonymous || typ.IsTest) || !typesys.PaymentFlowCapturedVersion(typ.EffectiveAPIVersion) || named != 0 || len(args) == 0 {
		return ""
	}
	canonical := ""
	arity := 1
	switch strings.ToLower(name) {
	case "commercepayments.authorizationrequest":
		canonical = "commercepayments.AuthorizationRequest"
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
	if strings.EqualFold(name, "commercepayments.AuthorizationReversalRequest") && apexversion.Before(typ.EffectiveAPIVersion, 51) && (strings.EqualFold(args[0], "Integer") || strings.EqualFold(args[0], "Double")) {
		return "Method not added until version 51.0: void commercepayments.AuthorizationReversalRequest.<init>(Double, String)"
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
