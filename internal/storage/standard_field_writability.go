package storage

import (
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

// StandardFieldAssignmentRequiresEmptyID records standard fields whose Apex
// setter rejects an ID-bearing receiver, including a synthetic or sparse ID.
// This is an assignment contract, separate from DML create/update permissions.
func StandardFieldAssignmentRequiresEmptyID(objectName, fieldName string) bool {
	return strings.EqualFold(objectName, "PricebookEntry") && strings.EqualFold(fieldName, "Pricebook2Id")
}

// AccountShareContactFieldReadOnly identifies the child access field whose
// value is inherited from the Account grant under parent-controlled Contacts.
// A Developer org uses this Contact sharing model by default.
func AccountShareContactFieldReadOnly(field, contactModel string) bool {
	return strings.EqualFold(field, "ContactAccessLevel") &&
		(contactModel == "" || strings.EqualFold(contactModel, "ControlledByParent"))
}

// StandardFieldAssignmentReadOnly combines retained accessor metadata with
// fields assignable when creating or updating a record. An insert-only field
// can still be assigned in Apex even when its stub omits a setter.
// Record identity remains assignable even though its describe flags are false.
func StandardFieldAssignmentReadOnly(objectName, fieldName string) bool {
	if standardRTEMEventAssignable(objectName) || StandardFieldAssignmentRequiresNamedCode(objectName, fieldName) {
		return false
	}
	fields, known := standardSObjectStubReadOnlyFieldsFor(objectName)
	if !known {
		return false
	}
	found := false
	for _, name := range fields {
		if strings.EqualFold(name, fieldName) {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	definition, known := StandardObjectDefinition(objectName)
	if !known {
		return false
	}
	for name, field := range definition.Fields {
		if strings.EqualFold(name, fieldName) {
			return field.Type != FieldID && !FieldFlagValue(field.Createable, false) && !FieldFlagValue(field.Updateable, false)
		}
	}
	return false
}

// StandardFeatureEnabledFieldAssignmentReadOnly is the assignment rule for a
// field that a declared org feature switches on (Case.Division). It applies
// only to a known scratch shape that has the feature; an unknown shape keeps
// the earlier behavior.
func StandardFeatureEnabledFieldAssignmentReadOnly(objectName, fieldName string, features []string) bool {
	if StandardObjectUnsuppliedFieldRejected(objectName, fieldName, features) {
		return false
	}
	policy := standardFieldPolicyFor(objectName)
	if policy == nil || hasCanonicalFeature(features, project.UnspecifiedStandardFieldShape) {
		return false
	}
	field, enabled := standardFeatureEnabledField(objectName, fieldName)
	return enabled && field.Type != FieldID && !FieldFlagValue(field.Createable, false) && !FieldFlagValue(field.Updateable, false)
}

// standardFeatureEnabledField returns the generated catalog field that a
// feature switches on (surface file feature_enabled_fields). The baseline
// definition omits it, so writability follows the catalog facets.
func standardFeatureEnabledField(objectName, fieldName string) (Field, bool) {
	policy := standardFieldPolicyFor(objectName)
	if policy == nil {
		return Field{}, false
	}
	groups, ok := standardPolicyLookup(policy.featureEnabledFields, fieldName)
	if !ok || len(groups) == 0 {
		return Field{}, false
	}
	definition := ObjectDefinition{APIName: objectName, Fields: map[string]Field{}}
	EnsureStandardObjectFieldsForFeatures(&definition, groups[0])
	if name, found := ResolveFieldName(definition, "", fieldName); found {
		return definition.Fields[name], true
	}
	return Field{}, false
}

// StandardFeatureEnabledFieldDynamicPutReadOnly reports a field that an org
// feature switches on (Case.Division) and that describe marks neither
// createable nor updateable. A name-based put rejects it as not editable, but
// only once the org has the field, so callers check existence first.
func StandardFeatureEnabledFieldDynamicPutReadOnly(definition ObjectDefinition, fieldName string) bool {
	signature, applied := definition.Metadata[standardFieldsOverlayMarker]
	if !applied || featureSignatureHas(signature, project.UnspecifiedStandardFieldShape) {
		return false
	}
	field, enabled := standardFeatureEnabledField(definition.APIName, fieldName)
	return enabled && field.Type != FieldID && !FieldFlagValue(field.Createable, false) && !FieldFlagValue(field.Updateable, false)
}

// These setters compile in named Apex. Execute Anonymous applies a stricter
// compile-time check; named direct assignments fail at runtime from API 67.
func StandardFieldAssignmentRequiresNamedCode(objectName, fieldName string) bool {
	return strings.EqualFold(objectName, "AccountHistory") && strings.EqualFold(fieldName, "Field") ||
		strings.EqualFold(objectName, "EventLogFile") && strings.EqualFold(fieldName, "LogDate")
}

// SavedDynamicPutReadOnly reports fields whose dynamic put fails in named
// Apex from API 62 (apex_test_queue_insert/org.tsv:5-7). The captures cover
// typed and dynamic records, null values, SeeAllData, triggers, APIs 62 to 68
// and a saved class called from anonymous Apex
// (apex_test_queue_route_matrix/org.tsv:11-29). A put written directly in
// anonymous Apex and APIs before 62 are not captured.
func SavedDynamicPutReadOnly(objectName, fieldName string) bool {
	return strings.EqualFold(objectName, "ApexTestQueueItem") && strings.EqualFold(fieldName, "Status")
}

// A work step takes these lookups from its plan (cascade_undelete/org.tsv,
// 50.0, 62.0 and 68.0).
func workStepPlanLookup(fieldName string) bool {
	return strings.EqualFold(fieldName, "ParentRecordId") || strings.EqualFold(fieldName, "WorkOrderId") ||
		strings.EqualFold(fieldName, "WorkOrderLineItemId")
}

// Dynamic put rejects generated email domains and follows RTEM fields' describe
// permissions even though their Apex setters accept assignment. Record identity
// retains its ordinary rule.
func StandardFieldDynamicPutReadOnly(objectName, fieldName string) bool {
	if strings.EqualFold(objectName, "EmailServicesAddress") && strings.EqualFold(fieldName, "EmailDomainName") ||
		strings.EqualFold(objectName, "PermissionSetAssignment") && strings.EqualFold(fieldName, "IsActive") ||
		strings.EqualFold(objectName, "WorkStep") && workStepPlanLookup(fieldName) ||
		platformChildColumnGenerated(objectName, fieldName) {
		return true
	}
	if !standardRTEMEventAssignable(objectName) {
		return standardQuoteDerivedField(objectName, fieldName)
	}
	definition, known := StandardObjectDefinition(objectName)
	if !known {
		return false
	}
	name, known := ResolveFieldName(definition, "", fieldName)
	if !known {
		return false
	}
	field := definition.Fields[name]
	return field.Type != FieldID && !FieldFlagValue(field.Createable, false) && !FieldFlagValue(field.Updateable, false)
}

// rtemEventAssignableObjects are Real-Time Event Monitoring event and event
// store objects. Salesforce compiles Apex assignment to every field of these
// objects, including describe-read-only fields such as CreatedDate, at API 62
// and 67 (native deploy rows, 2026-10-18). Dynamic SObject.put stays read-only.
var rtemEventAssignableObjects = map[string]struct{}{
	"apianomalyeventstore": {}, "apievent": {}, "bulkapiresulteventstore": {},
	"credentialstuffingeventstore": {}, "fileeventstore": {},
	"guestuseranomalyeventstore": {}, "identityprovidereventstore": {},
	"identityverificationevent": {}, "lightningurievent": {},
	"listviewevent": {}, "loginanomalyeventstore": {}, "loginasevent": {},
	"loginevent": {}, "logoutevent": {}, "permissionsetevent": {}, "permissionseteventstore": {},
	"reportanomalyeventstore": {}, "reportevent": {},
	"sessionhijackingeventstore": {}, "universalanomalyeventstore": {},
	"urievent": {},
}

func standardRTEMEventAssignable(objectName string) bool {
	_, ok := rtemEventAssignableObjects[strings.ToLower(strings.TrimSpace(objectName))]
	return ok
}

// Quote and QuoteLineItem derived totals are neither createable nor updateable.
// The quote_totals_followup rows capture dynamic put rejecting Quote.GrandTotal
// and QuoteLineItem.Subtotal with "is not editable"; the other derived fields
// share the same describe flags.
func standardQuoteDerivedField(objectName, fieldName string) bool {
	derived := map[string][]string{"quote": {"GrandTotal", "Discount"}, "quotelineitem": {"Subtotal", "TotalPrice", "ListPrice"}}[strings.ToLower(objectName)]
	listed := false
	for _, name := range derived {
		listed = listed || strings.EqualFold(name, fieldName)
	}
	if !listed {
		return false
	}
	definition, known := StandardObjectDefinition(objectName)
	if !known {
		return false
	}
	for name, field := range definition.Fields {
		if strings.EqualFold(name, fieldName) {
			return field.Type != FieldID && !FieldFlagValue(field.Createable, true) && !FieldFlagValue(field.Updateable, true)
		}
	}
	return false
}
