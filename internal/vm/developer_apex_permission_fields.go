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
	switch api {
	case 50, 58, 62:
		if vm.currentTrigger {
			return 0
		}
	case 51, 52, 53, 54, 55, 56, 57, 59, 60, 61, 63, 64, 65, 66:
		// The Developer administrator captures cover anonymous Apex, saved
		// classes, triggers, and tests at these source APIs.
	case 67:
		if vm.currentTrigger || vm.testContext == nil || !vm.currentClassIsTest() {
			return 0
		}
	default:
		return 0
	}
	profile, known := vm.standardAPI68Profile()
	if !known || profile != "P0" || vm.currentUserProfileName(vm.fieldPermissionPrincipal()) != "System Administrator" {
		return 0
	}
	return api
}

// Apply the captured permission field membership while preserving other fields
// and explicit project metadata.
func projectDeveloperApexPermissionFields(object string, api int, definition, source storage.ObjectDefinition) storage.ObjectDefinition {
	definition.Fields = maps.Clone(definition.Fields)
	captured := storage.DeveloperApexPermissionFields(object, api)
	present := make(map[string]bool, len(captured))
	for name := range definition.Fields {
		key := strings.ToLower(name)
		if _, observed := captured[key]; observed {
			present[key] = true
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
