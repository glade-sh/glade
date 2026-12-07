package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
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
	case strings.EqualFold(object, "WebCartAdjustmentBasis"):
		// Grid int6 chunk 03, methodfixture-a34cbd9dd5bbc15bf272e4d4.
		first, last = 50, 53
		shape = savedDeveloperCommerceOrdersShape
	case strings.EqualFold(object, "RegulatoryTrxnFee"):
		// Grid int6 chunk 00, anonfixture-5f4306945de0d9d5d2740e71.
		first, last = 50, 50
		shape = savedPublicSectorShape
	default:
		return false
	}
	api := savedStandardObjectAPI(typ, model)
	return api >= first && api <= last && savedStandardObjectShape(model.state.base.orgShapeFeatures, shape)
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
	if !strings.EqualFold(object, "WebStore") || !strings.EqualFold(field, "OptionsCartCalculateEnabled") {
		return false
	}
	// Grid int6 chunks 02, 03, and 07 capture this constructor at APIs 56–58.
	api := savedStandardObjectAPI(typ, model)
	return api >= 56 && api <= 58 && savedStandardObjectShape(model.state.base.orgShapeFeatures, savedEnterpriseCommerceShape)
}
