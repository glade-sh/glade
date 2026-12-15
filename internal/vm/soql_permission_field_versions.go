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
func (vm *VM) orgWithVersionedQueryFields(org *storage.OrgState, query *soql.Query, accessMode bool) (*storage.OrgState, error) {
	saved, err := vm.orgWithSavedInventoryQueryFields(org, query, accessMode)
	if err != nil || saved != org {
		return saved, err
	}
	if org == nil || vm.dynamicSOQLBindRoute != "Database.query" {
		return org, nil
	}
	if strings.EqualFold(query.Object, "Profile") || strings.EqualFold(query.Object, "PermissionSet") {
		return vm.orgWithVersionedPermissionQueryFields(org, query), nil
	}
	// A captured lookup may be queryable before it enters the base catalog.
	// Add only measured dynamic-query fields to this query's schema view.
	observations := vm.capturedApexSchemaFields(query.Object)
	object, ok := org.Objects[query.Object]
	if !ok || len(observations) == 0 {
		return org, nil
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
		return org, nil
	}
	return orgWithQueryFieldOverlay(org, query.Object, object, overlay), nil
}

// NATIVE saved_user_field_soql_{dynamic,static}/org.tsv:2-5. The only
// supplemental User column selected by the probes is the prospecting
// checkbox. The relationship projection is a dynamic Opportunity query.
func (vm *VM) orgWithSavedInventoryQueryFields(org *storage.OrgState, query *soql.Query, accessMode bool) (*storage.OrgState, error) {
	if org == nil || vm.testContext == nil || len(query.Fields) != 1 || query.Where != nil || len(query.Order) != 0 {
		return org, nil
	}
	const name = "UserPermissionsJigsawProspectingUser"
	dynamic := vm.dynamicSOQLBindRoute == "Database.query"
	inline := vm.staticSOQLQuery && vm.dynamicSOQLBindRoute == ""
	direct := (inline || dynamic) && strings.EqualFold(query.Object, "User") && strings.EqualFold(query.Fields[0], name)
	related := dynamic && strings.EqualFold(query.Object, "Opportunity") && strings.EqualFold(query.Fields[0], "CreatedBy."+name)
	if !direct && !related {
		return org, nil
	}
	object, ok := org.Objects["User"]
	if !ok {
		return org, nil
	}
	if _, exists := storage.ResolveFieldName(object.Definition, org.Namespace, name); exists {
		return org, nil
	}
	names, api := vm.savedTestFieldInventory("User")
	switch api {
	case "50.0", "62.0", "67.0", "68.0":
	default:
		return org, nil
	}
	field, measured := savedCheckboxField("User", name, api)
	if !measured || !slices.Contains(names, name) {
		return org, nil
	}
	// Only the plain single-column projection has a native capture. Child
	// queries, explicit security or access modes (accessMode, computed before
	// the default mode is applied) and other clauses do not.
	if accessMode || len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || query.Count || query.ForUpdate ||
		query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" || len(query.Aggregates) != 0 || len(query.GroupBy) != 0 {
		return nil, unsupportedCallError("SOQL " + name + " projection variant without a native capture")
	}
	return orgWithQueryFieldOverlay(org, "User", object, map[string]storage.Field{name: field}), nil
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
