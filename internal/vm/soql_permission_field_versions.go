package vm

import (
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

const bundlingPermissionField = "PermissionsAcceptInboundBundling"

// Supply missing fields from native dynamic-query observations for this
// source API, including the versioned Profile and PermissionSet inventories.
func (vm *VM) orgWithVersionedQueryFields(org *storage.OrgState, query *soql.Query, accessMode bool) *storage.OrgState {
	org = vm.orgWithDescribedUserFields(org, query)
	if org != nil && permissionQueryObject(query.Object) {
		return vm.orgWithVersionedPermissionQueryFields(org, query)
	}
	if org == nil || vm.dynamicSOQLBindRoute != "Database.query" {
		return org
	}
	// A captured lookup may be queryable before it enters the base catalog.
	// Add only measured dynamic-query fields to this query's schema view.
	observations := vm.capturedApexSchemaFields(query.Object)
	object, ok := org.Objects[query.Object]
	// Leave inline and explicit access queries on their original inventory.
	if ok && !accessMode && materializedDMLObject(query.Object) == requestInfoObject &&
		savedReferenceQuery(*query, requestParentField, vm.currentMethod.APIVersion) {
		if field, found := vm.savedReferenceInput(query.Object, requestParentField); found {
			query.ExplicitOnlyFields = []string{field.APIName}
			return orgWithQueryFieldOverlay(org, query.Object, object, map[string]storage.Field{field.APIName: field})
		}
	}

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

// The saved readback selects the reference and may order by it. At API 67
// the Id-only query also uses the reference as a sort key without selecting it.
func savedReferenceQuery(query soql.Query, name, api string) bool {
	matches := func(field string) bool { return strings.EqualFold(field, name) }
	if slices.ContainsFunc(query.Fields, matches) {
		query.Fields, query.Order, query.OrderBy = nil, nil, ""
		return !query.ReferencesStandardField(matches)
	}
	if api != "67.0" || len(query.Fields) != 1 || !strings.EqualFold(query.Fields[0], "Id") ||
		len(query.Order) != 1 || !matches(query.Order[0].Field) || query.AllRows || query.Count ||
		len(query.Aggregates) != 0 || len(query.GroupBy) != 0 || len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 ||
		query.ForUpdate || query.ForView || query.ForReference || query.UsingScope != "" ||
		query.HasLimit || query.HasOffset || query.HasFromRelationships() {
		return false
	}
	// The sort key must not make a predicate or a relationship readable.
	query.Order, query.OrderBy = nil, ""
	return !query.ReferencesFieldPath(func(path string) bool { return !strings.EqualFold(path, "Id") })
}

// A field that User describe lists is a column in every query that names it,
// directly or through a relationship. The describe inventory can list fields
// that the materialized schema lacks. FIELDS(STANDARD) on User contains them.
// NATIVE user_describe_field_soql/org.tsv 50.0-68.0
// NATIVE described_user_field_queries internal/apextest/testdata/conformance/described_user_field_queries/org.tsv:2-20 istest 50.0-68.0
// NATIVE saved_user_field_soql_static internal/apextest/testdata/conformance/saved_user_field_soql_static/org.tsv:2-5 istest 50.0,62.0,67.0,68.0
func (vm *VM) orgWithDescribedUserFields(org *storage.OrgState, query *soql.Query) *storage.OrgState {
	if org == nil {
		return org
	}
	object, ok := org.Objects["User"]
	if !ok {
		return org
	}
	userQuery := strings.EqualFold(query.Object, "User")
	overlay := make(map[string]storage.Field)
	add := func(name string) {
		if canonical, field, described := vm.describedUserColumn(object.Definition, org.Namespace, name); described {
			overlay[canonical] = field
		}
	}
	otherUserFields := len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || conditionHasSubquery(query.Where)
	query.ReferencesFieldPath(func(path string) bool {
		if path == "*" && userQuery {
			for name := range userInventoryNames() {
				add(name)
			}
			return false
		}
		name := path[strings.LastIndexByte(path, '.')+1:]
		// A plain column of another object is not a User column. It can be one
		// in a child query, a TYPEOF branch or a semi-join.
		if userQuery || otherUserFields || name != path {
			add(name)
		}
		return false
	})
	if len(overlay) == 0 {
		return org
	}
	return orgWithQueryFieldOverlay(org, "User", object, overlay)
}

func conditionHasSubquery(condition *soql.Condition) bool {
	if condition == nil {
		return false
	}
	hasSubquery := func(part soql.Condition) bool { return conditionHasSubquery(&part) }
	return condition.Subquery != nil || slices.ContainsFunc(condition.And, hasSubquery) || slices.ContainsFunc(condition.Or, hasSubquery)
}

// userInventoryNames holds the lower-case User names of every captured version.
var userInventoryNames = sync.OnceValue(func() map[string]bool {
	names := make(map[string]bool)
	for major := 50; major <= 68; major++ {
		fields, _ := storage.PlainDeveloperApexFieldInventory("User", strconv.Itoa(major)+".0")
		for _, field := range fields {
			names[strings.ToLower(field)] = true
		}
	}
	return names
})

// describedUserColumn returns a column that User describe lists and the
// materialized User schema lacks.
func (vm *VM) describedUserColumn(schema storage.ObjectDefinition, namespace, name string) (string, storage.Field, bool) {
	if _, exists := storage.ResolveFieldName(schema, namespace, name); exists {
		return "", storage.Field{}, false
	}
	// Most names a relationship path ends in are no User field in any version:
	// leave before reading the execution context.
	if _, captured := storage.CapturedApexDescribeField("User", name); !captured && !userInventoryNames()[strings.ToLower(name)] {
		return "", storage.Field{}, false
	}
	inventory, api := vm.savedTestFieldInventory("User")
	// Salesforce describes and queries the same User fields outside tests,
	// where the describe projection here does not yet read the inventory.
	if api == "" && vm.defaultDeveloperFieldOrg() {
		api = vm.currentSourceExecutionPolicy().APIVersion
		inventory, _ = storage.PlainDeveloperApexFieldInventory("User", api)
	}
	at := slices.IndexFunc(inventory, func(field string) bool { return strings.EqualFold(field, name) })
	if _, captured := storage.CapturedApexDescribeField("User", name); !captured && at < 0 {
		return "", storage.Field{}, false
	}
	definition := vm.describePreparedDefinition("User", schema)
	if at < 0 {
		described := vm.describeSObjectFieldMap("User", definition)
		if _, listed := described.Coll.GetMap()[mapKey(String(strings.ToLower(name)))]; !listed {
			return "", storage.Field{}, false
		}
	}
	canonical, field, found := storage.ResolveFieldDefinition(definition, namespace, name)
	if !found {
		canonical = name
		if at >= 0 {
			canonical = inventory[at]
		}
		if field, found = savedUserField(canonical, api); !found {
			field, found = storage.CapturedApexDescribeField("User", canonical)
		}
		if !found {
			// Describe lists the name without a captured type.
			field = storage.Field{Type: storage.FieldAny}
		}
	}
	field.APIName = canonical
	// Describe marks the permission and preference columns of User as not
	// sortable, groupable or aggregatable, and SOQL enforces it.
	// NATIVE user_describe_field_soql/org.tsv order, group and countf 50.0-68.0
	if lower := strings.ToLower(canonical); strings.HasPrefix(lower, "userpermissions") || strings.HasPrefix(lower, "userpreferences") {
		field.Sortable, field.Groupable, field.Aggregatable = storage.BoolFlag(false), storage.BoolFlag(false), storage.BoolFlag(false)
	}
	return canonical, field, true
}

// validateRelatedUserOrder applies User's sort rule to a sort key that reaches
// User through a relationship. It covers only the columns that this query view
// adds: no native row sorts by a related field that the User schema has.
// NATIVE user_describe_field_soql/org.tsv d_relorder_istest 50.0-68.0
func (vm *VM) validateRelatedUserOrder(order []soql.OrderSpec, objectName string, org *storage.OrgState) error {
	for _, spec := range order {
		parts := strings.Split(spec.Field, ".")
		targets := []string{objectName}
		for _, relationship := range parts[:len(parts)-1] {
			var next []string
			for _, target := range targets {
				related, _ := vm.parentRelationshipTargets(target, relationship)
				next = append(next, related...)
			}
			targets = next
		}
		if _, inSchema := storage.ResolveFieldName(vm.Org.Objects["User"].Definition, org.Namespace, parts[len(parts)-1]); inSchema {
			continue
		}
		if len(parts) > 1 && slices.ContainsFunc(targets, func(target string) bool { return strings.EqualFold(target, "User") }) {
			leaf := []soql.OrderSpec{{Field: parts[len(parts)-1]}}
			if err := validateSOQLOrder(leaf, org.Objects["User"].Definition, org.Namespace); err != nil {
				return err
			}
		}
	}
	return nil
}

// The API 68 Apex inventory can select the Profile and PermissionSet fields
// observed in describe. Before API 56 a permission field of a later version
// can also be queried explicitly, even though describe and FIELDS(STANDARD)
// omit it.
// NATIVE permission-token-versions internal/apextest/testdata/conformance/permission_fields_by_shape/tokens.tsv anonymous 50.0-55.0
func (vm *VM) versionedPermissionQueryFields(org *storage.OrgState, query soql.Query) (string, map[string]storage.Field, []string) {
	const subscriber = "PermissionsAccessSubscriber"
	inline := vm.staticSOQLQuery && vm.dynamicSOQLBindRoute == ""
	if org == nil || !inline && vm.dynamicSOQLBindRoute != "Database.query" {
		return "", nil, nil
	}
	var objectName string
	switch {
	case strings.EqualFold(query.Object, "Profile"):
		objectName = "Profile"
	case strings.EqualFold(query.Object, "PermissionSet"):
		objectName = "PermissionSet"
	default:
		return "", nil, nil
	}
	object, ok := org.Objects[objectName]
	profile, major, named, known := vm.standardAPI68Context()
	permissions, _ := vm.permissionProfile()
	permissionInventory := known && storage.HasPermissionInventory(permissions, objectName)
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
		return "", nil, nil
	}
	var overlay map[string]storage.Field
	if known && major == 68 && (named || permissionInventory) {
		overlay = storage.StandardAPI68DescribeFields(profile, objectName, named)
		if permissionInventory {
			storage.AddStandardAPI68PermissionFields(overlay, permissions, objectName)
		}
	} else if developerAPI != 0 {
		captured := vm.apexPermissionFields(objectName, developerAPI)
		overlay = make(map[string]storage.Field, len(captured))
		for _, field := range captured {
			overlay[field.APIName] = field
		}
	}
	if standalone {
		field, _, _ := vm.permissionToken(objectName, bundlingPermissionField, max(major, developerAPI))
		overlay[field.APIName] = field
	}
	var explicitOnly []string
	if version := vm.currentSourceExecutionPolicy().APIVersion; (apexversion.Range{Since: 50, Until: 56}).Allows(version) {
		sourceAPI, _ := apexversion.Major(version)
		shape, captured := vm.permissionProfile()
		query.ReferencesFieldPath(func(name string) bool {
			if name == "*" {
				return false // go on to the fields named beside FIELDS()
			}
			name = name[strings.LastIndexByte(name, '.')+1:]
			// An org shape without a captured inventory keeps the one field
			// that every captured shape has.
			if !captured && objectName == "Profile" && strings.EqualFold(name, subscriber) {
				shape = "P0"
			} else if !captured {
				return false
			}
			field, present, _ := storage.PermissionToken(shape, objectName, name, sourceAPI)
			if present && !storage.FieldFlagValue(field.Accessible, true) {
				if overlay == nil {
					overlay = make(map[string]storage.Field, 1)
				}
				if _, supplied := overlay[field.APIName]; !supplied {
					overlay[field.APIName] = field
				}
				explicitOnly = append(explicitOnly, field.APIName)
			}
			return false
		})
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
		return "", nil, nil
	}
	return objectName, overlay, explicitOnly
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
	objectName, overlay, explicitOnly := vm.versionedPermissionQueryFields(org, *query)
	if len(overlay) == 0 {
		return org
	}

	for _, name := range explicitOnly {
		if _, added := overlay[name]; added {
			query.ExplicitOnlyFields = append(query.ExplicitOnlyFields, name)
		}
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
