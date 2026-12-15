package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// FieldPermissions uses a schema-backed restricted field selector. Missing
// metadata keeps its existing behavior; only an explicit catalog denial is known.
func (e *Engine) validateFieldPermissionTarget(record storage.Record) error {
	if !strings.EqualFold(record.Object, "FieldPermissions") || e.Org == nil {
		return nil
	}
	value, ok := record.GetField("Field")
	if !ok || value.Kind != storage.ValueString {
		return nil
	}
	objectName, fieldName, qualified := strings.Cut(value.String, ".")
	if !qualified || fieldName == "" {
		return nil
	}
	canonicalObject, ok := storage.ResolveObjectName(*e.Org, objectName)
	if !ok {
		return nil
	}
	definition := e.Org.Objects[canonicalObject].Definition
	canonicalField, ok := storage.ResolveFieldName(definition, e.Org.Namespace, fieldName)
	if !ok {
		return nil
	}
	field := definition.Fields[canonicalField]
	if field.Permissionable != nil && !*field.Permissionable {
		return dmlErrorf("INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST", []string{"Field"}, "Field Name: bad value for restricted picklist field: %s", value.String)
	}
	return nil
}

// A permission set can grant Pricebook2 read access once it grants Product2 read access.
func (e *Engine) validateSparseObjectPermission(record storage.Record) error {
	object, _ := record.GetField("SObjectType")
	if object.Kind != storage.ValueString {
		return nil
	}
	if _, known := storage.ResolveObjectName(*e.Org, object.String); !known && !storage.IsKnownStandardObject(object.String) {
		return dmlErrorf("INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST", []string{"SObjectType"},
			"SObject Type Name: bad value for restricted picklist field: %s", object.String)
	}
	read, _ := record.GetField("PermissionsRead")
	if !strings.EqualFold(object.String, "Pricebook2") || read.Kind != storage.ValueBoolean || !read.Boolean {
		return nil
	}
	parentID := idFromStorageValue(record.Fields["ParentId"])
	_, parent, found := storage.LookupRecordByID(e.Org.Objects["PermissionSet"].Records, parentID)
	profileOwned, _ := parent.GetField("IsOwnedByProfile")
	if !found || profileOwned.Boolean {
		return nil
	}
	for _, grant := range e.Org.Objects["ObjectPermissions"].Records {
		target, _ := grant.GetField("SObjectType")
		owner, _ := grant.GetField("ParentId")
		read, _ := grant.GetField("PermissionsRead")
		if !grant.System.IsDeleted && strings.EqualFold(target.String, "Product2") &&
			storage.IDsEqual(parentID, idFromStorageValue(owner)) && read.Boolean {
			return nil
		}
	}
	return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"Permissions"}, "Permission Read Pricebook2 depends on permission(s): Read Product2")
}
