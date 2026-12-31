package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// Apply deployed grants only to a named non-administrator principal.
func (vm *VM) projectPermissionsApply() bool {
	if vm.Org == nil || vm.Org.Objects["PermissionSet"].Definition.Metadata[storage.ProjectPermissionFiles] != "true" {
		return false
	}
	user := vm.fieldPermissionPrincipal()
	profile := vm.currentUserProfileName(user)
	return profile != "" && profile != "System Administrator" && !automatedProcessPrincipal(user)
}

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
// 67.0, 68.0; platform events: namespaced_event_access/org.tsv), and a name no
// installed package owns. The requests restrictedRequestUser names refuse the
// same. The other callers have no row, so they keep the access they had before
// these rules, open or refused.
func (vm *VM) grantRuleCaptured(names ...string) bool {
	if vm.testContext == nil && !vm.restrictedRequestUser() ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentSourceAPIVersion()) {
		return false
	}
	for _, name := range names {
		if vm.packageOwnedName(name) {
			return false
		}
	}
	return true
}

// SetRequestAccess marks the Apex of a request whose access rows cover: every
// verb of Apex REST, the load, postback and AJAX action of a Visualforce page,
// and anonymous Apex by the Tooling and the SOAP API.
//
// NATIVE restricted_user_routes/org.tsv, more.tsv 50.0 62.0 67.0 68.0
func (vm *VM) SetRequestAccess(captured bool) {
	vm.requestAccess = captured
}

// restrictedRequestUser reports the request of a user the rows of
// restricted_user_routes describe: a profile on the Salesforce or Salesforce
// Platform license other than the administrator, in a project without a
// namespace. Every job of such a request refuses the same, in whatever order they
// queue each other: queueables and their finalizers, futures, the three methods
// of a batch and scheduled jobs (routes.tsv, job rows of more.tsv). Its flow paths
// and event subscribers, and the jobs those queue, have no row.
func (vm *VM) restrictedRequestUser() bool {
	if !vm.requestAccessCovered() {
		return false
	}
	profileID := stringField(vm.executionUser, "ProfileId")
	return vm.currentProfileName(profileID) != "System Administrator" &&
		(vm.profileHasLicense(profileID, "Salesforce") || vm.profileHasLicense(profileID, "Salesforce Platform"))
}

// requestAccessCovered reports whether rows cover the running part of a request.
// A job keeps the answer of the code that queued it.
func (vm *VM) requestAccessCovered() bool {
	if !vm.requestAccess || vm.OrgNamespace() != "" ||
		vm.eventSubscriberTriggerDepth > 0 || vm.platformEventSubscriberRoute != noPlatformEventSubscriber {
		return false
	}
	switch vm.currentAsyncKind {
	case "", "Queueable", "Future", "BatchApex", "ScheduledApex":
		return true
	}
	return false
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
	permissions := vm.allDataPermissions(objectName, method)
	if len(permissions) == 0 {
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
	return vm.recordHasAnyBooleanPermission("PermissionSet", profileSetID, permissions...) ||
		vm.assignedUserPermission(stringField(user, "Id"), permissions...)
}

// allDataPermissions lists the permissions that open the object for the method
// without a row for it.
func (vm *VM) allDataPermissions(objectName, method string) []string {
	permissions := []string{"PermissionsModifyAllData"}
	switch method {
	case "isAccessible":
		permissions = append(permissions, "PermissionsViewAllData")
	case "isCreateable", "isUpdateable", "isDeletable":
	default:
		return nil
	}
	name, _, ok := vm.describeObjectDefinition(objectName)
	if !ok || !vm.grantRuleCaptured(name) || !vm.allDataObject(name) {
		return nil
	}
	return permissions
}

// allDataObject reports an object that View All Data and Modify All Data open.
func (vm *VM) allDataObject(name string) bool {
	return vm.ordinaryCustomPermissionObject(name) || vm.ordinaryCustomEvent(name) || storage.PermissionableStandardObject(name)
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
	// NATIVE custom_setting_access SeHier and SeList. The legacy describe
	// flag belongs to pre54SettingDescribeAccessible, not to the read grant.
	return method != "isAccessible" || vm.projectPermissionsApply() || !apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 54)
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
	if vm.testContext == nil || !(apexversion.Range{Since: 50, Until: 69}).Allows(api) ||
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
	return vm.recordHasAnyBooleanPermission("PermissionSet", profileSetID, "PermissionsViewAllCustomSettings") ||
		vm.assignedUserPermission(stringField(user, "Id"), "PermissionsViewAllCustomSettings")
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
