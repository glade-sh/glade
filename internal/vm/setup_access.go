package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE muted_setup_access/org.tsv:4-6,9-11,14-16 istest 49.0, 50.0, 67.0.
// The default menu query and describeTabs see the same Classic application
// grants. The empty grant is for the older, explicit SYSTEM_MODE inventory.
// Lightning apps have no such marker.
func (vm *VM) classicAppAccess() map[string]bool {
	if vm.Org == nil || vm.Org.Namespace != "" || vm.testExecutionEntry == nil || vm.testContext == nil ||
		vm.testContext.SeeAllData || vm.userRunAsDepth() == 0 || vm.currentTrigger || vm.currentAsyncKind != "" ||
		len(vm.Org.Metadata.ApplicationMenuGrants) == 0 {
		return nil
	}
	switch savedSourceAPIVersion(vm.currentMethod.SavedAPIVersion, vm.currentMethod.APIVersion) {
	case "49.0", "50.0", "67.0":
	default:
		return nil
	}
	if vm.currentUserProfileName(vm.testContext.CurrentUser) != "Standard User" {
		return nil
	}
	sources := vm.assignedPermissionSources(vm.currentUserID())
	access := make(map[string]bool)
	for id, app := range vm.Org.Objects["CustomApplication"].Records {
		grants := vm.Org.Metadata.ApplicationMenuGrants[storage.IDIdentityKey(id)]
		if !app.System.IsDeleted && slices.Contains(grants, storage.UnrestrictedApplicationMenuGrant) {
			access[strings.ToLower(app.Fields["DeveloperName"].String)] = storage.GivesListed(sources, grants)
		}
	}
	return access
}

func (vm *VM) orgWithClassicAppMenu() *storage.OrgState {
	access := vm.classicAppAccess()
	if len(access) == 0 {
		return vm.Org
	}
	menu := vm.Org.Objects["AppMenuItem"]
	rows := make(map[storage.ID]storage.Record, len(menu.Records))
	for id, row := range menu.Records {
		if visible, classic := access[strings.ToLower(row.Fields["Name"].String)]; classic && row.Fields["Type"].String == "TabSet" {
			if !visible {
				continue
			}
			row = row.Clone()
			row.Fields["IsAccessible"] = storage.BooleanValue(true)
			row.Fields["IsVisible"] = storage.BooleanValue(true)
		}
		rows[id] = row
	}
	org := vm.Org.CloneObjectsShallow(0)
	menu.SetRecords(rows)
	menu.Indexes = nil
	org.Objects["AppMenuItem"] = menu
	return &org
}

// NATIVE muted_custom_access/org.tsv:2-3,7-8 istest 50.0, 67.0.
// Keep the API names used by the grant index and virtual schema internally.
// The two selected fields expose the same local definition ID to Apex.
func (vm *VM) projectCustomDefinitionID(row storage.Record) storage.Record {
	api := savedSourceAPIVersion(vm.currentMethod.SavedAPIVersion, vm.currentMethod.APIVersion)
	if vm.testExecutionEntry == nil || vm.testContext == nil || vm.testContext.SeeAllData ||
		vm.Org.Namespace != "" || vm.currentTrigger || vm.currentAsyncKind != "" ||
		api != "50.0" && api != "67.0" {
		return row
	}
	field := "DurableId"
	if row.Object == "SetupEntityAccess" {
		field = "SetupEntityId"
	}
	name := row.Fields[field].String
	object, ok := vm.Org.Objects[name]
	if !ok || !(storage.IsCustomSettingDefinition(object.Definition) || storage.IsCustomMetadataDefinition(object.Definition)) {
		return row
	}
	// Unlike a duplicate report, DurableId is cast from String to Id.
	// Reserve the fifth position for zero (validateApexIDConversionPrefix).
	token := duplicateObjectDefinitionID(name)
	id := token[:4] + "0" + token[5:]
	row = row.Clone()
	if field == "SetupEntityId" {
		row.Fields[field] = storage.IDValue(storage.ID(id))
	} else {
		row.Fields[field] = storage.StringValue(id)
	}
	return row
}
