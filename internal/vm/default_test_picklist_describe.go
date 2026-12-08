package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Saved Apex tests in a fresh Developer org see the same standard picklist
// defaults whether the project declares that shape or supplies no org features.
func (vm *VM) defaultTestPicklistAPI(object string) int {
	if vm == nil || vm.testContext == nil || vm.Org == nil || vm.currentMethod.ClassName == "" ||
		vm.currentTrigger || vm.currentAsyncKind != "" || vm.testContext.Draining || vm.testContext.RunAsDepth != 0 {
		return 0
	}
	switch strings.ToLower(object) {
	case "account", "contact", "lead", "case", "opportunity", "accountcleaninfo", "contactcleaninfo", "consumptionscheduleshare", "accountshare":
	default:
		return 0
	}
	if !vm.Org.HasFeature(project.PlainDeveloperObjectShape) && !vm.Org.HasFeature(project.UnspecifiedStandardFieldShape) {
		return 0
	}
	for _, feature := range vm.Org.Features {
		switch feature {
		case project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape, project.UnspecifiedStandardFieldShape:
		default:
			return 0
		}
	}
	if !strings.EqualFold(vm.currentUserInfoField("LanguageLocaleKey", "en_US"), "en_US") {
		return 0
	}
	api, ok := apexversion.Major(vm.currentMethod.APIVersion)
	if !ok || api < 50 || api > 68 {
		return 0
	}
	return api
}

// A dependent field's controller indexes refer to the project's field values.
func controlsPicklist(definition storage.ObjectDefinition, name string) bool {
	for field := range definition.Fields {
		if strings.EqualFold(strings.TrimSpace(definition.Fields[field].PicklistController), name) {
			return true
		}
	}
	return false
}

// The no-feature field-map capture checked both the missing token and the
// display type of present tokens at every source API.
func defaultTestPicklistAbsent(object, field string, api int) bool {
	switch strings.ToLower(object) {
	case "account":
		switch strings.ToLower(field) {
		case "division", "billingcountrycode", "billingstatecode", "shippingcountrycode", "shippingstatecode":
			return true
		}
	case "case", "opportunity":
		return strings.EqualFold(field, "division")
	case "contact":
		switch strings.ToLower(field) {
		case "division", "departmentgroup", "titletype", "mailingcountrycode", "mailingstatecode", "othercountrycode", "otherstatecode":
			return true
		case "buyerattributes", "contactsource":
			return api < 61
		case "genderidentity", "pronouns":
			return api < 57
		}
	case "lead":
		switch strings.ToLower(field) {
		case "countrycode", "statecode", "division":
			return true
		case "genderidentity", "pronouns":
			return api < 57
		}
	case "accountcleaninfo", "contactcleaninfo":
		return strings.EqualFold(field, "currencyisocode")
	}
	return false
}

// Execute Anonymous at source APIs 62 and 67 sees the current share reason
// catalog in a plain Developer org on REST API 68.
func (vm *VM) plainDeveloperAnonymousRowCause() bool {
	if !vm.inTopLevelAnonymousSource() || vm.Org == nil || vm.Org.Namespace != "" {
		return false
	}
	api, ok := apexversion.Major(vm.currentMethod.APIVersion)
	if !ok || (api != 62 && api != 67) {
		return false
	}
	release, err := storage.ResolveRESTAPIVersion(vm.Org.APIVersion)
	return err == nil && release == "68.0" && vm.defaultDeveloperFieldOrg()
}

// Saved classes see the org's share reason catalog at both source APIs.
// The plain Developer archive records 30 entries. Use that catalog for
// older emulated releases and keep the captured API 68 catalog for fresh orgs.
func (vm *VM) archivedTestRowCause() bool {
	if !vm.Org.HasFeature(project.PlainDeveloperObjectShape) {
		return false
	}
	release, err := storage.ResolveRESTAPIVersion(vm.Org.APIVersion)
	return err == nil && (apexversion.Range{Until: 68}).Allows(release)
}

type testPicklistDescribe struct {
	restricted bool
	entries    []storage.PicklistValue
}

func defaultTestPicklistValues(object, field string, archivedRowCause bool) (testPicklistDescribe, bool) {
	switch object + "." + field {
	case "Account.AccountSource", "Contact.LeadSource", "Opportunity.LeadSource":
		return testPicklistDescribe{restricted: false, entries: defaultTestAccountSource}, true
	case "Contact.BuyerAttributes":
		return testPicklistDescribe{restricted: false}, true
	case "AccountCleanInfo.CompanyStatusDataDotCom":
		return testPicklistDescribe{restricted: true, entries: defaultTestCompanyStatusDataDotCom}, true
	case "AccountCleanInfo.Industry":
		account, _ := storage.StandardObjectDefinition("Account")
		return testPicklistDescribe{entries: account.Fields["Industry"].PicklistValues}, true
	case "AccountCleanInfo.Ownership":
		return testPicklistDescribe{restricted: false, entries: defaultTestOwnership}, true
	case "ContactCleanInfo.ContactStatusDataDotCom":
		return testPicklistDescribe{restricted: true, entries: defaultTestContactStatusDataDotCom}, true
	case "Case.Origin":
		return testPicklistDescribe{restricted: false, entries: defaultTestOrigin}, true
	case "Case.Reason":
		return testPicklistDescribe{restricted: false, entries: defaultTestReason}, true
	case "Case.Type":
		return testPicklistDescribe{restricted: false, entries: defaultTestType}, true
	case "AccountShare.RowCause", "ConsumptionScheduleShare.RowCause":
		entries := defaultTestArchivedRowCause
		if !archivedRowCause {
			entries = defaultTestRowCause
		}
		return testPicklistDescribe{restricted: true, entries: entries}, true
	}
	return testPicklistDescribe{}, false
}

var defaultTestAccountSource = []storage.PicklistValue{
	{Value: "Web", Active: true},
	{Value: "Phone Inquiry", Active: true},
	{Value: "Partner Referral", Active: true},
	{Value: "Purchased List", Active: true},
	{Value: "Other", Active: true},
}

var defaultTestCompanyStatusDataDotCom = []storage.PicklistValue{
	{Value: "IsActiveCompanyDataDotCom", Label: "Company is In Business per Data.com", Active: true},
	{Value: "IsInactiveCompanyDataDotCom", Label: "Company is Out of Business per Data.com", Active: true},
}

var defaultTestOwnership = []storage.PicklistValue{
	{Value: "Public", Active: true},
	{Value: "Private", Active: true},
	{Value: "Subsidiary", Active: true},
	{Value: "Other", Active: true},
}

var defaultTestContactStatusDataDotCom = []storage.PicklistValue{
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

var defaultTestOrigin = []storage.PicklistValue{
	{Value: "Phone", Active: true},
	{Value: "Email", Active: true},
	{Value: "Web", Active: true},
}

var defaultTestReason = []storage.PicklistValue{
	{Value: "Installation", Active: true},
	{Value: "Equipment Complexity", Active: true},
	{Value: "Performance", Active: true},
	{Value: "Breakdown", Active: true},
	{Value: "Equipment Design", Active: true},
	{Value: "Feedback", Active: true},
	{Value: "Other", Active: true},
}

var defaultTestType = []storage.PicklistValue{
	{Value: "Mechanical", Active: true},
	{Value: "Electrical", Active: true},
	{Value: "Electronic", Active: true},
	{Value: "Structural", Active: true},
	{Value: "Other", Active: true},
}

const (
	territoryShareReason               = "Territory"               // Picklist API value.
	surveyShareShareReason             = "SurveyShare"             // Picklist API value.
	sharingRecordCollectionShareReason = "SharingRecordCollection" // Picklist API value.
	learningItemAssignmentShareReason  = "LearningItemAssignment"  // Picklist API value.
)

var defaultTestRowCause = []storage.PicklistValue{
	{Value: "Owner", Active: true},
	{Value: "Manual", Label: "Manual Sharing", Active: true, Default: true},
	{Value: "Rule", Label: "Sharing Rule", Active: true},
	{Value: "ImplicitChild", Label: "Account Sharing", Active: true},
	{Value: "ImplicitParent", Label: "Associated record owner or sharing", Active: true},
	{Value: "ImplicitPerson", Label: "Person Contact", Active: true},
	{Value: "Team", Label: "Sales Team", Active: true},
	{Value: territoryShareReason, Label: "Territory Assignment Rule", Active: true},
	{Value: "TerritoryManual", Label: "Territory Manual", Active: true},
	{Value: "Territory2AssociationManual", Label: "Territory Manual", Active: true},
	{Value: "TerritoryRule", Label: "Territory Sharing Rule", Active: true},
	{Value: "Territory2Forecast", Label: "Territory assignment for forecasting and reporting", Active: true},
	{Value: "Territory2SplitsForecast", Label: "Territory Splits Share", Active: true},
	{Value: "GuestRule", Label: "Guest User Sharing Rule", Active: true},
	{Value: "GuestParentImplicit", Label: "Associated guest user sharing", Active: true},
	{Value: "GuestPersonImplicit", Label: "Associated Guest User Sharing", Active: true},
	{Value: surveyShareShareReason, Label: "Survey Sharing Rule", Active: true},
	{Value: "CompliantDataSharing", Label: "Compliant Data Sharing", Active: true},
	{Value: "MfgTargetShare", Label: "Manufacturing Target Sharing Rule", Active: true},
	{Value: sharingRecordCollectionShareReason, Label: "Record Collection", Active: true},
	{Value: "ALMAssignmentSharing", Label: "Actionable List Member Sharing Rule", Active: true},
	{Value: "MktTacticAssigneeSharing", Label: "Marketing Tactic Assignee Share", Active: true},
	{Value: "LearningAssignment", Label: "Learning Assignment Share", Active: true},
	{Value: "LearningAssignmentImplicit", Label: "Learning Assignment Implicit Share", Active: true},
	{Value: learningItemAssignmentShareReason, Label: "Learning Item Assignment Share", Active: true},
	{Value: "ObligationAssigneeShare", Label: "Obligation Assignee Share", Active: true},
	{Value: "LSC4CEAutoShare", Label: "Lifesciences Commercial Auto Share", Active: true},
	{Value: "RcmPolicy", Label: "RCM Policy", Active: true},
	{Value: "AcademicAccessManagement", Label: "Academic Access Management", Active: true},
	{Value: "ReviewAssigneeShare", Label: "Review Assignee Share", Active: true},
	{Value: "SalesPlanAccessShare", Label: "Sales Plan Access Share", Active: true},
}

// The archive records the count only. Preserve the order of the shared
// catalog entries when emulating its 30-entry surface.
var defaultTestArchivedRowCause = defaultTestRowCause[:len(defaultTestRowCause)-1]
