package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// Access under a profile comes from grants: the profile's own rows and the
// assigned permission sets. An object no grant lists has no access, and an
// optional custom field no grant lists has none even when its object does.
//
// NATIVE custom_profile_access/org.tsv: four deployed profiles on the
// Salesforce and Salesforce Platform licenses with no, partial and full
// grants, with empty, read-only, object and full permission sets, in describe,
// query, DML and stripInaccessible, istest 50.0-68.0. Marketing User, Contract
// Manager and Solution Manager follow the same rule; the seed holds their
// captured rows (shipped_profile_access: rows.tsv, PfObj, PfDml, PfField,
// 50.0-68.0), and access_neighbors/org.tsv covers fields and describes of more
// standard objects. An object PermissionableStandardObject does not name is never
// refused here, because the seed holds no rows for it.

// grantRuleCaptured reports whether rows cover the refusals of this file for the
// named object and field: an isTest route at 50.0-68.0, in a project with or
// without a namespace (namespaced_profile_access/org.tsv istest 50.0, 62.0,
// 67.0, 68.0), and a name no installed package owns. No row covers a platform
// event in a project with a namespace. The other callers have no row either, so
// they keep the access they had before these rules, open or refused.
func (vm *VM) grantRuleCaptured(names ...string) bool {
	if vm.testContext == nil ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentSourceAPIVersion()) {
		return false
	}
	for _, name := range names {
		if vm.packageOwnedName(name) || vm.OrgNamespace() != "" && hasSuffixFold(name, "__e") {
			return false
		}
	}
	return true
}

// packageOwnedName reports a name with the prefix of a namespace other than the
// project's own.
func (vm *VM) packageOwnedName(name string) bool {
	prefix, qualified := namespaceTokenPrefix(name)
	return qualified && !strings.EqualFold(prefix, vm.OrgNamespace())
}

// grantBasedProfile reports a profile whose access is exactly its grants: any
// profile on the Salesforce or Salesforce Platform license other than the
// administrator, and the standard profiles with their own captured defaults.
func (vm *VM) grantBasedProfile(profileName, profileID string) bool {
	switch profileName {
	case "", "System Administrator", "Read Only", "Standard User", "Standard Platform User", "Minimum Access - Salesforce":
		return false
	}
	return vm.grantRuleCaptured() &&
		(vm.profileHasLicense(profileID, "Salesforce") || vm.profileHasLicense(profileID, "Salesforce Platform"))
}

// ungrantedObjectDenied reports an object that needs a grant. The caller has
// already found no grant for it.
func (vm *VM) ungrantedObjectDenied(user Value, profileName, profileID, profileSetID, objectName, method string) bool {
	if !vm.grantBasedProfile(profileName, profileID) {
		return false
	}
	switch method {
	case "isAccessible", "isCreateable", "isUpdateable", "isDeletable":
	default:
		return false
	}
	name, definition, ok := vm.describeObjectDefinition(objectName)
	if !ok || !vm.grantRuleCaptured(name) {
		return false
	}
	if storage.IsCustomSettingDefinition(definition) {
		return vm.ungrantedCustomSettingDenied(user, profileSetID, name, method)
	}
	if vm.ordinaryCustomPermissionObject(name) || vm.ordinaryCustomEvent(name) {
		return true
	}
	return storage.PermissionableStandardObject(name) && !vm.platformLicenseDefaultObject(profileID, name)
}

// allDataGrantsObject reports an object View All Data or Modify All Data opens
// without a row for it: the first to read, the second to every operation,
// under a custom and a standard profile alike. Custom settings and custom
// metadata stay closed and field permissions still apply (L2Vad v0, v3, v4).
func (vm *VM) allDataGrantsObject(user Value, profileSetID, objectName, method string) bool {
	permissions := []string{"PermissionsModifyAllData"}
	switch method {
	case "isAccessible":
		permissions = append(permissions, "PermissionsViewAllData")
	case "isCreateable", "isUpdateable", "isDeletable":
	default:
		return false
	}
	name, _, ok := vm.describeObjectDefinition(objectName)
	if !ok || !vm.grantRuleCaptured(name) ||
		!vm.ordinaryCustomPermissionObject(name) && !vm.ordinaryCustomEvent(name) && !storage.PermissionableStandardObject(name) {
		return false
	}
	for _, permission := range permissions {
		if userHasPermission(user, strings.TrimPrefix(permission, "Permissions")) {
			return true
		}
	}
	if vm.recordHasAnyBooleanPermission("Profile", stringField(user, "ProfileId"), permissions...) {
		return true
	}
	for _, id := range append([]string{profileSetID}, vm.assignedPermissionSetIDs(stringField(user, "Id"))...) {
		if vm.recordHasAnyBooleanPermission("PermissionSet", id, permissions...) {
			return true
		}
	}
	return false
}

// ungrantedCustomSettingDenied reports a custom setting the user may not use:
// it needs Customize Application, View All Custom Settings or, to read, a grant
// for the setting. Before 54.0 the setting still describes as accessible; its
// fields do not.
func (vm *VM) ungrantedCustomSettingDenied(user Value, profileSetID, objectName, method string) bool {
	name, definition, ok := vm.describeObjectDefinition(objectName)
	if !ok || !storage.IsCustomSettingDefinition(definition) || !vm.grantRuleCaptured(name) ||
		vm.customSettingManagementPermission(user, profileSetID) || vm.viewsAllCustomSettings(user, profileSetID) ||
		method == "isAccessible" && vm.customEntityGranted(user, objectName) {
		return false
	}
	return method != "isAccessible" || !apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 54)
}

// describesFieldsUnreadable reports an object whose every field, Id and the
// system fields included, describes as not accessible because the user cannot
// read the object.
func (vm *VM) describesFieldsUnreadable(user Value, profileName, profileID, objectName string) bool {
	name, _, ok := vm.describeObjectDefinition(objectName)
	if !ok || !vm.grantRuleCaptured(name) {
		return false
	}
	if !vm.grantBasedProfile(profileName, profileID) {
		switch profileName {
		case "Standard User", "Standard Platform User", "Minimum Access - Salesforce":
		default:
			return false
		}
	}
	if !vm.currentUserObjectPermission(objectName, "isAccessible") {
		return true
	}
	// A setting the user may not use is accessible before 54.0 only as an
	// object. No update permission tells it apart.
	return vm.ungrantedCustomSettingDenied(user, vm.profileOwnedPermissionSetID(profileID), objectName, "isUpdateable")
}

// testDescribeNeedsGrant reports an optional custom field an administrator
// describes in a test. It needs a grant on a standard object before, inside
// and after System.runAs, at 50.0-68.0 (L2Vad same, sameInsideFirst). For a
// custom object this covers the describes inside System.runAs; the ones
// outside have their own route policies. The install grants a package's fields
// to the administrator profile, so another namespace's field needs none
// (managed_installed_rt_contact, contact_describe_admin).
func (vm *VM) testDescribeNeedsGrant(api, objectName, fieldName string) bool {
	if !(apexversion.Range{Since: 50, Until: 69}).Allows(api) ||
		!isCustomSchemaName(fieldName) || vm.customFieldHasIntrinsicAccess(objectName, fieldName) {
		return false
	}
	if _, field, ok := vm.sObjectFieldDefinition(objectName, fieldName); ok {
		fieldName = field.APIName
	}
	name, _, ok := vm.describeObjectDefinition(objectName)
	if !ok || !vm.grantRuleCaptured(name, fieldName) {
		return false
	}
	if vm.ordinaryCustomPermissionObject(objectName) {
		return vm.testContext.RunAsDepth > 0
	}
	return storage.IsKnownStandardObject(name)
}

func (vm *VM) viewsAllCustomSettings(user Value, profileSetID string) bool {
	if userHasPermission(user, "ViewAllCustomSettings") {
		return true
	}
	for _, id := range append([]string{profileSetID}, vm.assignedPermissionSetIDs(stringField(user, "Id"))...) {
		if record, ok := vm.findOrgRecord("PermissionSet", storage.ID(id)); ok {
			if flag, ok := record.GetField("PermissionsViewAllCustomSettings"); ok && flag.Kind == storage.ValueBoolean && flag.Boolean {
				return true
			}
		}
	}
	return false
}

// ungrantedCustomFieldDenied reports an optional custom field. The caller has
// already found no grant for it. The fields of a platform event, of a custom
// setting and of a custom metadata type follow their object alone: no field
// permission exists for them.
//
// NATIVE SeMdt custom_setting_access/org.tsv istest 50.0-68.0
func (vm *VM) ungrantedCustomFieldDenied(profileName, profileID, objectName, fieldName string) bool {
	if vm.ordinaryCustomEvent(objectName) {
		return false
	}
	if _, definition, ok := vm.describeObjectDefinition(objectName); ok &&
		(storage.IsCustomSettingDefinition(definition) || storage.IsCustomMetadataDefinition(definition)) {
		return false
	}
	if profileName != "Standard Platform User" && !vm.grantBasedProfile(profileName, profileID) {
		return false
	}
	_, field, ok := vm.sObjectFieldDefinition(objectName, fieldName)
	return ok && vm.grantRuleCaptured(objectName, field.APIName) && strings.HasSuffix(strings.ToLower(field.APIName), "__c") && !field.Required && !field.MasterDetail &&
		storage.FieldFlagValue(field.Permissionable, true)
}
