package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// accountTierSource reports code that knows Account.Tier: a saved class from
// API 53.0. No user can read or write the field, and Salesforce leaves it null.
// It is no part of the stored definition of Account, which other routes list.
func (vm *VM) accountTierSource() bool {
	if !vm.savedClassSource() {
		return false
	}
	version := vm.currentMethod.APIVersion
	if version == "" {
		version = vm.Org.APIVersion
	}
	return (apexversion.Range{Since: 53, Until: 69}).Allows(version)
}

// savedClassSource reports that a saved class of the project is running, not a
// trigger and not anonymous Apex.
func (vm *VM) savedClassSource() bool {
	if vm == nil || vm.Org == nil || vm.currentClass == "" || vm.currentTrigger {
		return false
	}
	class, ok := vm.lookupClass(vm.currentClass)
	return ok && !class.PlatformType && !methodHasModifier(class.Modifiers, AnonymousClassModifier)
}

// accountTierField reports that field names the platform's Tier in such code,
// and not a field that the project has under that name.
//
// NATIVE account_tier/org.tsv,org-b.tsv istest 50.0,52.0,53.0,62.0,67.0,68.0
func (vm *VM) accountTierField(object, field string) bool {
	if !storage.StandardAccountTier(object, field) || !vm.accountTierSource() {
		return false
	}
	_, configured := storage.ResolveFieldName(vm.Org.Objects["Account"].Definition, "", "Tier")
	return !configured
}

// earlierAccountTier reports that code saved before API 50.0 names Account.Tier
// in a project whose source refers to the field. Such code reads, writes and
// queries it as in Glade 0.5.4: no row refuses it there.
func (vm *VM) earlierAccountTier(object, field string) bool {
	return storage.StandardAccountTier(object, field) && vm != nil && vm.Org != nil && !vm.newRefusals() &&
		vm.Org.Objects["Account"].Definition.Metadata[storage.SourceNamesAccountTier] != ""
}

// orgWithAccountTier gives a system-mode query of Account the column Tier,
// which is null unless typed code wrote it. User mode does not find the column.
func (vm *VM) orgWithAccountTier(org *storage.OrgState, query *soql.Query, mode string) *storage.OrgState {
	if org == nil || !strings.EqualFold(query.Object, "Account") || !strings.EqualFold(mode, "SYSTEM_MODE") ||
		!query.ReferencesStandardField(func(field string) bool { return strings.EqualFold(field, "Tier") }) ||
		!vm.accountTierField(query.Object, "Tier") && !vm.earlierAccountTier(query.Object, "Tier") {
		return org
	}
	query.ExplicitOnlyFields = append(query.ExplicitOnlyFields, "Tier")
	return orgWithQueryFieldOverlay(org, query.Object, org.Objects[query.Object], map[string]storage.Field{"Tier": plainDeveloperTierField()})
}

// accountTierToken carries the captured descriptor to code of any version.
func (vm *VM) accountTierToken(object string) Value {
	token := vm.sObjectFieldTokenFromField(object, plainDeveloperTierField())
	token.Fields["__plainDeveloperTier"] = Bool(true)
	return token
}
