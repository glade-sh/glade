package vm

import (
	"slices"

	"github.com/glade-sh/glade/internal/storage"
)

// A runAs user reaches a custom metadata type only through a Custom Metadata
// Types grant of an assigned permission set or of the profile (native rows
// share_mdt_profile_grant for a custom profile), or through Customize
// Application; View All Data and Modify All Data open none (native rows
// custom_profile_access L2Vad v0, v3 to v6). The grant covers every field of the type,
// MasterLabel, DeveloperName and custom fields alike; field permissions play
// no part. Without the grant the type is not accessible, the describe reports
// false for the type and every field, and a USER_MODE query raises
// "sObject type 'T__mdt' is not supported". Native rows:
// docs/native-evidence/share_mdt_native_fixtures/native-run.md (API 62.0, 67.0).
//
// The check applies only to an explicit runAs user. The default test user and
// anonymous execution keep the unrestricted read they had before, and so does a
// type of an installed package in a project with a namespace, which no native row
// covers. The project's own types: GpnSeMdt namespaced_profile_access/org.tsv
// istest 50.0, 62.0, 67.0, 68.0.
func (vm *VM) customMetadataTypeAccess(objectName string) (granted, applicable bool) {
	if vm == nil || vm.Org == nil || vm.testContext == nil || vm.testContext.RunAsDepth == 0 {
		return false, false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok || !storage.IsCustomMetadataDefinition(vm.Org.Objects[canonical].Definition) ||
		vm.Org.Namespace != "" && vm.packageOwnedName(canonical) {
		return false, false
	}
	user := vm.executionUser
	if vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	profileSet := vm.profileOwnedPermissionSetID(stringField(user, "ProfileId"))
	if vm.currentUserProfileName(user) == "System Administrator" || vm.customSettingManagementPermission(user, profileSet) {
		return true, true
	}
	return vm.entityAccessGranted(user, canonical), true
}

// entityAccessGranted reports a SetupEntityAccess row for a custom metadata
// type or custom setting, held by the profile's own set or an assigned one.
func (vm *VM) entityAccessGranted(user Value, canonical string) bool {
	parents := vm.customEntityParents(canonical)
	if len(parents) == 0 {
		return false
	}
	holds := func(source string) bool {
		return source != "" && slices.ContainsFunc(parents, func(parent storage.ID) bool { return storage.IDsEqual(parent, storage.ID(source)) })
	}
	return holds(vm.profileOwnedPermissionSetID(stringField(user, "ProfileId"))) ||
		slices.ContainsFunc(vm.assignedPermissionSources(stringField(user, "Id"), false), func(source permissionGrantSource) bool { return holds(source.ID) })
}

// customEntityGranted reports a custom setting or custom metadata type the user
// may read through a grant of the profile or an assigned set
// (customSettingAccesses, customMetadataTypeAccesses). The grant opens the
// object and every field of it to read, under every profile, and never to
// create, edit or delete.
//
// NATIVE SeHier, SeList, SeMdt custom_setting_access/org.tsv istest 50.0-68.0
func (vm *VM) customEntityGranted(user Value, objectName string) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	canonical, definition, ok := vm.describeObjectDefinition(objectName)
	return ok && (storage.IsCustomSettingDefinition(definition) || storage.IsCustomMetadataDefinition(definition)) &&
		vm.grantRuleCaptured(canonical) && vm.entityAccessGranted(user, canonical)
}
