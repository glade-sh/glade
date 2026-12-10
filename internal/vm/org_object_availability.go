package vm

import (
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

const (
	pendingOrderSummaryFirstAPI    = 55
	userLocationAssignmentFirstAPI = 57
)

// Native unlicensed CampaignInfluence has a separate test-context describe
// surface when its setting is enabled. Other objects use the org policy.
func (vm *VM) allowsStandardObject(name string) bool {
	if vm == nil || vm.Org == nil {
		return true
	}
	// R5G2-10: both payment objects enter the global inventory at API 51.
	if (strings.EqualFold(name, "AlternativePaymentMethod") || strings.EqualFold(name, "PaymentAuthAdjustment")) &&
		apexversion.Before(vm.currentMethod.APIVersion, 51) {
		return false
	}
	if strings.EqualFold(name, "PrivacyPolicyDefinition") && apexversion.Before(vm.currentMethod.APIVersion, 57) {
		return false
	}
	if strings.EqualFold(name, "Seller") && apexversion.Before(vm.currentMethod.APIVersion, 53) {
		return false
	}
	if vm.Org.HasFeature(project.PlainDeveloperObjectShape) && (!storage.PlainDeveloperObjectPresent(name, vm.plainDeveloperObjectMask()) || vm.plainDeveloperObjectBeforeCapturedAPI(name)) {
		return false
	}
	if strings.EqualFold(name, "CampaignInfluence") && vm.testContext != nil &&
		vm.Org.HasFeature("CampaignInfluence2Enabled") {
		return true
	}
	if (vm.Org.HasFeature("OrderManagement") || vm.Org.HasCapturedB2BCommerceShape()) && !vm.Org.HasFeature(project.UnspecifiedStandardFieldShape) {
		if vm.Org.HasFeature("OrderManagement") {
			if minimum := storage.OrderManagementObjectMinimumAPI(name); minimum > 0 && apexversion.Before(vm.currentMethod.APIVersion, minimum) {
				return false
			}
		}
		switch {
		case strings.EqualFold(name, "PendingOrderSummary") && vm.Org.HasFeature("OrderManagement"):
			if apexversion.Before(vm.currentMethod.APIVersion, pendingOrderSummaryFirstAPI) {
				return false
			}
		case strings.EqualFold(name, "UserLocationAssignment") && vm.Org.HasFeature("OrderManagement"):
			if apexversion.Before(vm.currentMethod.APIVersion, userLocationAssignmentFirstAPI) {
				return false
			}
		case strings.EqualFold(name, "ApprovalSubmission"):
			if vm.Org.HasCapturedB2BCommerceShape() && apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 62) {
				return false
			}
		case strings.EqualFold(name, "OrderDeliveryMethod"):
			// checkout_create_order_super: the Commerce scratch shape without
			// Order Management cannot describe or query an order delivery method.
			if vm.Org.HasCapturedB2BCommerceShape() && !vm.Org.HasFeature("OrderManagement") {
				return false
			}
		case strings.EqualFold(name, "WebCartCredit"):
			if apexversion.Before(vm.currentMethod.APIVersion, 64) {
				return false
			}
		case strings.EqualFold(name, "PaymentCredit"), strings.EqualFold(name, "PaymentCreditLinePayment"), strings.EqualFold(name, "PaymentCreditTransaction"):
			if apexversion.Before(vm.currentMethod.APIVersion, 65) {
				return false
			}
		}
	}
	return vm.Org.AllowsStandardObject(name)
}

// Both map construction and individual key lookup use this boundary.
func (vm *VM) historicalFeatureDescribeObjectHidden(name string) bool {
	return storage.StandardFeatureObjectUnavailableAtAPI(name, vm.currentMethod.APIVersion) &&
		!vm.Org.HasFeature(project.UnspecifiedStandardFieldShape)
}

// Global describe is shared only between caller versions with the same
// captured commerce-object availability. Unspecified shapes retain fallback.
func (vm *VM) globalDescribeAvailabilityKey() string {
	suffix := ""
	if vm != nil && apexversion.Before(vm.currentMethod.APIVersion, 51) {
		suffix = "@payments-before51"
	}
	if vm != nil && apexversion.Before(vm.currentMethod.APIVersion, 57) {
		suffix += "@privacy-policy-before57"
	}
	if vm.omitHistoricalDeveloperPrivacyRequest() {
		suffix += "@privacy-before59"
	}
	versionKey := ""
	if vm != nil && apexversion.Before(vm.currentMethod.APIVersion, 53) {
		versionKey = "before53"
	}
	if vm != nil && vm.Org != nil && vm.Org.HasFeature("OrderManagement") && !vm.Org.HasFeature(project.UnspecifiedStandardFieldShape) {
		if major, ok := apexversion.Major(vm.currentMethod.APIVersion); ok && major < 61 {
			versionKey += "@order-management-" + strconv.Itoa(major)
		}
	}
	if vm != nil && vm.Org != nil && vm.Org.HasFeature(project.PlainDeveloperObjectShape) {
		key := "plain" + strconv.Itoa(int(vm.plainDeveloperObjectMask()))
		if apexversion.Before(vm.currentMethod.APIVersion, 57) {
			key += "@before57"
		} else if apexversion.Before(vm.currentMethod.APIVersion, 59) {
			key += "@before59"
		} else if vm.usesPlainDeveloper62Inventory() {
			key += "@62"
		}
		if major, ok := apexversion.Major(vm.currentMethod.APIVersion); ok && major > 62 && major < 67 {
			key += "@" + strconv.Itoa(major)
		}
		return versionKey + key + suffix
	}
	if vm == nil || vm.Org == nil || (!vm.Org.HasFeature("OrderManagement") && !vm.Org.HasCapturedB2BCommerceShape()) || vm.Org.HasFeature(project.UnspecifiedStandardFieldShape) {
		return versionKey + suffix
	}
	if vm.Org.HasCapturedB2BCommerceShape() && apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 62) {
		suffix += "@beforeApprovalSubmission"
	}
	if apexversion.Before(vm.currentMethod.APIVersion, 64) {
		if vm.Org.HasFeature("OrderManagement") {
			switch {
			case apexversion.Before(vm.currentMethod.APIVersion, pendingOrderSummaryFirstAPI):
				return versionKey + "before55" + suffix
			case apexversion.Before(vm.currentMethod.APIVersion, userLocationAssignmentFirstAPI):
				return versionKey + "before57" + suffix
			}
		}
		return versionKey + "before64" + suffix
	}
	if apexversion.Before(vm.currentMethod.APIVersion, 65) {
		return "api64" + suffix
	}
	return "api65plus" + suffix
}

// INT6 chunk 01, LaneHProbe67Test.taskWhat: the named Developer test's
// global map first lists PrivacyRTBFRequest at 59. Its WhatId targets match.
func (vm *VM) omitHistoricalDeveloperPrivacyRequest() bool {
	return vm != nil && vm.currentMethod.ClassName != "" &&
		vm.currentAsyncKind == "" &&
		(apexversion.Range{Since: 50, Until: 59}).Allows(vm.currentMethod.APIVersion) &&
		vm.defaultDeveloperFieldTest() && !vm.testContext.Draining
}

// plainDeveloperObjectMask selects the captured plain Developer inventory for
// the caller's API version and route (plain_global_describe): the 62.0 list
// through API 62, the 67.0 list from API 67, and either between them, since no
// version between was captured. Test context adds the isTest-only objects.
func (vm *VM) plainDeveloperObjectMask() uint8 {
	api := vm.currentMethod.APIVersion
	var anonymous, testOnly uint8
	switch {
	case apexversion.Before(api, 63):
		anonymous, testOnly = storage.PlainDeveloperAnonymous62, storage.PlainDeveloperTestOnly62
	case !apexversion.Before(api, 67):
		anonymous, testOnly = storage.PlainDeveloperAnonymous67, storage.PlainDeveloperTestOnly67
	default:
		anonymous = storage.PlainDeveloperAnonymous62 | storage.PlainDeveloperAnonymous67
		testOnly = storage.PlainDeveloperTestOnly62 | storage.PlainDeveloperTestOnly67
	}
	if vm.testContext != nil {
		return anonymous | testOnly
	}
	return anonymous
}

// These native API 62 global keys are outside the general standard catalog.
// The plain_global_describe inventory gives membership and the P0 API 62
// standard_describe_profiles capture gives the object names.
var plainDeveloper62GlobalCatalogSupplement = [...]string{
	"AggregateResult",
	"AnalyticsTaskStatusEvent",
	"ApprovalWorkItemShare",
	"AsyncOperationEvent",
	"AsyncOperationStatus",
	"CuratedExpJobEvent",
	"CuratedExpPlanEvent",
	"CustomReportType",
	"EmailBounceEvent",
	"MLEngagementEvent",
	"MobilePushServiceDevice",
	"MsgSessStatusChangedEvent",
	"OrgLifecycleNotification",
	"PackageConversion",
	"ProductConsumptionSchedule",
	"QuoteTemplateRichTextData",
	"SourceChangeNotification",
	"WorkforceCapacityShare",
	"WorkloadShare",
}

func (vm *VM) usesPlainDeveloper62Inventory() bool {
	return vm.Org.HasFeature(project.PlainDeveloperObjectShape) &&
		(apexversion.Range{Since: 62, Until: 63}).Allows(vm.currentMethod.APIVersion)
}

// First API at which each object appears in plain Developer global describe.
// Sources include whatid_targets_tiebreak global8, the INT6 privacy rows,
// and privacy_policy_insert_limits/policy_describe.
var plainDeveloperObjectMinimumAPI = map[string]int{
	"workforcecapacity":       51,
	"workforcecapacityunit":   51,
	"privacypolicydefinition": 57,
	"privacyrtbfrequest":      59,
	"devopsenvironment":       64,
	"devopsactivitylog":       65,
	"devopsenvdeployment":     65,
	"devopsenvdeploymentmbr":  65,
	"devopsrequestinfo":       65,
	"sfdcpartnersbscroffer":   65,
	"paygroup":                66,
	"payperiod":               66,
	"extlrecshrstagedrecord":  67, // standard_platform_child_fields/api-axis.tsv
}

func (vm *VM) plainDeveloperObjectBeforeCapturedAPI(name string) bool {
	minimum, captured := plainDeveloperObjectMinimumAPI[strings.ToLower(strings.TrimSpace(name))]
	return captured && apexversion.Before(vm.currentMethod.APIVersion, minimum)
}
