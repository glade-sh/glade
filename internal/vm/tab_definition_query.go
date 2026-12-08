package vm

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// A system-mode catalog query still sees the runAs user's tab grants. The
// native custom object tab row uses the backing object's API name and plural
// label, including when the tab is absent from the user's application.
func (vm *VM) orgWithRunAsTabDefinitions(org *storage.OrgState) *storage.OrgState {
	if vm.testContext == nil || vm.userRunAsDepth() == 0 || len(org.Metadata.Tabs) == 0 {
		return org
	}

	parents := make(map[string]bool)
	for _, id := range vm.assignedPermissionSetIDsFiltered(vm.currentUserID(), true) {
		parents[canonicalIDMapKey(id)] = true
	}
	visible := make(map[string]bool)
	for _, setting := range org.Objects["PermissionSetTabSetting"].Records {
		parent := canonicalIDMapKey(storageValueIDText(setting.Fields["ParentId"]))
		if !setting.System.IsDeleted && parents[parent] && storageStringValueEquals(setting.Fields["Visibility"], "DefaultOn") {
			visible[strings.ToLower(setting.Fields["Name"].String)] = true
		}
	}
	if len(visible) == 0 {
		return org
	}

	view := org.CloneObjectsShallow(0)
	storage.EnsureStandardObject(&view, "TabDefinition")
	catalog, _ := storage.EnsureMutableObjectRecords(&view, "TabDefinition")
	names := make(map[string]bool)
	for _, record := range catalog.Records {
		names[strings.ToLower(record.Fields["Name"].String)] = true
	}
	for _, tab := range org.Metadata.Tabs {
		if !tab.Custom || tab.SObjectName == "" || tab.Page != "" || tab.URL != "" || tab.ComponentBundleID != "" {
			continue
		}
		if !visible[strings.ToLower(tab.Name)] {
			continue
		}
		name, ok := storage.ResolveObjectName(*org, tab.SObjectName)
		if !ok || names[strings.ToLower(name)] {
			continue
		}
		label := org.Objects[name].Definition.PluralLabel
		sum := sha256.Sum256([]byte(strings.ToLower(name)))
		id := storage.ID(fmt.Sprintf("%s%x", catalog.Definition.KeyPrefix, sum[:6]))
		if _, _, occupied := storage.LookupRecordByID(catalog.Records, id); occupied {
			id = nextMetadataRecordID(*catalog)
		}
		catalog.PutRecord(id, storage.Record{ID: id, Object: "TabDefinition", Fields: map[string]storage.Value{
			"Name":        storage.StringValue(name),
			"Label":       storage.StringValue(label),
			"IsCustom":    storage.BooleanValue(tab.Custom),
			"SobjectName": storage.StringValue(name),
		}})
		names[strings.ToLower(name)] = true
	}
	catalog.Indexes = nil
	view.Objects["TabDefinition"] = *catalog
	return &view
}
