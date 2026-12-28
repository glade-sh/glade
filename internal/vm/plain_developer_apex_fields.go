package vm

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

const savedDeveloperFieldDetailField = "__saved_developer_field_detail"

// User describes use the same source-version inventory as SOQL, including
// when anonymous Apex calls a saved class. Keep write permissions separate.
// NATIVE user_describe_field_soql/org.tsv:132-141 and user_describe_locale/org.tsv:2-9
func (vm *VM) describeFieldInventory(object string) ([]string, string) {
	if vm != nil && vm.testContext == nil && strings.EqualFold(object, "User") && vm.currentAsyncKind == "" && vm.defaultDeveloperAdministrator() {
		api := vm.currentSourceAPIVersion()
		if names, ok := storage.PlainDeveloperApexFieldInventory(object, api); ok && names != nil {
			return names, api
		}
	}
	return vm.savedTestFieldInventory(object)
}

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

// savedInventoryNullInput reports a string-selector put of null into a
// createable nillable STRING field that the saved-test describe inventory
// lists at the executing API although the materialized schema lacks it.
// NATIVE pcr-explicit-null lookup_parent_create_loaded/org.tsv:9-10 istest 67.0,68.0
// (PcrRouteTest explicitNull puts null into the first such field the describe
// lists, Swarm.ExpertNotificationKey at 67.0-68.0 and
// DevopsEnvDeployment.CheckDeployIdentifier at 68.0, and reaches the insert;
// at 66.0 neither is listed and Swarm takes MessageKey, org.tsv:8).
// The route conditions are those of savedReferenceInput: a fresh record on
// the isolated saved-test route of a class without with/inherited sharing,
// no local field, complete snapshot, flow or insert trigger. Other values,
// get, and every other route keep the merge-base Invalid field exception.
func (vm *VM) savedInventoryNullInput(receiver Value, selector, value Value, field string) bool {
	if receiver.classInstance || selector.Kind != ValueString || value.Kind != ValueNull || sObjectIDFromFields(receiver.Fields) != "" {
		return false
	}
	api := vm.savedRequestAPI()
	if api == "" {
		return false
	}
	_, def, ok := vm.sObjectDefinitionForRead(receiver.Type)
	if !ok || def.CompleteFieldSnapshot || storage.SavedLookupFieldIsConfigured(def, field) {
		return false
	}
	if _, declared := storage.ResolveFieldName(def, vm.Org.Namespace, field); declared {
		return false
	}
	if len(def.FlowRules) != 0 || len(vm.triggersForOperation(def.APIName, triggerTimingBefore, "insert")) != 0 ||
		len(vm.triggersForOperation(def.APIName, triggerTimingAfter, "insert")) != 0 {
		return false
	}
	fields, _ := vm.savedTestFieldInventory(def.APIName)
	if !slices.ContainsFunc(fields, func(name string) bool { return strings.EqualFold(name, field) }) {
		return false
	}
	// Key on the facets the probe reads from the field describe.
	desc, err := vm.describeFieldFromDefinition(def.APIName, field, def)
	if err != nil || desc.Kind != ValueObject {
		return false
	}
	kind, text := desc.Fields["type"], schemaDisplayTypeValue("STRING")
	return kind.Type == text.Type && strings.EqualFold(kind.Text, text.Text) &&
		desc.Fields["createable"].Bool && desc.Fields["nillable"].Bool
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
		if _, exists := result.Coll.GetMap()[mapKey(String(lower))]; exists {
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
	kept := result.Coll.GetMapOrder()[:0]
	for _, key := range result.Coll.GetMapOrder() {
		name, _ := sObjectFieldMapCanonicalFieldName(result.Coll.GetMap()[key])
		lower := strings.ToLower(name)
		if members[lower] || isCustomSchemaName(name) ||
			strings.HasSuffix(lower, "__s") || storage.SavedLookupFieldIsConfigured(definition, name) {
			kept = append(kept, key)
			continue
		}
		delete(result.Coll.GetMap(), key)
		delete(result.Coll.GetMapKeys(), key)
	}
	result.SetMapOrder(kept)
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
		field, ok := savedUserField(name, api)
		return field, ok && field.Type == storage.FieldBoolean
	}
	return storage.Field{}, false
}

// savedUserField is a User field that the saved describe lists. Queries can
// filter by its checkboxes, but not sort, group or aggregate them
// (standard_describe_profiles/P0 describes, described_user_field_queries).
func savedUserField(name, api string) (storage.Field, bool) {
	field, ok := storage.SavedDeveloperFieldDetail("User", name, api)
	if ok && field.Type == storage.FieldBoolean {
		field.Sortable, field.Groupable, field.Aggregatable = storage.BoolFlag(false), storage.BoolFlag(false), storage.BoolFlag(false)
	}
	return field, ok
}

// Dynamic put canonicalizes and checks the assigned value against the same
// field definition that dynamic get used for the untouched checkbox.
func (vm *VM) resolveDynamicField(definition storage.ObjectDefinition, namespace, name string) (storage.ObjectDefinition, string, bool) {
	canonical, ok := storage.ResolveFieldName(definition, namespace, name)
	if !ok && vm.Org != nil {
		canonical, ok = storage.ResolveQueryFieldName(vm.Org, definition, name)
	}
	// Source stubs can infer a short column from a dotted assignment.
	if !ok && definition.DeploymentOrdinal == 0 && !definition.CompleteFieldSnapshot && storage.IsNamespacedCustomFieldName(name) {
		if owner, qualified := namespaceTokenPrefix(definition.APIName); qualified && storage.StripNamespaceToken(owner, name) != name {
			canonical, ok = storage.ResolveFieldName(definition, owner, name)
		}
	}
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

// NATIVE required_picklists/org.tsv. Preserve configured fields and the
// definition shared by other describe contexts.
func withRequiredPicklists(definition storage.ObjectDefinition, names []string) storage.ObjectDefinition {
	cloned := false
	for _, name := range names {
		if _, exists := storage.ResolveFieldName(definition, "", name); exists {
			continue
		}
		if !cloned {
			definition.Fields = maps.Clone(definition.Fields)
			if definition.Fields == nil {
				definition.Fields = make(map[string]storage.Field)
			}
			cloned = true
		}
		field, ok := storage.CapturedApexDescribeField(definition.APIName, name)
		if !ok {
			field = storage.Field{APIName: name, Type: storage.FieldPicklist}
		}
		definition.Fields[name] = field
	}
	return definition
}

// NATIVE standard_catalog_additions/org.tsv. Event field membership is
// versioned separately from the source object. Event fields are read-only.
func changeEventInventory(object, api string) ([]string, string) {
	identity, found := storage.StandardObjectDescribeIdentityFor(object)
	if !found || identity.AssociateEntityType != "ChangeEvent" {
		return nil, ""
	}
	names, _ := storage.PlainDeveloperApexFieldInventory(object, api)
	return names, identity.AssociateParentEntity
}

func changeEventSourceField(object, name, api string) (storage.Field, string, bool) {
	names, parent := changeEventInventory(object, api)
	for _, member := range names {
		if !strings.EqualFold(member, name) {
			continue
		}
		field, ok := storage.CapturedApexDescribeField(parent, member)
		if !ok {
			break
		}
		field.Createable, field.Updateable = storage.BoolFlag(false), storage.BoolFlag(false)
		field.Filterable, field.Sortable = storage.BoolFlag(false), storage.BoolFlag(false)
		field.Groupable, field.Aggregatable = storage.BoolFlag(false), storage.BoolFlag(false)
		field.Permissionable = storage.BoolFlag(false)
		field.RelationshipName, field.ChildRelationshipName = "", ""
		return field, parent, true
	}
	return storage.Field{}, "", false
}

// NATIVE field_visibility/org.tsv:2-9, required_picklists/org.tsv.
// Field createability is independent of object createability. A zero
// introduction version means the field is missing in the plain edition.
type developerInputShape struct {
	denyCreate bool
	field      string
	since      int
}

var developerInputs = map[string]developerInputShape{
	"digitalsignature":          {field: "CurrencyIsoCode"},
	"orgwideemailaddress":       {denyCreate: true, field: "Purpose", since: 51},
	"livechatsensitivedatarule": {denyCreate: true},
	"skill":                     {denyCreate: true},
}

func (vm *VM) developerInputShape(object string) developerInputShape {
	shape, found := developerInputs[strings.ToLower(object)]
	if !found || !vm.defaultDeveloperAdministrator() {
		return developerInputShape{}
	}
	return shape
}
