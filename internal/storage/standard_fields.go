package storage

import (
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/apexlang"
)

const standardFieldsOverlayMarker = "__glade_standard_fields_overlay"

const defaultLeadStatus = "Open - Not Contacted"

// The standard statuses also seed the LeadStatus conversion metadata.
var standardLeadStatusPicklist = []PicklistValue{
	{Value: defaultLeadStatus, Label: defaultLeadStatus, Default: true, Active: true},
	{Value: "Working - Contacted", Label: "Working - Contacted", Active: true},
	{Value: "Closed - Converted", Label: "Closed - Converted", Active: true},
	{Value: "Closed - Not Converted", Label: "Closed - Not Converted", Active: true},
}

// EnsureStandardObjectFields adds public Salesforce standard fields for objects
// whose project metadata commonly only carries custom-field deltas.
func EnsureStandardObjectFields(definition *ObjectDefinition) {
	if definition == nil {
		return
	}
	// A refresh keeps the profile already applied to this definition. Callers
	// changing org shape pass the desired profile explicitly instead.
	EnsureStandardObjectFieldsForFeatures(definition, strings.Split(definition.Metadata[standardFieldsOverlayMarker], ","))
}

// StandardObjectFieldsNeedWrite reports whether EnsureStandardObjectFields
// would mutate definition.
func StandardObjectFieldsNeedWrite(definition ObjectDefinition) bool {
	if IsChangeEventObject(definition) {
		return false
	}
	return standardObjectFieldsNeedWrite(definition, definition.Metadata[standardFieldsOverlayMarker])
}

// RefreshStandardObjectFieldOverlay repairs an already-applied standard schema
// overlay without changing its enabled feature profile. Persisted definitions
// must receive the same updated field facets as prepared describe copies.
func RefreshStandardObjectFieldOverlay(definition *ObjectDefinition) bool {
	if definition == nil || IsChangeEventObject(*definition) {
		return false
	}
	if _, known := ResolveKnownStandardObjectName(definition.APIName); !known {
		return false
	}
	featureSignature, applied := definition.Metadata[standardFieldsOverlayMarker]
	if !applied {
		return refreshAssignmentStateFields(definition)
	}
	if !appliedOverlayNeedsWrite(definition, featureSignature) {
		return false
	}
	*definition = definition.Clone()
	EnsureStandardObjectFieldsForFeatures(definition, strings.Split(featureSignature, ","))
	return true
}

// The answer about a definition that tests share is kept: each save asks again.
// What standardObjectFieldsNeedWrite reads besides the fields, relationships,
// name and metadata is part of the question.
const askOverlayNeedsWrite = 120 // to 123

func appliedOverlayNeedsWrite(definition *ObjectDefinition, featureSignature string) bool {
	question := uint8(askOverlayNeedsWrite)
	if definition.EnableSearch {
		question++
	}
	if standardFieldPolicyHasRecordTypes(*definition) {
		question += 2
	}
	return AskDefinition(definition, question, "", definition.SharingModel, func() DefinitionAnswer {
		return DefinitionAnswer{OK: standardObjectFieldsNeedWrite(*definition, featureSignature)}
	}).OK
}

// Deterministic assignment fixtures can contain just the lookups, without a
// standard overlay. Add only the state fields used by reads and writes.
func refreshAssignmentStateFields(definition *ObjectDefinition) bool {
	if definition.APIName != "PermissionSetAssignment" || definition.Fields["AssigneeId"].Type != FieldReference || definition.Fields["PermissionSetId"].Type != FieldReference {
		return false
	}
	changed := false
	for _, name := range []string{"IsActive", "ExpirationDate", "IsRevoked"} {
		if _, ok := ResolveFieldName(*definition, "", name); ok {
			continue
		}
		if !changed {
			definition.Fields = maps.Clone(definition.Fields)
			changed = true
		}
		definition.Fields[name] = cloneField(standardObjectCatalogData["PermissionSetAssignment"].Definition.Fields[name])
	}
	return changed
}

// RefreshSavedOrgFeatures reconciles the local Organization seed and removes
// obsolete capability evidence after a project refresh has restored saved rows.
func RefreshSavedOrgFeatures(org *OrgState, previous []string) {
	reconcileSeedOrganizationEdition(org, false)
	retired := func(feature string) bool {
		return slices.Contains(previous, feature) && !slices.Contains(org.Features, feature)
	}
	if !slices.ContainsFunc(previous, retired) {
		return
	}
	for name, object := range org.Objects {
		signature := object.Definition.Metadata[standardFieldsOverlayMarker]
		features := strings.Split(signature, ",")
		kept := slices.DeleteFunc(features, retired)
		if len(kept) != len(features) {
			object.Definition.Metadata = maps.Clone(object.Definition.Metadata)
			markStandardFieldsOverlay(&object.Definition, strings.Join(kept, ","))
			org.Objects[name] = object
		}
	}
	org.ClearRuntimeSchemaStamp()
}

// EnsureStandardObjectFieldsForFeatures adds the base standard object overlay,
// plus feature-gated standard fields and record types for enabled org features.
func EnsureStandardObjectFieldsForFeatures(definition *ObjectDefinition, features []string) {
	// A change event keeps exactly the captured fields EnsureChangeEventObject
	// installed; the record audit overlay has no native row for events.
	if definition == nil || IsChangeEventObject(*definition) {
		return
	}
	defer PrepareRelationshipTargets(definition)
	if isBareStandardDefinition(*definition) {
		if canonical, ok := ResolveKnownStandardObjectName(definition.APIName); ok && canonical == definition.APIName {
			*definition = standardCatalogDefinition(canonical, features)
			return
		}
	}
	ensureStandardObjectFieldsForFeatures(definition, features)
}

func ensureStandardObjectFieldsForFeatures(definition *ObjectDefinition, features []string) {
	featureSignature := canonicalFeatureSignature(features)
	if !standardObjectFieldsNeedWrite(*definition, featureSignature) {
		return
	}
	snapshotConfiguredStandardPolicyFields(definition)
	snapshotConfiguredRESTFields(definition)
	// Enrichment repairs API-name placeholders, but a configured optional
	// field can explicitly use that same string as its label. Preserve it
	// through every merge, including refresh of an existing overlay.
	configuredLabels := make(map[string]string)
	for name, field := range definition.Fields {
		if field.Label != "" && field.Label == field.APIName && standardConfiguredOptionalField(*definition, name) {
			configuredLabels[name] = field.Label
		}
	}
	defer func() {
		for name, label := range configuredLabels {
			field, ok := definition.Fields[name]
			if ok {
				field.Label = label
				definition.Fields[name] = field
			}
		}
	}()
	removeDisabledStandardFeatureRecordTypes(definition, features)
	removeMasterDetailOwnerFields(definition)
	if _, _, ok := standardObjectCatalogLabels(definition.APIName); ok {
		definition.EnableSearch = true
	}
	if standardFieldsOverlayApplied(*definition, featureSignature) &&
		!standardFieldsOverlayNeedsRefresh(*definition, featureSignature) {
		if standardReadOnlyFlagsNeedRepair(definition) {
			applyStandardSObjectStubReadOnlyFields(definition)
		}
		return
	}
	if definition.Fields == nil {
		definition.Fields = make(map[string]Field)
	}
	if field, ok := definition.Fields["Id"]; !ok || field.APIName == "" {
		label := standardNativeIDLabel(definition.APIName)
		if label == "" {
			label = "Record ID"
		}
		definition.Fields["Id"] = Field{APIName: "Id", Label: label, Type: FieldID}
	} else if label := generatedStandardIDLabelRepair(*definition); label != "" {
		field.Label = label
		definition.Fields["Id"] = field
	}
	ensureCoreSystemFields(definition)
	mergeStandardObjectDefinition(definition, features)
	mergeStandardSObjectStubFields(definition, features)
	mergeStandardSObjectStubReferencesFromV2Describe(definition, features)
	enrichRequiredStandardStubFieldsFromV2Describe(definition)
	mergeStandardSObjectStubRelationships(definition, features)
	applyStandardObjectCompatibilityOverlays(definition)
	ensureRecordTypeIDField(definition, false)
	ensureCommonRecordTypeField(definition)
	fields := standardFieldsForObject(definition.APIName)
	if stringsHasSuffixFold(definition.APIName, "__c") && stringsEqualFold(definition.Metadata["enableActivities"], "true") {
		fields = append(fields, Field{APIName: "LastActivityDate", Label: "Last Activity", Type: FieldDate, DisplayType: "DATE", Createable: BoolFlag(false), Updateable: BoolFlag(false), Permissionable: BoolFlag(false)})
	}
	if IsCustomSettingDefinition(*definition) {
		fields = withoutCustomSettingUnsupportedFields(fields)
	}
	for _, field := range fields {
		if existingName, ok := ResolveFieldName(*definition, "", field.APIName); ok {
			existing := definition.Fields[existingName]
			enrichStandardField(&existing, field)
			definition.Fields[existingName] = existing
			continue
		}
		definition.Fields[field.APIName] = field
	}
	for _, field := range fields {
		ensureStandardRelationship(definition, field)
	}
	removeDisabledStandardOptionalFields(definition, featureSignature)
	removeOrganizationFeatureFlagFields(definition)
	// Relations is ordered and feeds the schema stamp, so visit the remaining
	// fields by API name rather than map order.
	fieldNames := make([]string, 0, len(definition.Fields))
	for name := range definition.Fields {
		fieldNames = append(fieldNames, name)
	}
	sort.Strings(fieldNames)
	for _, name := range fieldNames {
		ensureStandardRelationship(definition, definition.Fields[name])
	}
	RemoveCustomSettingUnsupportedFields(definition)
	applyCapturedReferences(definition, featureSignature)
	applyStandardRelationshipOrder(definition)
	markStandardFieldsOverlay(definition, featureSignature)
}

func standardObjectFieldsNeedWrite(definition ObjectDefinition, featureSignature string) bool {
	// A missing or different overlay already requires preparation. Build the
	// catalog check plan only when an applied overlay might be reusable.
	if !standardFieldsOverlayApplied(definition, featureSignature) {
		return true
	}
	if generatedStandardIDLabelRepair(definition) != "" {
		return true
	}
	if capturedDescribeFacetsNeedRepair(definition) || workTypeDefaultsNeedRepair(definition) {
		return true
	}
	if capturedReferencesNeedRepair(definition, featureSignature) || accountTeamReferencesNeedRepair(definition) || organizationFeatureFlagsNeedRepair(definition) || standardOptionalFieldsNeedRepair(definition, featureSignature) || userLicenseStatusDescribeNeedsRepair(definition) || permissionFieldCatalogNeedsRepair(definition) || permissionSetCheckboxSchemaNeedsRepair(definition) || objectPermissionCheckboxSchemaNeedsRepair(definition) || knowledgeVersionFieldsNeedRepair(definition) || knowledgeCategorySelectionCreationNeedsRepair(definition) || apexClassLengthNillabilityNeedsRepair(definition) || platformChildEdgeFieldsNeedRepair(definition) {
		return true
	}
	if masterDetailOwnerFieldsNeedRepair(definition) || standardRelationshipOrderNeedsRepair(definition) {
		return true
	}
	plan := standardOverlayCheckPlanFor(definition.APIName)
	if plan.catalogOK && !definition.EnableSearch {
		return true
	}
	if plan.needsRefresh(definition, featureSignature) {
		return true
	}
	return plan.readOnlyFlagsNeedRepair(&definition)
}

// Repair only when an existing pre-overlay field snapshot proves Id was
// generated. Older snapshots without that provenance may contain an explicitly
// configured label, and must remain untouched.
func generatedStandardIDLabelRepair(definition ObjectDefinition) string {
	if definition.Metadata[standardConfiguredPolicyFieldsLabelProvenance] != "true" || standardFieldPolicyPreservesConfiguredField(definition, "Id") {
		return ""
	}
	field, ok := definition.Fields["Id"]
	if !ok || field.Label != "Record ID" {
		return ""
	}
	label := standardNativeIDLabel(definition.APIName)
	if label == "Record ID" {
		return ""
	}
	return label
}

func standardNativeIDLabel(object string) string {
	// These objects have matching API 62 and 67 Id labels in the captured
	// granted describes (Order: native rows, standard_id_label_order_native); other catalog labels are not assumed version-stable.
	if !strings.EqualFold(object, "Account") && !strings.EqualFold(object, "Contact") &&
		!strings.EqualFold(object, "Lead") && !strings.EqualFold(object, "Order") {
		return ""
	}
	if describe, found, err := lookupStandardDescribeFieldsV2(object); err == nil && found {
		for _, field := range describe.Fields {
			if strings.EqualFold(field.Name, "Id") {
				return field.Label
			}
		}
	}
	return ""
}

// standardFieldsOverlayNeedsRefresh detects stale persisted overlays after the
// authoritative standard catalog gains metadata. The overlay marker records
// the feature shape, so it cannot by itself tell whether an older cache missed
// richer field metadata such as picklist entries.
func standardFieldsOverlayNeedsRefresh(definition ObjectDefinition, featureSignature string) bool {
	if generatedStandardIDLabelRepair(definition) != "" {
		return true
	}
	if capturedDescribeFacetsNeedRepair(definition) || workTypeDefaultsNeedRepair(definition) {
		return true
	}
	return capturedReferencesNeedRepair(definition, featureSignature) || accountTeamReferencesNeedRepair(definition) || organizationFeatureFlagsNeedRepair(definition) || standardOptionalFieldsNeedRepair(definition, featureSignature) || userLicenseStatusDescribeNeedsRepair(definition) || permissionFieldCatalogNeedsRepair(definition) || permissionSetCheckboxSchemaNeedsRepair(definition) || objectPermissionCheckboxSchemaNeedsRepair(definition) || knowledgeVersionFieldsNeedRepair(definition) || knowledgeCategorySelectionCreationNeedsRepair(definition) || apexClassLengthNillabilityNeedsRepair(definition) || platformChildEdgeFieldsNeedRepair(definition) || standardRelationshipOrderNeedsRepair(definition) || standardOverlayCheckPlanFor(definition.APIName).needsRefresh(definition, featureSignature)
}

// A cached definition missing a captured describe facet was written before
// the capture landed; refresh it so the supplemented field reappears.
func capturedDescribeFacetsNeedRepair(definition ObjectDefinition) bool {
	if stringsEqualFold(definition.APIName, "OpportunityLineItem") {
		for _, fieldName := range []string{"UnitPrice", "TotalPrice", "Quantity"} {
			name, ok := ResolveFieldName(definition, "", fieldName)
			if field := definition.Fields[name]; ok && field.Type == FieldDecimal &&
				!field.ScaleSpecified && field.Precision == 0 && field.Scale == 0 {
				return true
			}
		}
	}
	if strings.EqualFold(definition.APIName, "FinanceTransaction") {
		for _, standard := range financeTransactionDescribeFields {
			name, found := ResolveFieldName(definition, "", standard.APIName)
			field := definition.Fields[name]
			if !found || field.Type != standard.Type || field.DisplayType != standard.DisplayType ||
				field.Nillable == nil || *field.Nillable != *standard.Nillable ||
				field.Updateable == nil || *field.Updateable {
				return true
			}
			if standard.APIName == "CreationMode" && (FieldFlagValue(field.Createable, true) || !field.RestrictedPicklist) {
				return true
			}
			if standard.Type == FieldPicklist && !field.PicklistValuesConfigured && len(field.PicklistValues) == 0 {
				return true
			}
		}
	}
	for _, captured := range standardFeatureDescribeFacets(definition.APIName) {
		if _, found := ResolveFieldName(definition, "", captured.Name); !found {
			return true
		}
	}
	return false
}

// This folded key identifies an existing definition for overlay repairs.
const workTypeMetadataKey = "worktype"

func workTypeDefaultsNeedRepair(definition ObjectDefinition) bool {
	if !stringsEqualFold(definition.APIName, workTypeMetadataKey) {
		return false
	}
	if _, ok := ResolveFieldName(definition, "", "ShouldAutoCreateSvcAppt"); !ok {
		return true
	}
	name, ok := ResolveFieldName(definition, "", "DurationType")
	return !ok || definition.Fields[name].DefaultValue == ""
}

func apexClassLengthNillabilityNeedsRepair(definition ObjectDefinition) bool {
	if !stringsEqualFold(definition.APIName, "ApexClass") {
		return false
	}
	name, exists := ResolveFieldName(definition, "", "LengthWithoutComments")
	return !exists || FieldFlagValue(definition.Fields[name].Nillable, true)
}

func accountTeamReferencesNeedRepair(definition ObjectDefinition) bool {
	if !stringsEqualFold(definition.APIName, "AccountTeamMember") {
		return false
	}
	for _, reference := range []struct{ field, target string }{{"AccountId", "Account"}, {"UserId", "User"}} {
		name, exists := ResolveFieldName(definition, "", reference.field)
		if !exists || definition.Fields[name].RelationshipName == "" || !standardReferenceTargetContains(definition.Fields[name].ReferenceTo, reference.target) {
			return true
		}
	}
	return false
}

// Concrete article versions accept Language at creation (owned API62/67
// observations), although the inherited stub marks it read-only, and require a
// Title and a UrlName.
func knowledgeVersionFieldsNeedRepair(definition ObjectDefinition) bool {
	if !stringsEqualFold(definition.APIName, "Knowledge__kav") {
		return false
	}
	name, exists := ResolveFieldName(definition, "", "Language")
	if !exists {
		return true
	}
	createable := definition.Fields[name].Createable
	if title, ok := ResolveFieldName(definition, "", "Title"); ok && !definition.Fields[title].Required {
		return true
	}
	return createable == nil || !*createable
}

func knowledgeCategorySelectionCreationNeedsRepair(definition ObjectDefinition) bool {
	if !stringsEqualFold(definition.APIName, "Knowledge__DataCategorySelection") {
		return false
	}
	for _, field := range []string{"ParentId", "DataCategoryGroupName", "DataCategoryName"} {
		name, exists := ResolveFieldName(definition, "", field)
		if !exists || definition.Fields[name].Createable == nil || !*definition.Fields[name].Createable {
			return true
		}
	}
	return false
}

func standardTaskSubtypeDefaultNeedsRepair(field Field) bool {
	return field.DefaultValue == "Task" && !field.DefaultValueFromMetadata
}

func standardLeadUnreadDefaultNeedsRepair(field Field) bool {
	return field.DefaultValue == "true" && !field.DefaultValueFromMetadata
}

// FieldWithInsertDefault keeps insert-time values independent of field describe.
func FieldWithInsertDefault(org *OrgState, objectName string, field Field) Field {
	if status, captured := CapturedLeadStatusField(org, objectName, field); captured {
		return status
	}
	if objectName == "Lead" && field.APIName == "IsUnreadByOwner" &&
		field.DefaultValue == "false" && !field.DefaultValueFromMetadata {
		field.DefaultValue = "true"
	}
	return field
}

// CapturedLeadStatusField projects the plain Developer capture on the field
// used by describe or insert. A saved feature marker can outlive that shape.
func CapturedLeadStatusField(org *OrgState, objectName string, field Field) (Field, bool) {
	if objectName != "Lead" || field.APIName != "Status" || org == nil || !org.StandardSpreadCapturedPlain ||
		field.DefaultValueFromMetadata || field.PicklistValuesConfigured {
		return Field{}, false
	}
	baseline := standardObjectCatalogData["Lead"].Definition.Fields["Status"]
	if field.DefaultValue != baseline.DefaultValue && field.DefaultValue != defaultLeadStatus {
		return Field{}, false
	}
	field.DefaultValue = defaultLeadStatus
	field.PicklistValues = slices.Clone(standardLeadStatusPicklist)
	return field, true
}

func standardLeadStatusNeedsRepair(field Field) bool {
	return field.DefaultValue == defaultLeadStatus && !field.DefaultValueFromMetadata && !field.PicklistValuesConfigured
}

func userLicenseStatusDescribeNeedsRepair(definition ObjectDefinition) bool {
	if !stringsEqualFold(definition.APIName, "UserLicense") {
		return false
	}
	name, ok := ResolveFieldName(definition, "", "Status")
	if !ok {
		return true
	}
	field := definition.Fields[name]
	return field.Type != FieldPicklist || !strings.EqualFold(field.DisplayType, "PICKLIST") || field.Nillable == nil || *field.Nillable || !field.RestrictedPicklist || len(field.PicklistValues) == 0
}

func groupTypePicklistNeedsRepair(definition ObjectDefinition) bool {
	if !stringsEqualFold(definition.APIName, "Group") {
		return false
	}
	name, exists := ResolveFieldName(definition, "", "Type")
	if !exists {
		return true
	}
	field := definition.Fields[name]
	if field.Type != FieldPicklist || !strings.EqualFold(field.DisplayType, "PICKLIST") || !field.RestrictedPicklist {
		return true
	}
	for _, expected := range observedGroupTypePicklistValues() {
		found := false
		for _, value := range field.PicklistValues {
			if strings.EqualFold(value.Value, expected.Value) {
				found = true
				break
			}
		}
		if !found {
			return true
		}
	}
	return false
}

func RemoveCustomSettingUnsupportedFields(definition *ObjectDefinition) {
	if definition == nil || !IsCustomSettingDefinition(*definition) {
		return
	}
	for _, fieldName := range []string{"LastActivityDate", "RecordTypeId"} {
		if actual, ok := ResolveFieldName(*definition, "", fieldName); ok {
			delete(definition.Fields, actual)
		}
	}
	if len(definition.Relations) > 0 {
		out := definition.Relations[:0]
		for _, relation := range definition.Relations {
			if stringsEqualFold(relation.Field, "RecordTypeId") {
				continue
			}
			out = append(out, relation)
		}
		definition.Relations = out
	}
}

func withoutCustomSettingUnsupportedFields(fields []Field) []Field {
	out := fields[:0]
	for _, field := range fields {
		switch {
		case stringsEqualFold(field.APIName, "LastActivityDate"),
			stringsEqualFold(field.APIName, "RecordTypeId"):
			continue
		default:
			out = append(out, field)
		}
	}
	return out
}

func standardFieldsOverlayApplied(definition ObjectDefinition, featureSignature string) bool {
	// R068/R069: unrelated metadata does not establish an applied overlay,
	// even when the enabled feature signature is empty.
	appliedSignature, applied := definition.Metadata[standardFieldsOverlayMarker]
	return applied && appliedSignature == featureSignature
}

func markStandardFieldsOverlay(definition *ObjectDefinition, featureSignature string) {
	if definition == nil {
		return
	}
	if definition.Metadata == nil {
		definition.Metadata = make(map[string]string)
	}
	definition.Metadata[standardFieldsOverlayMarker] = featureSignature
}

func canonicalFeatureSignature(features []string) string {
	if len(features) == 0 {
		return ""
	}
	normalized := make([]string, 0, len(features))
	for _, feature := range features {
		feature = rememberedFeatureName(feature)
		if feature != "" {
			normalized = append(normalized, feature)
		}
	}
	if len(normalized) == 0 {
		return ""
	}
	sort.Strings(normalized)
	out := normalized[:0]
	last := ""
	for _, feature := range normalized {
		if feature == last {
			continue
		}
		out = append(out, feature)
		last = feature
	}
	return strings.Join(out, ",")
}

// IsMasterDetailCustomObject reports custom ownership controlled by parent metadata.
func IsMasterDetailCustomObject(definition ObjectDefinition) bool {
	return stringsHasSuffixFold(definition.APIName, "__c") && strings.EqualFold(definition.SharingModel, "ControlledByParent")
}

func masterDetailOwnerFieldsNeedRepair(definition ObjectDefinition) bool {
	if !IsMasterDetailCustomObject(definition) {
		return false
	}
	for name, field := range definition.Fields {
		if strings.EqualFold(name, "OwnerId") || strings.EqualFold(field.APIName, "OwnerId") {
			return true
		}
	}
	for _, relation := range definition.Relations {
		if strings.EqualFold(relation.Field, "OwnerId") {
			return true
		}
	}
	return false
}

func removeMasterDetailOwnerFields(definition *ObjectDefinition) {
	if !IsMasterDetailCustomObject(*definition) {
		return
	}
	for name, field := range definition.Fields {
		if strings.EqualFold(name, "OwnerId") || strings.EqualFold(field.APIName, "OwnerId") {
			delete(definition.Fields, name)
		}
	}
	relations := definition.Relations[:0]
	for _, relation := range definition.Relations {
		if !strings.EqualFold(relation.Field, "OwnerId") {
			relations = append(relations, relation)
		}
	}
	definition.Relations = relations
}

func ensureCoreSystemFields(definition *ObjectDefinition) {
	// Both derived types declare exactly their native system fields.
	if IsGeneratedHistoryObject(*definition) || IsGeneratedFeedObject(*definition) {
		return
	}
	readOnly := func(field Field) Field {
		field.Createable = BoolFlag(false)
		field.Updateable = BoolFlag(false)
		return field
	}
	if IsGeneratedShareObject(*definition) {
		// Native custom-object share tables carry Id, IsDeleted, the last
		// modified audit pair and their own columns; no CreatedBy/CreatedDate,
		// SystemModstamp, Name or OwnerId.
		ensureField(definition, readOnly(Field{APIName: "LastModifiedDate", Label: "Last Modified Date", Type: FieldDateTime, DisplayType: "DATETIME"}))
		ensureField(definition, readOnly(Field{APIName: "LastModifiedById", Label: "Last Modified By ID", Type: FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"User"}, RelationshipName: "LastModifiedBy"}))
		ensureField(definition, readOnly(Field{APIName: "IsDeleted", Label: "Deleted", Type: FieldBoolean, DisplayType: "BOOLEAN"}))
		return
	}
	ensureField(definition, readOnly(Field{APIName: "CreatedDate", Label: "Created Date", Type: FieldDateTime, DisplayType: "DATETIME"}))
	ensureField(definition, readOnly(Field{APIName: "CreatedById", Label: "Created By ID", Type: FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"User"}, RelationshipName: "CreatedBy"}))
	if !StandardObjectOmitsAuditField(definition.APIName, "LastModifiedDate") {
		ensureField(definition, readOnly(Field{APIName: "LastModifiedDate", Label: "Last Modified Date", Type: FieldDateTime, DisplayType: "DATETIME"}))
		ensureField(definition, readOnly(Field{APIName: "LastModifiedById", Label: "Last Modified By ID", Type: FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"User"}, RelationshipName: "LastModifiedBy"}))
	}
	ensureField(definition, readOnly(Field{APIName: "SystemModstamp", Label: "System Modstamp", Type: FieldDateTime, DisplayType: "DATETIME"}))
	if isOwnerBackedObject(definition.APIName) && !IsMasterDetailCustomObject(*definition) {
		targets := []string{"Group", "User"}
		if entry, ok := standardObjectCatalogEntryForName(definition.APIName); ok {
			if field, ok := entry.Definition.Fields["OwnerId"]; ok && len(field.ReferenceTo) != 0 {
				// Owner.Name controls use the captured relationship type.
				// A generic owner fallback must not widen catalog targets.
				targets = append([]string(nil), field.ReferenceTo...)
			}
		}
		ensureField(definition, Field{APIName: "OwnerId", Label: "Owner ID", Type: FieldReference, DisplayType: "REFERENCE", ReferenceTo: targets, RelationshipName: "Owner"})
	}
}

func isOwnerBackedObject(objectName string) bool {
	objectName = strings.TrimSpace(objectName)
	if objectName == "" || strings.HasSuffix(strings.ToLower(objectName), "__mdt") {
		return false
	}
	if stringsHasSuffixFold(objectName, "__c") || stringsHasSuffixFold(objectName, "__pc") || stringsHasSuffixFold(objectName, "__pr") {
		return true
	}
	switch {
	case stringsEqualFold(objectName, "Account"),
		stringsEqualFold(objectName, "Asset"),
		stringsEqualFold(objectName, "Campaign"),
		stringsEqualFold(objectName, "Case"),
		stringsEqualFold(objectName, "Contact"),
		stringsEqualFold(objectName, "Contract"),
		stringsEqualFold(objectName, "Event"),
		stringsEqualFold(objectName, "Lead"),
		stringsEqualFold(objectName, "Opportunity"),
		stringsEqualFold(objectName, "Order"),
		stringsEqualFold(objectName, "Task"):
		return true
	default:
		return false
	}
}

func IsOwnerBackedObject(objectName string) bool {
	return isOwnerBackedObject(objectName)
}

func ensureCommonRecordTypeField(definition *ObjectDefinition) {
	switch {
	case stringsEqualFold(definition.APIName, "Opportunity"):
	default:
		return
	}
	if _, ok := ResolveFieldName(*definition, "", "RecordTypeId"); ok {
		return
	}
	definition.Fields["RecordTypeId"] = Field{APIName: "RecordTypeId", Label: "Record Type ID", Type: FieldReference, ReferenceTo: []string{"RecordType"}, RelationshipName: "RecordType"}
}

func standardFieldsForObject(objectName string) []Field {
	if _, _, ok := standardObjectCatalogLabels(objectName); ok && !stringsEqualFold(objectName, "Account") {
		return nil
	}
	switch {
	case stringsEqualFold(objectName, "PermissionSetEvent"):
		return permissionSetEventFields
	case stringsEqualFold(objectName, "DocumentTemplateContentDoc"):
		// These query fields are documented in Salesforce Help's Omnistudio
		// community-user and Health Cloud group-benefits setup examples.
		// https://help.salesforce.com/s/articleView?id=ind.doc_gen_run_apex_code_for_omnistudio_foundation_customer_community_user_395891.htm&type=5
		// https://help.salesforce.com/s/articleView?id=sf.hc_admin_group_benefits_app_document_generation.htm&type=5
		// Keep this a query shape: the examples do not specify field facets
		// or forward relationship names. ID values do not require inventing
		// reference metadata from their field names.
		return []Field{
			{APIName: "Name", Type: FieldString},
			{APIName: "DocumentTemplateId", Type: FieldID},
			{APIName: "ContentDocumentId", Type: FieldID},
			{APIName: "LatestContentVersionId", Type: FieldID},
		}
	case strings.HasSuffix(objectName, "__e"):
		return []Field{
			{APIName: "EventUuid", Label: "Event UUID", Type: FieldString},
			{APIName: "ReplayId", Label: "Replay ID", Type: FieldString},
		}
	case strings.HasSuffix(strings.ToLower(objectName), "__mdt"):
		return []Field{
			{APIName: "DeveloperName", Label: "Developer Name", Type: FieldString},
			{APIName: "Label", Label: "Label", Type: FieldString},
			{APIName: "Language", Label: "Language", Type: FieldPicklist, Length: 40},
			{APIName: "MasterLabel", Label: "Master Label", Type: FieldString},
			{APIName: "NamespacePrefix", Label: "Namespace Prefix", Type: FieldString},
			{APIName: "QualifiedApiName", Label: "Qualified API Name", Type: FieldString},
		}
	case stringsEqualFold(objectName, "EntityDefinition"):
		return []Field{
			{APIName: "DeveloperName", Label: "Developer Name", Type: FieldString},
			{APIName: "DurableId", Label: "Durable ID", Type: FieldString},
			{APIName: "KeyPrefix", Label: "Key Prefix", Type: FieldString},
			{APIName: "Label", Label: "Label", Type: FieldString},
			{APIName: "NamespacePrefix", Label: "Namespace Prefix", Type: FieldString},
			{APIName: "QualifiedApiName", Label: "Qualified API Name", Type: FieldString},
		}
	case stringsEqualFold(objectName, "FieldDefinition"):
		return []Field{
			{APIName: "DeveloperName", Label: "Developer Name", Type: FieldString},
			{APIName: "DurableId", Label: "Durable ID", Type: FieldString},
			{APIName: "EntityDefinitionId", Label: "Entity Definition ID", Type: FieldReference, ReferenceTo: []string{"EntityDefinition"}, RelationshipName: "EntityDefinition"},
			{APIName: "Label", Label: "Label", Type: FieldString},
			{APIName: "NamespacePrefix", Label: "Namespace Prefix", Type: FieldString},
			{APIName: "QualifiedApiName", Label: "Qualified API Name", Type: FieldString},
		}
	case stringsEqualFold(objectName, "Group"):
		return []Field{
			{APIName: "Name", Label: "Group Name", Type: FieldString, Required: true},
			{APIName: "DeveloperName", Label: "Developer Name", Type: FieldString},
			{APIName: "Type", Label: "Type", Type: FieldPicklist, DisplayType: "PICKLIST", PicklistValues: observedGroupTypePicklistValues()},
		}
	case stringsEqualFold(objectName, "Account"):
		return withoutPersonAccountFields([]Field{
			{APIName: "Name", Label: "Account Name", Type: FieldString},
			{APIName: "AccountNumber", Label: "Account Number", Type: FieldString, Length: 40},
			{APIName: "AnnualRevenue", Label: "Annual Revenue", Type: FieldDecimal},
			{APIName: "CleanStatus", Label: "Clean Status", Type: FieldPicklist, DisplayType: "PICKLIST", Length: 40,
				Createable: BoolFlag(true), Updateable: BoolFlag(true), Nillable: BoolFlag(true), DefaultedOnCreate: BoolFlag(false),
				PicklistValues: []PicklistValue{
					{Value: "Matched", Label: "In Sync", Active: true},
					{Value: "Different", Label: "Different", Active: true},
					{Value: "Acknowledged", Label: "Reviewed", Active: true},
					{Value: "NotFound", Label: "Not Found", Active: true},
					{Value: "Inactive", Label: "Inactive", Active: true},
					{Value: "Pending", Label: "Not Compared", Active: true},
					{Value: "SelectMatch", Label: "Select Match", Active: true},
					{Value: "Skipped", Label: "Skipped", Active: true},
				}},
			{APIName: "BillingStreet", Label: "Billing Street", Type: FieldString},
			{APIName: "BillingCity", Label: "Billing City", Type: FieldString},
			{APIName: "BillingState", Label: "Billing State", Type: FieldString},
			{APIName: "BillingStateCode", Label: "Billing State/Province Code", Type: FieldString},
			{APIName: "BillingPostalCode", Label: "Billing Zip/Postal Code", Type: FieldString},
			{APIName: "BillingCountry", Label: "Billing Country", Type: FieldString},
			{APIName: "BillingCountryCode", Label: "Billing Country Code", Type: FieldString},
			{APIName: "BillingLatitude", Label: "Billing Latitude", Type: FieldDecimal},
			{APIName: "BillingLongitude", Label: "Billing Longitude", Type: FieldDecimal},
			{APIName: "Description", Label: "Account Description", Type: FieldString},
			{APIName: "Fax", Label: "Fax", Type: FieldString},
			{APIName: "FirstName", Label: "First Name", Type: FieldString},
			{APIName: "Industry", Label: "Industry", Type: FieldPicklist},
			{APIName: "IsActive", Label: "Active", Type: FieldBoolean, DisplayType: "BOOLEAN", DefaultValue: "false", Nillable: BoolFlag(false), DefaultedOnCreate: BoolFlag(true), Createable: BoolFlag(true), Updateable: BoolFlag(true)},
			{APIName: "IsPersonAccount", Label: "Is Person Account", Type: FieldBoolean},
			{APIName: "LastName", Label: "Last Name", Type: FieldString},
			{APIName: "MasterRecordId", Label: "Master Record ID", Type: FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "MasterRecord"},
			{APIName: "NumberOfEmployees", Label: "Employees", Type: FieldInteger},
			{APIName: "Ownership", Label: "Ownership", Type: FieldPicklist, PicklistValues: []PicklistValue{
				{Value: "Public", Label: "Public", Active: true},
				{Value: "Private", Label: "Private", Active: true},
				{Value: "Subsidiary", Label: "Subsidiary", Active: true},
				{Value: "Other", Label: "Other", Active: true},
			}},
			{APIName: "PersonBirthdate", Label: "Birthdate", Type: FieldDate},
			{APIName: "PersonDepartment", Label: "Department", Type: FieldString},
			{APIName: "PersonDoNotCall", Label: "Do Not Call", Type: FieldBoolean},
			{APIName: "PersonEmail", Label: "Person Email", Type: FieldString},
			{APIName: "PersonEmailBouncedDate", Label: "Email Bounced Date", Type: FieldDateTime},
			{APIName: "PersonEmailBouncedReason", Label: "Email Bounced Reason", Type: FieldString},
			{APIName: "PersonHasOptedOutOfEmail", Label: "Email Opt Out", Type: FieldBoolean},
			{APIName: "PersonHasOptedOutOfFax", Label: "Fax Opt Out", Type: FieldBoolean},
			{APIName: "PersonHomePhone", Label: "Home Phone", Type: FieldString},
			{APIName: "PersonMailingStreet", Label: "Mailing Street", Type: FieldString},
			{APIName: "PersonMailingCity", Label: "Mailing City", Type: FieldString},
			{APIName: "PersonMailingState", Label: "Mailing State", Type: FieldString},
			{APIName: "PersonMailingStateCode", Label: "Mailing State/Province Code", Type: FieldString},
			{APIName: "PersonMailingPostalCode", Label: "Mailing Zip/Postal Code", Type: FieldString},
			{APIName: "PersonMailingCountry", Label: "Mailing Country", Type: FieldString},
			{APIName: "PersonMailingCountryCode", Label: "Mailing Country Code", Type: FieldString},
			{APIName: "PersonMobilePhone", Label: "Mobile Phone", Type: FieldString},
			{APIName: "PersonOtherStreet", Label: "Other Street", Type: FieldString},
			{APIName: "PersonOtherCity", Label: "Other City", Type: FieldString},
			{APIName: "PersonOtherState", Label: "Other State", Type: FieldString},
			{APIName: "PersonOtherStateCode", Label: "Other State/Province Code", Type: FieldString},
			{APIName: "PersonOtherPostalCode", Label: "Other Zip/Postal Code", Type: FieldString},
			{APIName: "PersonOtherCountry", Label: "Other Country", Type: FieldString},
			{APIName: "PersonOtherCountryCode", Label: "Other Country Code", Type: FieldString},
			{APIName: "PersonTitle", Label: "Title", Type: FieldString},
			{APIName: "Phone", Label: "Account Phone", Type: FieldString},
			{APIName: "Rating", Label: "Account Rating", Type: FieldPicklist, PicklistValues: []PicklistValue{
				{Value: "Hot", Label: "Hot", Active: true},
				{Value: "Warm", Label: "Warm", Active: true},
				{Value: "Cold", Label: "Cold", Active: true},
			}},
			{APIName: "RecordTypeId", Label: "Record Type ID", Type: FieldReference, ReferenceTo: []string{"RecordType"}, RelationshipName: "RecordType"},
			{APIName: "ShippingStreet", Label: "Shipping Street", Type: FieldString},
			{APIName: "ShippingCity", Label: "Shipping City", Type: FieldString},
			{APIName: "ShippingState", Label: "Shipping State", Type: FieldString},
			{APIName: "ShippingStateCode", Label: "Shipping State/Province Code", Type: FieldString},
			{APIName: "ShippingPostalCode", Label: "Shipping Zip/Postal Code", Type: FieldString},
			{APIName: "ShippingCountry", Label: "Shipping Country", Type: FieldString},
			{APIName: "ShippingCountryCode", Label: "Shipping Country Code", Type: FieldString},
			{APIName: "ShippingLatitude", Label: "Shipping Latitude", Type: FieldDecimal},
			{APIName: "ShippingLongitude", Label: "Shipping Longitude", Type: FieldDecimal},
			{APIName: "Sic", Label: "SIC Code", Type: FieldString},
			{APIName: "Site", Label: "Account Site", Type: FieldString},
			{APIName: "TickerSymbol", Label: "Ticker Symbol", Type: FieldString},
			{APIName: "Type", Label: "Account Type", Type: FieldPicklist},
			{APIName: "Website", Label: "Website", Type: FieldString},
		})
	case stringsEqualFold(objectName, "Contact"):
		return []Field{
			{APIName: "Name", Label: "Full Name", Type: FieldString},
			{APIName: "FirstName", Label: "First Name", Type: FieldString},
			{APIName: "LastName", Label: "Last Name", Type: FieldString},
			{APIName: "Salutation", Label: "Salutation", Type: FieldPicklist},
			{APIName: "Title", Label: "Title", Type: FieldString},
			{APIName: "Email", Label: "Email", Type: FieldString},
			{APIName: "EmailBouncedDate", Label: "Email Bounced Date", Type: FieldDateTime},
			{APIName: "EmailBouncedReason", Label: "Email Bounced Reason", Type: FieldString},
			{APIName: "Birthdate", Label: "Birthdate", Type: FieldDate},
			{APIName: "Department", Label: "Department", Type: FieldString},
			{APIName: "DoNotCall", Label: "Do Not Call", Type: FieldBoolean},
			{APIName: "HasOptedOutOfEmail", Label: "Email Opt Out", Type: FieldBoolean},
			{APIName: "HasOptedOutOfFax", Label: "Fax Opt Out", Type: FieldBoolean},
			{APIName: "HomePhone", Label: "Home Phone", Type: FieldString},
			{APIName: "MobilePhone", Label: "Mobile Phone", Type: FieldString},
			{APIName: "Phone", Label: "Business Phone", Type: FieldString},
			{APIName: "MailingStreet", Label: "Mailing Street", Type: FieldString},
			{APIName: "MailingCity", Label: "Mailing City", Type: FieldString},
			{APIName: "MailingState", Label: "Mailing State", Type: FieldString},
			{APIName: "MailingStateCode", Label: "Mailing State/Province Code", Type: FieldString},
			{APIName: "MailingPostalCode", Label: "Mailing Zip/Postal Code", Type: FieldString},
			{APIName: "MailingCountry", Label: "Mailing Country", Type: FieldString},
			{APIName: "MailingCountryCode", Label: "Mailing Country Code", Type: FieldString},
			{APIName: "OtherStreet", Label: "Other Street", Type: FieldString},
			{APIName: "OtherCity", Label: "Other City", Type: FieldString},
			{APIName: "OtherState", Label: "Other State", Type: FieldString},
			{APIName: "OtherStateCode", Label: "Other State/Province Code", Type: FieldString},
			{APIName: "OtherPostalCode", Label: "Other Zip/Postal Code", Type: FieldString},
			{APIName: "OtherCountry", Label: "Other Country", Type: FieldString},
			{APIName: "OtherCountryCode", Label: "Other Country Code", Type: FieldString},
		}
	case stringsEqualFold(objectName, "OpportunityContactRole"):
		return []Field{
			{APIName: "ContactId", Label: "Contact ID", Type: FieldReference, ReferenceTo: []string{"Contact"}, RelationshipName: "Contact"},
			{APIName: "OpportunityId", Label: "Opportunity ID", Type: FieldReference, ReferenceTo: []string{"Opportunity"}, RelationshipName: "Opportunity", Required: true},
			{APIName: "Role", Label: "Role", Type: FieldPicklist},
			{APIName: "IsPrimary", Label: "Primary", Type: FieldBoolean},
		}
	case stringsEqualFold(objectName, "OpportunityLineItem"):
		return []Field{
			{APIName: "OpportunityId", Label: "Opportunity ID", Type: FieldReference, ReferenceTo: []string{"Opportunity"}, RelationshipName: "Opportunity", Required: true},
			{APIName: "PricebookEntryId", Label: "Price Book Entry ID", Type: FieldReference, ReferenceTo: []string{"PricebookEntry"}, RelationshipName: "PricebookEntry", Required: true},
			{APIName: "Product2Id", Label: "Product ID", Type: FieldReference, ReferenceTo: []string{"Product2"}, RelationshipName: "Product2"},
			{APIName: "Quantity", Label: "Quantity", Type: FieldDecimal},
			{APIName: "UnitPrice", Label: "Sales Price", Type: FieldDecimal},
			{APIName: "TotalPrice", Label: "Total Price", Type: FieldDecimal},
		}
	case stringsEqualFold(objectName, "PricebookEntry"):
		return []Field{
			{APIName: "Name", Label: "Price Book Entry Name", Type: FieldString},
			{APIName: "Pricebook2Id", Label: "Price Book ID", Type: FieldReference, ReferenceTo: []string{"Pricebook2"}, RelationshipName: "Pricebook2", Required: true},
			{APIName: "Product2Id", Label: "Product ID", Type: FieldReference, ReferenceTo: []string{"Product2"}, RelationshipName: "Product2", Required: true},
			{APIName: "UnitPrice", Label: "List Price", Type: FieldDecimal, DisplayType: "CURRENCY", Precision: 18, Scale: 2, Required: true},
			{APIName: "IsActive", Label: "Active", Type: FieldBoolean, DefaultValue: "false"},
			{APIName: "UseStandardPrice", Label: "Use Standard Price", Type: FieldBoolean, DefaultValue: "false"},
		}
	case stringsEqualFold(objectName, "EmailTemplate"):
		return []Field{
			{APIName: "ApiVersion", Label: "API Version", Type: FieldDecimal},
			{APIName: "Body", Label: "Body", Type: FieldString},
			{APIName: "BrandTemplateId", Label: "Letterhead ID", Type: FieldReference, ReferenceTo: []string{"BrandTemplate"}},
			{APIName: "Description", Label: "Description", Type: FieldString},
			{APIName: "DeveloperName", Label: "Developer Name", Type: FieldString},
			{APIName: "Encoding", Label: "Encoding", Type: FieldString},
			{APIName: "FolderId", Label: "Folder ID", Type: FieldReference, ReferenceTo: []string{"Folder"}},
			{APIName: "HtmlValue", Label: "HTML Value", Type: FieldString},
			{APIName: "IsActive", Label: "Active", Type: FieldBoolean},
			{APIName: "LastUsedDate", Label: "Last Used Date", Type: FieldDateTime},
			{APIName: "Markup", Label: "Markup", Type: FieldString},
			{APIName: "Name", Label: "Email Template Name", Type: FieldString},
			{APIName: "NamespacePrefix", Label: "Namespace Prefix", Type: FieldString},
			{APIName: "OwnerId", Label: "Owner ID", Type: FieldReference, ReferenceTo: []string{"User"}},
			{APIName: "Subject", Label: "Subject", Type: FieldString},
			{APIName: "TemplateStyle", Label: "Template Style", Type: FieldString, DefaultValue: "none"},
			{APIName: "TemplateType", Label: "Template Type", Type: FieldString, DefaultValue: "text"},
			{APIName: "TimesUsed", Label: "Times Used", Type: FieldInteger},
		}
	case stringsEqualFold(objectName, "KnowledgeArticleVersion") || stringsHasSuffixFold(objectName, "__kav"):
		return []Field{
			{APIName: "ArticleNumber", Label: "Article Number", Type: FieldString},
			{APIName: "FirstPublishedDate", Label: "First Published Date", Type: FieldDateTime},
			{APIName: "IsLatestVersion", Label: "Is Latest Version", Type: FieldBoolean},
			{APIName: "IsVisibleInCsp", Label: "Visible in Customer Portal", Type: FieldBoolean},
			{APIName: "IsVisibleInPkb", Label: "Visible in Public Knowledge Base", Type: FieldBoolean},
			{APIName: "IsVisibleInPrm", Label: "Visible in Partner Portal", Type: FieldBoolean},
			{APIName: "KnowledgeArticleId", Label: "Knowledge Article ID", Type: FieldReference, ReferenceTo: []string{"KnowledgeArticle"}},
			{APIName: "Language", Label: "Language", Type: FieldString},
			{APIName: "LastPublishedDate", Label: "Last Published Date", Type: FieldDateTime},
			{APIName: "PublishStatus", Label: "Publish Status", Type: FieldPicklist},
			{APIName: "RecordTypeId", Label: "Record Type ID", Type: FieldReference, ReferenceTo: []string{"RecordType"}, RelationshipName: "RecordType"},
			{APIName: "Summary", Label: "Summary", Type: FieldString},
			{APIName: "Title", Label: "Title", Type: FieldString},
			{APIName: "UrlName", Label: "URL Name", Type: FieldString},
			{APIName: "VersionNumber", Label: "Version Number", Type: FieldInteger},
		}
	case stringsHasSuffixFold(objectName, "__mdt"):
		// Public custom metadata records expose metadata identity fields.
		// Plain custom objects and custom settings do not get these by suffix.
		return []Field{
			{APIName: "DeveloperName", Label: "Developer Name", Type: FieldString},
			{APIName: "Label", Label: "Label", Type: FieldString},
			{APIName: "Language", Label: "Language", Type: FieldPicklist, Length: 40},
			{APIName: "MasterLabel", Label: "Master Label", Type: FieldString},
			{APIName: "NamespacePrefix", Label: "Namespace Prefix", Type: FieldString},
			{APIName: "QualifiedApiName", Label: "Qualified API Name", Type: FieldString},
		}
	case stringsHasSuffixFold(objectName, "__c"):
		return []Field{
			{APIName: "Name", Label: "Name", Type: FieldString},
			{APIName: "IsDeleted", Label: "Deleted", Type: FieldBoolean, DefaultValue: "false", Required: true, Nillable: BoolFlag(false), DefaultedOnCreate: BoolFlag(true), Createable: BoolFlag(false), Updateable: BoolFlag(false), Filterable: BoolFlag(true), Groupable: BoolFlag(true), Sortable: BoolFlag(true), Aggregatable: BoolFlag(false), Permissionable: BoolFlag(false)},
		}
	default:
		return nil
	}
}

func withoutPersonAccountFields(fields []Field) []Field {
	out := fields[:0]
	for _, field := range fields {
		if isPersonAccountField(field.APIName) {
			continue
		}
		out = append(out, field)
	}
	return out
}

// StandardObjectPrepared reports whether a canonical standard object is
// installed and can be used without schema initialization or repair.
func StandardObjectPrepared(org *OrgState, objectName string) bool {
	if org == nil || org.Features == nil {
		return false
	}
	state, exists := org.Objects[objectName]
	if !exists || state.Records == nil || state.Indexes == nil {
		return false
	}
	definition := state.Definition
	signature := canonicalFeatureSignature(org.Features)
	return !standardObjectFieldsNeedWrite(definition, signature) &&
		!standardObjectDefinitionNeedsWrite(definition, objectName, signature) &&
		(len(definition.RecordTypes) == 0 || standardRecordTypeEnsureProven(org, definition))
}

func EnsureStandardObject(org *OrgState, objectName string) {
	if org != nil && org.fixedSchema {
		return
	}
	if org == nil || objectName == "" {
		return
	}
	org.ensureFeatureProfile()
	ensureStandardObjectWithProfile(org, objectName, org.Features)
	if strings.EqualFold(objectName, "FinanceTransaction") && org.HasFeatureReadOnly("MultiCurrency") && applyMultiCurrencyField(org, "FinanceTransaction") {
		org.ClearRuntimeSchemaStamp()
	}
}

// ensureStandardObjectWithProfile is EnsureStandardObject for an explicit
// feature profile. A nil profile keeps the definition's own overlay profile,
// which for a new object is the plain catalog shape the standard spread seeds
// before a project shape refreshes it.
func ensureStandardObjectWithProfile(org *OrgState, objectName string, profile []string) {
	if canonical, ok := ResolveKnownStandardObjectName(objectName); ok {
		objectName = canonical
	}
	ensureCanonicalStandardObjectWithProfile(org, objectName, profile)
}

// ensureCanonicalStandardObjectWithProfile accepts a name already resolved
// against the immutable standard catalog.
func ensureCanonicalStandardObjectWithProfile(org *OrgState, objectName string, profile []string) {
	if org != nil && org.fixedSchema {
		return
	}
	if org.Objects == nil {
		org.Objects = make(map[string]ObjectState)
	}
	if org.StandardSpread != "" {
		// An object the lazy spread owes starts from what the eager spread
		// holds, then this call refreshes it as it would an existing object.
		installSpreadObject(org, objectName)
	}
	state, existed := org.Objects[objectName]
	features := strings.Split(state.Definition.Metadata[standardFieldsOverlayMarker], ",")
	if profile != nil {
		features = profile
	}
	featureSignature := canonicalFeatureSignature(features)
	var fieldsNeedWrite, definitionNeedsWrite, refreshed bool
	if existed {
		known := false
		if org.StandardSpread != "" && profile != nil {
			// A definition that is still a shared template takes the refresh
			// every org with these features takes.
			shared := sharedDefinitionRefreshFor(features, featureSignature)
			if definition, changed, ok := shared.refreshed(objectName, state.Definition); ok {
				state.Definition, refreshed, known = definition, changed, true
			}
		}
		if !known {
			fieldsNeedWrite = standardObjectFieldsNeedWrite(state.Definition, featureSignature)
		}
		definitionNeedsWrite = standardObjectDefinitionNeedsWrite(state.Definition, objectName, featureSignature)
	}
	// A prepared definition and complete record-type seed need no schema writes.
	// Keep their shared generation and avoid replacing its proof with a private
	// clone's field map. Unprepared or changed seeds take the repair path below.
	definitionNoop := existed && !refreshed && (len(state.Definition.RecordTypes) == 0 || standardRecordTypeEnsureProven(org, state.Definition)) &&
		!definitionNeedsWrite &&
		!fieldsNeedWrite
	if definitionNoop {
		// The definition and feature profile checked above are still in hand.
		// Refresh derived relationship lookups even when the schema is ready.
		if !IsChangeEventObject(state.Definition) {
			PrepareRelationshipTargets(&state.Definition)
		}
		storeEnsuredStandardObject(org, objectName, state, true)
		return
	}
	if existed && (definitionNeedsWrite || fieldsNeedWrite) {
		state.Definition = state.Definition.Clone()
	}
	completeStandardObjectDefinition(&state.Definition, objectName, features)
	storeEnsuredStandardObject(org, objectName, state, false)
}

func completeStandardObjectDefinition(definition *ObjectDefinition, objectName string, features []string) {
	if definition.APIName == "" {
		definition.APIName = objectName
	}
	if definition.Label == "" {
		definition.Label = objectName
	}
	if definition.PluralLabel == "" {
		definition.PluralLabel = objectName + "s"
	}
	if definition.KeyPrefix == "" {
		definition.KeyPrefix = StandardKeyPrefix(objectName)
	}
	EnsureStandardObjectFieldsForFeatures(definition, features)
	if label, pluralLabel, ok := standardObjectCatalogLabels(objectName); ok {
		if definition.Label == objectName && label != "" {
			definition.Label = label
		}
		if definition.PluralLabel == objectName+"s" && pluralLabel != "" {
			definition.PluralLabel = pluralLabel
		}
	}
	if definition.KeyPrefix == "" {
		definition.KeyPrefix = AssignDeterministicPrefixes([]string{objectName}, nil)[objectName]
	}
}

func storeEnsuredStandardObject(org *OrgState, objectName string, state ObjectState, definitionNoop bool) {
	if state.Records == nil {
		state.SetRecords(make(map[ID]Record))
	}
	if state.Indexes == nil {
		state.Indexes = make(map[string]IndexSet)
	}
	org.Objects[objectName] = state
	if !definitionNoop {
		org.ClearRuntimeSchemaStamp()
	}
	if len(state.Definition.RecordTypes) > 0 && !definitionNoop {
		ensureRecordTypeObject(org)
		ensureRecordTypeRecordsForObject(org, objectName)
		rememberStandardRecordTypeEnsure(org, org.Objects[objectName].Definition)
	}
}

// standardObjectDefinitionNeedsWrite reports whether EnsureStandardObject
// would change anything besides the overlay fields for the org's enabled
// feature signature. The overlay marker records that signature, so an org with
// enabled features is prepared when its marker carries the same signature;
// comparing against the empty signature would treat every prepared definition
// of a feature-enabled org as a write and drop its schema generation.
func standardObjectDefinitionNeedsWrite(definition ObjectDefinition, objectName, featureSignature string) bool {
	if masterDetailOwnerFieldsNeedRepair(definition) {
		return true
	}
	if definition.APIName == "" || definition.Label == "" || definition.PluralLabel == "" || definition.KeyPrefix == "" {
		return true
	}
	if !standardFieldsOverlayApplied(definition, featureSignature) {
		return true
	}
	if standardReadOnlyFlagsNeedRepair(&definition) {
		return true
	}
	if label, pluralLabel, ok := standardObjectCatalogLabels(objectName); ok {
		if definition.Label == objectName && label != "" && label != definition.Label {
			return true
		}
		if definition.PluralLabel == objectName+"s" && pluralLabel != "" && pluralLabel != definition.PluralLabel {
			return true
		}
	}
	return false
}

var knownStandardObjectCache struct {
	once          sync.Once
	names         []string
	canonicalByLC map[string]string
	catalogByLC   map[string]standardObjectCatalogEntry
}

func IsKnownStandardObject(objectName string) bool {
	_, ok := ResolveKnownStandardObjectName(objectName)
	return ok
}

func isKnownStandardObjectExact(objectName string) bool {
	for _, name := range platformRelationshipChildObjectNames {
		if objectName == name {
			return true
		}
	}
	if objectName == "" {
		return false
	}
	if standardKeyPrefixBaseData[objectName] != "" || standardObjectKeyPrefixData[objectName] != "" {
		return true
	}
	if _, ok := standardObjectCatalogData[objectName]; ok {
		return true
	}
	if standardSObjectStubHasFieldsExact(objectName) {
		return true
	}
	if canonical, ok := standardDescribeCatalogCanonicalName(objectName); ok && canonical == objectName {
		return true
	}
	if stringsHasSuffixFold(objectName, "__c") || stringsHasSuffixFold(objectName, "__mdt") ||
		stringsHasSuffixFold(objectName, "__e") || stringsHasSuffixFold(objectName, "__r") {
		return false
	}
	return false
}

// knownStandardObjectMemo remembers ResolveKnownStandardObjectName answers by
// trimmed spelling. The key is all the answer depends on: everything else the
// lookup reads is embedded, generated or built once per process, so a
// remembered answer equals a fresh one. The VM
// asks the same handful of class names on every static call, and since the
// feature-describe catalog joined the name resolution (v0.3.5 b5b9features)
// each miss walks several catalogs; the memo keeps that walk to one per
// spelling. The memo is generational: an org build asks about every catalog
// object once, which would fill a fixed-size memo before the first Apex call,
// so a full memo is cleared and the names in use are retained again. Memory
// stays bounded by the limit; a spelling asked twice in a row is served once.
var knownStandardObjectMemo nameCache[string, knownStandardObjectResult]

// Published after catalog initialization; entries refer only to embedded names.
var knownStandardObjectExactNames atomic.Pointer[map[string]string]

const knownStandardObjectMemoLimit = 4096

type knownStandardObjectResult struct {
	canonical string
	ok        bool
}

func ResolveKnownStandardObjectName(objectName string) (string, bool) {
	objectName = strings.TrimSpace(objectName)
	// The exact catalog names are in the published map, so most lookups are
	// this one.
	if result, ok := knownStandardObjectMemo.load(objectName); ok {
		if verifyNameCaches {
			if canonical, found := resolveKnownStandardObjectName(objectName); canonical != result.canonical || found != result.ok {
				panic("storage: the remembered standard object of " + objectName + " differs")
			}
		}
		return result.canonical, result.ok
	}
	if exact := knownStandardObjectExactNames.Load(); exact != nil {
		if canonical, ok := (*exact)[objectName]; ok {
			return canonical, true
		}
	}
	canonical, ok := resolveKnownStandardObjectNameUncached(objectName)
	key, result := strings.Clone(objectName), knownStandardObjectResult{canonical: canonical, ok: ok}
	if !knownStandardObjectMemo.store(key, result, knownStandardObjectMemoLimit) {
		knownStandardObjectMemo.clear()
		knownStandardObjectMemo.store(key, result, knownStandardObjectMemoLimit)
	}
	return canonical, ok
}

func resetKnownStandardObjectMemo() {
	knownStandardObjectMemo.clear()
}

// knownStandardObjectResolves counts uncached resolutions; a test bounds it.
var knownStandardObjectResolves atomic.Uint64

func resolveKnownStandardObjectNameUncached(objectName string) (string, bool) {
	knownStandardObjectResolves.Add(1)
	return resolveKnownStandardObjectName(objectName)
}

func resolveKnownStandardObjectName(objectName string) (string, bool) {
	objectName = strings.TrimSpace(objectName)
	if isKnownStandardObjectExact(objectName) {
		return objectName, true
	}
	initKnownStandardObjectCache()
	if candidate, ok := knownStandardObjectCache.canonicalByLC[standardObjectLookupKey(objectName)]; ok {
		return candidate, true
	}
	return "", false
}

func KnownStandardObjectNames() []string {
	initKnownStandardObjectCache()
	return append([]string(nil), knownStandardObjectCache.names...)
}

func initKnownStandardObjectCache() {
	knownStandardObjectCache.once.Do(func() {
		names := buildKnownStandardObjectNameSet()
		out := make([]string, 0, len(names))
		for name := range names {
			out = append(out, name)
		}
		sort.Strings(out)
		canonicalByLC := make(map[string]string, len(out))
		for _, name := range out {
			canonicalByLC[standardObjectLookupKey(name)] = name
		}
		knownStandardObjectCache.names = out
		knownStandardObjectCache.canonicalByLC = canonicalByLC
		exact := make(map[string]string, len(out))
		seed := make(map[string]knownStandardObjectResult, len(out))
		for _, name := range out {
			if name != "" && canonicalByLC[standardObjectLookupKey(name)] == name {
				exact[name] = name
				seed[name] = knownStandardObjectResult{canonical: name, ok: true}
			}
		}
		knownStandardObjectExactNames.Store(&exact)
		knownStandardObjectMemo.setSeed(seed)
	})
}

func standardObjectLookupKey(name string) string {
	return apexlang.LowerName(strings.TrimSpace(name))
}

func buildKnownStandardObjectNameSet() map[string]bool {
	// A catalog reference target does not establish a standalone Apex type.
	// Keep those names available only to reference-field metadata validation.
	return buildKnownStandardObjectNameSetWithoutReferenceOnly()
}

// buildKnownStandardObjectNameSetWithoutReferenceOnly is every known standard
// object name except the derived reference-only targets. The generator that
// derives that list reads this set, so it must not include the list itself.
func buildKnownStandardObjectNameSetWithoutReferenceOnly() map[string]bool {
	names := make(map[string]bool)
	for name := range loadStandardFeatureDescribes().Objects {
		names[name] = true
	}
	for _, name := range platformRelationshipChildObjectNames {
		names[name] = true
	}

	for name := range standardKeyPrefixBaseData {
		names[name] = true
	}
	for name := range standardObjectKeyPrefixData {
		names[name] = true
	}
	for name := range standardObjectCatalogData {
		names[name] = true
	}
	for _, name := range standardDescribeCatalogObjectNames {
		names[name] = true
	}
	// Keep the names-only standard-object set aligned with the bounded V2
	// describe catalog. The V2 index contains objects added after the legacy
	// names snapshot and does not require decoding any catalog member.
	for _, entry := range standardDescribeCatalogV2Index {
		names[entry.Name] = true
	}
	// Parent catalogs can name child entities outside the rich describe spread.
	for _, entry := range standardDescribeChildRelationshipsV2Index {
		names[entry.Name] = true
	}

	for _, name := range standardSObjectStubNames() {
		names[name] = true
	}
	for _, name := range referenceBackedStandardObjectNames {
		names[name] = true
	}
	for _, name := range []string{
		"Account",
		"Contact",
		"DocumentTemplateContentDoc",
		"EmailTemplate",
		"EntityDefinition",
		"FieldDefinition",
		"KnowledgeArticleVersion",
		"OpportunityContactRole",
		"OpportunityLineItem",
		"PricebookEntry",
		"PermissionSetEvent",
	} {
		names[name] = true
	}
	return names
}

// IsReferenceOnlyStandardObject reports catalog reference targets that are not
// globally registered standard objects.
//
// The set (referenceOnlyStandardObjectNames, standard_reference_only_generated.go)
// is every reference target in the describe catalog that is not itself a known
// standard object. Reference-field metadata admits every name. Native source
// availability and reflection depend on the execution context; the bounded
// named-source exceptions are listed by NamedApexReferenceObjectNames. See
// apextest/testdata/conformance/reference_only_names for the captured contracts.
func IsReferenceOnlyStandardObject(objectName string) bool {
	_, ok := referenceOnlyStandardObjectSet()[standardObjectLookupKey(objectName)]
	return ok
}

var referenceOnlyStandardObjectSetOnce struct {
	sync.Once
	set map[string]struct{}
}

func referenceOnlyStandardObjectSet() map[string]struct{} {
	referenceOnlyStandardObjectSetOnce.Do(func() {
		set := make(map[string]struct{}, len(referenceOnlyStandardObjectNames))
		for _, name := range referenceOnlyStandardObjectNames {
			set[standardObjectLookupKey(name)] = struct{}{}
		}
		referenceOnlyStandardObjectSetOnce.set = set
	})
	return referenceOnlyStandardObjectSetOnce.set
}

// ReferenceOnlyStandardObjectNames returns the derived reference-only names.
func ReferenceOnlyStandardObjectNames() []string {
	return append([]string(nil), referenceOnlyStandardObjectNames...)
}

var referenceBackedStandardObjectNames = []string{
	// These objects are valid polymorphic ContextRecordId targets in the
	// Salesforce FlowExecutionErrorEvent describe. They have no standalone
	// member in the bounded V2 catalog, so retain their names for sema and
	// runtime type admission.
	"AIMetric",
	"ApexInlineEventLog",
	"ArticleType__DataCategorySelection",
	"ActionPlanItemDependency",
	"ActionPlnTmplItmDependency",
	"DataAssetSemanticGraphEdge",
	"CareEpisode",
	"ClinicalMeasure",
	"ConsumptionRate",
	"ConsumptionSchedule",
	"DataDetectJobObjectSession",
	"DataDetectJobSessSummary",
	"DataDetectPolicySnapshot",
	"EmailMessageMigration",
	"FinanceBalanceSnapshot",
	"FinanceTransaction",
	"ForecastingColumnDefinitionFormulaFieldDetails",
	"FSL__Time_Dependency__c",
	"MigratedEmail",
	"ProspectingAgentDataSource",
	"ProspectingAgentSpec",
	"ProspectingAgentSpecParm",
	"ProspectingAgentUserSpec",
	"RecordVisibility",
	"RpaFlowResultEvent",
	"RpaRobot",
	"RpaRobotAsgnMaintWindow",
	"RpaRobotAsgnSessionInf",
	"RpaRobotDefinition",
	"RpaRobotMaintWindow",
	"RpaRobotMaintWindowDef",
	"RpaRobotPool",
	"RpaRobotPoolAsgnRobot",
	"RpaRobotPoolDefinition",
	"RpaRobotPoolFlowAsgn",
	"RpaRobotSessionInfo",
	"RpaRobotSessionInfoDef",
	"SchedulingWorkspace",
	"SchedulingWorkspaceTerritory",
	"ScoreIntelligence",
	"ServiceAppointmentCapacityUsage",
	"StagedEmail",
	"TopInsight",
	"feedSignal",
}

func StandardObjectDefinition(objectName string) (ObjectDefinition, bool) {
	canonical, ok := ResolveKnownStandardObjectName(objectName)
	if !ok {
		return ObjectDefinition{}, false
	}
	objectName = canonical
	definition := standardCatalogDefinition(objectName, nil)
	if definition.Label == "" {
		definition.Label = objectName
	}
	if definition.PluralLabel == "" {
		definition.PluralLabel = objectName + "s"
	}
	if definition.KeyPrefix == "" {
		definition.KeyPrefix = StandardKeyPrefix(objectName)
	}
	PrepareRelationshipTargets(&definition)
	return definition, true
}

// StandardObjectMetadata returns catalog or captured compatibility metadata
// without mutating the runtime definition. This keeps optional describe
// properties separate from the field/record-type overlay.
func StandardObjectMetadata(objectName, key string) (string, bool) {
	canonical, ok := ResolveKnownStandardObjectName(objectName)
	if !ok {
		return "", false
	}
	if key == "customizable" {
		if value, observed := standardEntityCustomizable[canonical]; observed {
			return strconv.FormatBool(value), true
		}
	}
	if key == "triggerable" && stringsEqualFold(canonical, "EntityDefinition") {
		return "false", true
	}
	if key == "keyPrefixNull" {
		// The captured virtual-object describe has no public key prefix.
		// Local storage can still retain its deterministic record-ID prefix.
		if stringsEqualFold(canonical, "UserRecordAccess") {
			return "true", true
		}
		return "", false
	}
	if key == "feedEnabled" && stringsEqualFold(canonical, "Account") {
		return "true", true
	}
	entry, ok := standardObjectCatalogEntryForName(canonical)
	if !ok || entry.Definition.Metadata == nil {
		return "", false
	}
	value, ok := entry.Definition.Metadata[key]
	return value, ok
}

func mergeStandardObjectDefinition(definition *ObjectDefinition, features []string) {
	entry, ok := standardObjectCatalogEntryForName(definition.APIName)
	if !ok {
		enrichStandardDescribeMetadataFromV2(definition)
		return
	}
	if definition.APIName == "" {
		definition.APIName = entry.Definition.APIName
	}
	if definition.Label == "" {
		definition.Label = entry.Definition.Label
	}
	if definition.PluralLabel == "" {
		definition.PluralLabel = entry.Definition.PluralLabel
	}
	if definition.KeyPrefix == "" {
		definition.KeyPrefix = entry.Definition.KeyPrefix
	}
	mergeStandardFields(definition, entry.Definition.Fields)
	mergeStandardRelationships(definition, entry.Definition.Relations)
	if len(definition.RecordTypes) == 0 {
		mergeStandardRecordTypes(definition, entry.Definition.RecordTypes)
	}
	for _, feature := range features {
		feature = canonicalFeatureName(feature)
		if feature == "" {
			continue
		}
		if feature == "PersonAccounts" && stringsEqualFold(definition.APIName, "Account") {
			for i := range definition.RecordTypes {
				if stringsEqualFold(definition.RecordTypes[i].DeveloperName, "Master") {
					definition.RecordTypes[i].Default = false
				}
			}
		}
		mergeStandardFields(definition, entry.FeatureFields[feature])
		recordTypes := entry.FeatureRecordTypes[feature]
		if feature == "PersonAccounts" && stringsEqualFold(definition.APIName, "Account") {
			// Supply the intrinsic catalog entry's person-family metadata. Existing
			// definitions retain their own explicit family when the catalog merges.
			recordTypes = append([]RecordTypeInfo(nil), recordTypes...)
			for i := range recordTypes {
				if !stringsEqualFold(recordTypes[i].DeveloperName, "PersonAccount") {
					continue
				}
				recordTypes[i].PersonAccount = true
			}
		}
		mergeStandardRecordTypes(definition, recordTypes)
	}
	if stringsEqualFold(definition.APIName, "Account") && len(definition.RecordTypes) == 1 &&
		stringsEqualFold(definition.RecordTypes[0].DeveloperName, "Master") &&
		!hasCanonicalFeature(features, "PersonAccounts") {
		definition.RecordTypes[0].Default = true
	}
	enrichStandardFieldsFromV2Describe(definition)
}

func enrichStandardDescribeMetadataFromV2(definition *ObjectDefinition) {
	if definition == nil {
		return
	}
	canonical, ok := standardDescribeCatalogCanonicalName(definition.APIName)
	if !ok {
		return
	}
	describe, ok, err := lookupStandardDescribeNarrowV2(canonical)
	if err != nil || !ok {
		return
	}
	enrichStandardDescribeMetadata(definition, standardDescribeObject{Mergeable: describe.mergeable})
}

func usesMessagingRequiredStubDescribeFields(objectName string) bool {
	switch strings.ToLower(objectName) {
	case "messagingchannel", "messagingenduser", "messagingsession":
		return true
	default:
		return false
	}
}

func requiredStandardStubFieldsFromV2Describe(objectName string) []Field {
	describe, ok, err := lookupStandardDescribeFieldsV2(objectName)
	if err != nil || !ok {
		return nil
	}
	var required []Field
	for _, captured := range describe.Fields {
		field := describeField(captured)
		if field.Required {
			required = append(required, field)
		}
	}
	return required
}

// These stub objects use captured describe facets for their non-nullable
// inputs. The DML engine validates the separately observed insert requirements.
func enrichRequiredStandardStubFieldsFromV2Describe(definition *ObjectDefinition) {
	if definition == nil {
		return
	}
	var fields []Field
	switch {
	case usesMessagingRequiredStubDescribeFields(definition.APIName):
		fields = standardOverlayCheckPlanFor(definition.APIName).stubRequiredDescribeFields
	case stringsEqualFold(definition.APIName, "AccountBrand"):
		fields = requiredStandardStubFieldsFromV2Describe(definition.APIName)
	}
	for _, field := range fields {
		name, ok := ResolveFieldName(*definition, "", field.APIName)
		if !ok || definition.Fields[name].Nillable != nil {
			continue
		}
		existing := definition.Fields[name]
		// Describe non-nillability does not establish omitted-field DML errors.
		// Keep any explicitly supplied requiredness while filling describe facets.
		field.Required = false
		enrichStandardField(&existing, field)
		definition.Fields[name] = existing
	}
}

func enrichStandardFieldsFromV2Describe(definition *ObjectDefinition) {
	describe, ok, err := lookupStandardDescribeFieldsV2(definition.APIName)
	if err != nil || !ok {
		return
	}
	// Keep the last capture for each exact name, as describeFieldMap does.
	// Resolve fields before converting any of their captured facets.
	fieldIndices := make(map[string]int, len(describe.Fields))
	for i, captured := range describe.Fields {
		if captured.Name != "" {
			fieldIndices[captured.Name] = i
		}
	}
	var lookup standardFieldLookup
	for name, i := range fieldIndices {
		if existingName, ok := lookup.resolve(definition, name); ok {
			existing := definition.Fields[existingName]
			captured := describe.Fields[i]
			if existing.PicklistValuesConfigured || len(existing.PicklistValues) != 0 {
				captured.PicklistValues = nil
			}
			projected := describeField(captured)
			markCatalogPicklistValues(definition.APIName, &projected)
			enrichStandardField(&existing, projected)
			definition.Fields[existingName] = existing
		}
	}
	enrichStandardDescribeMetadata(definition, describe)
}

func enrichStandardDescribeMetadata(definition *ObjectDefinition, describe standardDescribeObject) {
	if definition == nil || describe.Mergeable == nil {
		return
	}
	if definition.Metadata == nil {
		definition.Metadata = make(map[string]string)
	}
	if _, explicit := definition.Metadata["mergeable"]; explicit {
		return
	}
	definition.Metadata["mergeable"] = strconv.FormatBool(*describe.Mergeable)
}

func mergeStandardSObjectStubFields(definition *ObjectDefinition, features []string) {
	mergeStandardSObjectStubObjectInfo(definition)
	fields, ok := standardSObjectStubFieldsFor(definition.APIName)
	if !ok {
		return
	}
	if stringsEqualFold(definition.APIName, "Account") && !hasCanonicalFeature(features, "PersonAccounts") {
		fields = withoutPersonAccountFieldMap(fields)
	}
	if _, hasCurrency := fields["CurrencyIsoCode"]; hasCurrency && !hasCanonicalFeature(features, "MultiCurrency") {
		filtered := make(map[string]Field, len(fields))
		for name, field := range fields {
			if !stringsEqualFold(name, "CurrencyIsoCode") {
				filtered[name] = field
			}
		}
		fields = filtered
	}
	mergeStandardFields(definition, fields)
	// Preserve explicit field overrides while filling captured calculated and
	// currency facets, repairing scalar Time references, and filling write flags.
	enrichStandardStubWriteFlagsFromV2Describe(definition)
	applyStandardStubRestrictedPicklists(definition)
	applyStandardSObjectStubReadOnlyFields(definition)
}

// Stub field lists carry no precision or scale. The native quote and
// opportunity line fields use the numeric facets from the embedded describe.
func standardStubScaleFromDescribe(objectName, fieldName string) bool {
	return stringsEqualFold(objectName, "QuoteLineItem") ||
		stringsEqualFold(objectName, "OpportunityLineItem") &&
			(stringsEqualFold(fieldName, "UnitPrice") || stringsEqualFold(fieldName, "TotalPrice") || stringsEqualFold(fieldName, "Quantity"))
}

func enrichStandardStubWriteFlagsFromV2Describe(definition *ObjectDefinition) {
	describe, ok, err := lookupStandardDescribeNarrowV2(definition.APIName)
	if err != nil || !ok {
		return
	}
	stubFields, _ := standardSObjectStubFieldsFor(definition.APIName)
	var lookup standardFieldLookup
	for _, captured := range describe.fields {
		name, exists := lookup.resolve(definition, captured.Name)
		if !exists {
			continue
		}
		field := definition.Fields[name]
		if stub, exists := stubFields[captured.Name]; exists && (captured.Calculated || stub.Type == FieldDecimal && strings.EqualFold(stub.DisplayType, "DOUBLE") && strings.EqualFold(captured.Type, "currency")) &&
			field.Type == stub.Type && field.DisplayType == stub.DisplayType && field.Formula == "" {
			if captured.Calculated {
				field.Type = FieldCalculated
			}
			field.DisplayType = describeDisplayType(captured.Type)
		}
		if strings.EqualFold(captured.Type, "time") && standardStubTimeReference(field) {
			field.Type = describeFieldType(standardDescribeField{Type: captured.Type, Calculated: captured.Calculated})
			field.DisplayType = describeDisplayType(captured.Type)
			field.ReferenceTo = append([]string(nil), captured.ReferenceTo...)
			field.RelationshipName = captured.RelationshipName
			field.Aggregatable = cloneBoolFlag(captured.Aggregatable)
		}
		if standardStubScaleFromDescribe(definition.APIName, captured.Name) && field.Precision == 0 && field.Scale == 0 &&
			(!field.ScaleSpecified || stringsEqualFold(definition.APIName, "QuoteLineItem")) {
			field.Precision, field.Scale, field.ScaleSpecified = captured.Precision, captured.Scale, true
		}
		if field.Createable == nil {
			field.Createable = cloneBoolFlag(captured.Createable)
		}
		if field.Updateable == nil {
			field.Updateable = cloneBoolFlag(captured.Updateable)
		}
		definition.Fields[name] = field
	}
}

// mergeStandardSObjectStubReferencesFromV2Describe fills reference fields
// omitted by a generated SObject stub and corrects stub fields whose captured
// describe type is a reference. Other stub field types retain their existing
// precedence.
func mergeStandardSObjectStubReferencesFromV2Describe(definition *ObjectDefinition, features []string) {
	if definition == nil || definition.Fields == nil {
		return
	}
	fields := standardStubReferenceFieldsFromV2Describe(definition.APIName)
	for _, described := range fields {
		if !standardStubReferenceFieldEnabled(definition.APIName, described.APIName, features) {
			continue
		}
		name, exists := ResolveFieldName(*definition, "", described.APIName)
		if !exists {
			definition.Fields[described.APIName] = cloneField(described)
			continue
		}
		existing := definition.Fields[name]
		if existing.Type == FieldLocation {
			existing.Type = described.Type
			existing.DisplayType = described.DisplayType
			existing.ReferenceTo = append([]string(nil), described.ReferenceTo...)
			if described.RelationshipName != "" {
				existing.RelationshipName = described.RelationshipName
			}
		} else {
			enrichStandardField(&existing, described)
		}
		definition.Fields[name] = existing
	}
}

func standardStubReferenceFieldEnabled(objectName, fieldName string, features []string) bool {
	return standardStubReferenceFieldEnabledForSignature(objectName, fieldName, canonicalFeatureSignature(features))
}

func standardStubReferenceFieldEnabledForSignature(objectName, fieldName, featureSignature string) bool {
	if stringsEqualFold(objectName, "Account") && !featureSignatureHas(featureSignature, "PersonAccounts") && isPersonAccountField(fieldName) {
		return false
	}
	if strings.EqualFold(fieldName, "CurrencyIsoCode") && !featureSignatureHas(featureSignature, "MultiCurrency") {
		return false
	}
	return standardOptionalFieldEnabledForDefinition(ObjectDefinition{APIName: objectName}, fieldName, featureSignature)
}

func featureSignatureHas(signature, want string) bool {
	for signature != "" {
		feature, rest, found := strings.Cut(signature, ",")
		if rememberedFeatureName(feature) == want {
			return true
		}
		if !found {
			break
		}
		signature = rest
	}
	return false
}

func standardStubReferenceFieldsFromV2Describe(objectName string) []Field {
	if _, hasStub := standardSObjectStubFieldsFor(objectName); !hasStub {
		return nil
	}
	narrow, ok, err := lookupStandardDescribeNarrowV2(objectName)
	if err != nil || !ok {
		return nil
	}
	return narrow.references
}

// Incremental projection must not require optional objects absent from the
// local registry. Keep polymorphic target lists whole rather than narrowing
// captured metadata to the available subset.
func standardStubReferenceTargetsAvailable(targets []string) bool {
	for _, target := range targets {
		if target == "" {
			continue
		}
		if _, known := ResolveKnownStandardObjectName(target); !known && !IsReferenceOnlyStandardObject(target) {
			return false
		}
	}
	return true
}

func standardStubTimeReference(field Field) bool {
	// Repeated stub merges can restore the target after the catalog repairs the type.
	return (field.Type == FieldReference || field.Type == FieldTime) && len(field.ReferenceTo) == 1 &&
		strings.EqualFold(field.ReferenceTo[0], "Time")
}

func mergeStandardSObjectStubObjectInfo(definition *ObjectDefinition) {
	info, ok := standardSObjectStubObjectInfoFor(definition.APIName)
	if !ok {
		return
	}
	if definition.Label == "" || stringsEqualFold(definition.Label, definition.APIName) {
		definition.Label = info.Label
	}
	if definition.PluralLabel == "" || stringsEqualFold(definition.PluralLabel, definition.APIName+"s") {
		definition.PluralLabel = info.PluralLabel
	}
}

func applyStandardSObjectStubReadOnlyFields(definition *ObjectDefinition) {
	readOnlyFields, ok := standardSObjectStubReadOnlyFieldsFor(definition.APIName)
	if !ok {
		return
	}
	for _, name := range readOnlyFields {
		field, ok := definition.Fields[name]
		if !ok {
			continue
		}
		if field.Createable == nil {
			field.Createable = BoolFlag(false)
		}
		if field.Updateable == nil {
			field.Updateable = BoolFlag(false)
		}
		definition.Fields[name] = field
	}
}

func standardReadOnlyFlagsNeedRepair(definition *ObjectDefinition) bool {
	if definition == nil {
		return false
	}
	return standardOverlayCheckPlanFor(definition.APIName).readOnlyFlagsNeedRepair(definition)
}

func mergeStandardSObjectStubRelationships(definition *ObjectDefinition, features []string) {
	relationships, ok := standardSObjectStubRelationshipsFor(definition.APIName)
	if !ok {
		return
	}
	if !hasCanonicalFeature(features, "PersonAccounts") {
		relationships = withoutPersonAccountRelationships(relationships)
	}
	mergeStubRelationshipRows(definition, relationships)
}

// The stub catalog represents some polymorphic relationships with hundreds of
// consecutive rows, one per parent. Each singleton merge moves its target to
// the front. For a run that always selects the same relationship, the final
// order is the distinct targets in reverse encounter order, then old targets.
func mergeStubRelationshipRows(definition *ObjectDefinition, rows []Relationship) {
	for len(rows) != 0 {
		first := rows[0]
		n := 0
		if first.Field != "" && first.ChildRelationship != "" && first.Polymorphic {
			for _, row := range rows {
				if row.Field != first.Field || row.ParentRelationship != first.ParentRelationship ||
					row.ChildRelationship != first.ChildRelationship || !row.Polymorphic ||
					len(row.ParentObjects) != 1 || row.ParentObjects[0] == "" || !relationshipNameASCII(row.ParentObjects[0]) {
					break
				}
				n++
			}
		}
		if n > 8 && canMergeStubParentRun(definition, first) {
			parents := make([]string, 0, n)
			seen := make(map[string]struct{}, n)
			for i := n - 1; i >= 0; i-- {
				parent := rows[i].ParentObjects[0]
				key := asciiFoldKey(parent)
				if _, exists := seen[key]; !exists {
					seen[key] = struct{}{}
					parents = append(parents, parent)
				}
			}
			first.ParentObjects = parents
			mergeStandardRelationships(definition, []Relationship{first})
		} else {
			n = max(n, 1)
			mergeStandardRelationships(definition, rows[:n])
		}
		rows = rows[n:]
	}
}

func canMergeStubParentRun(definition *ObjectDefinition, first Relationship) bool {
	for _, existing := range definition.Relations {
		if !stringsEqualFold(existing.Field, first.Field) {
			continue
		}
		// An unnamed child may match individual rows by parent overlap.
		if existing.ChildRelationship == "" {
			return false
		}
		if sameStandardRelationship(existing, first) {
			// The small and large target merges agree on ASCII inputs.
			for _, parent := range existing.ParentObjects {
				if !relationshipNameASCII(parent) {
					return false
				}
			}
			return true
		}
	}
	return true
}

func VisitStandardObjectRelationships(objectName string, features []string, visit func(Relationship)) bool {
	found := false
	personAccounts := hasCanonicalFeature(features, "PersonAccounts")
	signature := canonicalFeatureSignature(features)
	if entry, ok := standardObjectCatalogEntryForName(objectName); ok {
		for _, relationship := range entry.Definition.Relations {
			if (!personAccounts && isPersonAccountRelationship(relationship)) || !standardOptionalFieldEnabledForDefinition(ObjectDefinition{APIName: objectName}, relationship.Field, signature) {
				continue
			}
			visit(cloneRelationship(relationship))
		}
		found = true
	}
	relationships, ok := standardSObjectStubRelationshipsFor(objectName)
	if !ok {
		return found
	}
	for _, relationship := range relationships {
		if (!personAccounts && isPersonAccountRelationship(relationship)) || !standardOptionalFieldEnabledForDefinition(ObjectDefinition{APIName: objectName}, relationship.Field, signature) {
			continue
		}
		visit(cloneRelationship(relationship))
	}
	return true
}

func withoutPersonAccountFieldMap(fields map[string]Field) map[string]Field {
	filtered := make(map[string]Field, len(fields))
	for name, field := range fields {
		if isPersonAccountField(name) {
			continue
		}
		filtered[name] = field
	}
	return filtered
}

func withoutPersonAccountRelationships(relationships []Relationship) []Relationship {
	filtered := make([]Relationship, 0, len(relationships))
	for _, relationship := range relationships {
		if isPersonAccountRelationship(relationship) {
			continue
		}
		filtered = append(filtered, relationship)
	}
	return filtered
}

func isPersonAccountRelationship(relationship Relationship) bool {
	if !parentObjectsContain(relationship.ParentObjects, "Account") {
		return false
	}
	return isPersonAccountField(relationship.ChildRelationship) || stringsEqualFold(relationship.Field, "ContactId") || stringsEqualFold(relationship.Field, "WhoId")
}

func parentObjectsContain(values []string, want string) bool {
	for _, value := range values {
		if stringsEqualFold(value, want) {
			return true
		}
	}
	return false
}

func isPersonAccountField(name string) bool {
	switch {
	case strings.HasPrefix(name, "Person"):
		return true
	case stringsEqualFold(name, "FirstName"),
		stringsEqualFold(name, "LastName"),
		stringsEqualFold(name, "MiddleName"),
		stringsEqualFold(name, "Suffix"),
		stringsEqualFold(name, "Salutation"),
		stringsEqualFold(name, "IsPersonAccount"):
		return true
	default:
		return false
	}
}

func applyStandardObjectCompatibilityOverlays(definition *ObjectDefinition) {
	// Owned describe observations keep integer digits separate from decimal precision.
	if fieldName, digits := standardIntegerDigits(definition.APIName); fieldName != "" {
		if name, exists := ResolveFieldName(*definition, "", fieldName); exists {
			field := definition.Fields[name]
			field.Digits = digits
			definition.Fields[name] = field
		}
	}
	applyPermissionFieldCatalog(definition)
	applyPermissionSetCheckboxSchema(definition)
	applyObjectPermissionCheckboxFacets(definition)
	applyPlatformChildEdgeFields(definition)
	// R120-R122: these generated identifiers expose the AutoNumber facet at
	// both source API endpoints, although the generated catalog omits it.
	if name := standardGeneratedNumberField(definition.APIName); name != "" {
		if field, exists := definition.Fields[name]; exists {
			field.AutoNumber = true
			definition.Fields[name] = field
		}
	}
	switch {
	case stringsEqualFold(definition.APIName, workTypeMetadataKey):
		ensureField(definition, Field{
			APIName: "ShouldAutoCreateSvcAppt", Label: "Auto-Create Service Appointment",
			Type: FieldBoolean, DisplayType: "BOOLEAN", Createable: BoolFlag(true),
			DefaultValue: "false", DefaultedOnCreate: BoolFlag(true),
		})
		ensureFieldDefault(definition, "DurationType", "Hours")
	case stringsEqualFold(definition.APIName, "ApexClass"):
		if name, ok := ResolveFieldName(*definition, "", "LengthWithoutComments"); ok {
			field := definition.Fields[name]
			field.Nillable = BoolFlag(false)
			definition.Fields[name] = field
		}
	case stringsEqualFold(definition.APIName, "AccountTeamMember"):
		ensureReferenceShape(definition, "AccountId", []string{"Account"}, "Account")
		ensureReferenceShape(definition, "UserId", []string{"User"}, "User")
	case stringsEqualFold(definition.APIName, "Knowledge__kav"):
		// The concrete Language field is createable; retain its native
		// non-updateable describe facet and every other field's flags.
		markFieldCreateable(definition, "Language")
		// NATIVE internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1KbUnDml, N1K13Un 50.0-68.0
		markFieldRequired(definition, "Title")
		markFieldRequired(definition, "UrlName")
		for _, fieldName := range []string{"Title", "Language", "OwnerId"} {
			if name, ok := ResolveFieldName(*definition, "", fieldName); ok {
				field := definition.Fields[name]
				field.Nillable = BoolFlag(false)
				if fieldName == "Title" {
					field.DefaultedOnCreate = BoolFlag(true)
				}
				definition.Fields[name] = field
			}
		}
	case stringsEqualFold(definition.APIName, "Knowledge__DataCategorySelection"):
		markFieldCreateable(definition, "ParentId")
		markFieldCreateable(definition, "DataCategoryGroupName")
		markFieldCreateable(definition, "DataCategoryName")
	case stringsEqualFold(definition.APIName, "UserLicense"):
		// The owned setup-license observations distinguish the describe
		// picklist type from the String value returned by a record projection.
		setFieldTypeAndDisplay(definition, "Status", FieldPicklist, "PICKLIST")
		if name, ok := ResolveFieldName(*definition, "", "Status"); ok {
			field := definition.Fields[name]
			field.Nillable = BoolFlag(false)
			// P0 describes (API 62.0/67.0): a restricted picklist of
			// Active and Disabled.
			markStandardDescribeRestricted(&field)
			if len(field.PicklistValues) == 0 {
				field.PicklistValues = []PicklistValue{{Value: "Active", Label: "Active", Active: true}, {Value: "Disabled", Label: "Disabled", Active: true}}
			}
			definition.Fields[name] = field
		}
	case stringsEqualFold(definition.APIName, "Account"):
		markFieldRequired(definition, "Name")
		// R177 observes this standard field even without the optional portal
		// and person-account profiles enabled.
		ensureField(definition, Field{APIName: "DunsNumber", Type: FieldString, DisplayType: "STRING", Length: 9, Nillable: BoolFlag(true), DefaultedOnCreate: BoolFlag(false)})
	case stringsEqualFold(definition.APIName, "AccountShare"):
		ensureReferenceTarget(definition, "UserOrGroupId", "User")
		markFieldCreateable(definition, "AccountId")
		markFieldCreateable(definition, "UserOrGroupId")
		markFieldCreateable(definition, "AccountAccessLevel")
		markFieldCreateable(definition, "OpportunityAccessLevel")
		markFieldCreateable(definition, "CaseAccessLevel")
		markFieldCreateable(definition, "RowCause")
	case stringsEqualFold(definition.APIName, "GroupMember"):
		// Salesforce accepts either a User or a Group in this polymorphic target.
		// The generated stub overlay only carries the Group target.
		ensureReferenceTarget(definition, "UserOrGroupId", "User")
	case stringsEqualFold(definition.APIName, "Group"):
		// The SObject stub exposes Group.Type as String and omits its describe
		// entries. The API 62/67 probe confirms each baseline entry below is
		// active. Also, an inserted Group without Type is a regular public group.
		setFieldTypeAndDisplay(definition, "Type", FieldPicklist, "PICKLIST")
		if name, ok := ResolveFieldName(*definition, "", "Type"); ok {
			field := definition.Fields[name]
			field.PicklistValues = mergeObservedGroupTypePicklistValues(field.PicklistValues)
			// P0 describes (API 62.0/67.0): a restricted picklist.
			markStandardDescribeRestricted(&field)
			definition.Fields[name] = field
		}
		ensureFieldDefault(definition, "Type", "Regular")
	case stringsEqualFold(definition.APIName, "Asset"):
		ensureField(definition, Field{APIName: "ExternalIdentifier", Label: "External Identifier", Type: FieldString, DisplayType: "STRING", Length: 255, Createable: BoolFlag(true), Updateable: BoolFlag(true)})
		ensureField(definition, Field{APIName: "CurrentMrr", Label: "Current MRR", Type: FieldDecimal, DisplayType: "CURRENCY", Precision: 18, Scale: 2, Createable: BoolFlag(true), Updateable: BoolFlag(true)})
		ensureField(definition, Field{APIName: "Uuid", Label: "UUID", Type: FieldString, DisplayType: "STRING", Length: 255, Createable: BoolFlag(true), Updateable: BoolFlag(true)})
		ensureField(definition, Field{APIName: "StatusReason", Label: "Status Reason", Type: FieldPicklist, DisplayType: "PICKLIST", Length: 255, Createable: BoolFlag(true), Updateable: BoolFlag(true)})
	case stringsEqualFold(definition.APIName, "Attachment"):
		ensureReferenceTarget(definition, "ParentId", "User")
	case stringsEqualFold(definition.APIName, "Document"):
		ensureReferenceTarget(definition, "FolderId", "User")
	case stringsEqualFold(definition.APIName, "ContentVersion"):
		allowGeneratedContentDocument(definition)
	case stringsEqualFold(definition.APIName, "ContentDistribution"):
		markFieldCreateable(definition, "ContentVersionId")
	case stringsEqualFold(definition.APIName, "PricebookEntry"):
		// The scalar stub loses Currency display type and
		// checkbox defaults; the standard field overlay supplies those facets.
		setFieldTypeAndDisplay(definition, "UnitPrice", FieldDecimal, "CURRENCY")
		markFieldCreateable(definition, "Pricebook2Id")
		markFieldCreateable(definition, "Product2Id")
	case stringsEqualFold(definition.APIName, "Case"):
		markFieldOptional(definition, "BusinessHoursId")
	case stringsEqualFold(definition.APIName, "EmailMessage"):
		ensureField(definition, Field{APIName: "RelatedToId", Label: "Related To ID", Type: FieldReference, Createable: BoolFlag(true), Updateable: BoolFlag(true)})
		ensureField(definition, Field{APIName: "ToIds", Label: "To IDs", Type: FieldAny, Createable: BoolFlag(true), Updateable: BoolFlag(true)})
		markFieldOptional(definition, "ParentId")
		markFieldCreateable(definition, "ParentId")
		markFieldCreateable(definition, "Incoming")
		markFieldCreateable(definition, "IsClientManaged")
	case stringsEqualFold(definition.APIName, "EmailMessageRelation"):
		markFieldCreateable(definition, "EmailMessageId")
		markFieldCreateable(definition, "RelationId")
		markFieldCreateable(definition, "RelationType")
		markFieldCreateable(definition, "RelationAddress")
	case stringsEqualFold(definition.APIName, "QuickText"):
		// QuickText.Channel is a Salesforce multi-select picklist. The public
		// SObject stub exposes only its Apex String shape, so correct the
		// runtime field metadata at the standard-object compatibility seam.
		setFieldTypeAndDisplay(definition, "Channel", FieldMultiPicklist, "MULTIPICKLIST")
		if name, exists := ResolveFieldName(*definition, "", "Channel"); exists {
			field := definition.Fields[name]
			if !field.PicklistValuesConfigured && len(field.PicklistValues) == 0 {
				for _, value := range []string{"Email", "Portal", "Phone", "Internal", "Event", "Task", "CaseComment", "Messaging"} {
					field.PicklistValues = append(field.PicklistValues, PicklistValue{Value: value, Label: value, Active: true})
				}
				definition.Fields[name] = field
			}
		}

	case stringsEqualFold(definition.APIName, "FeedItem"):
		// FeedItem.ParentId is polymorphic on Salesforce: Chatter posts can
		// target a user, a collaboration group, or a record feed. The public
		// stub overlay only names Account, so retain the additional runtime
		// targets used by ConnectApi posts.
		ensureReferenceTarget(definition, "ParentId", "User")
		ensureReferenceTarget(definition, "ParentId", "CollaborationGroup")
		markFieldCreateable(definition, "ParentId")
		if name, ok := ResolveFieldName(*definition, "", "Body"); ok {
			body := definition.Fields[name]
			body.Createable = BoolFlag(true)
			// NATIVE g2p_runas_query_feed/org.tsv:2-5 rejects a Body predicate.
			body.Filterable = BoolFlag(false)
			definition.Fields[name] = body
		}
		markFieldCreateable(definition, "Type")
		markFieldCreateable(definition, "Visibility")
	case stringsEqualFold(definition.APIName, "Site"):
		ensureField(definition, Field{APIName: "OptionsRequireHttps", Label: "Require HTTPS", Type: FieldBoolean, DisplayType: "BOOLEAN"})
	case stringsEqualFold(definition.APIName, "Note"):
		markFieldWriteable(definition, "ParentId")
	case stringsEqualFold(definition.APIName, "PayGroup"):
		// NATIVE null_order_setup/org.tsv L4Pay.PayGroup_desc istest 66.0-68.0
		ensureField(definition, Field{APIName: "IsDefault", Type: FieldBoolean, DisplayType: "BOOLEAN",
			Createable: BoolFlag(false), Accessible: BoolFlag(false), Nillable: BoolFlag(false),
			DefaultValue: "false", DefaultedOnCreate: BoolFlag(true)})
	case stringsEqualFold(definition.APIName, "Workload"):
		// NATIVE null_order_setup/org.tsv L2Load and L2Misc istest 50.0-68.0
		for _, input := range []Field{
			{APIName: "Name", Type: FieldString, DisplayType: "STRING"},
			{APIName: "StartDateTime", Type: FieldDateTime, DisplayType: "DATETIME"},
			{APIName: "EndDateTime", Type: FieldDateTime, DisplayType: "DATETIME"},
		} {
			ensureField(definition, input)
			field := definition.Fields[input.APIName]
			field.Createable = BoolFlag(true)
			field.Nillable = BoolFlag(false)
			field.DefaultedOnCreate = BoolFlag(false)
			definition.Fields[input.APIName] = field
		}
	case stringsEqualFold(definition.APIName, "EmailTemplate"):
		ensureFieldDefault(definition, "TemplateStyle", "none")
		ensureFieldDefault(definition, "TemplateType", "text")
	case stringsEqualFold(definition.APIName, "Lead"):
		status := definition.Fields["Status"]
		if standardLeadStatusNeedsRepair(status) {
			baseline := standardObjectCatalogData["Lead"].Definition.Fields["Status"]
			status.PicklistValues = slices.Clone(baseline.PicklistValues)
			status.DefaultValue = baseline.DefaultValue
			definition.Fields["Status"] = status
		}
		if standardLeadUnreadDefaultNeedsRepair(definition.Fields["IsUnreadByOwner"]) {
			setFieldDefault(definition, "IsUnreadByOwner", "false")
		}
		markFieldRequired(definition, "Company")
		markFieldRequired(definition, "LastName")
		ensureField(definition, Field{APIName: "DoNotCall", Label: "Do Not Call", Type: FieldBoolean, DisplayType: "BOOLEAN", DefaultValue: "false", Createable: BoolFlag(true), Updateable: BoolFlag(true)})
		ensureField(definition, Field{APIName: "HasOptedOutOfEmail", Label: "Email Opt Out", Type: FieldBoolean, DisplayType: "BOOLEAN", DefaultValue: "false", Createable: BoolFlag(true), Updateable: BoolFlag(true)})
		ensureField(definition, Field{APIName: "HasOptedOutOfFax", Label: "Fax Opt Out", Type: FieldBoolean, DisplayType: "BOOLEAN", DefaultValue: "false", Createable: BoolFlag(true), Updateable: BoolFlag(true)})
	case stringsEqualFold(definition.APIName, "Opportunity"):
		ensureField(definition, Field{APIName: "ContractId", Label: "Contract ID", Type: FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"Contract"}, RelationshipName: "Contract", ChildRelationshipName: "Opportunities", Createable: BoolFlag(true), Updateable: BoolFlag(true)})
		ensureField(definition, Field{APIName: "ExpectedRevenue", Label: "Expected Revenue", Type: FieldDecimal, DisplayType: "CURRENCY", Precision: 18, Scale: 2, Nillable: BoolFlag(true), Createable: BoolFlag(false), Updateable: BoolFlag(false), Filterable: BoolFlag(true), Groupable: BoolFlag(false), Sortable: BoolFlag(true), Aggregatable: BoolFlag(true)})
		ensureField(definition, Field{APIName: "IsPrivate", Label: "Private", Type: FieldBoolean, DisplayType: "BOOLEAN", DefaultValue: "false", Nillable: BoolFlag(false), Createable: BoolFlag(true), Updateable: BoolFlag(true), Filterable: BoolFlag(true), Groupable: BoolFlag(true), Sortable: BoolFlag(true), Aggregatable: BoolFlag(false)})
		ensureField(definition, Field{APIName: "IqScore", Label: "Opportunity Score", Type: FieldInteger, DisplayType: "INTEGER", Nillable: BoolFlag(true), Createable: BoolFlag(false), Updateable: BoolFlag(false), Filterable: BoolFlag(true), Groupable: BoolFlag(false), Sortable: BoolFlag(true), Aggregatable: BoolFlag(true)})
		// Salesforce Opportunity reference lists Create and Update for quantity.
		ensureField(definition, Field{APIName: "TotalOpportunityQuantity", Label: "Quantity", Type: FieldDecimal, DisplayType: "DOUBLE", Precision: 18, Scale: 2, Nillable: BoolFlag(true), Createable: BoolFlag(true), Updateable: BoolFlag(true), Filterable: BoolFlag(true), Groupable: BoolFlag(false), Sortable: BoolFlag(true), Aggregatable: BoolFlag(true)})
	case stringsEqualFold(definition.APIName, "User"):
		ensureField(definition, Field{APIName: "AssistantName", Label: "Assistant", Type: FieldString, DisplayType: "STRING", Createable: BoolFlag(true), Updateable: BoolFlag(true)})
		ensureField(definition, Field{APIName: "LeadSource", Label: "Lead Source", Type: FieldPicklist, DisplayType: "PICKLIST", Createable: BoolFlag(true), Updateable: BoolFlag(true)})
		ensureField(definition, Field{APIName: "Salutation", Label: "Salutation", Type: FieldPicklist, DisplayType: "PICKLIST", Createable: BoolFlag(true), Updateable: BoolFlag(true)})
		ensureFieldDefault(definition, "Alias", "local")
		ensureFieldDefault(definition, "Email", "local-user@example.invalid")
		ensureFieldDefault(definition, "EmailEncodingKey", "UTF-8")
		setFieldDefault(definition, "IsActive", "true")
		ensureFieldDefault(definition, "LanguageLocaleKey", "en_US")
		ensureFieldDefault(definition, "LocaleSidKey", "en_US")
		ensureFieldDefault(definition, "ProfileId", DefaultProfileID)
		// Native user-zone rows 037-053/066: this required field has no
		// construction or insert default. Rows 052/068 reject non-picklist IDs.
		setFieldDefault(definition, "TimeZoneSidKey", "")
		markFieldRequired(definition, "TimeZoneSidKey")
		if name, ok := ResolveFieldName(*definition, "", "TimeZoneSidKey"); ok {
			field := definition.Fields[name]
			field.DefaultedOnCreate = BoolFlag(false)
			field.RestrictedPicklist = true
			field.RestrictedPicklistFromCatalog = false
			definition.Fields[name] = field
		}
		ensureFieldDefault(definition, "Username", "local-user@example.invalid")
	case stringsEqualFold(definition.APIName, "ApptBundlePolicy"):
		// recordset_filter_criteria/org.tsv, method ranges.
		setFieldDefault(definition, "IsManualBundling", "true")
		setFieldDefault(definition, "LimitAmountOfBundleMembers", "50")
	case stringsEqualFold(definition.APIName, "UserRole"):
		// Salesforce defaults this required createable picklist to Edit when it
		// is omitted from a UserRole insert.
		ensureFieldDefault(definition, "OpportunityAccessForAccountOwner", "Edit")
	case stringsEqualFold(definition.APIName, "EntityDefinition"):
		ensureReferenceShape(definition, "RunningUserEntityAccessId", []string{"UserEntityAccess"}, "RunningUserEntityAccess")
	case stringsEqualFold(definition.APIName, "EntityParticle"):
		ensureReferenceShape(definition, "FieldDefinitionId", []string{"FieldDefinition"}, "FieldDefinition")
	case stringsEqualFold(definition.APIName, "FieldDefinition"):
		ensureReferenceShape(definition, "RunningUserFieldAccessId", []string{"UserFieldAccess"}, "RunningUserFieldAccess")
	case stringsEqualFold(definition.APIName, "Activity"):
		ensureField(definition, Field{APIName: "IsClosed", Label: "Closed", Type: FieldBoolean, DisplayType: "BOOLEAN", Createable: BoolFlag(false), Updateable: BoolFlag(false)})
	case stringsEqualFold(definition.APIName, "NetworkMember"):
		for _, name := range []string{"LastModifiedDate", "LastModifiedById"} {
			removeField(definition, name)
		}
	case stringsEqualFold(definition.APIName, "Event"):
		removeField(definition, "Name")
		ensureField(definition, Field{APIName: "IsClosed", Label: "Closed", Type: FieldBoolean, DisplayType: "BOOLEAN", Createable: BoolFlag(false), Updateable: BoolFlag(false)})
		ensureField(definition, Field{APIName: "Type", Label: "Type", Type: FieldPicklist, DisplayType: "PICKLIST", Length: 255, Createable: BoolFlag(true), Updateable: BoolFlag(true)})
	case stringsEqualFold(definition.APIName, "Task"):
		// TaskSubtype is populated by insert. The schema constructor has no default.
		if standardTaskSubtypeDefaultNeedsRepair(definition.Fields["TaskSubtype"]) {
			setFieldDefault(definition, "TaskSubtype", "")
		}
		ensureField(definition, Field{APIName: "Type", Label: "Type", Type: FieldPicklist, DisplayType: "PICKLIST", Length: 255, Createable: BoolFlag(true), Updateable: BoolFlag(true)})
	case stringsEqualFold(definition.APIName, "PermissionSetGroupComponent"):
		markFieldCreateable(definition, "PermissionSetGroupId")
		markFieldCreateable(definition, "PermissionSetId")
	}
	for _, field := range standardObjectCompatibilitySupplementFields(definition.APIName) {
		if name, exists := ResolveFieldName(*definition, "", field.APIName); exists {
			existing := definition.Fields[name]
			enrichStandardField(&existing, field)
			if stringsEqualFold(definition.APIName, "FinanceTransaction") {
				existing.Type = field.Type
				existing.DisplayType = field.DisplayType
				existing.Nillable = cloneBoolFlag(field.Nillable)
				existing.Updateable = cloneBoolFlag(field.Updateable)
				if field.APIName == "CreationMode" {
					existing.Createable = cloneBoolFlag(field.Createable)
				}
			}
			definition.Fields[name] = existing
		} else {
			ensureField(definition, field)
		}
	}
}

// Native Apex field describes report the same facets from API 50 through 68.
var financeTransactionDescribeFields = [...]Field{
	{
		APIName: "CreationMode", Label: "Creation Mode", Type: FieldPicklist, DisplayType: "PICKLIST",
		Nillable: BoolFlag(false), Createable: BoolFlag(false), Updateable: BoolFlag(false),
		RestrictedPicklist: true, RestrictedPicklistFromCatalog: true,
		PicklistValues: []PicklistValue{
			{Value: "Salesforce", Label: "Salesforce", Active: true},
			{Value: "External", Label: "External", Active: true},
		},
	},
	{APIName: "ReferenceEntityType", Label: "Reference Entity Type", Type: FieldPicklist, DisplayType: "PICKLIST", Nillable: BoolFlag(true), Createable: BoolFlag(true), Updateable: BoolFlag(false)},
	{APIName: "TotalAmountWithTax", Label: "Total Amount With Tax", Type: FieldDecimal, DisplayType: "CURRENCY", Precision: 18, Scale: 2, Nillable: BoolFlag(false), Createable: BoolFlag(true), Updateable: BoolFlag(false)},
	{APIName: "TransactionDate", Label: "Transaction Date", Type: FieldDateTime, DisplayType: "DATETIME", Nillable: BoolFlag(false), Createable: BoolFlag(true), Updateable: BoolFlag(false)},
	{APIName: "EffectiveDate", Label: "Effective Date", Type: FieldDateTime, DisplayType: "DATETIME", Nillable: BoolFlag(false), Createable: BoolFlag(true), Updateable: BoolFlag(false)},
}

// IsFinanceTransactionDescribeField reports membership in the standard
// supplement also observed by REST and Tooling in whole_org_digest_facets.
func IsFinanceTransactionDescribeField(object, field string) bool {
	return object == "FinanceTransaction" && slices.ContainsFunc(financeTransactionDescribeFields[:], func(f Field) bool {
		return f.APIName == field
	})
}

func standardObjectCompatibilitySupplementFields(objectName string) []Field {
	var fields []Field
	// Captured describe facets (messaging_campaign_presence/facets.tsv) cover
	// fields whose object describe is not part of the feature packet.
	for _, captured := range standardFeatureDescribeFacets(objectName) {
		fields = append(fields, describeField(captured))
	}
	switch {
	case stringsEqualFold(objectName, "FinanceTransaction"):
		for _, standard := range financeTransactionDescribeFields {
			field := cloneField(standard)
			if field.APIName == "ReferenceEntityType" {
				// l1_finance_reference_entity_type/org.tsv records these active values
				// in the same order at APIs 62 and 67.
				for _, value := range []string{
					"Invoice",
					"Invoice line",
					"Invoice line tax",
					"Sub invoice line",
					"Sub invoice line tax",
					"Credit memo",
					"Credit memo line",
					"Credit memo line tax",
					"Credit memo line invoice application",
					"Credit memo line invoice line application",
					"Debit memo",
					"Debit memo line",
					"Debit memo line tax",
					"Debit memo line credit memo application",
					"Debit memo line credit memo line application",
					"Debit memo line invoice application",
					"Debit memo line invoice line application",
					"Payment",
					"Payment debit memo application",
					"Payment debit memo line application",
					"Payment invoice application",
					"Payment invoice line application",
					"Refund",
					"Refund credit memo application",
					"Refund credit memo line application",
					"Refund payment application",
					"Other",
				} {
					field.PicklistValues = append(field.PicklistValues, PicklistValue{Value: value, Label: value, Active: true})
				}
			}
			fields = append(fields, field)
		}
		return fields
	case stringsEqualFold(objectName, "Account"):
		fields = []Field{
			{APIName: "Tradestyle", Type: FieldString, DisplayType: "STRING", Length: 255},
			{APIName: "NaicsCode", Type: FieldString, DisplayType: "STRING", Length: 8},
			{APIName: "NaicsDesc", Type: FieldString, DisplayType: "STRING", Length: 120},
			{APIName: "YearStarted", Type: FieldString, DisplayType: "STRING", Length: 4},
			{APIName: "DandbCompanyId", Type: FieldReference, DisplayType: "REFERENCE", Length: 18, ReferenceTo: []string{"DandBCompany"}, RelationshipName: "DandbCompany"},
		}
	case stringsEqualFold(objectName, "Contact"):
		// P0 describes (API 62.0/67.0) report Contact.CleanStatus restricted.
		fields = []Field{{APIName: "CleanStatus", Type: FieldPicklist, DisplayType: "PICKLIST", Length: 40, RestrictedPicklist: true, RestrictedPicklistFromCatalog: true}}
	case stringsEqualFold(objectName, "Case"):
		// Native case_standard_field_fls named describe and REST describe (API
		// 62.0 and 67.0): both are 18-character createable, updateable,
		// filterable references the generated catalog lacks.
		fields = []Field{
			{APIName: "ServiceContractId", Label: "Service Contract ID", Type: FieldReference, DisplayType: "REFERENCE", Length: 18, ReferenceTo: []string{"ServiceContract"}, RelationshipName: "ServiceContract", Filterable: BoolFlag(true)},
			{APIName: "AssetWarrantyId", Label: "Asset Warranty ID", Type: FieldReference, DisplayType: "REFERENCE", Length: 18, ReferenceTo: []string{"AssetWarranty"}, RelationshipName: "AssetWarranty", Filterable: BoolFlag(true)},
		}
	case stringsEqualFold(objectName, "Order"):
		fields = []Field{
			{APIName: "PoNumber", Type: FieldString, DisplayType: "STRING", Length: 80},
			{APIName: "PoDate", Type: FieldDate, DisplayType: "DATE"},
			{APIName: "BillToContactId", Type: FieldReference, DisplayType: "REFERENCE", Length: 18, ReferenceTo: []string{"Contact"}, RelationshipName: "BillToContact"},
			{APIName: "ShipToContactId", Type: FieldReference, DisplayType: "REFERENCE", Length: 18, ReferenceTo: []string{"Contact"}, RelationshipName: "ShipToContact"},
			{APIName: "CompanyAuthorizedDate", Type: FieldDate, DisplayType: "DATE"},
			{APIName: "CustomerAuthorizedDate", Type: FieldDate, DisplayType: "DATE"},
		}
	case stringsEqualFold(objectName, "Lead"):
		fields = []Field{
			{APIName: "CompanyDunsNumber", Type: FieldString, DisplayType: "STRING", Length: 9},
			{APIName: "CleanStatus", Type: FieldPicklist, DisplayType: "PICKLIST", Length: 40},
			{APIName: "Fax", Type: FieldString, DisplayType: "PHONE", Length: 40},
			{APIName: "MobilePhone", Type: FieldString, DisplayType: "PHONE", Length: 40},
			{APIName: "DandbCompanyId", Type: FieldReference, DisplayType: "REFERENCE", Length: 18, ReferenceTo: []string{"DandBCompany"}, RelationshipName: "DandbCompany"},
		}
	}
	// Granted native describes expose these standard fields at both source API
	// endpoints. Keep their shared nullable/writeable facets explicit.
	for i := range fields {
		field := &fields[i]
		field.Nillable = BoolFlag(true)
		field.Createable = BoolFlag(true)
		field.Updateable = BoolFlag(true)
		field.Permissionable = BoolFlag(true)
		field.DefaultedOnCreate = BoolFlag(false)
		if field.Type == FieldPicklist {
			field.PicklistValues = []PicklistValue{
				{Value: "Matched", Label: "In Sync", Active: true},
				{Value: "Different", Label: "Different", Active: true},
				{Value: "Acknowledged", Label: "Reviewed", Active: true},
				{Value: "NotFound", Label: "Not Found", Active: true},
				{Value: "Inactive", Label: "Inactive", Active: true},
				{Value: "Pending", Label: "Not Compared", Active: true},
				{Value: "SelectMatch", Label: "Select Match", Active: true},
				{Value: "Skipped", Label: "Skipped", Active: true},
			}
		}
	}
	return fields
}

// markStandardDescribeRestricted sets the native describe facet with catalog
// provenance: DML enforces catalog restrictions only for captured fields
// (standard_picklist_validation.go).
func markStandardDescribeRestricted(field *Field) {
	if !field.RestrictedPicklist {
		field.RestrictedPicklist = true
		field.RestrictedPicklistFromCatalog = true
	}
}

func observedGroupTypePicklistValues() []PicklistValue {
	values := []string{"Queue", "Regular", "Role", "RoleAndSubordinates", "RoleAndSubordinatesInternal"}
	out := make([]PicklistValue, 0, len(values))
	for _, value := range values {
		out = append(out, PicklistValue{Value: value, Label: value, Active: true})
	}
	return out
}

func mergeObservedGroupTypePicklistValues(existing []PicklistValue) []PicklistValue {
	out := append([]PicklistValue(nil), existing...)
	for _, expected := range observedGroupTypePicklistValues() {
		found := false
		for _, value := range out {
			if strings.EqualFold(value.Value, expected.Value) {
				found = true
				break
			}
		}
		if !found {
			out = append(out, expected)
		}
	}
	return out
}

func standardIntegerDigits(objectName string) (string, int) {
	switch {
	case strings.EqualFold(objectName, "Account"):
		return "NumberOfEmployees", 8
	case strings.EqualFold(objectName, "ContactPointAddress"), strings.EqualFold(objectName, "ContactPointEmail"):
		return "PreferenceRank", 9
	default:
		return "", 0
	}
}

func standardGeneratedNumberField(objectName string) string {
	switch strings.ToLower(objectName) {
	case "case":
		return "CaseNumber"
	case "contract":
		return "ContractNumber"
	case "order":
		return "OrderNumber"
	default:
		return ""
	}
}

func ensureField(definition *ObjectDefinition, field Field) {
	if definition == nil || field.APIName == "" {
		return
	}
	if _, ok := ResolveFieldName(*definition, "", field.APIName); ok {
		return
	}
	definition.Fields[field.APIName] = field
}

func setFieldTypeAndDisplay(definition *ObjectDefinition, fieldName string, fieldType FieldType, displayType string) {
	if definition == nil {
		return
	}
	resolved, ok := ResolveFieldName(*definition, "", fieldName)
	if !ok {
		return
	}
	field := definition.Fields[resolved]
	field.Type = fieldType
	field.DisplayType = displayType
	definition.Fields[resolved] = field
}

func ensureReferenceShape(definition *ObjectDefinition, fieldName string, referenceTo []string, relationshipName string) {
	if definition == nil {
		return
	}
	resolved, ok := ResolveFieldName(*definition, "", fieldName)
	if !ok {
		ensureField(definition, Field{APIName: fieldName, Type: FieldReference, ReferenceTo: referenceTo, RelationshipName: relationshipName})
		return
	}
	field := definition.Fields[resolved]
	if field.Type == "" || field.Type == FieldAny {
		field.Type = FieldReference
	}
	if len(field.ReferenceTo) == 0 {
		field.ReferenceTo = append([]string(nil), referenceTo...)
	} else {
		field.ReferenceTo = appendUniqueStringsFold(field.ReferenceTo, referenceTo...)
	}
	if field.RelationshipName == "" {
		field.RelationshipName = relationshipName
	}
	definition.Fields[resolved] = field
}

func removeField(definition *ObjectDefinition, fieldName string) {
	resolved, ok := ResolveFieldName(*definition, "", fieldName)
	if !ok {
		return
	}
	delete(definition.Fields, resolved)
}

func markFieldRequired(definition *ObjectDefinition, fieldName string) {
	resolved, ok := ResolveFieldName(*definition, "", fieldName)
	if !ok {
		return
	}
	field := definition.Fields[resolved]
	field.Required = true
	field.Nillable = BoolFlag(false)
	definition.Fields[resolved] = field
}

func allowGeneratedContentDocument(definition *ObjectDefinition) {
	markFieldOptional(definition, "ContentDocumentId")
}

func markFieldOptional(definition *ObjectDefinition, fieldName string) {
	resolved, ok := ResolveFieldName(*definition, "", fieldName)
	if !ok {
		return
	}
	field := definition.Fields[resolved]
	field.Required = false
	definition.Fields[resolved] = field
}

func markFieldCreateable(definition *ObjectDefinition, fieldName string) {
	resolved, ok := ResolveFieldName(*definition, "", fieldName)
	if !ok {
		return
	}
	field := definition.Fields[resolved]
	field.Createable = BoolFlag(true)
	definition.Fields[resolved] = field
}

func markFieldWriteable(definition *ObjectDefinition, fieldName string) {
	resolved, ok := ResolveFieldName(*definition, "", fieldName)
	if !ok {
		return
	}
	field := definition.Fields[resolved]
	field.Createable = BoolFlag(true)
	field.Updateable = BoolFlag(true)
	definition.Fields[resolved] = field
}

func ensureFieldDefault(definition *ObjectDefinition, fieldName string, defaultValue string) {
	resolved, ok := ResolveFieldName(*definition, "", fieldName)
	if !ok {
		return
	}
	field := definition.Fields[resolved]
	if field.DefaultValue == "" {
		field.DefaultValue = defaultValue
		field.DefaultValueFromMetadata = false
		definition.Fields[resolved] = field
	}
}

func setFieldDefault(definition *ObjectDefinition, fieldName string, defaultValue string) {
	resolved, ok := ResolveFieldName(*definition, "", fieldName)
	if !ok {
		return
	}
	field := definition.Fields[resolved]
	field.DefaultValue = defaultValue
	field.DefaultValueFromMetadata = false
	definition.Fields[resolved] = field
}

func ensureReferenceTarget(definition *ObjectDefinition, fieldName string, targetName string) {
	if field, ok := definition.Fields[fieldName]; ok {
		field.ReferenceTo = appendUniqueStringsFold(field.ReferenceTo, targetName)
		definition.Fields[fieldName] = field
	}
	for i := range definition.Relations {
		if stringsEqualFold(definition.Relations[i].Field, fieldName) {
			definition.Relations[i].ParentObjects = appendUniqueStringsFold(definition.Relations[i].ParentObjects, targetName)
		}
	}
}

func appendUniqueStringsFold(values []string, additions ...string) []string {
	// For small slices the linear scan dominates the work and avoids a map
	// allocation. The crossover from benchmarks against the large workspace
	// is in the high single digits; pick 8 conservatively.
	if len(values)+len(additions) <= 8 {
		for _, addition := range additions {
			if addition == "" {
				continue
			}
			found := false
			for _, value := range values {
				if stringsEqualFold(value, addition) {
					found = true
					break
				}
			}
			if !found {
				values = append(values, addition)
			}
		}
		return values
	}
	seen := foldSeenPool.Get().(*foldSeen)
	defer seen.release()
	for _, value := range values {
		seen.add(value)
	}
	for _, addition := range additions {
		if addition == "" {
			continue
		}
		if !seen.add(addition) {
			continue
		}
		values = append(values, addition)
	}
	return values
}

// foldSeen is a reusable ASCII case-insensitive string set. Reusing the map
// avoids building and growing one per call; lookups of mixed-case strings use
// a scratch buffer, so only inserted mixed-case keys allocate.
type foldSeen struct {
	m   map[string]struct{}
	buf []byte
}

var foldSeenPool = sync.Pool{New: func() any {
	return &foldSeen{m: make(map[string]struct{}, 512)}
}}

// maxPooledFoldSeen bounds the map size kept in the pool.
const maxPooledFoldSeen = 8192

// add inserts s and reports whether it was absent.
func (f *foldSeen) add(s string) bool {
	key := s
	upper := false
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= 'A' && c <= 'Z' {
			upper = true
			break
		}
	}
	if upper {
		f.buf = append(f.buf[:0], s...)
		for i, c := range f.buf {
			if c >= 'A' && c <= 'Z' {
				f.buf[i] = c + 'a' - 'A'
			}
		}
		if _, ok := f.m[string(f.buf)]; ok {
			return false
		}
		key = string(f.buf)
	} else if _, ok := f.m[key]; ok {
		return false
	}
	f.m[key] = struct{}{}
	return true
}

func (f *foldSeen) release() {
	if len(f.m) > maxPooledFoldSeen {
		return
	}
	clear(f.m)
	foldSeenPool.Put(f)
}

// asciiFoldEqual reports asciiFoldKey(a) == asciiFoldKey(b) without
// allocating. It compares every byte, unlike stringsEqualFold, which steps
// through the string by rune.
func asciiFoldEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		l, r := a[i], b[i]
		if l >= 'A' && l <= 'Z' {
			l += 'a' - 'A'
		}
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		if l != r {
			return false
		}
	}
	return true
}

// asciiFoldKey returns a lowercase ASCII fold of s without allocating when
// the input is already lowercase. Apex identifiers are ASCII, so this is
// both correct and cheaper than strings.ToLower in the common case.
func asciiFoldKey(s string) string {
	needsFold := false
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= 'A' && c <= 'Z' {
			needsFold = true
			break
		}
	}
	if !needsFold {
		return s
	}
	buf := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		buf[i] = c
	}
	return string(buf)
}

const standardFieldFilterWords = 256

// A catalog pass can probe hundreds of absent fields. Scan directly for the
// first few misses before paying to hash the whole definition.
// A set bit only means "possible": the live resolver decides folded matches.
type standardFieldLookup struct {
	bits    [standardFieldFilterWords]uint64
	misses  uint8
	indexed bool
}

func (l *standardFieldLookup) resolve(definition *ObjectDefinition, name string) (string, bool) {
	if strings.EqualFold(name, "Id") || strings.Contains(name, "__") {
		// Id is implicit. Custom names can resolve through namespaces or a
		// compound field even when no key folds to the requested name.
		return ResolveFieldName(*definition, "", name)
	}
	if _, ok := definition.Fields[name]; ok {
		return name, true
	}
	if !l.indexed {
		const missesBeforeFilter = 3
		if l.misses < missesBeforeFilter {
			// Only ordinary names reach this path. With an empty namespace,
			// the requested, prefixed and stripped names are identical.
			for field := range definition.Fields {
				if strings.EqualFold(field, name) {
					return field, true
				}
			}
			l.misses++
			return "", false
		}
		l.indexed = true
		for field := range definition.Fields {
			l.inserted(field)
		}
	}
	word, mask := standardFieldFilterBit(name)
	if l.bits[word]&mask == 0 {
		return "", false
	}
	return ResolveFieldName(*definition, "", name)
}

// Hash the same simple-fold representatives as FoldKey, without
// allocating a string for each field. Collisions only cause an extra scan.
func standardFieldFilterBit(name string) (uint32, uint64) {
	hash := uint32(2166136261)
	for _, r := range name {
		switch {
		case 'a' <= r && r <= 'z':
			r -= 'a' - 'A'
		case r >= utf8.RuneSelf:
			r = smallestFoldRune(r)
		}
		hash = (hash ^ uint32(r)) * 16777619
	}
	return (hash >> 6) % standardFieldFilterWords, uint64(1) << (hash % 64)
}

// Ordinary names cannot fold to a key containing "__". Deleted keys may
// leave a bit set because the live resolver verifies every possible match.
func (l *standardFieldLookup) inserted(name string) {
	if l.indexed && !strings.Contains(name, "__") {
		word, mask := standardFieldFilterBit(name)
		l.bits[word] |= mask
	}
}

func mergeStandardFields(definition *ObjectDefinition, fields map[string]Field) {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	var lookup standardFieldLookup
	for _, name := range names {
		field := fields[name]
		field.RestrictedPicklistFromCatalog = field.RestrictedPicklist
		if existingName, ok := lookup.resolve(definition, field.APIName); ok {
			existing := definition.Fields[existingName]
			enrichStandardField(&existing, field)
			definition.Fields[existingName] = existing
			continue
		}
		definition.Fields[field.APIName] = cloneField(field)
		lookup.inserted(field.APIName)
	}
}

func enrichStandardField(existing *Field, field Field) {
	if existing.APIName == "" {
		existing.APIName = field.APIName
	}
	if existing.Label == "" || (field.RestrictedPicklist && existing.Label == field.APIName) {
		existing.Label = field.Label
	}
	if existing.DisplayType == "" || strings.EqualFold(existing.DisplayType, "ANY") {
		existing.DisplayType = field.DisplayType
		// The broad catalog represents multiselects with a PICKLIST storage
		// type. An existing single-select declaration keeps its cardinality.
		if existing.Type == FieldPicklist && strings.EqualFold(field.DisplayType, string(FieldMultiPicklist)) {
			existing.DisplayType = string(FieldPicklist)
		}
	}
	if existing.Type == "" || existing.Type == FieldAny {
		existing.Type = field.Type
	}
	if strings.EqualFold(field.APIName, "PersonDoNotCall") && field.Type == FieldBoolean {
		existing.Type = field.Type
	}
	if existing.Length == 0 {
		existing.Length = field.Length
	}
	if existing.Precision == 0 {
		existing.Precision = field.Precision
	}
	if existing.Scale == 0 {
		existing.Scale = field.Scale
	}
	if existing.Formula == "" {
		existing.Formula = field.Formula
	}
	if existing.DefaultValue == "" {
		existing.DefaultValue = field.DefaultValue
		existing.DefaultValueFromMetadata = field.DefaultValueFromMetadata
	}
	if existing.CompoundFieldName == "" {
		existing.CompoundFieldName = field.CompoundFieldName
	}
	if existing.DisplayFormat == "" {
		existing.DisplayFormat = field.DisplayFormat
	}
	if existing.SummarizedField == "" {
		existing.SummarizedField = field.SummarizedField
	}
	if existing.SummaryForeignKey == "" {
		existing.SummaryForeignKey = field.SummaryForeignKey
	}
	if existing.SummaryOperation == "" {
		existing.SummaryOperation = field.SummaryOperation
	}
	if len(existing.SummaryFilterItems) == 0 && len(field.SummaryFilterItems) != 0 {
		existing.SummaryFilterItems = append([]SummaryFilterItem(nil), field.SummaryFilterItems...)
	}
	if (len(existing.FilteredLookupInfo.ControllingFields) == 0 && len(field.FilteredLookupInfo.ControllingFields) != 0) || (len(existing.FilteredLookupInfo.FilterItems) == 0 && len(field.FilteredLookupInfo.FilterItems) != 0) {
		existing.FilteredLookupInfo = cloneFilteredLookupInfo(field.FilteredLookupInfo)
	}
	if field.AutoNumber {
		existing.AutoNumber = true
	}
	if field.ExternalID {
		existing.ExternalID = true
	}
	if field.Unique {
		existing.Unique = true
	}
	if field.Encrypted {
		existing.Encrypted = true
	}
	if field.CaseSensitive {
		existing.CaseSensitive = true
	}
	if field.RestrictedPicklist && !existing.RestrictedPicklist {
		existing.RestrictedPicklist = true
		existing.RestrictedPicklistFromCatalog = true
	}
	if field.IDLookup {
		existing.IDLookup = true
	}
	if field.NamePointing {
		existing.NamePointing = true
	}
	if field.Required {
		existing.Required = true
	}
	if existing.Nillable == nil {
		existing.Nillable = cloneBoolFlag(field.Nillable)
	}
	if existing.DefaultedOnCreate == nil {
		existing.DefaultedOnCreate = cloneBoolFlag(field.DefaultedOnCreate)
	}
	if existing.Accessible == nil {
		existing.Accessible = cloneBoolFlag(field.Accessible)
	}
	if existing.Createable == nil {
		existing.Createable = cloneBoolFlag(field.Createable)
	}
	if existing.Updateable == nil {
		existing.Updateable = cloneBoolFlag(field.Updateable)
	}
	if existing.Filterable == nil {
		existing.Filterable = cloneBoolFlag(field.Filterable)
	}
	if existing.Groupable == nil {
		existing.Groupable = cloneBoolFlag(field.Groupable)
	}
	if existing.Sortable == nil {
		existing.Sortable = cloneBoolFlag(field.Sortable)
	}
	if existing.Aggregatable == nil {
		existing.Aggregatable = cloneBoolFlag(field.Aggregatable)
	}
	if existing.Permissionable == nil {
		existing.Permissionable = cloneBoolFlag(field.Permissionable)
	}
	if existing.DeprecatedAndHidden == nil {
		existing.DeprecatedAndHidden = cloneBoolFlag(field.DeprecatedAndHidden)
	}
	if existing.ChildRelationshipName == "" {
		existing.ChildRelationshipName = field.ChildRelationshipName
	}
	if existing.RelationshipName == "" {
		existing.RelationshipName = field.RelationshipName
	}
	if len(existing.ReferenceTo) == 0 && len(field.ReferenceTo) != 0 {
		existing.ReferenceTo = append([]string(nil), field.ReferenceTo...)
	} else if len(field.ReferenceTo) != 0 {
		existing.ReferenceTo = mergeStandardReferenceTargets(existing.ReferenceTo, field.ReferenceTo)
	}
	if !existing.PicklistValuesConfigured && len(existing.PicklistValues) == 0 && len(field.PicklistValues) != 0 {
		existing.PicklistValues = append([]PicklistValue(nil), field.PicklistValues...)
	}
}

// mergeStandardReferenceTargets returns a fresh slice holding standard followed
// by every non-empty element of existing that is not fold-equal to an element
// already present (first occurrence wins). The result never aliases either
// input.
//
// Callers repeat this merge for the same object with existing already equal to
// (or a subset of) standard. That case is decided by comparing in place,
// without the per-call map appendUniqueStringsFold builds for long lists.
func mergeStandardReferenceTargets(existing, standard []string) []string {
	if len(existing) == 0 {
		return append([]string(nil), standard...)
	}
	// Room for every existing element avoids regrowing when the merge adds
	// most of them.
	merged := append(make([]string, 0, len(standard)+len(existing)), standard...)
	if len(standard)+len(existing) <= 8 {
		// appendUniqueStringsFold compares with stringsEqualFold on this
		// path and allocates nothing beyond the appended elements.
		return appendUniqueStringsFold(merged, existing...)
	}
	const maxSlowLookups = 16
	var extras []string
	slow := 0
	hint := 0
	for _, value := range existing {
		if value == "" {
			continue
		}
		at := -1
		// In-order input hits at the hint.
		for i := hint; i < len(standard); i++ {
			if asciiFoldEqual(standard[i], value) {
				at = i
				break
			}
		}
		if at < 0 {
			for i := 0; i < hint; i++ {
				if asciiFoldEqual(standard[i], value) {
					at = i
					break
				}
			}
		}
		if at >= 0 {
			if at != hint {
				slow++
			}
			hint = at + 1
			if slow > maxSlowLookups {
				return appendUniqueStringsFold(merged, existing...)
			}
			continue
		}
		slow++
		if slow > maxSlowLookups {
			return appendUniqueStringsFold(merged, existing...)
		}
		duplicate := false
		for _, extra := range extras {
			if asciiFoldEqual(extra, value) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			extras = append(extras, value)
		}
	}
	return append(merged, extras...)
}

func mergeStandardRelationships(definition *ObjectDefinition, relationships []Relationship) {
	for _, relationship := range relationships {
		if relationship.Field == "" {
			continue
		}
		found := false
		for i, existing := range definition.Relations {
			if sameStandardRelationship(existing, relationship) {
				definition.Relations[i].ParentObjects = mergeStandardReferenceTargets(definition.Relations[i].ParentObjects, relationship.ParentObjects)
				if definition.Relations[i].ParentRelationship == "" && relationship.ParentRelationship != "" {
					definition.Relations[i].ParentRelationship = relationship.ParentRelationship
				}
				if definition.Relations[i].ChildRelationship == "" && relationship.ChildRelationship != "" {
					definition.Relations[i].ChildRelationship = relationship.ChildRelationship
				}
				if relationship.Polymorphic {
					definition.Relations[i].Polymorphic = true
				}
				found = true
				break
			}
		}
		if !found {
			definition.Relations = append(definition.Relations, cloneRelationship(relationship))
		}
	}
}

func cloneRelationship(relationship Relationship) Relationship {
	relationship.ParentObjects = append([]string(nil), relationship.ParentObjects...)
	relationship.JunctionIDListNames = append([]string(nil), relationship.JunctionIDListNames...)
	relationship.JunctionReferenceTo = append([]string(nil), relationship.JunctionReferenceTo...)
	return relationship
}

func sameStandardRelationship(left, right Relationship) bool {
	if !stringsEqualFold(left.Field, right.Field) {
		return false
	}
	if left.ParentRelationship != "" && right.ParentRelationship != "" && !stringsEqualFold(left.ParentRelationship, right.ParentRelationship) {
		return false
	}
	if left.ChildRelationship != "" && right.ChildRelationship != "" && !stringsEqualFold(left.ChildRelationship, right.ChildRelationship) {
		return false
	}
	if (left.ChildRelationship == "") != (right.ChildRelationship == "") && len(left.ParentObjects) != 0 && len(right.ParentObjects) != 0 && !parentObjectsOverlap(left.ParentObjects, right.ParentObjects) {
		return false
	}
	return true
}

func parentObjectsOverlap(left, right []string) bool {
	for _, l := range left {
		for _, r := range right {
			if stringsEqualFold(l, r) {
				return true
			}
		}
	}
	return false
}

func mergeStandardRecordTypes(definition *ObjectDefinition, recordTypes []RecordTypeInfo) {
	for _, recordType := range recordTypes {
		if recordType.DeveloperName == "" {
			continue
		}
		found := false
		for _, existing := range definition.RecordTypes {
			if stringsEqualFold(existing.DeveloperName, recordType.DeveloperName) {
				found = true
				break
			}
		}
		if !found {
			definition.RecordTypes = append(definition.RecordTypes, cloneRecordTypeInfo(recordType))
		}
	}
}

func cloneRecordTypeInfo(recordType RecordTypeInfo) RecordTypeInfo {
	if recordType.PicklistDefaults != nil {
		picklistDefaults := recordType.PicklistDefaults
		recordType.PicklistDefaults = make(map[string]string, len(recordType.PicklistDefaults))
		for field, value := range picklistDefaults {
			recordType.PicklistDefaults[field] = value
		}
	}
	return recordType
}

func cloneField(field Field) Field {
	field.SummaryFilterItems = append([]SummaryFilterItem(nil), field.SummaryFilterItems...)
	field.FilteredLookupInfo = cloneFilteredLookupInfo(field.FilteredLookupInfo)
	field.Nillable = cloneBoolFlag(field.Nillable)
	field.DescribeCaseSensitive = cloneBoolFlag(field.DescribeCaseSensitive)
	field.DefaultedOnCreate = cloneBoolFlag(field.DefaultedOnCreate)
	field.Accessible = cloneBoolFlag(field.Accessible)
	field.Createable = cloneBoolFlag(field.Createable)
	field.Updateable = cloneBoolFlag(field.Updateable)
	field.Filterable = cloneBoolFlag(field.Filterable)
	field.Groupable = cloneBoolFlag(field.Groupable)
	field.Sortable = cloneBoolFlag(field.Sortable)
	field.Aggregatable = cloneBoolFlag(field.Aggregatable)
	field.Permissionable = cloneBoolFlag(field.Permissionable)
	field.DeprecatedAndHidden = cloneBoolFlag(field.DeprecatedAndHidden)
	field.RelationshipOrder = cloneIntFlag(field.RelationshipOrder)
	field.ReferenceTo = append([]string(nil), field.ReferenceTo...)
	field.PicklistValueSettings = clonePicklistSettings(field.PicklistValueSettings)
	field.PicklistValues = append([]PicklistValue(nil), field.PicklistValues...)
	return field
}

func cloneFilteredLookupInfo(value FilteredLookupInfo) FilteredLookupInfo {
	value.FilterItems = append([]LookupFilterItem(nil), value.FilterItems...)
	value.ControllingFields = append([]string(nil), value.ControllingFields...)
	return value
}

func cloneBoolFlag(flag *bool) *bool {
	if flag == nil {
		return nil
	}
	value := *flag
	return &value
}

func cloneIntFlag(flag *int) *int {
	if flag == nil {
		return nil
	}
	value := *flag
	return &value
}

// canonicalFeatureNames remembers canonicalFeatureName by spelling. Installing
// the standard objects asks for the same few features thousands of times. The
// spellings come from project files, so their number is limited.
var canonicalFeatureNames struct {
	names sync.Map
	count atomic.Int64
}

const canonicalFeatureNamesLimit = 4096

// rememberedFeatureName is canonicalFeatureName for the paths that ask for
// every object.
func rememberedFeatureName(feature string) string {
	if name, ok := canonicalFeatureNames.names.Load(feature); ok {
		return name.(string)
	}
	name := canonicalFeatureName(feature)
	if canonicalFeatureNames.count.Load() < canonicalFeatureNamesLimit {
		if _, loaded := canonicalFeatureNames.names.LoadOrStore(strings.Clone(feature), strings.Clone(name)); !loaded {
			canonicalFeatureNames.count.Add(1)
		}
	}
	return name
}

func canonicalFeatureName(feature string) string {
	if idx := strings.IndexByte(feature, ':'); idx >= 0 {
		feature = feature[:idx]
	}
	switch {
	case stringsEqualFold(feature, "PersonAccounts"):
		return "PersonAccounts"
	case stringsEqualFold(feature, "MultiCurrency"):
		return "MultiCurrency"
	case stringsEqualFold(feature, "Quotes"):
		return "Quotes"
	case stringsEqualFold(feature, "OrdersEnabled"):
		return "OrdersEnabled"
	case stringsEqualFold(feature, "OrderManagement"):
		return "OrderManagement"
	case stringsEqualFold(feature, "FieldService"):
		return "FieldService"
	case stringsEqualFold(feature, "OrderManagementEnabled"):
		return "OrderManagementEnabled"
	case stringsEqualFold(feature, "B2BCommerce"):
		return "B2BCommerce"
	case stringsEqualFold(feature, "CommerceEnabled"):
		return "CommerceEnabled"
	case stringsEqualFold(feature, "Territory2"):
		return "Territory2"
	case stringsEqualFold(feature, "AccountTeams"):
		return "AccountTeams"
	case stringsEqualFold(feature, "Forecasts"):
		return "Forecasts"
	case stringsEqualFold(feature, "OpportunityTeam"):
		return "OpportunityTeam"
	case stringsEqualFold(feature, "OpportunitySplits"):
		return "OpportunitySplits"
	case stringsEqualFold(feature, "OmniChannel"):
		return "OmniChannel"
	case stringsEqualFold(feature, "Surveys"):
		return "Surveys"
	case stringsEqualFold(feature, "CampaignInfluence2Enabled"):
		return "CampaignInfluence2Enabled"
	case stringsEqualFold(feature, "KnowledgeEnabled"):
		return "KnowledgeEnabled"
	case stringsEqualFold(feature, "NetworksEnabled"):
		return "NetworksEnabled"
	case stringsEqualFold(feature, "Sites"):
		return "Sites"
	case stringsEqualFold(feature, "Communities") || stringsEqualFold(feature, "FlowSites"):
		return "Communities"
	case stringsEqualFold(feature, "StateAndCountryPicklist"):
		return "StateAndCountryPicklist"
	case stringsEqualFold(feature, "ContactsToMultipleAccounts"):
		return "ContactsToMultipleAccounts"
	case stringsEqualFold(feature, "PlatformCache") || stringsEqualFold(feature, "ProviderFreePlatformCache"):
		return "PlatformCache"
	case stringsEqualFold(feature, "EnableSetPasswordInApi"):
		return "EnableSetPasswordInApi"
	case stringsEqualFold(feature, "AddCustomApps"):
		return "AddCustomApps"
	case stringsEqualFold(feature, "AnalyticsAdminPerms"):
		return "AnalyticsAdminPerms"
	case hasPrefixFoldASCII(feature, "healthcloud"):
		return "HealthCloud"
	case stringsEqualFold(feature, "LiveMessageEnabled"):
		return "LiveMessageEnabled"
	case stringsEqualFold(feature, "LightningExperience"):
		return "LightningExperience"
	case stringsEqualFold(feature, "LiveMessage"):
		return "LiveMessage"
	case stringsEqualFold(feature, "Chatter"):
		return "Chatter"
	case stringsEqualFold(feature, "Fundraising"):
		return "Fundraising"
	case stringsEqualFold(feature, "FundraisingEnabled"):
		return "FundraisingEnabled"
	case stringsEqualFold(feature, "DocGen"):
		return "DocGen"
	case stringsEqualFold(feature, "EinsteinVisits"):
		return "EinsteinVisits"
	case stringsEqualFold(feature, "PublicSectorAccess"):
		return "PublicSectorAccess"
	default:
		return feature
	}
}

// hasPrefixFoldASCII reports whether value starts with the ASCII prefix under
// ASCII case folding, without lower-casing the whole value. No rune outside
// ASCII lower-cases to a letter of the prefixes used here, so the answer
// matches strings.HasPrefix(strings.ToLower(value), prefix).
func hasPrefixFoldASCII(value, prefix string) bool {
	return len(value) >= len(prefix) && stringsEqualFold(value[:len(prefix)], prefix)
}

func hasCanonicalFeature(features []string, want string) bool {
	for _, feature := range features {
		if rememberedFeatureName(feature) == want {
			return true
		}
	}
	return false
}

func stringsEqualFold(left, right string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		l, r := left[i], right[i]
		if l >= 'A' && l <= 'Z' {
			l += 'a' - 'A'
		}
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		if l != r {
			return false
		}
	}
	return true
}

func stringsHasSuffixFold(value, suffix string) bool {
	if len(value) < len(suffix) {
		return false
	}
	return stringsEqualFold(value[len(value)-len(suffix):], suffix)
}

func ensureStandardRelationship(definition *ObjectDefinition, field Field) {
	relationshipName := ParentRelationshipName(field)
	if relationshipName == "" || len(field.ReferenceTo) == 0 {
		return
	}
	matchingFields := 0
	for _, relation := range definition.Relations {
		if stringsEqualFold(relation.Field, field.APIName) {
			matchingFields++
		}
	}
	childRelationshipName := ChildRelationshipName(field)
	if matchingFields > 1 && childRelationshipName == "" {
		return
	}
	for i, relation := range definition.Relations {
		if stringsEqualFold(relation.Field, field.APIName) {
			if childRelationshipName != "" && relation.ChildRelationship != "" && !stringsEqualFold(relation.ChildRelationship, childRelationshipName) {
				continue
			}
			definition.Relations[i].ParentRelationship = relationshipName
			definition.Relations[i].ParentObjects = mergeStandardReferenceTargets(definition.Relations[i].ParentObjects, field.ReferenceTo)
			if definition.Relations[i].ChildRelationship == "" && childRelationshipName != "" {
				definition.Relations[i].ChildRelationship = childRelationshipName
			}
			return
		}
		if stringsEqualFold(relation.ParentRelationship, relationshipName) {
			if definition.Relations[i].ChildRelationship == "" && childRelationshipName != "" {
				definition.Relations[i].ChildRelationship = childRelationshipName
			}
			return
		}
	}
	definition.Relations = append(definition.Relations, Relationship{
		Field:              field.APIName,
		ParentObjects:      append([]string(nil), field.ReferenceTo...),
		ParentRelationship: relationshipName,
		ChildRelationship:  childRelationshipName,
		Polymorphic:        len(field.ReferenceTo) > 1,
	})
}

func ParentRelationshipName(field Field) string {
	switch {
	case stringsHasSuffixFold(field.APIName, "__c"):
		return field.APIName[:len(field.APIName)-len("__c")] + "__r"
	case field.RelationshipName != "":
		return field.RelationshipName
	case stringsHasSuffixFold(field.APIName, "Id"):
		return field.APIName[:len(field.APIName)-len("Id")]
	default:
		return ""
	}
}

func ChildRelationshipName(field Field) string {
	if field.ChildRelationshipName != "" {
		return field.ChildRelationshipName
	}
	if stringsHasSuffixFold(field.APIName, "__c") && field.RelationshipName != "" && !stringsHasSuffixFold(field.RelationshipName, "__r") {
		return field.RelationshipName + "__r"
	}
	return ""
}

// StandardObjectOmitsAuditField reports an audit field that the captured native
// describe of a standard object does not carry, so generic audit defaults must
// not add it. The NetworkMember describe has no last-modified pair.
func StandardObjectOmitsAuditField(objectName, fieldName string) bool {
	if !stringsEqualFold(objectName, "NetworkMember") {
		return false
	}
	return stringsEqualFold(fieldName, "LastModifiedDate") || stringsEqualFold(fieldName, "LastModifiedById")
}
