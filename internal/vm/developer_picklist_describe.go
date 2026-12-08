package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// The saved Developer test observations in developer_picklist_describe agree
// across APIs 50–68. Explicit project value sets take precedence at the caller.
var savedDeveloperPicklists = map[string]map[string][]storage.PicklistValue{
	"account":                  {"accountsource": developerLeadSources},
	"contact":                  {"leadsource": developerLeadSources, "buyerattributes": nil},
	"opportunity":              {"leadsource": developerLeadSources},
	"case":                     {"origin": developerCaseOrigins, "reason": developerCaseReasons, "type": developerCaseTypes},
	"accountshare":             {"rowcause": developerShareReasons},
	"consumptionscheduleshare": {"rowcause": developerShareReasons},
	"accountcleaninfo":         {"companystatusdatadotcom": developerCompanyStatuses, "industry": developerIndustries, "ownership": developerOwnership},
	"contactcleaninfo":         {"contactstatusdatadotcom": developerContactStatuses},
}

// Older saved definitions omit entry provenance. Compare all ordered public
// facets so a stored label, default, or inactive choice survives reload.
func usesDeveloperCatalogPicklist(object string, field storage.Field) bool {
	if field.PicklistValuesConfigured {
		return false
	}
	if len(field.PicklistValues) == 0 {
		return true
	}
	catalog, _ := storage.StandardObjectDefinition(object)
	_, catalogField, ok := storage.ResolveFieldDefinition(catalog, "", field.APIName)
	return ok && slices.EqualFunc(field.PicklistValues, catalogField.PicklistValues, func(stored, standard storage.PicklistValue) bool {
		stored.CatalogSynthesized = standard.CatalogSynthesized
		return stored == standard
	})
}

func developerPicklistEntries(entries ...string) []storage.PicklistValue {
	values := make([]storage.PicklistValue, len(entries))
	for i, entry := range entries {
		values[i] = storage.PicklistValue{Value: entry, Label: entry, Active: true}
	}
	return values
}

func (vm *VM) omitsDeveloperPicklistFields(object string) bool {
	switch strings.ToLower(object) {
	case "contact":
		return apexversion.Before(vm.currentMethod.APIVersion, 61) && vm.plainDeveloperFieldOrderTest()
	case "accountcleaninfo", "contactcleaninfo":
		return vm.plainDeveloperFieldOrderTest()
	}
	return false
}

func omittedDeveloperPicklistField(object, field string) bool {
	if strings.EqualFold(object, "Contact") {
		return strings.EqualFold(field, "BuyerAttributes") || strings.EqualFold(field, "ContactSource")
	}
	return strings.EqualFold(field, "CurrencyIsoCode")
}

var developerLeadSources = developerPicklistEntries(
	"Web",
	"Phone Inquiry",
	"Partner Referral",
	"Purchased List",
	"Other",
)

const (
	rowCauseTerritory               = "Territory"               // Picklist API value.
	rowCauseSurveyShare             = "SurveyShare"             // Picklist API value.
	rowCauseSharingRecordCollection = "SharingRecordCollection" // Picklist API value.
	rowCauseLearningItemAssignment  = "LearningItemAssignment"  // Picklist API value.
)

var developerShareReasons = []storage.PicklistValue{
	{Value: "Owner", Label: "Owner", Active: true},
	{Value: "Manual", Label: "Manual Sharing", Active: true, Default: true},
	{Value: "Rule", Label: "Sharing Rule", Active: true},
	{Value: "ImplicitChild", Label: "Account Sharing", Active: true},
	{Value: "ImplicitParent", Label: "Associated record owner or sharing", Active: true},
	{Value: "ImplicitPerson", Label: "Person Contact", Active: true},
	{Value: "Team", Label: "Sales Team", Active: true},
	{Value: rowCauseTerritory, Label: "Territory Assignment Rule", Active: true},
	{Value: "TerritoryManual", Label: "Territory Manual", Active: true},
	{Value: "Territory2AssociationManual", Label: "Territory Manual", Active: true},
	{Value: "TerritoryRule", Label: "Territory Sharing Rule", Active: true},
	{Value: "Territory2Forecast", Label: "Territory assignment for forecasting and reporting", Active: true},
	{Value: "Territory2SplitsForecast", Label: "Territory Splits Share", Active: true},
	{Value: "GuestRule", Label: "Guest User Sharing Rule", Active: true},
	{Value: "GuestParentImplicit", Label: "Associated guest user sharing", Active: true},
	{Value: "GuestPersonImplicit", Label: "Associated Guest User Sharing", Active: true},
	{Value: rowCauseSurveyShare, Label: "Survey Sharing Rule", Active: true},
	{Value: "CompliantDataSharing", Label: "Compliant Data Sharing", Active: true},
	{Value: "MfgTargetShare", Label: "Manufacturing Target Sharing Rule", Active: true},
	{Value: rowCauseSharingRecordCollection, Label: "Record Collection", Active: true},
	{Value: "ALMAssignmentSharing", Label: "Actionable List Member Sharing Rule", Active: true},
	{Value: "MktTacticAssigneeSharing", Label: "Marketing Tactic Assignee Share", Active: true},
	{Value: "LearningAssignment", Label: "Learning Assignment Share", Active: true},
	{Value: "LearningAssignmentImplicit", Label: "Learning Assignment Implicit Share", Active: true},
	{Value: rowCauseLearningItemAssignment, Label: "Learning Item Assignment Share", Active: true},
	{Value: "ObligationAssigneeShare", Label: "Obligation Assignee Share", Active: true},
	{Value: "LSC4CEAutoShare", Label: "Lifesciences Commercial Auto Share", Active: true},
	{Value: "RcmPolicy", Label: "RCM Policy", Active: true},
	{Value: "AcademicAccessManagement", Label: "Academic Access Management", Active: true},
	{Value: "ReviewAssigneeShare", Label: "Review Assignee Share", Active: true},
	{Value: "SalesPlanAccessShare", Label: "Sales Plan Access Share", Active: true},
}

var developerCaseOrigins = developerPicklistEntries(
	"Phone",
	"Email",
	"Web",
)

var developerCaseReasons = developerPicklistEntries(
	"Installation",
	"Equipment Complexity",
	"Performance",
	"Breakdown",
	"Equipment Design",
	"Feedback",
	"Other",
)

var developerCaseTypes = developerPicklistEntries(
	"Mechanical",
	"Electrical",
	"Electronic",
	"Structural",
	"Other",
)

var developerCompanyStatuses = []storage.PicklistValue{
	{Value: "IsActiveCompanyDataDotCom", Label: "Company is In Business per Data.com", Active: true},
	{Value: "IsInactiveCompanyDataDotCom", Label: "Company is Out of Business per Data.com", Active: true},
}

var developerContactStatuses = []storage.PicklistValue{
	{Value: "IsActiveContactDataDotCom", Label: "Contact is Active per Data.com", Active: true},
	{Value: "WrongPhoneDataDotCom", Label: "Phone is Wrong per Data.com", Active: true},
	{Value: "WrongEmailDataDotCom", Label: "Email is Wrong per Data.com", Active: true},
	{Value: "WrongPhoneAndEmailDataDotCom", Label: "Phone and Email are Wrong per Data.com", Active: true},
	{Value: "NotAtCompanyContactDataDotCom", Label: "Contact Not at Company per Data.com", Active: true},
	{Value: "InactiveDataDotCom", Label: "Contact is Inactive per Data.com", Active: true},
	{Value: "CompanyOutOfBusinessDataDotCom", Label: "Company this contact belongs to is out of business per Data.com", Active: true},
	{Value: "CompanyNeverExistedDataDotCom", Label: "Company this contact belongs to never existed per Data.com", Active: true},
	{Value: "DeadEmailDomainDataDotCom", Label: "Email address is invalid per Data.com", Active: true},
}

var developerIndustries = developerPicklistEntries(
	"Agriculture",
	"Apparel",
	"Banking",
	"Biotechnology",
	"Chemicals",
	"Communications",
	"Construction",
	"Consulting",
	"Education",
	"Electronics",
	"Energy",
	"Engineering",
	"Entertainment",
	"Environmental",
	"Finance",
	"Food & Beverage",
	"Government",
	"Healthcare",
	"Hospitality",
	"Insurance",
	"Machinery",
	"Manufacturing",
	"Media",
	"Not For Profit",
	"Recreation",
	"Retail",
	"Shipping",
	"Technology",
	"Telecommunications",
	"Transportation",
	"Utilities",
	"Other",
)

var developerOwnership = developerPicklistEntries(
	"Public",
	"Private",
	"Subsidiary",
	"Other",
)
