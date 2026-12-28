package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE schema_paths/org.tsv:22-26,37-41 and catalog_paths/org.tsv:2-5,10-13.
// Both anonymous and saved callers see the plain Developer value sets.
var developerPicklists = map[string]map[string][]storage.PicklistValue{
	"accounthistory": {"field": {
		{Value: "accountMerged", Label: "Account Merged", Active: true},
		{Value: "Name", Label: "Account Name", Active: true},
		{Value: "TextName", Label: "Account Name", Active: true},
		{Value: "AccountNumber", Label: "Account Number", Active: true},
		{Value: "Owner", Label: "Account Owner", Active: true},
		{Value: "Site", Label: "Account Site", Active: true},
		{Value: "AccountSource", Label: "Account Source", Active: true},
		{Value: "AnnualRevenue", Label: "Annual Revenue", Active: true},
		{Value: "BillingAddress", Label: "Billing Address", Active: true},
		{Value: "BillingCity", Label: "Billing City", Active: true},
		{Value: "BillingCountry", Label: "Billing Country", Active: true},
		{Value: "BillingGeocodeAccuracy", Label: "Billing Geocode Accuracy", Active: true},
		{Value: "BillingLatitude", Label: "Billing Latitude", Active: true},
		{Value: "BillingLongitude", Label: "Billing Longitude", Active: true},
		{Value: "BillingState", Label: "Billing State/Province", Active: true},
		{Value: "BillingStreet", Label: "Billing Street", Active: true},
		{Value: "BillingPostalCode", Label: "Billing Zip/Postal Code", Active: true},
		{Value: "CleanStatus", Label: "Clean Status", Active: true},
		{Value: "created", Label: "Created.", Active: true},
		{Value: "accountCreatedFromLead", Label: "Created by lead convert", Active: true},
		{Value: "customPersonMerged", Label: "Custom Person Merged", Active: true},
		{Value: "DandbCompany", Label: "D&B Company", Active: true},
		{Value: "Jigsaw", Label: "Data.com Key", Active: true},
		{Value: "Description", Label: "Description", Active: true},
		{Value: "DunsNumber", Label: "D-U-N-S Number", Active: true},
		{Value: "NumberOfEmployees", Label: "Employees", Active: true},
		{Value: "Fax", Label: "Fax", Active: true},
		{Value: "feedEvent", Label: "Feed event", Active: true},
		{Value: "individualMerged", Label: "Individual Merged", Active: true},
		{Value: "Industry", Label: "Industry", Active: true},
		{Value: "accountUpdatedByLead", Label: "Lead converted to Account", Active: true},
		{Value: "personAccountUpdatedByLead", Label: "Lead converted to Person Account", Active: true},
		{Value: "NaicsCode", Label: "NAICS Code", Active: true},
		{Value: "NaicsDesc", Label: "NAICS Description", Active: true},
		{Value: "OperatingHours", Label: "Operating Hours", Active: true},
		{Value: "ownerAccepted", Label: "Owner (Accepted)", Active: true},
		{Value: "ownerAssignment", Label: "Owner (Assignment)", Active: true},
		{Value: "Ownership", Label: "Ownership", Active: true},
		{Value: "Parent", Label: "Parent Account", Active: true},
		{Value: "Phone", Label: "Phone", Active: true},
		{Value: "Rating", Label: "Rating", Active: true},
		{Value: "locked", Label: "Record locked.", Active: true},
		{Value: "unlocked", Label: "Record unlocked.", Active: true},
		{Value: "ShippingAddress", Label: "Shipping Address", Active: true},
		{Value: "ShippingCity", Label: "Shipping City", Active: true},
		{Value: "ShippingCountry", Label: "Shipping Country", Active: true},
		{Value: "ShippingGeocodeAccuracy", Label: "Shipping Geocode Accuracy", Active: true},
		{Value: "ShippingLatitude", Label: "Shipping Latitude", Active: true},
		{Value: "ShippingLongitude", Label: "Shipping Longitude", Active: true},
		{Value: "ShippingState", Label: "Shipping State/Province", Active: true},
		{Value: "ShippingStreet", Label: "Shipping Street", Active: true},
		{Value: "ShippingPostalCode", Label: "Shipping Zip/Postal Code", Active: true},
		{Value: "Sic", Label: "SIC Code", Active: true},
		{Value: "SicDesc", Label: "SIC Description", Active: true},
		{Value: "TickerSymbol", Label: "Ticker Symbol", Active: true},
		{Value: "Tradestyle", Label: "Tradestyle", Active: true},
		{Value: "Type", Label: "Type", Active: true},
		{Value: "Website", Label: "Website", Active: true},
		{Value: "YearStarted", Label: "Year Started", Active: true},
	}},
	// NATIVE standard_catalog_additions/picklists.tsv, histField.
	"timesheetentryhistory": {"field": {
		{Value: "Category", Label: "Category", Active: true},
		{Value: "created", Label: "Created.", Active: true},
		{Value: "customPersonMerged", Label: "Custom Person Merged", Active: true},
		{Value: "Description", Label: "Description", Active: true},
		{Value: "DurationInMinutes", Label: "Duration (In Minutes)", Active: true},
		{Value: "EndTime", Label: "End Time", Active: true},
		{Value: "feedEvent", Label: "Feed event", Active: true},
		{Value: "individualMerged", Label: "Individual Merged", Active: true},
		{Value: "LocationTimeZone", Label: "Location Time Zone", Active: true},
		{Value: "ownerAccepted", Label: "Owner (Accepted)", Active: true},
		{Value: "ownerAssignment", Label: "Owner (Assignment)", Active: true},
		{Value: "locked", Label: "Record locked.", Active: true},
		{Value: "unlocked", Label: "Record unlocked.", Active: true},
		{Value: "ReferenceRecord", Label: "Reference Record", Active: true},
		{Value: "StartTime", Label: "Start Time", Active: true},
		{Value: "Status", Label: "Status", Active: true},
		{Value: "Subject", Label: "Subject", Active: true},
		{Value: "TimeSheet", Label: "Time Sheet", Active: true},
		{Value: "Type", Label: "Type", Active: true},
		{Value: "WorkOrder", Label: "Work Order", Active: true},
		{Value: "WorkOrderLineItem", Label: "Work Order Line Item", Active: true},
	}},
	"account":     {"accountsource": developerLeadSources},
	"contact":     {"leadsource": developerLeadSources},
	"opportunity": {"leadsource": developerLeadSources},
	"case":        {"origin": developerCaseOrigins, "reason": developerCaseReasons, "type": developerCaseTypes},
}

// The remaining developer_picklist_describe rows cover saved tests only.
var savedDeveloperPicklists = map[string]map[string][]storage.PicklistValue{
	"contact":                  {"buyerattributes": nil},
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
