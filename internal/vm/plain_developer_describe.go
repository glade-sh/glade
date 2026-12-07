package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// These describe projections were observed in named source at two source APIs
// in an explicitly declared plain Developer org.
func (vm *VM) plainDeveloperDescribe(object string) bool {
	switch strings.ToLower(object) {
	case "account", "case", "contact", "lead":
	default:
		return false
	}
	if vm == nil || vm.Org == nil || vm.currentTrigger || !slices.Contains(vm.Org.Features, project.PlainDeveloperDescribeShape) {
		return false
	}
	version := vm.currentMethod.APIVersion
	if version == "" {
		version = vm.Org.APIVersion
	}
	if version != "62.0" && version != "67.0" {
		return false
	}
	return vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator" &&
		strings.EqualFold(vm.currentUserInfoField("LocaleSidKey", "en_US"), "en_US") &&
		strings.EqualFold(vm.currentUserInfoField("LanguageLocaleKey", "en_US"), "en_US")
}

func (vm *VM) plainDeveloperNamedDescribe(object string) bool {
	if vm.currentClass == "" {
		return false
	}
	capturedTier := strings.EqualFold(object, "Account") &&
		apexversion.AtLeast(vm.currentMethod.APIVersion, 53) && vm.defaultDeveloperFieldTest()
	if !vm.plainDeveloperDescribe(object) && !capturedTier {
		return false
	}
	class, ok := vm.lookupClass(vm.currentClass)
	return ok && !class.PlatformType && !methodHasModifier(class.Modifiers, AnonymousClassModifier)
}

func (vm *VM) plainDeveloperFieldOrderTest() bool {
	return vm.currentMethod.ClassName != "" && vm.currentMethod.Namespace == "" && vm.currentAsyncKind == "" &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) &&
		vm.defaultDeveloperFieldTest() && !vm.testContext.Draining && vm.Org.Namespace == ""
}

// The field availability probes ran as the administrator of a default Developer
// scratch org, whose declaration can omit empty feature and setting overrides.
func (vm *VM) defaultDeveloperFieldTest() bool {
	return vm != nil && vm.testContext != nil && vm.defaultDeveloperFieldOrg()
}

func (vm *VM) defaultDeveloperFieldOrg() bool {
	if vm.Org == nil || vm.currentTrigger ||
		!slices.Contains(vm.Org.Features, project.PlainDeveloperObjectShape) {
		return false
	}
	for _, feature := range vm.Org.Features {
		switch feature {
		case project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape:
		default:
			return false
		}
	}
	return vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator" &&
		strings.EqualFold(vm.currentUserInfoField("LocaleSidKey", "en_US"), "en_US") &&
		strings.EqualFold(vm.currentUserInfoField("LanguageLocaleKey", "en_US"), "en_US")
}

func (vm *VM) omitAccountPortalDescribeField(object string) bool {
	return strings.EqualFold(object, "Account") && (vm.plainDeveloperDescribe(object) || vm.defaultDeveloperFieldTest())
}

// The saved Developer field-map observations introduce these Contact and
// Lead identity picklists at API 57.
func (vm *VM) omitIdentityPicklistFields(object string) bool {
	return (strings.EqualFold(object, "Lead") ||
		strings.EqualFold(object, "Contact") && vm.currentMethod.ClassName != "" &&
			vm.currentAsyncKind == "" && vm.testContext != nil && !vm.testContext.Draining) &&
		apexversion.Before(vm.currentMethod.APIVersion, 57) && vm.defaultDeveloperFieldTest()
}

// The grid int6 named default Developer field-map capture lists only Master
// for PrivacyRTBFRequest, with no RecordTypeId field, at APIs 59–68.
func (vm *VM) omitPrivacyRequestRecordType(object string) bool {
	if !strings.EqualFold(object, "PrivacyRTBFRequest") {
		return false
	}
	api, ok := apexversion.Major(vm.currentMethod.APIVersion)
	return ok && api >= 59 && api <= 68 && vm.currentMethod.ClassName != "" &&
		vm.currentAsyncKind == "" && vm.defaultDeveloperFieldTest() && !vm.testContext.Draining
}

func identityPicklistDescribeField(field string) bool {
	return strings.EqualFold(field, "GenderIdentity") || strings.EqualFold(field, "Pronouns")
}

func (vm *VM) developerLeadDescribeRequiresGrant(object, field string) bool {
	if !strings.EqualFold(object, "Lead") {
		return false
	}
	switch strings.ToLower(field) {
	case "donotcall", "hasoptedoutofemail", "hasoptedoutoffax", "lasttransferdate", "genderidentity", "pronouns":
		return vm.defaultDeveloperFieldTest()
	default:
		return false
	}
}

// Facets not covered by the native fixture retain synthetic-field defaults;
// they are not qualified as native behavior.
func plainDeveloperTierField() storage.Field {
	return storage.Field{APIName: "Tier", Label: "Einstein Account Tier", Type: storage.FieldString, DisplayType: "STRING", Length: 2, Nillable: storage.BoolFlag(true), Accessible: storage.BoolFlag(false), Createable: storage.BoolFlag(false), Updateable: storage.BoolFlag(false), Permissionable: storage.BoolFlag(false), Filterable: storage.BoolFlag(true), Sortable: storage.BoolFlag(true), Groupable: storage.BoolFlag(true)}
}

func plainDeveloperPicklist(object string, field storage.Field) ([]storage.PicklistValue, bool) {
	if field.PicklistValuesConfigured {
		return nil, false
	}
	var entries []string
	defaultIndex := -1
	switch strings.ToLower(object + "." + field.APIName) {
	case "account.type":
		entries = []string{"Prospect", "Customer - Direct", "Customer - Channel", "Channel Partner / Reseller", "Installation Partner", "Technology Partner", "Other"}
	case "case.origin":
		entries = []string{"Phone", "Email", "Web"}
	case "case.status":
		entries = []string{"New", "Working", "Escalated", "Closed"}
		defaultIndex = 0
	case "contact.leadsource":
		entries = []string{"Web", "Phone Inquiry", "Partner Referral", "Purchased List", "Other"}
	case "lead.status":
		entries = []string{"Open - Not Contacted", "Working - Contacted", "Closed - Converted", "Closed - Not Converted"}
		defaultIndex = 0
	default:
		return nil, false
	}
	values := make([]storage.PicklistValue, 0, len(entries))
	for i, value := range entries {
		values = append(values, storage.PicklistValue{Value: value, Label: value, Active: true, Default: i == defaultIndex})
	}
	return values, true
}
