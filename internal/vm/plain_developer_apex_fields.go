package vm

import (
	"maps"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

const savedDeveloperFieldDetailField = "__saved_developer_field_detail"

// Check the measured object and source API before resolving the principal.
func (vm *VM) savedTestFieldInventory(object string) ([]string, string) {
	if vm == nil || vm.testContext == nil {
		return nil, ""
	}
	api := vm.currentMethod.APIVersion
	fields, _ := storage.PlainDeveloperApexFieldInventory(object, api)
	if fields == nil || vm.plainDeveloperApexInventoryAPI() == "" {
		return nil, ""
	}
	return fields, api
}

// The native inventory was measured on the plain Developer administrator's
// synchronous saved-test route.
func (vm *VM) plainDeveloperApexInventoryAPI() string {
	if _, captured := vm.plainDeveloperTestInventoryAPI(); captured {
		return vm.currentMethod.APIVersion
	}
	return ""
}

// projectSavedTestFieldInventory reuses the prepared tokens, including their
// relationship and qualified aliases, and retains fields added by the project.
func (vm *VM) projectSavedTestFieldInventory(result *Value, object string, definition storage.ObjectDefinition, names []string) {
	members := make(map[string]bool, len(names))
	order := make([]string, 0, len(names))
	for _, name := range names {
		lower := strings.ToLower(name)
		members[lower] = true
		order = append(order, lower)
		if _, exists := result.Map[mapKey(String(lower))]; exists {
			continue
		}
		field, found := definition.Fields[name]
		if !found {
			field, found = storage.SavedDeveloperFieldDetail(object, name, vm.currentMethod.APIVersion)
		}
		if !found {
			field, _ = storage.CapturedApexDescribeField(object, name)
		}
		field.APIName = name
		token := vm.sObjectFieldTokenFromField(object, field)
		vm.addSObjectFieldMapFieldEntry(result, object, definition, field, token)
	}
	kept := result.MapOrder[:0]
	for _, key := range result.MapOrder {
		name, _ := sObjectFieldMapCanonicalFieldName(result.Map[key])
		lower := strings.ToLower(name)
		if members[lower] || isCustomSchemaName(name) ||
			strings.HasSuffix(lower, "__s") || storage.SavedLookupFieldIsConfigured(definition, name) {
			kept = append(kept, key)
			continue
		}
		delete(result.Map, key)
		delete(result.MapKeys, key)
	}
	result.MapOrder = kept
	result.sobjectFieldMapPolicy |= completeFieldInventory
	applyCapturedApexDescribeOrder(result, storage.ApexDescribeFieldMap{CatalogOrder: order})
}

// Saved tests can read and set the checkboxes exposed by the source version
// even when those fields are absent from the materialized schema.
func savedCheckboxDefinition(definition storage.ObjectDefinition, names []string, api string) storage.ObjectDefinition {
	if api == "" {
		return definition
	}
	cloned := false
	for _, name := range names {
		if _, exists := definition.Fields[name]; exists {
			continue
		}
		field, measured := savedCheckboxField(definition.APIName, name, api)
		if !measured {
			continue
		}
		if _, configured := storage.ResolveFieldName(definition, "", name); configured {
			continue
		}
		if !cloned {
			definition.Fields = maps.Clone(definition.Fields)
			cloned = true
		}
		definition.Fields[name] = field
	}
	return definition
}

func savedCheckboxField(object, name, api string) (storage.Field, bool) {
	switch object {
	case "PermissionSet":
		return storage.SavedPermissionSetCheckbox(name, api)
	case "User":
		field, ok := storage.SavedDeveloperFieldDetail(object, name, api)
		return field, ok && field.Type == storage.FieldBoolean
	}
	return storage.Field{}, false
}

// Dynamic put canonicalizes and checks the assigned value against the same
// field definition that dynamic get used for the untouched checkbox.
func (vm *VM) resolveDynamicField(definition storage.ObjectDefinition, namespace, name string) (storage.ObjectDefinition, string, bool) {
	canonical, ok := storage.ResolveFieldName(definition, namespace, name)
	if ok || (definition.APIName != "PermissionSet" && definition.APIName != "User") {
		return definition, canonical, ok
	}
	if _, api := vm.savedTestFieldInventory(definition.APIName); api != "" {
		prepared := vm.describePreparedDefinition(definition.APIName, definition)
		if canonical, ok := storage.ResolveFieldName(prepared, namespace, name); ok {
			if _, measured := savedCheckboxField(definition.APIName, canonical, api); measured {
				return prepared, canonical, true
			}
		}
	}
	return definition, canonical, false
}
