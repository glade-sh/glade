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
	if api < 50 || api > 67 {
		return 0
	}
	profile, known := vm.standardAPI68Profile()
	if !known || (profile != "P0" && profile != "P2") || vm.currentUserProfileName(vm.fieldPermissionPrincipal()) != "System Administrator" {
		return 0
	}
	if profile == "P2" {
		// The recapture used this shape for anonymous Apex at 50–61 and
		// 63–66, and for saved tests at 51–57, 59–61 and 63–67.
		if vm.currentTrigger || api == 62 {
			return 0
		}
		if vm.currentClass == "" {
			if api == 67 {
				return 0
			}
		} else if vm.testContext == nil || !vm.currentClassIsTest() || api == 50 || api == 58 {
			return 0
		}
	} else if api == 67 {
		// Plain Developer API 67 covers anonymous Apex and saved tests.
		if !vm.inTopLevelAnonymousSource() && (vm.currentTrigger || vm.testContext == nil || !vm.currentClassIsTest()) {
			return 0
		}
	} else if vm.currentTrigger && (api == 50 || api == 58 || api == 62) {
		return 0
	}
	return api
}

// Apply the captured permission field membership while preserving other fields
// and explicit project metadata.
func projectDeveloperApexPermissionFields(object string, api int, anonymous bool, definition, source storage.ObjectDefinition) storage.ObjectDefinition {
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
			if api == 67 && anonymous && field.Permissionable == nil {
				field.Permissionable = storage.BoolFlag(false)
			}
			definition.Fields[field.APIName] = field
		}
	}
	return definition
}
