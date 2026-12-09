package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/typesys"
)

func savedStandardObjectDefaultDeveloper(features []string) bool {
	plain := false
	for _, feature := range features {
		switch feature {
		case project.PlainDeveloperObjectShape:
			plain = true
		case project.StandardFieldEditionDeveloper, project.PlainDeveloperDescribeShape:
		default:
			return false
		}
	}
	return plain
}

var (
	savedPublicSectorShape            = []string{project.StandardFieldEditionDeveloper, "PublicSectorAccess"}
	savedEnterpriseCommerceShape      = []string{project.StandardFieldEditionEnterprise, "B2BCommerce", "Communities", "CommerceEnabled", "NetworksEnabled"}
	savedDeveloperCommerceOrdersShape = []string{
		project.StandardFieldEditionDeveloper, "B2BCommerce", "Communities", "CommerceEnabled", "NetworksEnabled",
		"MultiCurrency", "OrderManagement", "OrderSaveBehaviorBoth", "OrderManagementEnabled", "EnhancedCommerceOrders",
	}
)

func savedStandardObjectShape(features, required []string) bool {
	if len(features) != len(required) {
		return false
	}
	for _, name := range required {
		if !slices.ContainsFunc(features, func(feature string) bool { return strings.EqualFold(name, feature) }) {
			return false
		}
	}
	return true
}

func savedStandardObjectAPI(typ typesys.TypeSymbol, model *semaTypeMemberView) int {
	if !semaNamedApexSourceType(typ) || model.anonymous {
		return 0
	}
	api, _ := apexversion.Major(typ.EffectiveAPIVersion)
	return api
}

func savedStandardObjectTypeUnavailable(typ typesys.TypeSymbol, object string, model *semaTypeMemberView) bool {
	if !savedStandardObjectUnavailableAtAPI(typ, object, model) {
		return false
	}
	members, _, known := semaLookupTypeMembers(model, object)
	return known && members.sobject
}

func savedStandardObjectUnavailableAtAPI(typ typesys.TypeSymbol, object string, model *semaTypeMemberView) bool {
	var first, last int
	var shape []string
	switch {
	case strings.EqualFold(object, "AttributePicklistValue"):
		// Grid int6 chunk 06, anonfixture-b658ca58c7d5e1bb5ab7f4a5.
		api := savedStandardObjectAPI(typ, model)
		return api >= 50 && api < 57 && savedStandardObjectDefaultDeveloper(model.state.base.orgShapeFeatures)
	case strings.EqualFold(object, "WebCartAdjustmentBasis"):
		// Grid int6 chunk 03, methodfixture-a34cbd9dd5bbc15bf272e4d4.
		first, last = 50, 53
		shape = savedDeveloperCommerceOrdersShape
	case strings.EqualFold(object, "RegulatoryTrxnFee"):
		// Grid int6 chunk 00, anonfixture-5f4306945de0d9d5d2740e71.
		first, last = 50, 50
		shape = savedPublicSectorShape
	case strings.EqualFold(object, "FlowOrchestrationWorkItem"):
		// fixture-companion-deployment rejects the token at 50.0–53.0
		// (U0344, U0375) and accepts it starting at 54.0.
		first, last = 50, 53
	default:
		return false
	}
	api := savedStandardObjectAPI(typ, model)
	return api >= first && api <= last && (shape == nil || savedStandardObjectShape(model.state.base.orgShapeFeatures, shape))
}

func savedFlowInterviewStatusUnavailable(typ typesys.TypeSymbol, object, field string, model *semaTypeMemberView) bool {
	// Grid int6 chunks 09 and 10 capture only API 50 for the missing field.
	if !strings.EqualFold(object, "FlowInterview") || !strings.EqualFold(field, "InterviewStatus") ||
		savedStandardObjectAPI(typ, model) != 50 || !savedStandardObjectDefaultDeveloper(model.state.base.orgShapeFeatures) {
		return false
	}
	members, _, known := semaLookupTypeMembers(model, object)
	return known && members.sobject
}

func savedWebStoreCartOptionUnavailable(typ typesys.TypeSymbol, object, field string, model *semaTypeMemberView) bool {
	if !strings.EqualFold(object, "WebStore") {
		return false
	}
	var last int
	switch strings.ToLower(field) {
	case "optionscartcalculateenabled":
		last = 58
	case "optionssplitshipmentenabled":
		last = 59
	default:
		return false
	}
	api := savedStandardObjectAPI(typ, model)
	return api >= 56 && api <= last && savedStandardObjectShape(model.state.base.orgShapeFeatures, savedEnterpriseCommerceShape)
}

func savedSObjectTokenDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, name string, scope irSemaScope, model *semaTypeMemberView, nameStart int, source string, callReceiver bool) (diagnostic.Diagnostic, bool) {
	object, field, _ := strings.Cut(name, ".")
	if !strings.EqualFold(field, "SObjectType") || !savedStandardObjectTypeUnavailable(typ, resolveNestedTypeName(model, typ.Name, object), model) ||
		!semaIRExprLooksLikeStaticSObjectToken(name, scope, model) {
		return diagnostic.Diagnostic{}, false
	}
	if callReceiver || member.Kind == apexast.DeclarationField {
		// These saved expression forms were captured on a plain Developer org at 53.
		features := model.state.base.orgShapeFeatures
		if !strings.EqualFold(object, "FlowOrchestrationWorkItem") || savedStandardObjectAPI(typ, model) != 53 ||
			!(savedStandardObjectDefaultDeveloper(features) || slices.Equal(features, []string{project.UnspecifiedStandardFieldShape})) {
			return diagnostic.Diagnostic{}, false
		}
	}
	start, end, found := semaIRNameSpan(source, nameStart, name)
	if callReceiver {
		object = name
	} else {
		end = start + len(object)
	}
	message := "Variable does not exist: " + object
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message,
		File: typ.File, Range: semaRange(source, start, end), HasNativeTokenRange: found}, true
}
