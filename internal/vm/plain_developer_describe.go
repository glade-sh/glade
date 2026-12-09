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
	return vm.capturedPlainDescribeContext()
}

func (vm *VM) capturedPlainDescribeContext() bool {
	version := vm.currentMethod.APIVersion
	if version == "" {
		version = vm.Org.APIVersion
	}
	if version != "62.0" && version != "67.0" {
		return false
	}
	return vm.describeAsEnglishUSAdministrator()
}

func (vm *VM) describeAsEnglishUSAdministrator() bool {
	return vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator" &&
		strings.EqualFold(vm.currentUserInfoField("LocaleSidKey", "en_US"), "en_US") &&
		strings.EqualFold(vm.currentUserInfoField("LanguageLocaleKey", "en_US"), "en_US")
}

func (vm *VM) namedAccountTier() bool {
	if vm.currentClass == "" || vm.Org == nil || vm.currentTrigger {
		return false
	}
	class, ok := vm.lookupClass(vm.currentClass)
	if !ok || class.PlatformType || methodHasModifier(class.Modifiers, AnonymousClassModifier) {
		return false
	}
	if apexversion.AtLeast(vm.currentMethod.APIVersion, 53) && vm.defaultDeveloperFieldTest() {
		return true
	}
	if !slices.Contains(vm.Org.Features, project.PlainDeveloperDescribeShape) {
		// P11 also exposes Tier in its named administrator field map.
		profile, _ := vm.standardAPI68Profile()
		if profile != "P11" || vm.currentAsyncKind != "" || vm.currentClassIsTest() {
			return false
		}
	}
	return vm.capturedPlainDescribeContext()
}

func (vm *VM) plainDeveloperFieldOrderTest() bool {
	return vm.savedFieldOrderContext() && vm.defaultDeveloperFieldOrg()
}

func (vm *VM) savedFieldOrderContext() bool {
	return vm.testContext != nil && !vm.testContext.Draining && vm.Org != nil && vm.Org.Namespace == "" &&
		vm.currentMethod.ClassName != "" && vm.currentMethod.Namespace == "" && vm.currentAsyncKind == "" && !vm.currentTrigger &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion)
}

// The field availability probes ran as the administrator of a default Developer
// scratch org, whose declaration can omit empty feature and setting overrides.
func (vm *VM) defaultDeveloperFieldTest() bool {
	return vm != nil && vm.testContext != nil && vm.defaultDeveloperFieldOrg()
}

func (vm *VM) defaultDeveloperFieldOrg() bool {
	return vm.defaultDeveloperAdministrator() &&
		strings.EqualFold(vm.currentUserInfoField("LocaleSidKey", "en_US"), "en_US") &&
		strings.EqualFold(vm.currentUserInfoField("LanguageLocaleKey", "en_US"), "en_US")
}

func (vm *VM) defaultDeveloperAdministrator() bool {
	return vm.Org != nil && !vm.currentTrigger && developerFieldDescribeFeatures(vm.Org.Features) &&
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator"
}

func developerFieldDescribeFeatures(features []string, optional ...string) bool {
	if !slices.Contains(features, project.PlainDeveloperObjectShape) {
		return false
	}
	for _, feature := range features {
		switch feature {
		case project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape:
		default:
			if !slices.Contains(optional, feature) {
				return false
			}
		}
	}
	return true
}

func (vm *VM) omitAccountPortalDescribeField(object string) bool {
	return strings.EqualFold(object, "Account") && (vm.plainDeveloperDescribe(object) || vm.defaultDeveloperFieldTest())
}

// The source doing the describe selects this boundary, including when a
// differently versioned test invokes a trigger through DML.
func (vm *VM) omitIdentityPicklistFields(object string) bool {
	lead := strings.EqualFold(object, "Lead")
	if (!lead && !strings.EqualFold(object, "Contact")) || !apexversion.Before(vm.currentMethod.APIVersion, 57) {
		return false
	}
	saved := vm.currentMethod.ClassName != "" && vm.currentAsyncKind == "" &&
		vm.testContext != nil && !vm.testContext.Draining
	if vm.defaultDeveloperFieldTest() {
		return lead || saved
	}
	if !saved || vm.Org == nil || !apexversion.AtLeast(vm.currentMethod.APIVersion, 50) {
		return false
	}
	features := vm.Org.ResolvedFeaturesReadOnly()
	bareEnterprise := len(features) == 1 && features[0] == project.StandardFieldEditionEnterprise
	return (bareEnterprise || developerFieldDescribeFeatures(features, "LightningExperience")) && vm.describeAsEnglishUSAdministrator()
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

// AnonymousConstructorFieldHidden applies P0's default/granted constructor
// observations. Named source does not use the executing user's field grants.
func (vm *VM) AnonymousConstructorFieldHidden(object, field string) bool {
	needsGrant := (strings.EqualFold(object, "Contact") || strings.EqualFold(object, "Lead")) && identityPicklistDescribeField(field) ||
		strings.EqualFold(object, "Lead") && strings.EqualFold(field, "HasOptedOutOfEmail") ||
		strings.EqualFold(object, "OpportunityLineItem") && strings.EqualFold(field, "Discount")
	if !needsGrant || !vm.defaultDeveloperAdministrator() {
		return false
	}
	user := vm.fieldPermissionPrincipal()
	return !vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), object, field, "isAccessible")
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
