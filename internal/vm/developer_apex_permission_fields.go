package vm

import (
	"maps"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) developerApexPermissionInventoryAPI(object string) int {
	if vm == nil || vm.Org == nil ||
		(!strings.EqualFold(object, "Profile") && !strings.EqualFold(object, "PermissionSet")) {
		return 0
	}
	version := vm.currentMethod.APIVersion
	if version == "" {
		version = vm.Org.APIVersion
	}
	api, _ := apexversion.Major(version)
	if api < 50 || api > 68 {
		return 0
	}
	if api == 68 {
		// The API 68 describe projection holds the inventory of the shapes it knows.
		if _, projected := vm.standardAPI68Profile(); projected || vm.currentTrigger {
			return 0
		}
	}
	if _, known := vm.permissionProfile(); !known || vm.currentUserProfileName(vm.fieldPermissionPrincipal()) != "System Administrator" {
		return 0
	}
	if api == 67 {
		// API 67 covers anonymous Apex and saved tests.
		if !vm.inTopLevelAnonymousSource() && (vm.currentTrigger || vm.testContext == nil || !vm.currentClassIsTest()) {
			return 0
		}
	} else if vm.currentTrigger && (api == 50 || api == 58 || api == 62) {
		return 0
	}
	return api
}

// permissionProfile names the captured org shape whose permission inventory
// applies, including the shapes whose settings the API 68 signatures omit.
func (vm *VM) permissionProfile() (string, bool) {
	profile, known := vm.standardAPI68Profile()
	memo := vm.standardAPI68Memo
	if !memo.captureResolved {
		features := vm.Org.ResolvedFeaturesReadOnly()
		if known {
			memo.captureProfile = storage.PermissionProfile(profile, features)
		} else {
			memo.captureProfile, _ = storage.PermissionCaptureProfile(features)
		}
		memo.captureResolved = true
	}
	return memo.captureProfile, memo.captureProfile != ""
}

// apexPermissionFields returns the permission inventory of the org's shape.
func (vm *VM) apexPermissionFields(object string, api int) map[string]storage.Field {
	if api == 0 {
		return nil
	}
	profile, _ := vm.permissionProfile()
	return storage.ApexPermissionFields(profile, object, api)
}

func (vm *VM) permissionToken(object, name string, api int) (field storage.Field, present, observed bool) {
	if api == 0 || !storage.PermissionTokenName(object, name) {
		return storage.Field{}, false, false
	}
	profile, _ := vm.permissionProfile()
	return storage.PermissionToken(profile, object, name, api)
}

// sourcePermissionToken returns a permission field that Apex of the current
// source API version knows by name, inside or outside the describe map.
func (vm *VM) sourcePermissionToken(object, name string) (storage.Field, bool) {
	if !storage.PermissionTokenName(object, name) {
		return storage.Field{}, false
	}
	profile, known := vm.permissionProfile()
	if !known {
		return storage.Field{}, false
	}
	api, _ := apexversion.Major(vm.currentMethod.APIVersion)
	field, present, _ := storage.PermissionToken(profile, object, name, api)
	return field, present
}

// Apply the captured permission field membership while preserving other fields
// and explicit project metadata.
func projectDeveloperApexPermissionFields(captured map[string]storage.Field, api int, definition, source storage.ObjectDefinition) storage.ObjectDefinition {
	definition.Fields = maps.Clone(definition.Fields)
	present := make(map[string]bool, len(captured))
	for name := range definition.Fields {
		key := strings.ToLower(name)
		if _, observed := captured[key]; observed {
			present[key] = true
			definition.Fields[name] = storage.PermissionFieldWithFlags(definition.Fields[name], definition.APIName, api)
		} else if strings.HasPrefix(key, "permissions") {
			// Only a provenance snapshot can identify a generated baseline field.
			configured, recorded := storage.StandardAPI68ConfiguredField(source, name)
			if recorded && !configured {
				delete(definition.Fields, name)
			}
		}
	}
	for key, field := range captured {
		if !present[key] {
			definition.Fields[field.APIName] = field
		}
	}
	return definition
}
