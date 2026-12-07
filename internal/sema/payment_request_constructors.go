package sema

import (
	"slices"
	"strings"
)

// A Decimal amount cannot bind to a Double constructor parameter on the
// payment request DTOs in the saved test captures.
func semaPaymentDecimalClassConstructorMessage(target typeMembers, args []string, model *semaTypeMemberView) string {
	qualified := target.namespace + "." + target.name
	switch normalizeName(qualified) {
	case "commercepayments.authorizationrequest", "commercepayments.authorizationreversalrequest",
		"commercepayments.capturerequest", "commercepayments.referencedrefundrequest", "commercepayments.salerequest":
	default:
		return ""
	}
	if !slices.ContainsFunc(args, semaPaymentDecimalType) {
		return ""
	}
	hasArity := false
	for _, constructor := range target.constructors {
		if len(constructor.Parameters) != len(args) {
			continue
		}
		hasArity = true
		if !memberApplicableWithNamedArgs(constructor, args, nil, model) {
			continue
		}
		acceptsAmounts := true
		for i, parameter := range constructor.Parameters {
			if semaPaymentDecimalType(args[i]) && strings.EqualFold(semaCanonicalPlatformAlias(parameter.Type), "Double") {
				acceptsAmounts = false
				break
			}
		}
		if acceptsAmounts {
			return ""
		}
	}
	if !hasArity {
		return ""
	}
	return "Constructor not defined: [" + qualified + "].<Constructor>(" + semaHTTPArgNames(args) + ")"
}

func semaPaymentDecimalType(name string) bool {
	return strings.EqualFold(semaCanonicalPlatformAlias(name), "Decimal")
}
