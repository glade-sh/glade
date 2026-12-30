package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// The API 50 saved-field rejection was captured on both plain Developer
// and Developer with Person Accounts (process_builder_wait/org.tsv).
func savedFlowInterviewStatusShape(features []string) bool {
	return savedStandardObjectDefaultDeveloper(features) ||
		savedStandardObjectShape(features, []string{project.StandardFieldEditionDeveloper, "PersonAccounts"})
}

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
	savedPublicSectorShape       = []string{project.StandardFieldEditionDeveloper, "PublicSectorAccess"}
	savedDeveloperCommerceShape  = []string{project.StandardFieldEditionDeveloper, "B2BCommerce", "Communities", "CommerceEnabled", "NetworksEnabled"}
	savedEnterpriseCommerceShape = []string{project.StandardFieldEditionEnterprise, "B2BCommerce", "Communities", "CommerceEnabled", "NetworksEnabled"}
)

func savedStandardObjectShape(features, required []string) bool {
	features = project.WithoutPortalFieldsShape(features)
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
	// The same version boundaries apply in the captured Developer and
	// Enterprise orgs with these features enabled.
	var last int
	var feature string
	switch {
	case strings.EqualFold(object, "DocumentGenerationProcess"), strings.EqualFold(object, "GiftTransaction"):
		// The API 50 compile controls used both anonymous Apex and saved classes.
		features := model.state.base.orgShapeFeatures
		feature := "DocGen"
		if strings.EqualFold(object, "GiftTransaction") {
			feature = "FundraisingEnabled"
		}
		return slices.Contains(features, feature) && storage.StandardFeatureObjectUnavailableAtAPI(object, typ.EffectiveAPIVersion)
	case strings.EqualFold(object, "AttributePicklistValue"):
		// The saved query rejects this token through API 56 in Developer
		// scratch orgs with default settings or with Communities enabled.
		api := savedStandardObjectAPI(typ, model)
		features := model.state.base.orgShapeFeatures
		return api >= 50 && api < 57 && (savedStandardObjectDefaultDeveloper(features) ||
			savedStandardObjectShape(features, []string{project.StandardFieldEditionDeveloper, "Communities", "NetworksEnabled"}))
	case strings.EqualFold(object, "WebCartAdjustmentBasis"):
		last, feature = 53, "EnhancedCommerceOrders"
	case strings.EqualFold(object, "RegulatoryTrxnFee"):
		last, feature = 50, "PublicSectorAccess"
	case strings.EqualFold(object, "FlowOrchestrationStepInstance"):
		last = 52
	case strings.EqualFold(object, "FlowOrchestrationWorkItem"):
		// fixture-companion-deployment rejects the token at 50.0–53.0
		// (U0344, U0375) and accepts it starting at 54.0.
		last = 53
	default:
		return false
	}
	api := savedStandardObjectAPI(typ, model)
	return api >= 50 && api <= last && (feature == "" || slices.ContainsFunc(model.state.base.orgShapeFeatures, func(name string) bool {
		return strings.EqualFold(name, feature)
	}))
}

func savedFlowInterviewStatusUnavailable(typ typesys.TypeSymbol, object, field string, model *semaTypeMemberView) bool {
	// Grid int6 chunks 09 and 10 capture only API 50 for the missing field.
	if !strings.EqualFold(object, "FlowInterview") || !strings.EqualFold(field, "InterviewStatus") ||
		savedStandardObjectAPI(typ, model) != 50 || !savedFlowInterviewStatusShape(model.state.base.orgShapeFeatures) {
		return false
	}
	members, _, known := semaLookupTypeMembers(model, object)
	return known && members.sobject
}

func savedStandardConstructorFieldUnavailable(typ typesys.TypeSymbol, object, field string, model *semaTypeMemberView) bool {
	if strings.EqualFold(object, "WorkPlan") && strings.EqualFold(field, "ParentRecordId") {
		visible, captured := storage.StandardFeatureFieldVersion(object, field, typ.EffectiveAPIVersion)
		return typ.SourceBacked && savedStandardObjectAPI(typ, model) >= 50 && captured && !visible &&
			savedStandardObjectDefaultDeveloper(model.state.base.orgShapeFeatures)
	}
	return savedWebStoreCartOptionUnavailable(typ, object, field, model, true)
}

func savedWebStoreCartOptionUnavailable(typ typesys.TypeSymbol, object, field string, model *semaTypeMemberView, constructor bool) bool {
	if !strings.EqualFold(object, "WebStore") {
		return false
	}
	api := savedStandardObjectAPI(typ, model)
	features := model.state.base.orgShapeFeatures
	if storage.StandardWebStoreOptionUnavailable(object, field, api, features, false) {
		if constructor {
			return true
		}
		members, _, known := semaLookupTypeMembers(model, resolveNestedTypeName(model, typ.Name, object))
		return known && members.sobject
	}
	if !constructor {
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
	return api >= 56 && api <= last && savedStandardObjectShape(features, savedEnterpriseCommerceShape)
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

// savedStandardTokenAbsent returns the field of a token that a saved class of
// this API version cannot name.
func (a *Analyzer) savedStandardTokenAbsent(typ typesys.TypeSymbol, path string, scope irSemaScope, model *semaTypeMemberView) string {
	object, field := semaSObjectFieldTokenPath(path)
	if strings.EqualFold(object, "Account") {
		// NATIVE account_tier/org.tsv compile.tokenTier deploy 50.0,52.0,53.0,62.0,67.0,68.0
		visible, captured := sourceFieldVersion(typ, object, field)
		if scope.anonymous || !captured || visible || a.explicitFeatureFieldDeclared(object, field) {
			return ""
		}
	} else if !typ.IsTest || !strings.EqualFold(object, "PrivacyRTBFRequest") || !a.savedDeveloperFieldAbsent(typ, object, field, model) {
		return ""
	}
	root, _, _ := strings.Cut(path, ".")
	projectRoot, declared := model.state.base.members[normalizeName(root)]
	if _, bound := scope.lookup(root); bound || (declared && !projectRoot.dependency && !projectRoot.sobject && projectRoot.nestingDepth == 0) {
		return ""
	}
	if _, nested := a.scopedNestedType(model, typ.Name, root); nested {
		return ""
	}
	return field
}

// The default Developer capture covers static privacy field tokens in test classes
// and safe-navigation reads on FlowInterview. Declared schema fields take precedence.
func (a *Analyzer) savedDeveloperFieldAbsent(typ typesys.TypeSymbol, object, field string, model *semaTypeMemberView) bool {
	privacy := strings.EqualFold(object, "PrivacyRTBFRequest")
	if !privacy && !strings.EqualFold(object, "FlowInterview") {
		return false
	}
	custom := semaHasAPISuffixFold(field, "__c") && !semaIsExternalManagedPackageAPIName(a.namespace, field)
	if !custom && !(privacy && strings.EqualFold(field, "RecordTypeId")) {
		return false
	}
	api := savedStandardObjectAPI(typ, model)
	if api < 50 || api > 68 || privacy && (!typ.IsTest || api < 59) ||
		!savedStandardObjectDefaultDeveloper(model.state.base.orgShapeFeatures) {
		return false
	}
	for _, declared := range a.queryDeclaredObjects {
		if strings.EqualFold(declared.Name, object) {
			if _, found := newSemaSObjectFieldMapProvider(a.namespace, declared.Name, declared.Fields).lookup(field); found {
				return false
			}
		}
	}
	members, _, known := semaLookupTypeMembers(model, object)
	return known && members.sobject && !members.dependency && !members.externalPackageSObject &&
		(custom || a.semaRecordTypeFieldAbsent(object, field, model))
}
