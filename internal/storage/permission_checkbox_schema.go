package storage

import "strings"

func checkboxFacetsNeedRepair(field Field) bool {
	return field.Type == FieldBoolean && (field.Required || field.Nillable == nil || field.DefaultedOnCreate == nil)
}

// Absent checkboxes are never added. If every live Boolean already has its
// facets, neither checking nor applying the catalog can change the definition.
func hasIncompleteCheckboxFacets(definition *ObjectDefinition) bool {
	for _, field := range definition.Fields {
		if checkboxFacetsNeedRepair(field) {
			return true
		}
	}
	return false
}

// The owned describe catalog records permission checkboxes as non-nillable
// even when defaultedOnCreate is false. That is not a caller-required value.
// Preserve these native facets separately from derived DML requiredness.
func permissionSetCheckboxSchemaNeedsRepair(definition ObjectDefinition) bool {
	if !strings.EqualFold(definition.APIName, "PermissionSet") || !hasIncompleteCheckboxFacets(&definition) {
		return false
	}
	describe, ok, err := lookupStandardDescribeFieldsV2(definition.APIName)
	if err != nil || !ok {
		return false
	}
	var lookup standardFieldLookup
	for _, captured := range describe.Fields {
		if captured.Type != "boolean" || !strings.HasPrefix(captured.Name, "Permissions") {
			continue
		}
		name, exists := lookup.resolve(&definition, captured.Name)
		if !exists {
			continue
		}
		field := definition.Fields[name]
		if checkboxFacetsNeedRepair(field) {
			return true
		}
	}
	return false
}

func applyPermissionSetCheckboxSchema(definition *ObjectDefinition) {
	if definition == nil || !strings.EqualFold(definition.APIName, "PermissionSet") || !hasIncompleteCheckboxFacets(definition) {
		return
	}
	describe, ok, err := lookupStandardDescribeFieldsV2(definition.APIName)
	if err != nil || !ok {
		return
	}
	var lookup standardFieldLookup
	for _, captured := range describe.Fields {
		if captured.Type != "boolean" || !strings.HasPrefix(captured.Name, "Permissions") {
			continue
		}
		name, exists := lookup.resolve(definition, captured.Name)
		if !exists {
			continue
		}
		field := definition.Fields[name]
		if !checkboxFacetsNeedRepair(field) {
			continue
		}
		field.Required = false
		if field.Nillable == nil {
			field.Nillable = cloneBoolFlag(captured.Nillable)
		}
		if field.DefaultedOnCreate == nil {
			field.DefaultedOnCreate = cloneBoolFlag(captured.DefaultedOnCreate)
		}
		definition.Fields[name] = field
	}
}

// Keep the existing sparse ObjectPermissions insertion shape separate from
// permission-set defaults. These facets do not imply caller-required inputs.
func applyObjectPermissionCheckboxFacets(definition *ObjectDefinition) {
	if definition == nil || !strings.EqualFold(definition.APIName, "ObjectPermissions") {
		return
	}
	describe, ok, err := lookupStandardDescribeFieldsV2(definition.APIName)
	if err != nil || !ok {
		return
	}
	for _, captured := range describe.Fields {
		if captured.Type != "boolean" {
			continue
		}
		name, exists := ResolveFieldName(*definition, "", captured.Name)
		if !exists || definition.Fields[name].Type != FieldBoolean {
			continue
		}
		field := definition.Fields[name]
		facets := describeField(captured)
		facets.Required = false
		enrichStandardField(&field, facets)
		definition.Fields[name] = field
	}
}

func objectPermissionCheckboxSchemaNeedsRepair(definition ObjectDefinition) bool {
	if !strings.EqualFold(definition.APIName, "ObjectPermissions") {
		return false
	}
	describe, ok, err := lookupStandardDescribeFieldsV2(definition.APIName)
	if err != nil || !ok {
		return false
	}
	for _, captured := range describe.Fields {
		if captured.Type != "boolean" {
			continue
		}
		name, exists := ResolveFieldName(definition, "", captured.Name)
		if !exists {
			continue
		}
		field := definition.Fields[name]
		if field.Type == FieldBoolean && (field.Nillable == nil || field.Createable == nil || field.DefaultedOnCreate == nil) {
			return true
		}
	}
	return false
}

// The owned Developer captures list this Boolean permission on both setup
// objects. It is readable and is not itself permissionable.
const fieldServiceAccessPermission = "PermissionsFieldServiceAccess"

// StandardPermissionDescribeOmission reports the field omitted from the
// captured P11 Profile and PermissionSet describes at APIs 62 and 67.
func StandardPermissionDescribeOmission(profile, objectName string, api int) string {
	if profile == "P11" && (api == 62 || api == 67) &&
		(strings.EqualFold(objectName, "Profile") || strings.EqualFold(objectName, "PermissionSet")) {
		return fieldServiceAccessPermission
	}
	return ""
}

func permissionFieldCatalogNeedsRepair(definition ObjectDefinition) bool {
	if !strings.EqualFold(definition.APIName, "Profile") && !strings.EqualFold(definition.APIName, "PermissionSet") {
		return false
	}
	_, exists := ResolveFieldName(definition, "", fieldServiceAccessPermission)
	return !exists
}

func applyPermissionFieldCatalog(definition *ObjectDefinition) {
	if !permissionFieldCatalogNeedsRepair(*definition) {
		return
	}
	describe, ok, err := lookupStandardDescribeFieldsV2(definition.APIName)
	if err != nil || !ok {
		return
	}
	for _, captured := range describe.Fields {
		if captured.Name == fieldServiceAccessPermission {
			field := describeField(captured)
			// The native non-nillable checkbox is optional in DML.
			field.Required = false
			definition.Fields[field.APIName] = field
			return
		}
	}
}
