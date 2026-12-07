package vm

import (
	"maps"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// Supply missing fields from native dynamic-query observations for this
// source API. Permission inventories also distinguish explicit selections
// from fields returned by FIELDS(STANDARD).
func (vm *VM) orgWithVersionedQueryFields(org *storage.OrgState, query *soql.Query) *storage.OrgState {
	const subscriber = "PermissionsAccessSubscriber"
	if org == nil || vm.dynamicSOQLBindRoute != "Database.query" {
		return org
	}
	var objectName string
	switch {
	case strings.EqualFold(query.Object, "Profile"):
		objectName = "Profile"
	case strings.EqualFold(query.Object, "PermissionSet"):
		objectName = "PermissionSet"
	default:
		// A captured lookup may be queryable before it enters the base catalog.
		// Add only measured dynamic-query fields to this query's schema view.
		observations := vm.capturedApexSchemaFields(query.Object)
		object, ok := org.Objects[query.Object]
		if !ok || len(observations) == 0 {
			return org
		}
		var overlay map[string]storage.Field
		for name, observed := range observations {
			if observed.Field == nil || observed.DynamicQuery == nil || !*observed.DynamicQuery {
				continue
			}
			if _, exists := storage.ResolveFieldName(object.Definition, org.Namespace, name); exists ||
				!query.ReferencesStandardField(func(field string) bool { return strings.EqualFold(field, name) }) {
				continue
			}
			if overlay == nil {
				overlay = make(map[string]storage.Field)
			}
			overlay[observed.Field.APIName] = *observed.Field
		}
		if len(overlay) == 0 {
			return org
		}
		return orgWithQueryFieldOverlay(org, query.Object, object, overlay)
	}
	object, ok := org.Objects[objectName]
	if !ok || !query.ReferencesStandardField(func(field string) bool {
		_, exists := storage.ResolveFieldName(object.Definition, org.Namespace, field)
		return !exists
	}) {
		// Reuse the original records, indexes and execution cache when
		// the query can run against the live schema.
		return org
	}
	profile, major, named, known := vm.standardAPI68Context()
	var overlay map[string]storage.Field
	var developerAPI int
	permissionInventory := vm.standardAPI68PermissionInventory(profile, objectName)
	if known && major == 68 && (named || permissionInventory) {
		overlay = storage.StandardAPI68DescribeFields(profile, objectName, named)
		if permissionInventory {
			storage.AddStandardAPI68PermissionFields(overlay, profile, objectName)
		}
	} else if developerAPI = vm.developerApexPermissionInventoryAPI(objectName); developerAPI != 0 {
		captured := storage.DeveloperApexPermissionFields(objectName, developerAPI)
		overlay = make(map[string]storage.Field, len(captured))
		for _, field := range captured {
			overlay[field.APIName] = field
		}
	}
	var explicitOnlyField string
	if (objectName == "Profile" || developerAPI != 0) &&
		(apexversion.Range{Since: 50, Until: 56}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
		if field, ok := storage.StandardAPI68DescribeFields("P0", objectName, true)[subscriber]; ok {
			if overlay == nil {
				overlay = make(map[string]storage.Field, 1)
			}
			overlay[subscriber] = field
			explicitOnlyField = subscriber
		}
	}
	if len(overlay) == 0 {
		return org
	}
	if !query.ReferencesStandardField(func(field string) bool {
		for name := range overlay {
			if strings.EqualFold(name, field) {
				_, exists := storage.ResolveFieldName(object.Definition, org.Namespace, name)
				return !exists
			}
		}
		return false
	}) {
		return org
	}
	for name := range overlay {
		if _, exists := storage.ResolveFieldName(object.Definition, org.Namespace, name); exists {
			delete(overlay, name)
		}
	}
	if len(overlay) == 0 {
		return org
	}

	if _, added := overlay[explicitOnlyField]; added {
		query.ExplicitOnlyField = explicitOnlyField
	}

	return orgWithQueryFieldOverlay(org, objectName, object, overlay)
}

func orgWithQueryFieldOverlay(org *storage.OrgState, objectName string, object storage.ObjectState, overlay map[string]storage.Field) *storage.OrgState {
	// Keep the versioned view private to this query. The live object schema
	// remains usable by describe, DML and other source API versions.
	view := *org
	view.Objects = maps.Clone(org.Objects)
	fields := make(map[string]storage.Field, len(object.Definition.Fields)+len(overlay))
	maps.Copy(fields, object.Definition.Fields)
	maps.Copy(fields, overlay)
	object.Definition.Fields = fields
	projectedRecords := make(map[storage.ID]storage.Record, len(object.Records))
	for id, record := range object.Records {
		var projected map[string]storage.Value
		for name, field := range overlay {
			if _, stored := record.GetField(name); stored || record.HasExplicitNull(name) {
				continue
			}
			if projected == nil {
				projected = make(map[string]storage.Value, len(record.Fields)+len(overlay))
				maps.Copy(projected, record.Fields)
			}
			value := storage.NullValue()
			if field.Type == storage.FieldBoolean && !storage.FieldFlagValue(field.Nillable, true) {
				value = storage.BooleanValue(false)
			}
			projected[name] = value
		}
		if projected != nil {
			record.Fields = projected
		}
		projectedRecords[id] = record
	}
	object.SetRecords(projectedRecords)
	object.Indexes = nil
	view.Objects[objectName] = object
	return &view
}
