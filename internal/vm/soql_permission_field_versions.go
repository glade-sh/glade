package vm

import (
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

const bundlingPermissionField = "PermissionsAcceptInboundBundling"

// Supply missing fields from native dynamic-query observations for this
// source API, including the versioned Profile and PermissionSet inventories.
func (vm *VM) orgWithVersionedQueryFields(org *storage.OrgState, query *soql.Query) *storage.OrgState {
	if saved := vm.orgWithSavedInventoryQueryFields(org, query); saved != org {
		return saved
	}
	if org == nil || vm.dynamicSOQLBindRoute != "Database.query" {
		return org
	}
	if strings.EqualFold(query.Object, "Profile") || strings.EqualFold(query.Object, "PermissionSet") {
		return vm.orgWithVersionedPermissionQueryFields(org, query)
	}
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

// A saved test describes the plain Developer User checkboxes that the base
// catalog lacks, and inline and dynamic queries select them on that route,
// from User itself or through a relationship such as CreatedBy.
func (vm *VM) orgWithSavedInventoryQueryFields(org *storage.OrgState, query *soql.Query) *storage.OrgState {
	if org == nil || vm.testContext == nil {
		return org
	}
	object, ok := org.Objects["User"]
	if !ok {
		return org
	}
	fields := append([]string(nil), query.Fields...)
	if query.Where != nil {
		fields = append(fields, soqlConditionFields(query.Where)...)
	}
	for _, order := range query.Order {
		fields = append(fields, order.Field)
	}
	root := strings.EqualFold(query.Object, "User")
	referenced := func(name string) bool {
		for _, field := range fields {
			if (root && strings.EqualFold(field, name)) || (len(field) > len(name) && field[len(field)-len(name)-1] == '.' && strings.EqualFold(field[len(field)-len(name):], name)) {
				return true
			}
		}
		return false
	}
	names, api := vm.savedTestFieldInventory("User")
	if names == nil {
		return org
	}
	var overlay map[string]storage.Field
	for _, name := range names {
		if !referenced(name) {
			continue
		}
		if _, exists := storage.ResolveFieldName(object.Definition, org.Namespace, name); exists {
			continue
		}
		field, measured := storage.SavedDeveloperFieldDetail("User", name, api)
		field.APIName = name
		if !measured {
			continue
		}
		if overlay == nil {
			overlay = make(map[string]storage.Field)
		}
		overlay[field.APIName] = field
	}
	if len(overlay) == 0 {
		return org
	}
	return orgWithQueryFieldOverlay(org, "User", object, overlay)
}

// The API 68 Apex inventory can select the Profile and PermissionSet fields
// observed in describe. Before API 56 the subscriber permission can also be
// queried explicitly, even though describe and FIELDS(STANDARD) omit it.
func (vm *VM) versionedPermissionQueryFields(org *storage.OrgState, query soql.Query) (string, map[string]storage.Field, string) {
	const subscriber = "PermissionsAccessSubscriber"
	if org == nil || vm.dynamicSOQLBindRoute != "Database.query" {
		return "", nil, ""
	}
	var objectName string
	switch {
	case strings.EqualFold(query.Object, "Profile"):
		objectName = "Profile"
	case strings.EqualFold(query.Object, "PermissionSet"):
		objectName = "PermissionSet"
	default:
		return "", nil, ""
	}
	object, ok := org.Objects[objectName]
	profile, major, named, known := vm.standardAPI68Context()
	permissionInventory := vm.standardAPI68PermissionInventory(profile, objectName)
	developerAPI := vm.developerApexPermissionInventoryAPI(objectName)
	matchesBundling := func(name string) bool { return strings.EqualFold(name, bundlingPermissionField) }
	standalone := permissionInventory && (major == 67 || major == 68) && query.ReferencesStandardField(matchesBundling)
	if developerAPI >= 50 && developerAPI <= 55 {
		// A FIELDS expansion by itself does not select the early checkbox.
		standalone = slices.ContainsFunc(query.Fields, matchesBundling) || slices.ContainsFunc(soqlConditionFields(query.Where), matchesBundling) ||
			slices.ContainsFunc(query.Order, func(order soql.OrderSpec) bool { return matchesBundling(order.Field) })
	}
	standalone = standalone && objectName == "PermissionSet" && !vm.currentTrigger && vm.testContext != nil && vm.currentClassIsTest() &&
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator"
	needsProjection := func(name string) bool {
		canonical, exists := storage.ResolveFieldName(object.Definition, org.Namespace, name)
		return !exists || isInferredPermissionQueryField(object.Definition, canonical) ||
			(standalone && matchesBundling(canonical) && !configuredPermissionToken(object.Definition, canonical))
	}
	if !ok || !query.ReferencesStandardField(needsProjection) {
		// Reuse the original records, indexes and execution cache when
		// the query can run against the live schema.
		return "", nil, ""
	}
	var overlay map[string]storage.Field
	if known && major == 68 && (named || permissionInventory) {
		overlay = storage.StandardAPI68DescribeFields(profile, objectName, named)
		if permissionInventory {
			storage.AddStandardAPI68PermissionFields(overlay, profile, objectName)
		}
	} else if developerAPI != 0 {
		captured := storage.DeveloperApexPermissionFields(objectName, developerAPI)
		overlay = make(map[string]storage.Field, len(captured))
		for _, field := range captured {
			overlay[field.APIName] = field
		}
	}
	if standalone {
		field, _, _ := storage.DeveloperPermissionToken(objectName, bundlingPermissionField, max(major, developerAPI))
		overlay[field.APIName] = field
	}
	var explicitOnlyField string
	shape, _ := vm.standardAPI68Profile()
	if (objectName == "Profile" || developerAPI != 0 || shape == "P11") &&
		(apexversion.Range{Since: 50, Until: 56}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
		if field, ok := storage.StandardAPI68DescribeFields("P0", objectName, true)[subscriber]; ok {
			if overlay == nil {
				overlay = make(map[string]storage.Field, 1)
			}
			overlay[subscriber] = field
			explicitOnlyField = subscriber
		}
	}
	// On a plain Enterprise org, anonymous and trigger queries can also
	// select the API 68 subscriber field from the describe delta.
	if known && major == 68 && profile == "P11" && !named {
		if field, ok := storage.StandardAPI68DescribeFields(profile, objectName, named)[subscriber]; ok {
			if overlay == nil {
				overlay = make(map[string]storage.Field, 1)
			}
			overlay[subscriber] = field
		}
	}
	for name := range overlay {
		if !needsProjection(name) {
			delete(overlay, name)
		}
	}
	if len(overlay) == 0 || !query.ReferencesStandardField(func(name string) bool {
		canonical, _, ok := storage.ResolveFieldDefinition(storage.ObjectDefinition{Fields: overlay}, "", name)
		return ok && strings.EqualFold(canonical, name)
	}) {
		return "", nil, ""
	}
	return objectName, overlay, explicitOnlyField
}

// A declared legacy facet that differs from the stock checkbox identifies an override.
func configuredPermissionToken(definition storage.ObjectDefinition, name string) bool {
	if configured, recorded := storage.StandardAPI68ConfiguredField(definition, name); recorded {
		return configured
	}
	name, field, exists := storage.ResolveFieldDefinition(definition, "", name)
	if !exists || field.Type != storage.FieldBoolean {
		return exists && !isInferredPermissionQueryField(definition, name)
	}
	stock, known := storage.CapturedApexDescribeField(definition.APIName, name)
	if !known {
		fields := storage.StandardAPI68DescribeFields("P0", definition.APIName, true)
		_, stock, _ = storage.ResolveFieldDefinition(storage.ObjectDefinition{Fields: fields}, "", name)
	}
	stock.APIName = field.APIName
	stock.Accessible = storage.BoolFlag(storage.FieldFlagValue(stock.Accessible, true))
	declared, catalog := reflect.ValueOf(field), reflect.ValueOf(stock)
	for i := 0; i < declared.NumField(); i++ {
		facet := declared.Field(i)
		if !facet.IsZero() && !reflect.DeepEqual(facet.Interface(), catalog.Field(i).Interface()) {
			return true
		}
	}
	return false
}

// Source inference adds a name-only ANY field after configured fields have been recorded.
func isInferredPermissionQueryField(definition storage.ObjectDefinition, name string) bool {
	field := definition.Fields[name]
	return field.Type == storage.FieldAny && strings.HasPrefix(strings.ToLower(name), "permissions") &&
		!storage.StandardFieldPolicyPreservesConfiguredField(definition, name) &&
		reflect.DeepEqual(field, storage.Field{APIName: name, Label: name, Type: storage.FieldAny})
}

func (vm *VM) orgWithVersionedPermissionQueryFields(org *storage.OrgState, query *soql.Query) *storage.OrgState {
	objectName, overlay, explicitOnlyField := vm.versionedPermissionQueryFields(org, *query)
	if len(overlay) == 0 {
		return org
	}

	if _, added := overlay[explicitOnlyField]; added {
		query.ExplicitOnlyField = explicitOnlyField
	}

	return orgWithQueryFieldOverlay(org, objectName, org.Objects[objectName], overlay)
}

func orgWithQueryFieldOverlay(org *storage.OrgState, objectName string, object storage.ObjectState, overlay map[string]storage.Field) *storage.OrgState {
	// Keep the versioned view private to this query. The live object schema
	// remains usable by describe, DML and other source API versions.
	view := *org
	view.Objects = maps.Clone(org.Objects)
	fields := make(map[string]storage.Field, len(object.Definition.Fields)+len(overlay))
	maps.Copy(fields, object.Definition.Fields)
	for name := range overlay {
		if prior, ok := storage.ResolveFieldName(object.Definition, org.Namespace, name); ok && prior != name {
			delete(fields, prior)
		}
	}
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

func permissionQueryObject(name string) bool {
	return strings.EqualFold(name, "Profile") || strings.EqualFold(name, "PermissionSet")
}
