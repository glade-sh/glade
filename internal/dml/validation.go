package dml

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

var singleLineTextReplacer = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")

func (e *Engine) object(name string) (storage.ObjectState, string, error) {
	objectName, ok := storage.ResolveObjectName(*e.Org, name)
	if !ok {
		if !isSyntheticCustomDMLObject(name) {
			return storage.ObjectState{}, "", fmt.Errorf("dml: unknown object %s", name)
		}
		objectName = name
		storage.EnsureStandardObject(e.Org, objectName)
		if prefix := e.Org.Objects[objectName].Definition.KeyPrefix; prefix != "" {
			e.IDs.Prefixes[objectName] = prefix
		}
	}
	object := e.Org.Objects[objectName]
	// R183: generated defaults must use refreshed persisted field facets,
	// rather than relying on the VM's separately prepared describe definition.
	if storage.RefreshStandardObjectFieldOverlay(&object.Definition) {
		e.Org.Objects[objectName] = object
		e.Org.ClearRuntimeSchemaStamp()
	}
	if object.Records == nil {
		object.SetRecords(make(map[storage.ID]storage.Record))
	}
	return object, objectName, nil
}

func canonicalizeRecord(namespace string, definition storage.ObjectDefinition, objectName string, record storage.Record) (storage.Record, error) {
	record.Object = objectName
	fields := make(map[string]storage.Value, len(record.Fields))
	for field, value := range record.Fields {
		if isSystemOwnerField(field) {
			if ownerID := idFromStorageValue(value); ownerID != "" {
				record.System.OwnerID = ownerID
			}
			continue
		}
		if shouldStripDMLRelationshipField(definition, namespace, field, value) {
			continue
		}
		canonical, ok := storage.ResolveFieldName(definition, namespace, field)
		if !ok {
			fields[field] = value
			continue
		}
		if _, exists := fields[canonical]; exists && canonical != field {
			return storage.Record{}, fmt.Errorf("dml: duplicate field alias %s.%s", objectName, field)
		}
		normalized := normalizeStoredFieldValue(definition.Fields[canonical], value)
		if value.Kind == storage.ValueString && normalized.Kind == storage.ValueString && record.KeepsDefaultedLineBreak(canonical) && strings.ContainsAny(value.String, "\r\n") {
			normalized = value
		}
		if normalized.Kind == storage.ValueNull {
			if record.ExplicitNulls == nil {
				record.ExplicitNulls = make(map[string]bool)
			}
			record.ExplicitNulls[canonical] = true
			continue
		}
		fields[canonical] = normalized
	}
	record.Fields = fields
	nulls := make(map[string]bool, len(record.ExplicitNulls))
	for field, value := range record.ExplicitNulls {
		if isDMLRelationshipPseudoField(definition, namespace, field) {
			continue
		}
		canonical, ok := storage.ResolveFieldName(definition, namespace, field)
		if !ok {
			nulls[field] = value
			continue
		}
		nulls[canonical] = value
	}
	record.ExplicitNulls = nulls
	NormalizeEmailFields(definition, namespace, &record)
	return record, nil
}

func normalizeStoredFieldValue(field storage.Field, value storage.Value) storage.Value {
	// Every reader finds one form for each field type.
	value, _ = storage.FieldForm(field, value)
	if value.Kind != storage.ValueString {
		return value
	}
	if emptyOptionalMultiPicklistSelection(field, value) {
		return storage.NullValue()
	}
	if strings.EqualFold(field.DisplayType, "RICHTEXTAREA") {
		value.String = sanitizeRichText(value.String)
		return value
	}
	if field.Type == storage.FieldString {
		// An empty text area or long text area is stored as null (org capture
		// sobject_empty_string_fields, API 62 and 67). Only the exact empty string
		// is established; whitespace-only shapes keep their existing handling.
		if value.String == "" {
			switch strings.ToUpper(strings.TrimSpace(field.DisplayType)) {
			case "TEXTAREA", "LONGTEXTAREA":
				return storage.NullValue()
			}
		}
		// Normalize the stored copy without rewriting the caller's SObject.
		value.String = strings.Trim(value.String, " ")
		if field.LongTextArea {
			// Owned named boundary observations at API 62/67/68 preserve the
			// caller and interior line breaks, but trim stored LF/CRLF edges.
			// Bare CR, leading CRLF and empty-only shapes remain unestablished.
			trimmed := strings.TrimLeft(value.String, "\n")
			for strings.HasSuffix(trimmed, "\n") {
				trimmed = strings.TrimSuffix(trimmed, "\n")
				trimmed = strings.TrimSuffix(trimmed, "\r")
			}
			if strings.Trim(trimmed, " ") != "" {
				value.String = trimmed
			}
		}
	}
	if !isSingleLineTextField(field) {
		return value
	}
	if strings.ContainsAny(value.String, "\r\n") {
		value.String = singleLineTextReplacer.Replace(value.String)
	}
	if value.String == "" {
		return storage.NullValue()
	}
	if field.Type == storage.FieldPicklist {
		if canonical, ok := canonicalPicklistValue(field, value.String); ok {
			value.String = canonical
		}
	}
	return value
}

func emptyOptionalMultiPicklistSelection(field storage.Field, value storage.Value) bool {
	return field.Type == storage.FieldMultiPicklist && !field.Required && !field.RestrictedPicklist &&
		value.Kind == storage.ValueString && value.String != "" && strings.Trim(value.String, ";") == ""
}

func canonicalPicklistValue(field storage.Field, value string) (string, bool) {
	for _, picklistValue := range field.PicklistValues {
		if picklistValue.Value != "" && strings.EqualFold(picklistValue.Value, value) {
			return picklistValue.Value, true
		}
	}
	return "", false
}

func isSingleLineTextField(field storage.Field) bool {
	if field.Type != storage.FieldString && field.Type != storage.FieldPicklist {
		return false
	}
	switch strings.ToUpper(strings.TrimSpace(field.DisplayType)) {
	case "TEXTAREA", "LONGTEXTAREA", "RICHTEXTAREA":
		return false
	default:
		return true
	}
}

func (e *Engine) validateFieldsForOperation(definition storage.ObjectDefinition, record storage.Record, existing []storage.Record, originalFields map[string]storage.Value) error {
	namespace, wording := e.Org.Namespace, numberRefusalLong
	if e.Options.ShortNumberRefusal {
		wording = numberRefusalShort
	}
	if err := validateCustomAddressComponents(definition, namespace, record, existing); err != nil {
		return err
	}
	for field := range record.Fields {
		if field == "Id" {
			continue
		}
		canonical, ok := storage.ResolveFieldName(definition, namespace, field)
		if !ok {
			if len(existing) == 0 && storage.StandardObjectInsertInputFieldAllowed(definition.APIName, field) {
				continue
			}
			if shouldStripDMLRelationshipField(definition, namespace, field, record.Fields[field]) {
				continue
			}
			if allowSyntheticCustomDMLField(definition, field) || sourceNamedAccountTier(definition, field) {
				continue
			}
			if err := personAccountFeatureFieldError(definition, record.Object, field); err != nil {
				return err
			}
			return fmt.Errorf("dml: unknown field %s.%s", record.Object, field)
		}
		if isCalculatedOrSummaryField(definition.Fields[canonical]) {
			return dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{canonical}, "dml: field %s.%s is not writeable", record.Object, canonical)
		}
		if e.refusesNumber(definition.Fields[canonical], len(existing) == 0) {
			if err := validateNumberField(canonical, definition.Fields[canonical], record.Fields[field], wording); err != nil {
				return err
			}
		}
		if err := validateDateTimeFieldRange(canonical, definition.Fields[canonical], record.Fields[field]); err != nil {
			return err
		}
		if strings.EqualFold(definition.Fields[canonical].DisplayType, "EMAIL") && capturedInvalidEmailShape(record.Fields[field]) && originalEmailValueUnchanged(definition, namespace, canonical, record.Fields[field], originalFields) {
			if err := validateInsertEmailField(record.Object, canonical, definition.Fields[canonical], record.Fields[field]); err != nil {
				return err
			}
		}
		if err := validateEmailField(canonical, definition.Fields[canonical], record.Fields[field]); err != nil {
			return err
		}
		if isCustomAddressStateCode(definition, canonical) {
			continue
		}
		if keepsInactiveValue(canonical, definition.Fields[canonical], record.Fields[field], existing) {
			continue
		}
		if err := validateRestrictedPicklistField(&record, canonical, definition.Fields[canonical], record.Fields[field]); err != nil {
			var refused dmlError
			if inactivePicklistValue(definition.Fields[canonical], record.Fields[field]) && errors.As(err, &refused) {
				// NATIVE save_ends/org.tsv apex_old and fb_old istest 50.0 62.0: the
				// triggers of the other rows run, and once more in a partial save.
				refused.retryPartialTriggers = true
				return refused
			}
			return err
		}
		if err := validateDependentPicklistField(definition, namespace, record, existing, canonical, record.Fields[field]); err != nil {
			return err
		}
	}
	for field := range record.ExplicitNulls {
		canonical, ok := storage.ResolveFieldName(definition, namespace, field)
		if !ok {
			if len(existing) == 0 && storage.StandardObjectInsertInputFieldAllowed(definition.APIName, field) {
				continue
			}
			if isDMLRelationshipPseudoField(definition, namespace, field) {
				continue
			}
			if allowSyntheticCustomDMLField(definition, field) || sourceNamedAccountTier(definition, field) {
				continue
			}
			if err := personAccountFeatureFieldError(definition, record.Object, field); err != nil {
				return err
			}
			return fmt.Errorf("dml: unknown field %s.%s", record.Object, field)
		}
		if isCalculatedOrSummaryField(definition.Fields[canonical]) {
			return dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{canonical}, "dml: field %s.%s is not writeable", record.Object, canonical)
		}
		fieldDef := definition.Fields[canonical]
		// API 62/67 reject an explicit null for a non-nillable custom
		// checkbox with default true on insert; omission uses the default.
		// linked_checkbox_default_true/org.tsv:7,30.
		if len(existing) == 0 && record.HasExplicitNull(canonical) &&
			hasSuffixFold(definition.APIName, "__c") && !storage.IsCustomSettingDefinition(definition) &&
			hasSuffixFold(canonical, "__c") && fieldDef.Type == storage.FieldBoolean &&
			(fieldDef.Nillable != nil && !*fieldDef.Nillable || fieldDef.Nillable == nil && strings.EqualFold(fieldDef.DisplayType, "boolean")) &&
			strings.EqualFold(strings.TrimSpace(fieldDef.DefaultValue), "true") {
			label := strings.TrimSpace(fieldDef.Label)
			if label == "" {
				label = canonical
			}
			return dmlErrorf("INVALID_TYPE_ON_FIELD_IN_RECORD", []string{canonical}, "%s: value not of required type: ", label)
		}
	}
	return nil
}

// sourceNamedAccountTier lets a save keep what typed code wrote to Account.Tier,
// as Glade 0.5.4 did. No row shows how Salesforce answers such code.
func sourceNamedAccountTier(definition storage.ObjectDefinition, field string) bool {
	return storage.StandardAccountTier(definition.APIName, field) && definition.Metadata[storage.SourceNamesAccountTier] != ""
}

func validateDependentPicklistField(definition storage.ObjectDefinition, namespace string, record storage.Record, existing []storage.Record, fieldName string, value storage.Value) error {
	field := definition.Fields[fieldName]
	if !strings.HasSuffix(strings.ToLower(fieldName), "__c") || !field.RestrictedPicklist || field.Type != storage.FieldPicklist ||
		strings.TrimSpace(field.PicklistController) == "" || len(field.PicklistValueSettings) == 0 || value.Kind != storage.ValueString || strings.TrimSpace(value.String) == "" {
		return nil
	}
	controllerName, known := storage.ResolveFieldName(definition, namespace, field.PicklistController)
	if !known || definition.Fields[controllerName].Type != storage.FieldPicklist {
		return nil
	}
	controller, supplied := record.GetField(controllerName)
	if record.HasExplicitNull(controllerName) {
		controller = storage.NullValue()
	} else if !supplied && len(existing) > 0 {
		if existing[0].HasExplicitNull(controllerName) {
			controller = storage.NullValue()
		} else {
			controller, _ = existing[0].GetField(controllerName)
		}
	}
	if controller.Kind == storage.ValueString {
		for _, setting := range field.PicklistValueSettings {
			if !strings.EqualFold(setting.ValueName, value.String) {
				continue
			}
			for _, allowed := range setting.ControllingFieldValues {
				if strings.EqualFold(allowed, controller.String) {
					return nil
				}
			}
		}
	}
	return restrictedPicklistValueError(fieldName, value.String)
}

func validateRestrictedPicklistField(record *storage.Record, fieldName string, field storage.Field, value storage.Value) error {
	if field.RestrictedPicklist {
		if handled, err := validateCapturedUserLocale(record, fieldName, field, value); handled {
			return err
		}
	}
	if !field.RestrictedPicklist || (field.Type != storage.FieldPicklist && field.Type != storage.FieldMultiPicklist) {
		return nil
	}
	if field.RestrictedPicklistFromCatalog && storage.StandardPicklistCatalogValidationExcluded(record.Object, fieldName) {
		return nil
	}
	if value.Kind == storage.ValueNull {
		return nil
	}
	if value.Kind != storage.ValueString {
		return nil
	}
	if field.Type == storage.FieldMultiPicklist {
		for remaining := value.String; ; {
			part, rest, found := strings.Cut(remaining, ";")
			part = strings.TrimSpace(part)
			if part != "" && !restrictedPicklistValueAllowed(record.Object, fieldName, field, part) {
				if inactivePicklistValue(field, storage.StringValue(part)) {
					return restrictedPicklistValueError(fieldName, part)
				}
				return labeledRestrictedPicklistValueError(fieldName, field, part)
			}
			if !found {
				return nil
			}
			remaining = rest
		}
	}
	if strings.TrimSpace(value.String) == "" || restrictedPicklistValueAllowed(record.Object, fieldName, field, value.String) {
		return nil
	}
	if inactivePicklistValue(field, value) {
		// NATIVE save_ends/org.tsv apex_old, fa_old and wf_old istest 50.0 62.0, and
		// rest_old: an inactive value is refused without the label of the field.
		return restrictedPicklistValueError(fieldName, value.String)
	}
	return labeledRestrictedPicklistValueError(fieldName, field, value.String)
}

// liveChatEventTypes are the values of LiveChatTranscriptEvent.Type.
//
// NATIVE live_chat_event_types/org.tsv liveChatValues at API 50.0-68.0.
const liveChatEventTypes = "Transfer,ChatRequest,Enqueue,PushAssignment,DeclineManual,DeclineTimeout,CancelNoAgent,CancelNoQueue,Accept,LeaveAgent,LeaveVisitor,EndAgent,EndVisitor,ChoiceRoute,Other,TransferRequest,TransferCancelled,AlertCriticalWaitChat,ClearCriticalWaitChat,TransferDeclined,FileTransferRequested,FileCanceledAgent,FileCanceledChasitor,FileTransferSuccess,FileTransferFailure,TransferredToButton,TransferToButtonFailed,ConferenceRequest,ConferenceRequestCanceled,ConferenceRequestDeclined,OperatorJoinedConference,OperatorLeftConference,CancelBlocked,AgentBlocked,CancelVisitor,FlagRaised,FlagLoweredAgent,FlagLoweredSupervisor,SensitiveDataAgent,SensitiveDataVisitor,SensitiveDataSupervisor,ChasitorIdleTimeout,ChasitorIdleTimeoutWarningTriggered,ChasitorIdleTimeoutWarningCleared,FileTransferToChasitor,ChatbotEstablished,ChatbotNotEstablished,TransferredToSbrSkill,Unassigned,TransferredToQueue,TransferredToBot,ChatbotEndChat,ChatResumedAfterTransfer,TransferToQueueFailed,TransferToBotFailed,ChatbotEndedChatByAction,TransferToSbrSkillFailed,ConnectionTimeout,ConnectionWarning"

// liveChatStatuses are the values of LiveChatTranscript.Status with Live Agent
// on. A plain org refuses another value the same way.
//
// NATIVE live_chat_event_types/status.tsv at API 50.0-68.0.
const liveChatStatuses = "Missed,Completed,Dropped,Blocked,Waiting,InProgress"

// capturedPicklists are the restricted standard picklists whose values the
// catalog lacks.
var capturedPicklists = map[materializedDMLObject]struct{ field, values string }{
	liveChatEventObject:      {"Type", liveChatEventTypes},
	liveChatTranscriptObject: {"Status", liveChatStatuses},
}

// validateCapturedPicklist refuses a value of a captured picklist that is not
// in its list. No row covers code saved before API 50.
func (e *Engine) validateCapturedPicklist(definition storage.ObjectDefinition, record storage.Record) error {
	captured, ok := capturedPicklists[materializedDMLObject(definition.APIName)]
	if !ok || e.EarlierRefusalsOnly {
		return nil
	}
	for name, value := range record.Fields {
		canonical, ok := storage.ResolveFieldName(definition, e.Org.Namespace, name)
		if !ok || canonical != captured.field {
			continue
		}
		return validateRestrictedPicklistField(&record, canonical, withCapturedPicklist(definition.APIName, canonical, definition.Fields[canonical]), value)
	}
	return nil
}

// withCapturedPicklist gives a standard picklist the restricted values that the
// catalog lacks. Salesforce refuses another value before the rules of the
// object, such as the need for Live Agent.
func withCapturedPicklist(object, name string, field storage.Field) storage.Field {
	captured, ok := capturedPicklists[materializedDMLObject(object)]
	if !ok || name != captured.field {
		return field
	}
	field.Type, field.RestrictedPicklist, field.RestrictedPicklistFromCatalog = storage.FieldPicklist, true, false
	field.PicklistValues = nil
	for value := range strings.SplitSeq(captured.values, ",") {
		field.PicklistValues = append(field.PicklistValues, storage.PicklistValue{Value: value, Active: true})
	}
	return field
}

// labeledRestrictedPicklistValueError is the native message for a value
// outside a restricted picklist (custom_address_fields P15/P19).
func labeledRestrictedPicklistValueError(fieldName string, field storage.Field, value string) error {
	label := strings.TrimSpace(field.Label)
	if label == "" {
		label = fieldName
	}
	return dmlErrorf("INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST", []string{fieldName}, "%s: bad value for restricted picklist field: %s", label, value)
}

func restrictedPicklistValueAllowed(objectName, fieldName string, field storage.Field, value string) bool {
	for _, picklistValue := range field.PicklistValues {
		if picklistValue.Active && picklistValue.Value != "" && strings.EqualFold(picklistValue.Value, value) {
			return true
		}
	}
	// project-valuesets/org.tsv rows 2-5 capture a deployed OrderStatus set
	// whose describe omits Draft while DML still accepts it.
	return field.RestrictedPicklistFromCatalog && field.StandardValueSetApplied &&
		strings.EqualFold(objectName, "Order") && strings.EqualFold(fieldName, "Status") && strings.EqualFold(value, "Draft")
}

// restrictedPicklistValueError is the native message for a dependent
// picklist value that its controlling value does not allow. Native names no
// field label here, unlike the out-of-list message (custom_address_fields
// followup R04 against R05, R06, R22).
func restrictedPicklistValueError(fieldName, value string) error {
	return dmlErrorf("INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST", []string{fieldName}, "bad value for restricted picklist field: %s", value)
}

func shouldStripDMLRelationshipField(definition storage.ObjectDefinition, namespace, field string, value storage.Value) bool {
	if !isDMLRelationshipPseudoField(definition, namespace, field) {
		return false
	}
	if value.Kind == storage.ValueNull || value.Kind == storage.ValueList {
		return true
	}
	return dmlRelationshipPseudoFieldHasMetadata(definition, namespace, field)
}

func isDMLRelationshipPseudoField(definition storage.ObjectDefinition, namespace, field string) bool {
	field = strings.TrimSpace(field)
	if field == "" || strings.Contains(field, ".") {
		return false
	}
	if _, ok := storage.ResolveFieldName(definition, namespace, field); ok {
		return false
	}
	if dmlRelationshipPseudoFieldHasMetadata(definition, namespace, field) {
		return true
	}
	return false
}

func dmlRelationshipPseudoFieldHasMetadata(definition storage.ObjectDefinition, namespace, field string) bool {
	for _, relation := range definition.Relations {
		if dmlRelationshipNameMatches(namespace, relation.ParentRelationship, field) || dmlRelationshipNameMatches(namespace, relation.ChildRelationship, field) {
			return true
		}
	}
	for name, fieldDef := range definition.Fields {
		if fieldDef.Type != storage.FieldReference && len(fieldDef.ReferenceTo) == 0 {
			continue
		}
		apiName := fieldDef.APIName
		if apiName == "" {
			apiName = name
		}
		if dmlRelationshipNameMatches(namespace, fieldDef.RelationshipName, field) || dmlParentRelationshipNameMatches(namespace, apiName, field) {
			return true
		}
	}
	return false
}

func dmlParentRelationshipNameMatches(namespace, fieldName, relationshipName string) bool {
	fieldName = strings.TrimSpace(fieldName)
	if strings.HasSuffix(fieldName, "__c") {
		return dmlRelationshipNameMatches(namespace, strings.TrimSuffix(fieldName, "__c")+"__r", relationshipName)
	}
	if strings.HasSuffix(fieldName, "Id") && len(fieldName) > len("Id") {
		return dmlRelationshipNameMatches(namespace, strings.TrimSuffix(fieldName, "Id"), relationshipName)
	}
	return false
}

func dmlRelationshipNameMatches(namespace, canonical, candidate string) bool {
	canonical = strings.TrimSpace(canonical)
	candidate = strings.TrimSpace(candidate)
	if canonical == "" || candidate == "" {
		return false
	}
	return storage.MatchesAPIName(namespace, canonical, candidate)
}

func isSyntheticCustomDMLObject(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	return strings.HasSuffix(lower, "__c") || strings.HasSuffix(lower, "__e")
}

func allowSyntheticCustomDMLField(definition storage.ObjectDefinition, field string) bool {
	if !isSyntheticCustomDMLObject(definition.APIName) {
		return false
	}
	lower := strings.ToLower(strings.TrimSpace(field))
	return strings.HasSuffix(lower, "__c") || strings.HasSuffix(lower, "__pc") || strings.EqualFold(field, "Name")
}

func validateEmailField(fieldName string, field storage.Field, value storage.Value) error {
	if !strings.EqualFold(fieldName, "Email") && !strings.EqualFold(field.DisplayType, "EMAIL") {
		return nil
	}
	if InvalidEmailValue(value) {
		// NATIVE save_ends_values/org.tsv apex_mail istest 62.0.
		return invalidEmailError(fieldName, field, strings.TrimSpace(value.String))
	}
	return nil
}

func originalEmailValueUnchanged(definition storage.ObjectDefinition, namespace, fieldName string, value storage.Value, original map[string]storage.Value) bool {
	if original == nil || value.Kind != storage.ValueString || !strings.EqualFold(definition.Fields[fieldName].DisplayType, "EMAIL") {
		return false
	}
	for name, input := range original {
		canonical, ok := storage.ResolveFieldName(definition, namespace, name)
		if ok && canonical == fieldName && input.Kind == storage.ValueString && input.String == value.String {
			return true
		}
	}
	return false
}

func validateInsertEmailField(objectName, fieldName string, field storage.Field, value storage.Value) error {
	if !strings.EqualFold(field.DisplayType, "EMAIL") {
		return nil
	}
	if capturedInvalidEmailShape(value) {
		return invalidEmailError(fieldName, field, strings.TrimSpace(value.String))
	}
	return nil
}

// capturedInvalidEmailShape handles the independently observed insert shapes.
// Leave other email syntax to the existing validation path.
func capturedInvalidEmailShape(value storage.Value) bool {
	if value.Kind != storage.ValueString || strings.TrimSpace(value.String) != value.String || strings.Count(value.String, "@") != 1 {
		return false
	}
	parts := strings.SplitN(value.String, "@", 2)
	local, domain := parts[0], parts[1]
	asciiWord := func(s string) bool {
		if s == "" {
			return false
		}
		for _, c := range s {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
				return false
			}
		}
		return true
	}
	if strings.HasPrefix(local, "\"") && strings.HasSuffix(local, "\"") && strings.Count(local, "\"") == 2 {
		words := strings.Split(strings.Trim(local, "\""), " ")
		labels := strings.Split(domain, ".")
		return len(words) == 2 && asciiWord(words[0]) && asciiWord(words[1]) && len(labels) == 2 && asciiWord(labels[0]) && asciiWord(labels[1])
	}
	if !asciiWord(local) {
		return false
	}
	labels := strings.Split(domain, ".")
	return len(labels) == 3 && asciiWord(labels[0]) && ((asciiWord(labels[1]) && labels[2] == "") || (labels[1] == "" && asciiWord(labels[2])))
}

// InvalidEmailValue is the shared DML syntax predicate for a supplied email.
func InvalidEmailValue(value storage.Value) bool {
	if value.Kind != storage.ValueString || strings.TrimSpace(value.String) == "" {
		return false
	}
	text := strings.TrimSpace(value.String)
	at := strings.LastIndex(text, "@")
	return at <= 0 || at == len(text)-1 || !strings.Contains(text[at+1:], ".")
}

// CapturedTextLength gives a standard text field the length that the
// catalog lacks, so that a longer value is refused for its length before any
// rule of its object.
//
// NATIVE insert_related_records/org.tsv wo.inactiveLongSubject and
// longDescription, API 50.0-68.0.
// earlier is set for Apex saved before API 50, which keeps the 0.5.4 answer:
// no row has these limits there.
func CapturedTextLength(object, name string, field storage.Field, earlier bool) storage.Field {
	if earlier || field.Type != storage.FieldString || field.Length > 0 {
		return field
	}
	switch {
	case materializedDMLObject(object) == workOrderObject && name == "Subject":
		field.Length = 255
	case materializedDMLObject(object) == recommendationObject && name == "Description":
		field.Length, field.DisplayType = 255, "TEXTAREA"
	}
	return field
}

func (e Engine) applyStringLengthRules(definition storage.ObjectDefinition, record *storage.Record, utf16ExternalID, raw bool) error {
	if record == nil {
		return nil
	}
	for fieldName, value := range record.Fields {
		if value.Kind != storage.ValueString {
			continue
		}
		canonical, ok := storage.ResolveFieldName(definition, e.Org.Namespace, fieldName)
		if !ok {
			continue
		}
		field := definition.Fields[canonical]
		if definition.APIName == "WorkOrderLineItem" && canonical == "Description" && field.Type == storage.FieldString {
			// A sparse standard-object definition can omit the native textarea traits.
			field.Length = 32000
			field.DisplayType = "TEXTAREA"
		}
		field = CapturedTextLength(definition.APIName, canonical, field, e.EarlierRefusalsOnly)
		// Textarea length limits
		// apply independently of single-line whitespace normalization.
		textArea := field.Type == storage.FieldString && strings.EqualFold(strings.TrimSpace(field.DisplayType), "TEXTAREA")
		if textArea && field.Length <= 0 && hasSuffixFold(canonical, "__c") && !e.EarlierRefusalsOnly {
			// The metadata of a text area names no length. NATIVE save_ends_values/org.tsv
			// apex_area, fb_area, fa_area and wf_area istest 62.0.
			field.Length = 255
		}
		// NATIVE save_ends_values/org.tsv apex_lta, fb_lta, fa_lta and wf_lta istest 62.0. No
		// row has a long text area of a standard field, or a class before API 50.
		longText := field.LongTextArea && hasSuffixFold(canonical, "__c") && !strings.EqualFold(field.DisplayType, "RICHTEXTAREA") && !e.EarlierRefusalsOnly
		if field.Length <= 0 || (!isSingleLineTextField(field) && !textArea && !longText) {
			continue
		}
		// Keep the base width for ill-formed UTF-8. The selector, unique
		// index and persistence paths do not preserve lone surrogate units.
		if utf16ExternalID && field.ExternalID && isPlainTextWriteField(field) && utf8.ValidString(value.String) {
			// Only the pricebook precheck receives an unnormalized value.
			if raw {
				if !record.KeepsDefaultedLineBreak(canonical) || !strings.ContainsAny(value.String, "\r\n") {
					value = normalizeStoredFieldValue(field, value)
				}
				value.String = strings.Trim(value.String, textWriteTrimSet)
			}
			if prefix := apexTextPrefix(value.String, field.Length); prefix == value.String {
				continue
			} else if e.Options.AllowFieldTruncation {
				record.Fields[fieldName] = storage.StringValue(prefix)
				continue
			}
		} else if utf8.RuneCountInString(value.String) <= field.Length {
			continue
		} else if e.Options.AllowFieldTruncation {
			value.String = truncateRunes(value.String, field.Length)
			record.Fields[fieldName] = value
			continue
		}
		label := strings.TrimSpace(field.Label)
		if label == "" {
			label = canonical
		}
		return dmlErrorf("STRING_TOO_LONG", []string{canonical}, "%s: data value too large: %s (max length=%d)", label, value.String, field.Length)
	}
	return nil
}

// TruncatedTextValue cuts a value that is too long for its field, as
// allowFieldTruncation does: what storage trims goes first, so that the cut
// takes no character that would have fitted. A value that fits once trimmed
// stays as it is.
func TruncatedTextValue(field storage.Field, value storage.Value) (storage.Value, bool) {
	stored := normalizeStoredFieldValue(field, value)
	if stored.Kind != storage.ValueString || utf8.RuneCountInString(stored.String) <= field.Length {
		return value, false
	}
	stored.String = truncateRunes(stored.String, field.Length)
	return stored, true
}

// apexTextPrefix clips valid UTF-8 at its UTF-16 width and replaces a split pair.
func apexTextPrefix(text string, units int) string {
	for i, r := range text {
		if units == 0 {
			return text[:i]
		}
		if r > 0xffff {
			if units == 1 {
				return text[:i] + "\uFFFD"
			}
			units--
		}
		units--
	}
	return text
}

func truncateRunes(value string, length int) string {
	if length <= 0 {
		return ""
	}
	if utf8.RuneCountInString(value) <= length {
		return value
	}
	runes := []rune(value)
	return string(runes[:length])
}

func validateFieldWriteability(definition storage.ObjectDefinition, namespace string, record storage.Record, create bool) error {
	for field := range record.Fields {
		if err := validateFieldWriteabilityName(definition, namespace, record.Object, field, create); err != nil {
			return err
		}
	}
	for field := range record.ExplicitNulls {
		if err := validateFieldWriteabilityName(definition, namespace, record.Object, field, create); err != nil {
			return err
		}
	}
	return nil
}

func prepareFieldWriteabilityCheck(definition storage.ObjectDefinition, namespace string, record *storage.Record, supplied map[string]storage.Value, create bool) error {
	// A direct assignment derives its active state after validation. Its
	// describe default is false, which is also a possible explicit input.
	if definition.APIName == "PermissionSetAssignment" {
		input := storage.Record{Fields: supplied}
		if _, explicit := input.GetField("IsActive"); explicit || record.HasExplicitNull("IsActive") {
			if err := validateFieldWriteabilityName(definition, namespace, record.Object, "IsActive", create); err != nil {
				return err
			}
		}
	}
	for field, value := range record.Fields {
		canonical, ok := storage.ResolveFieldName(definition, namespace, field)
		if !ok {
			continue
		}
		fieldDef := definition.Fields[canonical]
		writeable := storage.FieldFlagValue(fieldDef.Updateable, true)
		if create {
			writeable = storage.FieldFlagValue(fieldDef.Createable, true)
		}
		if writeable || !storageFieldValueLooksImplicit(fieldDef, value) {
			continue
		}
		delete(record.Fields, field)
	}
	return nil
}

func storageFieldValueLooksImplicit(field storage.Field, value storage.Value) bool {
	if field.Type == storage.FieldString &&
		storage.FieldFlagValue(field.DefaultedOnCreate, false) &&
		!storage.FieldFlagValue(field.Createable, true) &&
		!storage.FieldFlagValue(field.Updateable, true) &&
		(strings.HasSuffix(strings.ToLower(field.APIName), "number") || field.AutoNumber) {
		return true
	}
	if storageValueIsDefaultZero(value) {
		return true
	}
	return storageValueMatchesDefault(field, value)
}

func storageValueMatchesDefault(field storage.Field, value storage.Value) bool {
	defaultValue := strings.TrimSpace(field.DefaultValue)
	if defaultValue == "" {
		return false
	}
	switch value.Kind {
	case storage.ValueString, storage.ValueID:
		actual := value.String
		if value.Kind == storage.ValueID {
			actual = string(value.ID)
		}
		return strings.EqualFold(actual, strings.Trim(defaultValue, `'"`))
	case storage.ValueBoolean:
		switch strings.ToLower(defaultValue) {
		case "true":
			return value.Boolean
		case "false":
			return !value.Boolean
		default:
			return false
		}
	case storage.ValueInteger:
		return strconv.FormatInt(value.Integer, 10) == defaultValue
	case storage.ValueDecimal:
		return value.Decimal == defaultValue
	default:
		return false
	}
}

func storageValueIsDefaultZero(value storage.Value) bool {
	switch value.Kind {
	case storage.ValueNull:
		return true
	case storage.ValueBoolean:
		return !value.Boolean
	case storage.ValueInteger:
		return value.Integer == 0
	case storage.ValueDecimal:
		return value.Decimal == "" || value.Decimal == "0" || value.Decimal == "0.0"
	case storage.ValueString:
		return value.String == ""
	default:
		return false
	}
}

func validateFieldWriteabilityName(definition storage.ObjectDefinition, namespace, objectName, field string, create bool) error {
	if field == "Id" {
		return nil
	}
	canonical, ok := storage.ResolveFieldName(definition, namespace, field)
	if !ok {
		return nil
	}
	fieldDef := definition.Fields[canonical]
	if isCalculatedOrSummaryField(fieldDef) {
		return dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{canonical}, "dml: field %s.%s is not writeable", objectName, canonical)
	}
	writeable := storage.FieldFlagValue(fieldDef.Updateable, true)
	if create {
		writeable = storage.FieldFlagValue(fieldDef.Createable, true)
	}
	if !writeable {
		if allowLocalWriteabilityOverride(definition, objectName, canonical, fieldDef, create) {
			return nil
		}
		return dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{canonical}, "dml: field %s.%s is not writeable", objectName, canonical)
	}
	return nil
}

func allowLocalWriteabilityOverride(definition storage.ObjectDefinition, objectName, field string, fieldDef storage.Field, create bool) bool {
	if allowSObjectWriteabilityOverride(objectName, field) {
		return true
	}
	if !create {
		return false
	}
	if allowLocalCreateRelationshipField(definition, objectName, field, fieldDef) {
		return true
	}
	if allowLocalCreateConfigurationField(definition, field, fieldDef) {
		return true
	}
	return false
}

func allowLocalCreateRelationshipField(definition storage.ObjectDefinition, objectName, field string, fieldDef storage.Field) bool {
	if fieldDef.Type != storage.FieldReference || isSystemManagedReadonlyField(field) {
		return false
	}
	if fieldDef.DefaultedOnCreate != nil && *fieldDef.DefaultedOnCreate {
		return false
	}
	if fieldDef.Required && isLocalCreateIdentityObject(definition) {
		return true
	}
	if isStandardSObjectCreateIdentityRelationship(objectName, field) {
		return true
	}
	if isLocalSetupConfigurationObject(definition) && hasSuffixFold(field, "id") {
		return true
	}
	return false
}

func isLocalCreateIdentityObject(definition storage.ObjectDefinition) bool {
	if isLocalSetupConfigurationObject(definition) {
		return true
	}
	requiredReferences := 0
	for _, field := range definition.Fields {
		if field.Required && field.Type == storage.FieldReference && field.RelationshipName != "" {
			requiredReferences++
		}
	}
	return requiredReferences >= 2
}

func allowLocalCreateConfigurationField(definition storage.ObjectDefinition, field string, fieldDef storage.Field) bool {
	if fieldDef.Type != storage.FieldString && fieldDef.Type != storage.FieldPicklist {
		return false
	}
	if fieldDef.Required {
		return true
	}
	if strings.EqualFold(field, "Type") && isLocalDeveloperNamedSetupObject(definition) {
		return true
	}
	return isLocalSetupConfigurationObject(definition) && hasSuffixFold(field, "type")
}

func isLocalDeveloperNamedSetupObject(definition storage.ObjectDefinition) bool {
	if _, ok := fieldByName(definition, "DeveloperName"); !ok {
		return false
	}
	if _, ok := fieldByName(definition, "RelatedId"); ok {
		return true
	}
	if _, ok := fieldByName(definition, "SetupEntityId"); ok {
		return true
	}
	return false
}

func isLocalSetupConfigurationObject(definition storage.ObjectDefinition) bool {
	if _, ok := fieldByName(definition, "ParentId"); !ok {
		return false
	}
	for _, name := range []string{"SObjectType", "Field", "SetupEntityId", "SetupEntityType"} {
		if _, ok := fieldByName(definition, name); ok {
			return true
		}
	}
	return false
}

func fieldByName(definition storage.ObjectDefinition, name string) (storage.Field, bool) {
	for fieldName, field := range definition.Fields {
		if strings.EqualFold(fieldName, name) {
			return field, true
		}
	}
	return storage.Field{}, false
}

func isSystemOwnerField(field string) bool {
	return strings.EqualFold(field, "OwnerId")
}

func isSystemManagedReadonlyField(field string) bool {
	switch strings.ToLower(field) {
	case "id", "isdeleted", "createddate", "createdbyid", "lastmodifieddate", "lastmodifiedbyid", "systemmodstamp", "lastvieweddate", "lastreferenceddate":
		return true
	default:
		return false
	}
}

func validateRequired(definition storage.ObjectDefinition, record storage.Record) error {
	return validateRequiredWithInsertDefaults(definition, record, nil, false)
}

const (
	announcementObject    materializedDMLObject = "Announcement"
	feedItemObject        materializedDMLObject = "FeedItem"
	liveChatVisitorObject materializedDMLObject = "LiveChatVisitor"
	scorecardObject       materializedDMLObject = "Scorecard"
	workTypeObject        materializedDMLObject = "WorkType"
)

func (e *Engine) validateRequiredInsert(definition storage.ObjectDefinition, record storage.Record, duplicateReportSet bool) error {
	// NATIVE default_writes/org.tsv:6,11,16,21 istest 50.0,62.0,67.0,68.0
	if materializedDMLObject(definition.APIName) == "Workload" && !e.EarlierRefusalsOnly {
		if err := missingStandardInsertFields(record, "Name", "StartDateTime", "EndDateTime"); err != nil {
			return err
		}
	}
	// NATIVE template_folders/org.tsv:2-5 istest 50.0,62.0,67.0,68.0
	if materializedDMLObject(definition.APIName) == "EmailTemplate" && !e.EarlierRefusalsOnly && missingInsertField(record, "FolderId") {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "invalid cross reference id")
	}
	if materializedDMLObject(definition.APIName) == feedItemObject && e.SavedApexTest &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(e.ApexSourceVersion) && e.Org.HasFeature(project.PlainDeveloperObjectShape) &&
		missingInsertField(record, "Body") {
		kind, _ := record.GetField("Type")
		if strings.EqualFold(kind.String, "TextPost") || kind.String == "" && missingInsertField(record, "LinkUrl") &&
			missingInsertField(record, "ContentData") && missingInsertField(record, "RelatedRecordId") {
			return missingStandardInsertFields(record, "Body")
		}
	}
	if strings.EqualFold(definition.APIName, "Knowledge__kav") {
		// An insert names the first missing column, an update all of them.
		// NATIVE internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1K13Un 50.0-62.0
		for _, field := range []string{"Title", "UrlName"} {
			if value, _ := record.GetField(field); requiredFieldValueIsBlank(definition.Fields[field], value) {
				return dmlErrorf("REQUIRED_FIELD_MISSING", []string{field}, "Required fields are missing: [%s]", field)
			}
		}
	}
	// A missing time slot still reports an invalid topic choice before
	// required fields. Valid work type groups use the normal required checks.
	if materializedDMLObject(definition.APIName) == appointmentTopicTimeSlotObject && missingInsertField(record, "TimeSlotId") {
		if err := e.validateFieldServiceRules(record, fieldServiceRules[appointmentTopicTimeSlotObject]); err != nil {
			return err
		}
	}
	// Service appointments require their parent independently of the
	// scheduling window. The dates may be omitted or explicitly null.
	if strings.EqualFold(definition.APIName, "ServiceAppointment") && missingInsertField(record, "ParentRecordId") {
		return dmlErrorf("REQUIRED_FIELD_MISSING", []string{"ParentRecordId"}, "Required fields are missing: [ParentRecordId]")
	}
	if strings.EqualFold(definition.APIName, "WorkOrderLineItem") && (e.SavedApexTest || e.ToolingExecuteAnonymous) &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(e.ApexSourceVersion) &&
		e.Org.HasFeature(project.PlainDeveloperObjectShape) && missingInsertField(record, "WorkOrderId") {
		return dmlErrorf("INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", nil, "insufficient access rights on cross-reference id")
	}
	if strings.EqualFold(definition.APIName, "ReturnOrderLineItem") {
		if missingInsertField(record, "ReturnOrderId") {
			return dmlErrorf("INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", nil, "insufficient access rights on cross-reference id")
		}
		if missingInsertField(record, "QuantityReturned") {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"QuantityReturned"}, "Quantity Returned is required")
		}
	}
	if strings.EqualFold(definition.APIName, "Shift") {
		var faults recordDMLErrors
		for _, field := range []string{"StartTime", "EndTime"} {
			if err := missingStandardInsertFields(record, field); err != nil {
				faults = append(faults, err)
			}
		}
		if len(faults) > 0 {
			return faults
		}
	}
	if strings.EqualFold(definition.APIName, "QuoteLineItem") {
		if err := e.validateQuoteLineItemInsert(record); err != nil {
			return err
		}
	}
	if strings.EqualFold(definition.APIName, string(scorecardObject)) {
		if err := missingStandardInsertFields(record, "Name"); err != nil {
			return err
		}
	}
	if strings.EqualFold(definition.APIName, string(workTypeObject)) {
		if record.HasExplicitNull("ShouldAutoCreateSvcAppt") {
			return dmlErrorf("INVALID_TYPE_ON_FIELD_IN_RECORD", []string{"ShouldAutoCreateSvcAppt"}, "Auto-Create Service Appointment: value not of required type: ")
		}
		if err := missingStandardInsertFields(record, "EstimatedDuration"); err != nil {
			return err
		}
	}
	if strings.EqualFold(definition.APIName, "WorkPlan") {
		if err := missingStandardInsertFields(record, "ParentRecordId"); err != nil {
			return err
		}
		if err := missingStandardInsertFields(record, "Name"); err != nil {
			return err
		}
	}
	if strings.EqualFold(definition.APIName, "MessagingEndUser") {
		if err := missingStandardInsertFields(record, "Name", "MessagingChannelId", "MessageType", "MessagingPlatformKey"); err != nil {
			return err
		}
	}
	if strings.EqualFold(definition.APIName, "MessagingSession") {
		version := e.SourceAPIVersion
		if version == "" {
			version = e.Org.APIVersion
		}
		fields := []string{"MessagingChannelId", "MessagingEndUserId"}
		if (apexversion.Range{Since: 50, Until: 69}).Allows(version) {
			fields = append(fields, "Status")
		}
		if err := missingStandardInsertFields(record, fields...); err != nil {
			return err
		}
	}
	// A gateway requires a provider even though describe marks it nullable.
	if definition.APIName == "PaymentGateway" {
		if err := e.validatePaymentGatewayInsert(record); err != nil {
			return err
		}
	}
	if definition.APIName == "FinanceTransaction" {
		if err := e.validateFinanceTransactionInsert(definition, record); err != nil {
			return err
		}
	}
	if definition.APIName == "EmailMessageRelation" && idFromStorageValue(record.Fields["EmailMessageId"]) == "" {
		return dmlErrorf("REQUIRED_FIELD_MISSING", []string{"EmailMessageId"}, "Required fields are missing: [EmailMessageId]")
	}
	if err := e.validateStandardInsertInputs(record, duplicateReportSet); err != nil {
		return err
	}
	// The captured empty and populated controls establish the precedence of
	// omitted Name and AccountId on Entitlement insertion. Explicit null and
	// other reference combinations remain on their existing paths.
	if strings.EqualFold(definition.APIName, "Entitlement") {
		name, hasName := record.GetField("Name")
		if !hasName && !record.HasExplicitNull("Name") {
			message := "You must enter a name for your entitlement."
			if e.FlowFaultInTest == nil || !e.FlowFaultInTest() {
				message += ": Entitlement Name"
			}
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"Name"}, "%s", message)
		}
		if hasName && name.Kind == storage.ValueString && name.String != "" {
			_, hasAccount := record.GetField("AccountId")
			if !hasAccount && !record.HasExplicitNull("AccountId") {
				return dmlErrorf("REQUIRED_FIELD_MISSING", []string{"AccountId"}, "Required fields are missing: [AccountId]")
			}
		}
	}
	// The captured Idea controls all omit CommunityId, including controls
	// that supply Title, Body and Status. Supplied or explicit-null values
	// keep their existing behavior until separately captured.
	if strings.EqualFold(definition.APIName, "Idea") {
		_, supplied := record.GetField("CommunityId")
		if !supplied && !record.HasExplicitNull("CommunityId") {
			return dmlErrorf("REQUIRED_FIELD_MISSING", []string{"CommunityId"}, "Required fields are missing: [CommunityId]")
		}
	}
	if err := e.validateLiveAgentInsert(record); err != nil {
		return err
	}
	if strings.EqualFold(definition.APIName, "MessagingChannel") && !e.Org.HasFeature("LiveMessageEnabled") {
		version, _ := apexversion.Major(e.Org.APIVersion)
		if version >= apexversion.MinSourceMajor && version <= 68 {
			return validateDisabledMessagingChannelInsert(definition, record)
		}
		return dmlErrorf("UNKNOWN_EXCEPTION", []string{"MessageType"}, "MessagingDisabled")
	}
	if err := e.validateRequiredPaymentFields(definition, record); err != nil {
		return err
	}
	// Saved Apex tests report the missing coverage or target before a missing
	// warranty term or product service campaign.
	if e.SavedApexTest {
		switch materializedDMLObject(definition.APIName) {
		case productWarrantyTermObject:
			if missingInsertField(record, "WarrantyTermId") && warrantyTermHasNoCoverage(e, record) {
				return missingWarrantyCoverageErrors()
			}
		case "ProductServiceCampaignItem":
			if err := e.validateCampaignItemTarget(record); err != nil {
				return err
			}
		}
	}
	if err := e.validateFilterCriteriaSource(record); err != nil {
		return err
	}
	if err := validateRequiredWithInsertDefaults(e.insertDefinitionAtAPI(definition), record, e.Org, e.Options.ApexMultirowInput); err != nil {
		return err
	}
	if definition.APIName == "WorkPlan" {
		return e.validateWorkPlanParent(record)
	}
	if !e.SavedApexTest && materializedDMLObject(definition.APIName) == "ProductServiceCampaignItem" {
		return e.validateCampaignItemTarget(record)
	}
	return nil
}

func (e *Engine) validateCampaignItemTarget(record storage.Record) error {
	if idFromStorageValue(record.Fields["AssetId"]) == "" &&
		idFromStorageValue(record.Fields["SerializedProductId"]) == "" &&
		idFromStorageValue(record.Fields["Product2Id"]) == "" {
		message := "Select an Asset, Serialized Product, or Product."
		allTargetsNull := record.HasExplicitNull("AssetId") && record.HasExplicitNull("SerializedProductId") && record.HasExplicitNull("Product2Id")
		if apexversion.AtLeast(e.ApexSourceVersion, 51) && (allTargetsNull || e.ApexSourceVersion != "62.0" && e.ApexSourceVersion != "67.0") {
			message = e.productIntegrityMessage(record, "AssetId", message)
		}
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"AssetId"}, "%s", message)
	}
	return nil
}

// Disabled channels validate the message kind and the queue ID's type before
// reporting MessagingDisabled. A correctly typed queue ID need not resolve.
func validateDisabledMessagingChannelInsert(definition storage.ObjectDefinition, record storage.Record) error {
	messageType, supplied := record.GetField("MessageType")
	if !supplied || messageType.Kind == storage.ValueNull {
		return dmlError{code: "UNKNOWN_EXCEPTION", message: "An unexpected error occurred", platformFault: true}
	}
	field, _ := fieldByName(definition, "MessageType")
	if _, known := storage.StandardPicklistValue(definition.APIName, "MessageType", messageType.String); !known &&
		!restrictedPicklistValueAllowed(definition.APIName, "MessageType", field, messageType.String) {
		return labeledRestrictedPicklistValueError("MessageType", field, messageType.String)
	}
	if queue, exists := record.GetField("TargetQueueId"); exists && queue.Kind != storage.ValueNull {
		id := idFromStorageValue(queue)
		if storage.ValidateID(id) != nil || !strings.HasPrefix(string(id), storage.StandardKeyPrefix("Group")) {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"TargetQueueId"}, "id value of incorrect type: %s", id)
		}
	}
	return dmlErrorf("UNKNOWN_EXCEPTION", []string{"MessageType"}, "MessagingDisabled")
}

func (e *Engine) validateWorkPlanParent(record storage.Record) error {
	parentID := idFromStorageValue(record.Fields["ParentRecordId"])
	if parentID == "" {
		return dmlErrorf("REQUIRED_FIELD_MISSING", []string{"ParentRecordId"}, "Required fields are missing: [ParentRecordId]")
	}
	_, line, lineParent := storage.LookupRecordByID(e.Org.Objects["WorkOrderLineItem"].Records, parentID)
	lineID := idFromStorageValue(record.Fields["WorkOrderLineItemId"])
	orderID := idFromStorageValue(record.Fields["WorkOrderId"])
	if lineID != "" && !lineParent {
		message := "Leave the Work Order Line Item field blank"
		if e.ToolingExecuteAnonymous {
			message += anonymousFieldServiceSuffix[message]
		}
		lineErr := dmlError{code: "FIELD_INTEGRITY_EXCEPTION", fields: []string{"WorkOrderLineItemId"}, message: message}
		// A work order parent with a different order also reports the order
		// link, first (R5G3-13).
		if _, parentOrder, isOrder := storage.LookupRecordByID(e.Org.Objects["WorkOrder"].Records, parentID); isOrder &&
			!parentOrder.System.IsDeleted && orderID != "" && !storage.IDsEqual(orderID, parentID) {
			orderMessage := "Select the same work order in the Parent Record and Work Order fields"
			if e.ToolingExecuteAnonymous {
				orderMessage += ": Work Order ID"
			}
			return dmlError{code: "FIELD_INTEGRITY_EXCEPTION", fields: []string{"WorkOrderId"}, message: orderMessage,
				additionalErrors: []Error{{StatusCode: lineErr.code, Message: lineErr.message, Fields: lineErr.fields}}}
		}
		return lineErr
	}
	if orderID == "" {
		return nil
	}
	parentOrderID := parentID
	if lineParent {
		value, _ := line.GetField("WorkOrderId")
		parentOrderID = idFromStorageValue(value)
	}
	matches := canonicalWorkOrderID(orderID) == canonicalWorkOrderID(parentOrderID)
	if _, exact := e.Org.Objects["WorkOrder"].Records[orderID]; !exact {
		// An alias that is not itself a stored key names the resolved parent
		// when it shares its prefix, instead of any other imported order.
		matches = storage.IDsEqual(orderID, parentOrderID)
	}
	if !matches {
		message := "Select the same work order in the Parent Record and Work Order fields"
		if e.ToolingExecuteAnonymous {
			message += ": Work Order ID"
		}
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"WorkOrderId"}, "%s", message)
	}
	return nil
}

// R5G2-17 captures the relationship between DataType and PicklistId.
func validateAttributeDefinitionPicklist(record storage.Record) error {
	if record.Object != "AttributeDefinition" {
		return nil
	}
	dataType, _ := record.GetField("DataType")
	picklist, _ := record.GetField("PicklistId")
	requiresPicklist := strings.EqualFold(dataType.String, "Picklist")
	hasPicklist := idFromStorageValue(picklist) != ""
	switch {
	case requiresPicklist && !hasPicklist:
		return dmlErrorf("INVALID_INPUT", []string{"PicklistId"}, "Select a picklist.")
	case !requiresPicklist && hasPicklist:
		return dmlErrorf("INVALID_INPUT", []string{"PicklistId"}, "Select a picklist only if you selected the picklist data type.")
	}
	return nil
}

// Two spellings of one native key compare equal, but distinct stored keys that
// share a 15-character prefix are different orders (imported fixtures only;
// native rejects the second with MALFORMED_ID).
func canonicalWorkOrderID(id storage.ID) storage.ID {
	if len(id) == 15 {
		return storage.ID(storage.ID18(string(id)))
	}
	return id
}

// Native Messaging insert captures report missing channel and conversation
// references before other requirements inferred from the standard schema.
var nativeRequiredInsertReferences = map[string][]string{
	"conversationentry": {"ConversationId"},
	"messagingenduser":  {"MessagingChannelId"},
	"messagingsession":  {"MessagingChannelId", "MessagingEndUserId"},
}

func missingStandardInsertFields(record storage.Record, fields ...string) error {
	var missing []string
	for _, field := range fields {
		if missingInsertField(record, field) {
			missing = append(missing, field)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return dmlErrorf("REQUIRED_FIELD_MISSING", missing, "Required fields are missing: [%s]", strings.Join(missing, ", "))
}

func missingInsertField(record storage.Record, name string) bool {
	value, present := record.GetField(name)
	return !present || value.Kind == storage.ValueNull || record.HasExplicitNull(name)
}

// insertDefinitionAtAPI drops the standard fields the calling API does not have
// yet, so an insert does not ask for them.
func (e *Engine) insertDefinitionAtAPI(definition storage.ObjectDefinition) storage.ObjectDefinition {
	later := storage.StandardFieldsAfterAPI(definition.APIName, e.Options.ApexSourceAPIVersion)
	if len(later) == 0 {
		return definition
	}
	definition.Fields = maps.Clone(definition.Fields)
	for _, name := range later {
		delete(definition.Fields, name)
	}
	return definition
}

func validateRequiredWithInsertDefaults(definition storage.ObjectDefinition, record storage.Record, insertOrg *storage.OrgState, multirow bool) error {
	inserting := insertOrg != nil
	var missing []string
	if inserting {
		for _, field := range nativeRequiredInsertReferences[strings.ToLower(definition.APIName)] {
			if value, _ := record.GetField(field); idFromStorageValue(value) == "" {
				missing = append(missing, field)
			}
		}
		if len(missing) > 0 {
			sortRequiredFields(definition, missing)
			return dmlErrorf("REQUIRED_FIELD_MISSING", missing, "%s", requiredFieldsMessage(definition, missing))
		}
	}
	for name, field := range definition.Fields {
		if !isDMLRequiredFieldForRecord(definition, name, field, record) {
			continue
		}
		if inserting && strings.EqualFold(name, "Name") && !storage.IsCustomSettingDefinition(definition) && customTextNameUsesRecordID(definition, record) {
			continue
		}
		if value, ok := record.GetField(name); ok {
			if requiredFieldValueIsBlankForObject(definition, name, field, value) {
				missing = append(missing, name)
			}
			continue
		}
		if record.HasExplicitNull(name) {
			if explicitNullCustomTextNameUsesRecordID(definition, record) && strings.EqualFold(name, "Name") {
				continue
			}
			missing = append(missing, name)
			continue
		}
		missing = append(missing, name)
	}
	if inserting {
		missing = appendMissingStandardStubInsertFields(insertOrg, definition, record, missing)
		if materializedDMLObject(definition.APIName) == accountPartnerObject && fieldServiceReference(record, "OpportunityId") != "" {
			// The opportunity supplies the account, and may have none.
			missing = slices.DeleteFunc(missing, func(name string) bool { return name == "AccountFromId" })
		}
	}
	missing = appendMissingListCustomSettingName(definition, record, missing)
	// R5G2-16 distinguishes omission from explicit null in multirow
	// insert and upsert-insert. Scalar calls name the field in both cases.
	const pricebookField = "PricebookEntryId"
	if inserting && definition.APIName == "OpportunityLineItem" &&
		(len(missing) == 0 || len(missing) == 1 && missing[0] == pricebookField) {
		_, supplied := record.GetField(pricebookField)
		explicitNull := record.HasExplicitNull(pricebookField)
		if explicitNull || !supplied && len(missing) == 1 {
			field := pricebookField
			if multirow && explicitNull {
				field = "unknown"
			}
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{field, "unknown"},
				"field integrity exception: %s, unknown (versions 3.0 and higher must specify pricebook entry id, others must specify product id)", field)
		}
	}
	if len(missing) > 0 {
		sortRequiredFields(definition, missing)
		return dmlErrorf("REQUIRED_FIELD_MISSING", missing, "%s", requiredFieldsMessage(definition, missing))
	}
	if inserting && strings.EqualFold(definition.APIName, "Asset") &&
		idFromStorageValue(record.Fields["AccountId"]) == "" && idFromStorageValue(record.Fields["ContactId"]) == "" {
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"AccountId", "ContactId"}, "Every asset needs an account, a contact, or both.")
	}
	return nil
}

func appendMissingStandardStubInsertFields(org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, missing []string) []string {
	var unscheduledAppointment bool
	if definition.APIName == "ServiceAppointment" {
		_, hasEarliestStart := record.GetField("EarliestStartTime")
		_, hasDueDate := record.GetField("DueDate")
		unscheduledAppointment = !hasEarliestStart && !hasDueDate &&
			!record.HasExplicitNull("EarliestStartTime") && !record.HasExplicitNull("DueDate")
		hasSchedulingWindow := hasEarliestStart && hasDueDate
		// Native captures require a parent for unscheduled inserts and complete
		// scheduling windows. Explicit-null parents also fail validation.
		if unscheduledAppointment || hasSchedulingWindow || record.HasExplicitNull("ParentRecordId") {
			parent, defined := storage.ResolveFieldName(definition, "", "ParentRecordId")
			if _, supplied := record.GetField(parent); defined && !supplied && !requiredFieldsContain(missing, parent) {
				missing = append(missing, parent)
			}
		}
	}
	storage.VisitStandardStubRequiredInsertFields(definition.APIName, func(name string) {
		name, present := storage.ResolveFieldName(definition, "", name)
		if !present || requiredFieldsContain(missing, name) {
			return
		}
		// The insert cross-reference check handles missing ObjectPermissions parents (OPV4, OPV7).
		if strings.EqualFold(definition.APIName, "ObjectPermissions") && strings.EqualFold(name, "ParentId") {
			return
		}
		field := definition.Fields[name]
		// Respect the runtime schema's explicit facets. The existing required
		// pass already checked fields carrying their own requirement.
		// Ownership lives in Record.System and defaults after this check.
		if field.Required || isSystemOwnerField(name) || !storage.FieldFlagValue(field.Createable, true) ||
			storage.FieldFlagValue(field.Nillable, false) || storage.FieldFlagValue(field.DefaultedOnCreate, false) ||
			field.DefaultValue != "" || field.AutoNumber || isCalculatedOrSummaryField(field) {
			return
		}
		// appointment-null-windows captures show a supplied parent succeeds
		// with any omitted, null or partial scheduling window.
		if definition.APIName == "ServiceAppointment" && (name == "EarliestStartTime" || name == "DueDate") {
			return
		}
		// A quote line can identify its product through a price book entry
		// when the caller omits Product2Id.
		if definition.APIName == "QuoteLineItem" && name == "Product2Id" && insertFieldOmitted(record, name) {
			entryID := idFromStorageValue(record.Fields["PricebookEntryId"])
			if _, entry, found := storage.LookupRecordByID(org.Objects["PricebookEntry"].Records, entryID); found && !entry.System.IsDeleted {
				return
			}
		}
		// Omitted checkboxes have an implicit false on insert.
		if field.Type == storage.FieldBoolean && !record.HasExplicitNull(name) {
			return
		}
		if value, ok := record.GetField(name); !ok || requiredFieldValueIsBlankForObject(definition, name, field, value) {
			missing = append(missing, name)
		}
	})
	return missing
}

func insertFieldOmitted(record storage.Record, name string) bool {
	_, supplied := record.GetField(name)
	return !supplied && !record.HasExplicitNull(name)
}

// Preserve the canonical explicit-null-only contract for incomplete schemas.
func explicitNullCustomTextNameUsesRecordID(definition storage.ObjectDefinition, record storage.Record) bool {
	if !record.HasExplicitNull("Name") || !hasSuffixFold(definition.APIName, "__c") {
		return false
	}
	field, ok := fieldByName(definition, "Name")
	return ok && field.Type == storage.FieldString && !field.AutoNumber
}

// N001-N003/N009-N011: extend insert defaults only for an explicitly declared
// text NameField. An object's spelling does not establish that metadata.
func customTextNameUsesRecordID(definition storage.ObjectDefinition, record storage.Record) bool {
	if explicitNullCustomTextNameUsesRecordID(definition, record) {
		return true
	}
	if !strings.EqualFold(definition.Metadata["nameFieldType"], "Text") || storage.IsCustomSettingDefinition(definition) {
		return false
	}
	field, ok := fieldByName(definition, "Name")
	if !ok || field.Type != storage.FieldString || field.AutoNumber {
		return false
	}
	value, present := record.GetField("Name")
	return !present || record.HasExplicitNull("Name") || value.Kind == storage.ValueNull || value.Kind == storage.ValueString && value.String == ""
}

// final is the merged record; it classifies a Person Account update whose
// input omits IsPersonAccount.
func (e *Engine) validateRequiredUpdate(definition storage.ObjectDefinition, record, final storage.Record) error {
	if err := validateStandardInputRequirement(definition.APIName, final, &record); err != nil {
		return err
	}
	var missing []string
	for name, field := range definition.Fields {
		// R5G3-19 rejects clearing a saved return quantity as a missing
		// required field, even when the loaded definition marks it optional.
		requiredReturnQuantity := definition.APIName == "ReturnOrderLineItem" && name == "QuantityReturned" && e.productValidationSavedRoute()
		if !requiredReturnQuantity && !isDMLRequiredFieldForRecord(definition, name, field, final) {
			continue
		}
		if value, ok := record.GetField(name); ok {
			if requiredFieldValueIsBlankForObject(definition, name, field, value) {
				missing = append(missing, name)
			}
			continue
		}
		if record.HasExplicitNull(name) {
			if allowRequiredUpdateExplicitNull(definition, field, name) {
				continue
			}
			missing = append(missing, name)
		}
	}
	missing = appendUpdatedMissingListCustomSettingName(definition, record, missing)
	if len(missing) > 0 {
		sortRequiredFields(definition, missing)
		return dmlErrorf("REQUIRED_FIELD_MISSING", missing, "%s", requiredFieldsMessage(definition, missing))
	}
	return nil
}

func appendMissingListCustomSettingName(definition storage.ObjectDefinition, record storage.Record, missing []string) []string {
	if !isListCustomSettingDefinition(definition) || requiredFieldsContain(missing, "Name") {
		return missing
	}
	if value, ok := record.GetField("Name"); ok {
		if requiredFieldValueIsBlank(storage.Field{APIName: "Name", Type: storage.FieldString}, value) {
			return append(missing, "Name")
		}
		return missing
	}
	if record.HasExplicitNull("Name") {
		return append(missing, "Name")
	}
	return append(missing, "Name")
}

func appendUpdatedMissingListCustomSettingName(definition storage.ObjectDefinition, record storage.Record, missing []string) []string {
	if !isListCustomSettingDefinition(definition) || requiredFieldsContain(missing, "Name") {
		return missing
	}
	if value, ok := record.GetField("Name"); ok && requiredFieldValueIsBlank(storage.Field{APIName: "Name", Type: storage.FieldString}, value) {
		return append(missing, "Name")
	}
	if record.HasExplicitNull("Name") {
		return append(missing, "Name")
	}
	return missing
}

func isListCustomSettingDefinition(definition storage.ObjectDefinition) bool {
	return storage.IsCustomSettingDefinition(definition) &&
		strings.EqualFold(definition.Metadata["customSettingsType"], "List")
}

func requiredFieldsContain(fields []string, want string) bool {
	for _, field := range fields {
		if strings.EqualFold(field, want) {
			return true
		}
	}
	return false
}

func requiredFieldValueIsBlank(field storage.Field, value storage.Value) bool {
	switch field.Type {
	case storage.FieldString:
		return strings.TrimSpace(value.String) == ""
	case storage.FieldBlob:
		return value.Kind == storage.ValueBlob && value.String == ""
	default:
		return false
	}
}

func requiredFieldValueIsBlankForObject(definition storage.ObjectDefinition, fieldName string, field storage.Field, value storage.Value) bool {
	// Salesforce accepts an explicitly supplied empty Blob for Attachment.Body.
	// The field is required to be present, but zero-length content is a valid
	// attachment body. Keep the stricter empty-Blob rule for other objects,
	// including ContentVersion.VersionData.
	if strings.EqualFold(definition.APIName, "Attachment") && strings.EqualFold(fieldName, "Body") && value.Kind == storage.ValueBlob {
		return false
	}
	return requiredFieldValueIsBlank(field, value)
}

func requiredFieldsMessage(definition storage.ObjectDefinition, missing []string) string {
	if len(missing) == 1 && strings.EqualFold(missing[0], "Name") {
		// Apex Database.Error uses the API field name for the standard Account
		// required-name failure. Keep the label-based wording for other object
		// surfaces, which may expose a user-facing field label instead.
		if strings.EqualFold(definition.APIName, "Account") || materializedDMLObject(definition.APIName) == "RecordsetFilterCriteria" {
			return fmt.Sprintf("Required fields are missing: [%s]", strings.Join(missing, ", "))
		}
		if field, ok := fieldByName(definition, "Name"); ok {
			label := strings.TrimSpace(field.Label)
			if label != "" && !strings.EqualFold(label, "Name") {
				return fmt.Sprintf("%s is required", label)
			}
		}
	}
	return fmt.Sprintf("Required fields are missing: [%s]", strings.Join(missing, ", "))
}

// sortRequiredFields orders a REQUIRED_FIELD_MISSING list. LastName, Company
// and Name lead; other standard fields follow the object's describe sequence
// (Opportunity reports Name, StageName, CloseDate; dml_envelope_insert rows);
// remaining fields are alphabetical.
func sortRequiredFields(definition storage.ObjectDefinition, fields []string) {
	positions := standardRequiredFieldPositions(definition.APIName, fields)
	sort.SliceStable(fields, func(i, j int) bool {
		left, right := requiredFieldOrder(fields[i]), requiredFieldOrder(fields[j])
		if left != right {
			return left < right
		}
		li, lok := positions[strings.ToLower(fields[i])]
		ri, rok := positions[strings.ToLower(fields[j])]
		if lok != rok {
			return lok
		}
		if lok && li != ri {
			return li < ri
		}
		return strings.ToLower(fields[i]) < strings.ToLower(fields[j])
	})
}

func standardRequiredFieldPositions(objectName string, fields []string) map[string]int {
	if len(fields) < 2 || strings.HasSuffix(objectName, "__c") {
		return nil
	}
	wanted := make(map[string]bool, len(fields))
	for _, field := range fields {
		wanted[strings.ToLower(field)] = true
	}
	positions := map[string]int{}
	index := 0
	if !storage.VisitStandardFields(objectName, func(name string) {
		if key := strings.ToLower(name); wanted[key] {
			if _, seen := positions[key]; !seen {
				positions[key] = index
			}
		}
		index++
	}) {
		return nil
	}
	return positions
}

func requiredFieldOrder(field string) int {
	switch strings.ToLower(strings.TrimSpace(field)) {
	case "lastname":
		return 0
	case "company":
		return 1
	case "name":
		return 2
	default:
		return 10
	}
}

// A required Contact custom field mirrored onto Account (__pc) is required on
// Person Account records only. Native rows: person_account_pc_required_formula
// biz_insert, pa_no_pc_insert and pa_pc_insert.
func isDMLRequiredFieldForRecord(definition storage.ObjectDefinition, name string, field storage.Field, record storage.Record) bool {
	if definition.APIName == "ServiceResource" && name == "RelatedRecordId" {
		resourceType, _ := record.GetField("ResourceType")
		if resourceType.String == "C" && fieldServiceReference(record, "ServiceCrewId") != "" {
			return false
		}
	}
	if !isDMLRequiredField(definition, name, field) {
		return false
	}
	if strings.EqualFold(definition.APIName, "Account") && (hasSuffixFold(name, "__pc") || hasSuffixFold(field.APIName, "__pc")) {
		return isPersonAccountRecord(record)
	}
	if materializedDMLObject(definition.APIName) == serviceResourceObject && name == "RelatedRecordId" {
		resourceType, _ := record.GetField("ResourceType")
		return resourceType.String != "C" || fieldServiceReference(record, "ServiceCrewId") == ""
	}
	return true
}

// IsRequiredField reports a field that insert validation requires a value for.
func IsRequiredField(definition storage.ObjectDefinition, name string, field storage.Field) bool {
	return isDMLRequiredField(definition, name, field)
}

func isDMLRequiredField(definition storage.ObjectDefinition, name string, field storage.Field) bool {
	if field.Required || fieldServiceRequiredFields[materializedDMLObject(definition.APIName)] == name {
		return true
	}
	// Insert defaults supply omitted permission checkboxes before validation.
	// Preserve the existing explicit-null validation for this non-nullable
	// catalog shape without marking it as a caller-required schema input.
	if strings.EqualFold(definition.APIName, "PermissionSet") && strings.HasPrefix(field.APIName, "Permissions") && field.Type == storage.FieldBoolean &&
		field.Nillable != nil && !*field.Nillable && field.Createable != nil && *field.Createable &&
		field.DefaultedOnCreate != nil && !*field.DefaultedOnCreate && field.DefaultValue == "" {
		return true
	}
	return storage.IsCustomSettingDefinition(definition) &&
		strings.EqualFold(definition.Metadata["customSettingsType"], "List") &&
		(strings.EqualFold(name, "Name") || strings.EqualFold(field.APIName, "Name"))
}

func allowRequiredUpdateExplicitNull(definition storage.ObjectDefinition, field storage.Field, fieldName string) bool {
	if field.Type != storage.FieldString {
		return false
	}
	if !strings.EqualFold(fieldName, "Name") && !strings.EqualFold(field.APIName, "Name") {
		return false
	}
	return hasSuffixFold(definition.APIName, "__c")
}

func stripReadOnlyUpdateFields(definition storage.ObjectDefinition, namespace string, record *storage.Record) {
	if record == nil {
		return
	}
	for field := range record.Fields {
		canonical, ok := storage.ResolveFieldName(definition, namespace, field)
		if !ok {
			continue
		}
		fieldDef := definition.Fields[canonical]
		if !isCalculatedOrSummaryField(fieldDef) {
			continue
		}
		delete(record.Fields, field)
	}
}

func explicitNullsFromFieldValues(record storage.Record) map[string]bool {
	if len(record.Fields) == 0 {
		return nil
	}
	out := make(map[string]bool)
	for field, value := range record.Fields {
		if value.Kind == storage.ValueNull {
			out[field] = true
		}
	}
	return out
}

// sameRecordID tells whether two Ids name one record: an Id of 15 characters is
// also its form of 18. An upsert can repeat a fixed master in either form.
//
// NATIVE collection_parent_and_flow_text/bulk2.tsv upsertOld.CpDet__c.*
func sameRecordID(left, right storage.Value) bool {
	id := idFromStorageValue(left)
	return id != "" && storage.IDsEqual(id, idFromStorageValue(right))
}

func stripUnchangedNonUpdateableFields(definition storage.ObjectDefinition, namespace string, record *storage.Record, existing storage.Record, nullsFromFields map[string]bool) {
	if record == nil {
		return
	}
	for field, value := range record.Fields {
		canonical, ok := storage.ResolveFieldName(definition, namespace, field)
		if !ok {
			continue
		}
		fieldDef := definition.Fields[canonical]
		if !isCalculatedOrSummaryField(fieldDef) && storage.FieldFlagValue(fieldDef.Updateable, true) {
			continue
		}
		if isCalculatedOrSummaryField(fieldDef) && (fieldDef.Type == storage.FieldSummary || strings.TrimSpace(fieldDef.Formula) != "") {
			delete(record.Fields, field)
			continue
		}
		existingValue, ok := existing.GetField(canonical)
		if !ok {
			existingValue, ok = existingSystemFieldValue(existing, canonical)
		}
		if !ok && value.Kind == storage.ValueNull && !existing.HasExplicitNull(canonical) {
			delete(record.Fields, field)
			continue
		}
		if ok && (storage.FieldValuesEqual(fieldDef, value, existingValue) || fieldDef.MasterDetail && sameRecordID(value, existingValue)) {
			delete(record.Fields, field)
		}
	}
	for field := range record.ExplicitNulls {
		canonical, ok := storage.ResolveFieldName(definition, namespace, field)
		if !ok {
			continue
		}
		fieldDef := definition.Fields[canonical]
		if !isCalculatedOrSummaryField(fieldDef) && storage.FieldFlagValue(fieldDef.Updateable, true) {
			continue
		}
		if isCalculatedOrSummaryField(fieldDef) && (fieldDef.Type == storage.FieldSummary || strings.TrimSpace(fieldDef.Formula) != "") {
			delete(record.ExplicitNulls, field)
			continue
		}
		if canonical == "ClosedDate" && strings.EqualFold(definition.APIName, "Case") && existing.HasExplicitNull(canonical) {
			delete(record.ExplicitNulls, field) // Emptied when the case was opened again.
			continue
		}
		existingValue, ok := existing.GetField(canonical)
		if nullsFromFields[field] || nullsFromFields[canonical] {
			if (!ok && !existing.HasExplicitNull(canonical)) || (ok && existingValue.Kind == storage.ValueNull) {
				delete(record.ExplicitNulls, field)
			}
			continue
		}
		if ok && existingValue.Kind == storage.ValueNull {
			delete(record.ExplicitNulls, field)
		}
	}
}

func existingSystemFieldValue(record storage.Record, field string) (storage.Value, bool) {
	switch field {
	case "CreatedDate":
		if record.System.CreatedDate != "" {
			return storage.DateTimeValue(record.System.CreatedDate), true
		}
	case "CreatedById":
		if record.System.CreatedByID != "" {
			return storage.IDValue(record.System.CreatedByID), true
		}
	case "LastModifiedDate":
		if record.System.LastModifiedDate != "" {
			return storage.DateTimeValue(record.System.LastModifiedDate), true
		}
	case "LastModifiedById":
		if record.System.LastModifiedByID != "" {
			return storage.IDValue(record.System.LastModifiedByID), true
		}
	case "SystemModstamp":
		if record.System.SystemModstamp != "" {
			return storage.DateTimeValue(record.System.SystemModstamp), true
		}
	}
	return storage.Value{}, false
}

func (e *Engine) validateObjectID(definition storage.ObjectDefinition, record storage.Record) error {
	if record.ID == "" || definition.KeyPrefix == "" {
		return nil
	}
	if !strings.HasPrefix(string(record.ID), definition.KeyPrefix) {
		if e != nil && e.Org != nil {
			if objectName, ok := storage.ResolveObjectName(*e.Org, record.Object); ok {
				if object := e.Org.Objects[objectName]; object.Records != nil {
					if _, _, ok := storage.LookupRecordByID(object.Records, record.ID); ok {
						return nil
					}
				}
			}
		}
		return dmlErrorf("INVALID_FIELD", []string{"Id"}, "dml: id %s does not belong to %s", record.ID, record.Object)
	}
	return nil
}

func isGeneratedPlaceholderInsertID(id storage.ID) bool {
	if id == "" {
		return false
	}
	if strings.Contains(string(id), "#") {
		return true
	}
	return storage.ValidateID(id) != nil
}

// Pin a reference to its stored key before validation and insert-side effects
// can independently resolve it. A short reference may use a legacy suffix
// only when there is one candidate and neither native spelling is present.
func (e *Engine) resolveInsertReference(record *storage.Record, field string, targets ...string) bool {
	id := idFromStorageValue(record.Fields[field])
	if len(id) != 15 && len(id) != 18 {
		return true
	}
	short := id[:15]
	full := storage.ID(storage.ID18(string(short)))
	if len(id) == 18 && id != full {
		return true
	}
	var candidateObjects []string
	for _, target := range targets {
		name, ok := storage.ResolveObjectName(*e.Org, target)
		if !ok {
			continue
		}
		rows := e.Org.Objects[name].Records
		if len(id) == 18 {
			if _, exact := rows[id]; exact {
				return true
			}
			if _, exists := rows[short]; exists {
				record.Fields[field] = storage.IDValue(short)
				return true
			}
			continue
		}
		if _, ok := rows[short]; ok {
			return true
		}
		if _, ok := rows[full]; ok {
			record.Fields[field] = storage.IDValue(full)
			return true
		}
		if len(rows) != 0 {
			candidateObjects = append(candidateObjects, name)
		}
	}

	var legacy storage.ID
	for _, name := range candidateObjects {
		for id := range e.Org.Objects[name].Records {
			if !storage.IDsEqual(id, short) {
				continue
			}
			if legacy != "" {
				return false
			}
			legacy = id
		}
	}
	if legacy != "" {
		record.Fields[field] = storage.IDValue(legacy)
	}
	return true
}

type referenceValidationOperation uint8

const (
	referenceValidationInternal referenceValidationOperation = iota
	referenceValidationInsert
	referenceValidationUpdate
)

func (e *Engine) validateReferences(definition storage.ObjectDefinition, record storage.Record) error {
	return e.validateReferencesWithLoadedView(definition, record, referenceValidationInternal)
}

func (e *Engine) validateUpdateReferences(definition storage.ObjectDefinition, record storage.Record) error {
	return e.validateReferencesWithLoadedView(definition, record, referenceValidationUpdate)
}

func validateAssetContactParent(contact storage.Record) error {
	accountID, _ := contact.GetField("AccountId")
	if !contact.System.IsDeleted && idFromStorageValue(accountID) == "" {
		return dmlErrorf("PRIVATE_CONTACT_ON_ASSET", nil, "Cannot parent an asset to an unparented contact")
	}
	return nil
}

// queryLocalReference reports whether id names a row the caller's query
// served from a query-local view of a reference target of field.
func (e *Engine) queryLocalReference(field storage.Field, id storage.ID) bool {
	if e.Options.QueryLocalReferenceObject == "" {
		return false
	}
	targeted := false
	for _, target := range field.ReferenceTo {
		if strings.EqualFold(target, e.Options.QueryLocalReferenceObject) {
			targeted = true
			break
		}
	}
	if !targeted {
		return false
	}
	for _, local := range e.Options.QueryLocalReferenceIDs {
		if storage.IDsEqual(local, id) {
			return true
		}
	}
	return false
}

func (e *Engine) validateReferencesWithLoadedView(definition storage.ObjectDefinition, record storage.Record, operation referenceValidationOperation) error {
	update := operation == referenceValidationUpdate
	if err := e.validateFieldPermissionTarget(record); err != nil {
		return err
	}
	if record.System.OwnerID != "" && !e.validSystemOwnerID(definition, record.System.OwnerID) {
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"OwnerId"}, "dml: invalid owner reference %s.OwnerId %s", record.Object, record.System.OwnerID)
	}
	if err := e.validateUserOwnerReference(record.System.OwnerID); err != nil {
		return err
	}
	for name, field := range definition.Fields {
		if field.Type != storage.FieldReference || len(field.ReferenceTo) == 0 {
			continue
		}
		value, ok := record.GetField(name)
		if !ok || value.Kind == storage.ValueNull {
			continue
		}
		id := idFromStorageValue(value)
		if id == "" {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{name}, "dml: invalid reference %s.%s", record.Object, name)
		}
		if strings.EqualFold(definition.APIName, "Task") && strings.EqualFold(name, "WhatId") && storage.ValidateID(id) == nil && !e.validTaskWhatReferenceType(field, id) {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{name}, "id value of incorrect type: %s", id)
		}
		found := false
		deleted := false
		loadedID := record.LoadedReferences[name]
		loaded := loadedID != "" && storage.IDsEqual(loadedID, id)
		setNull := false
		if loaded {
			for _, relation := range definition.Relations {
				canonical, ok := storage.ResolveFieldName(definition, e.Org.Namespace, relation.Field)
				if ok && canonical == name && relation.SetNullOnDelete {
					setNull = true
					break
				}
			}
		}
		for _, targetName := range field.ReferenceTo {
			canonical, ok := storage.ResolveObjectName(*e.Org, targetName)
			if !ok {
				continue
			}
			target := e.Org.Objects[canonical]
			_, parent, ok := storage.LookupRecordByID(target.Records, id)
			if ok {
				if strings.EqualFold(name, "RecordTypeId") && strings.EqualFold(canonical, "RecordType") {
					owner, known := parent.GetField("SobjectType")
					if known && owner.String != "" && !strings.EqualFold(owner.String, definition.APIName) {
						if update {
							return dmlErrorf("INSUFFICIENT_ACCESS_OR_READONLY", nil, "insufficient access rights on object id")
						}
						return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", []string{name}, "Record Type ID: this ID value isn't valid for the user: %s", id)
					}
				}
				if !update && !parent.System.IsDeleted && materializedDMLObject(definition.APIName) == announcementObject && name == "FeedItemId" {
					postType, _ := parent.GetField("Type")
					if postType.String != "AdvancedTextPost" {
						return dmlErrorf("INVALID_OPERATION", nil, "Error: You can create an announcement only with the AdvancedTextPost feed item type.")
					}
				}
				if update && e.AnonymousApex && (e.ApexSourceVersion == "50.0" || e.ApexSourceVersion == "62.0" || e.ApexSourceVersion == "68.0") &&
					strings.EqualFold(name, "ContactId") && strings.EqualFold(definition.APIName, "Asset") && strings.EqualFold(canonical, "Contact") {
					if err := validateAssetContactParent(parent); err != nil {
						return err
					}
				}
				if !parent.System.IsDeleted || (update && record.ID != "" && loaded && setNull) || (update && e.canRestoreClearedLookup(definition, record, name, id)) {
					found = true
					break
				}
				deleted = true
			}
		}
		if !found && !deleted && operation == referenceValidationInsert && e.queryLocalReference(field, id) {
			found = true
		}
		if !found && !deleted && operation == referenceValidationInsert && definition.APIName == "FeedComment" && name == "FeedItemId" {
			found = storage.SavedPostExists(e.Org, id, e.systemUserID())
		}
		// Captured muting permission sets can be the parent of an object
		// permission or the member of a permission-set group. Keep this
		// extension scoped to those two references.
		if !found && ((strings.EqualFold(definition.APIName, "ObjectPermissions") && strings.EqualFold(name, "ParentId")) || (strings.EqualFold(definition.APIName, "PermissionSetGroupComponent") && strings.EqualFold(name, "PermissionSetId"))) {
			_, parent, exists := storage.LookupRecordByID(e.Org.Objects["MutingPermissionSet"].Records, id)
			if exists {
				found = !parent.System.IsDeleted
				deleted = deleted || parent.System.IsDeleted
			}
		}
		if !found && deleted {
			return dmlErrorf("ENTITY_IS_DELETED", nil, "entity is deleted")
		}
		// Loaded provenance never authorizes an absent or hard-deleted target.
		if !found && loaded {
			return missingReferenceError(record, name, id)
		}
		if !found && isPolymorphicReference(definition, name) {
			found = e.referenceExistsInAnyObject(id)
		}
		if !found && allowDescribeOnlyMasterRecordTypeReference(name, field, id) {
			continue
		}
		if !found && !update && bareMissingReferences[materializedDMLObject(definition.APIName)][name] && storage.ValidateID(id) == nil {
			return bareCrossReferenceError()
		}
		if !found && !update && !isPolymorphicReference(definition, name) {
			if operation == referenceValidationInsert {
				if err := e.validateRESTLookupID(definition, name, field, id); err != nil {
					return err
				}
			}
			if requiresSelfLookupInsertTarget(definition, field, id) {
				return inaccessibleLookupIDError(id)
			}
			if operation == referenceValidationInsert {
				if err := e.validateUnmatchedLookupInsertTarget(definition, name, field, id); err != nil {
					return err
				}
			}
		}
		if !found && !update && definition.APIName == "PaymentGateway" && name == "PaymentGatewayProviderId" && storage.ValidateID(id) == nil {
			// Validate the provider before checking for a merchant credential.
			if strings.HasPrefix(string(id), storage.StandardKeyPrefix("PaymentGatewayProvider")) {
				return dmlErrorf("INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", nil, "insufficient access rights on cross-reference id: %s", id[:15])
			}
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{name}, "Payment Gateway Provider ID: id value of incorrect type: %s", storage.ID18(string(id)))
		}
		if !found && !update && definition.APIName == "WorkPlan" && (name == "ParentRecordId" || name == "WorkOrderId") &&
			strings.HasPrefix(string(id), storage.StandardKeyPrefix("WorkOrder")) && storage.ValidateID(id) == nil {
			// Either lookup can be visited first when both name the same missing order.
			parent := idFromStorageValue(record.Fields["ParentRecordId"])
			order := idFromStorageValue(record.Fields["WorkOrderId"])
			if order == "" || canonicalWorkOrderID(order) == canonicalWorkOrderID(parent) {
				return inaccessibleLookupIDError(id)
			}
		}
		if !found && allowMissingLocalReference(definition, name, id) {
			continue
		}
		if !found {
			return missingReferenceError(record, name, id)
		}
	}
	return nil
}

func (e *Engine) validTaskWhatReferenceType(field storage.Field, id storage.ID) bool {
	for _, target := range field.ReferenceTo {
		prefix := storage.StandardKeyPrefix(target)
		if canonical, ok := storage.ResolveObjectName(*e.Org, target); ok {
			prefix = e.Org.Objects[canonical].Definition.KeyPrefix
		}
		if prefix != "" && strings.HasPrefix(string(id), prefix) {
			return true
		}
	}
	// Custom objects can extend the captured standard targets.
	for name, object := range e.Org.Objects {
		if hasSuffixFold(name, "__c") && object.Definition.KeyPrefix != "" && strings.HasPrefix(string(id), object.Definition.KeyPrefix) {
			return true
		}
	}
	return false
}

func missingReferenceError(record storage.Record, field string, id storage.ID) error {
	if strings.EqualFold(record.Object, "Task") && strings.EqualFold(field, "WhatId") {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "invalid cross reference id")
	}
	// commerce_cartitem_missing_product (API 62.0, 67.0): a CartItem whose
	// Product2Id names no Product2 fails with the bare cross-reference error.
	if strings.EqualFold(record.Object, "CartItem") && strings.EqualFold(field, "Product2Id") {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "invalid cross reference id")
	}
	// case289_followups OPV8 (API 62.0, 67.0): an ObjectPermissions row whose
	// ParentId is a permission set Id (0PS) that no set holds fails with the
	// bare cross-reference error. An Id of another type (approval_reference
	// "wrong": a User Id) keeps FIELD_INTEGRITY_EXCEPTION.
	if strings.EqualFold(record.Object, "ObjectPermissions") && strings.EqualFold(field, "ParentId") && strings.HasPrefix(string(id), storage.StandardKeyPrefix("PermissionSet")) {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "invalid cross reference id")
	}
	return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{field}, "dml: reference %s.%s points to missing record %s", record.Object, field, id)
}

// Optional self lookups still require an existing target on insert. Keep the
// compatibility policy for other reference shapes and placeholder IDs separate.
func requiresSelfLookupInsertTarget(definition storage.ObjectDefinition, field storage.Field, id storage.ID) bool {
	return !storage.IsCustomSettingDefinition(definition) && !field.MasterDetail && !field.Required && len(field.ReferenceTo) == 1 &&
		strings.EqualFold(field.ReferenceTo[0], definition.APIName) &&
		definition.KeyPrefix != "" && strings.HasPrefix(string(id), definition.KeyPrefix) && storage.ValidateID(id) == nil
}

// Optional cross-object lookups require a matching target when a custom
// relationship clears on delete or a standard relationship cascades on delete.
// The caller has already resolved any live or deleted record.
func (e *Engine) validateUnmatchedLookupInsertTarget(definition storage.ObjectDefinition, name string, field storage.Field, id storage.ID) error {
	if storage.IsCustomSettingDefinition(definition) ||
		field.MasterDetail || field.Required || len(field.ReferenceTo) != 1 {
		return nil
	}
	target, ok := storage.ResolveObjectName(*e.Org, field.ReferenceTo[0])
	if !ok || strings.EqualFold(target, definition.APIName) || allowMissingSObjectReferenceTarget(target) {
		return nil
	}
	parent := e.Org.Objects[target].Definition
	if parent.KeyPrefix == "" {
		return nil
	}
	customChild := hasSuffixFold(definition.APIName, "__c")
	requiresTarget := false
	for _, relation := range definition.Relations {
		if (customChild && relation.SetNullOnDelete) || (!customChild && relation.CascadeDelete && !relation.RestrictedDelete) {
			canonical, ok := storage.ResolveFieldName(definition, e.Org.Namespace, relation.Field)
			if ok && canonical == name {
				requiresTarget = true
				break
			}
		}
	}
	if !requiresTarget {
		return nil
	}
	if e.Options.ValidateLookupInsertIDs && customChild && strings.HasPrefix(string(id), parent.KeyPrefix) {
		// Salesforce's sixth Id character is reserved and zero. The two
		// before it can name a server.
		invalid := storage.ValidateID(id) != nil || id[5] != '0'
		if invalid {
			return dmlErrorf("MALFORMED_ID", []string{name}, "%s: id value of incorrect type: %s", name, id)
		}
	}
	if strings.HasPrefix(string(id), parent.KeyPrefix) {
		if storage.ValidateID(id) == nil {
			return inaccessibleLookupIDError(id)
		}
		return nil
	}
	// The wrong-type probe covers a declared custom parent in Apex.
	if !customChild || !e.Options.ApexValidateCustomLookupInsert || !hasSuffixFold(target, "__c") || storage.IsCustomSettingDefinition(parent) {
		return nil
	}
	if len(id) != 15 && len(id) != 18 {
		return nil
	}
	// At APIs 50–53 a cast Id may contain punctuation. Its key prefix
	// still identifies the referenced type when Apex assigns the lookup.
	if storage.ValidateID(id) != nil && !(apexversion.Range{Since: 50, Until: 54}).Allows(e.ApexSourceVersion) {
		return nil
	}
	if !e.Org.HasDMLKeyPrefix(string(id[:3])) {
		return nil
	}
	label := field.Label
	if label == "" {
		label = name
	}
	status := "FIELD_INTEGRITY_EXCEPTION"
	if len(id) == 18 && storage.ID18(string(id[:15])) != string(id) {
		status = "MALFORMED_ID"
	}
	return dmlErrorf(status, []string{name}, "%s: id value of incorrect type: %s", label, storage.ID18(string(id)))
}

// Both lookup checks validate the ID before reporting it.
func inaccessibleLookupIDError(id storage.ID) error {
	return dmlErrorf("INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", nil, "insufficient access rights on cross-reference id: %s", id[:15])
}

func allowDescribeOnlyMasterRecordTypeReference(fieldName string, field storage.Field, id storage.ID) bool {
	if !strings.EqualFold(fieldName, "RecordTypeId") || !storage.IDsEqual(id, storage.ID("012000000000000AAA")) {
		return false
	}
	for _, target := range field.ReferenceTo {
		if strings.EqualFold(target, "RecordType") {
			return true
		}
	}
	return false
}

func (e *Engine) validSystemOwnerID(definition storage.ObjectDefinition, id storage.ID) bool {
	idText := string(id)
	if strings.EqualFold(idText, "system") {
		return true
	}
	if len(idText) < 3 {
		return false
	}
	for _, objectName := range ownerIDReferenceTargets(definition) {
		canonical, ok := storage.ResolveObjectName(*e.Org, objectName)
		if !ok {
			continue
		}
		prefix := e.Org.Objects[canonical].Definition.KeyPrefix
		if prefix != "" && strings.HasPrefix(idText, prefix) {
			return true
		}
	}
	for _, prefix := range []string{"005", "00G"} {
		if strings.HasPrefix(idText, prefix) {
			return true
		}
	}
	return false
}

// validateActiveOwner rejects an insert, or an update that changes the owner, when the
// new owner is an inactive user (org capture inactive_owner_dml, API 62 and 67). An update that
// keeps its current owner passes, as does any later change to another field. A
// standard object's message names its lower-case label; a custom object's names
// its entity id, which Glade does not model.
func (e *Engine) validateActiveOwner(definition storage.ObjectDefinition, id storage.ID, previous storage.ID) error {
	if id == "" || !strings.HasPrefix(string(id), "005") || storage.ValidateID(id) != nil {
		return nil
	}
	if previous != "" && storage.IDsEqual(previous, id) {
		return nil
	}
	userObject, ok := storage.ResolveObjectName(*e.Org, "User")
	if !ok {
		return nil
	}
	_, user, found := storage.LookupRecordByID(e.Org.Objects[userObject].Records, id)
	if !found {
		return nil
	}
	active, ok := user.GetField("IsActive")
	if !ok || active.Kind != storage.ValueBoolean || active.Boolean {
		return nil
	}
	owner := string(id)
	if len(owner) > 15 {
		owner = owner[:15]
	}
	entity := "01I000000000000"
	if !hasSuffixFold(definition.APIName, "__c") {
		entity = strings.ToLower(definition.Label)
		if entity == "" {
			entity = strings.ToLower(definition.APIName)
		}
	}
	return dmlErrorf("INACTIVE_OWNER_OR_USER", nil, "operation performed with inactive user [%s] as owner of %s", owner, entity)
}

func (e *Engine) validateUserOwnerReference(id storage.ID) error {
	if !strings.HasPrefix(string(id), "005") || storage.ValidateID(id) != nil {
		return nil
	}
	userObject, ok := storage.ResolveObjectName(*e.Org, "User")
	if !ok {
		return nil
	}
	_, user, found := storage.LookupRecordByID(e.Org.Objects[userObject].Records, id)
	if !found || user.System.IsDeleted {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "invalid cross reference id")
	}
	return nil
}

func allowMissingLocalReference(definition storage.ObjectDefinition, fieldName string, id storage.ID) bool {
	if id != "" && storage.ValidateID(id) != nil {
		return true
	}
	field, ok := fieldByName(definition, fieldName)
	if !ok || field.Type != storage.FieldReference {
		return false
	}
	if hasSuffixFold(definition.APIName, "__c") {
		return true
	}
	for _, target := range field.ReferenceTo {
		if allowMissingSObjectReferenceTarget(target) {
			return true
		}
	}
	return isLocalSetupConfigurationObject(definition) && strings.EqualFold(fieldName, "SetupEntityId")
}

func isPolymorphicReference(definition storage.ObjectDefinition, fieldName string) bool {
	for _, relationship := range definition.Relations {
		if strings.EqualFold(relationship.Field, fieldName) && relationship.Polymorphic {
			return true
		}
	}
	return strings.EqualFold(fieldName, "WhatId") || strings.EqualFold(fieldName, "WhoId")
}

func (e *Engine) referenceExistsInAnyObject(id storage.ID) bool {
	for _, object := range e.Org.Objects {
		_, record, ok := storage.LookupRecordByID(object.Records, id)
		if ok && !record.System.IsDeleted {
			return true
		}
	}
	return false
}

// Insert keys checked by Salesforce independently of the field's describe
// flags. Keep these in the regular index so failed saves never claim a key.
// NATIVE default_writes/org.tsv:4-5,9-10,14-15,19-20 istest 50.0,62.0,67.0,68.0
var standardInsertKeys = map[materializedDMLObject]string{
	"EmailTemplate":       "DeveloperName",
	serviceResourceObject: "RelatedRecordId",
}

func (e *Engine) validateUnique(objectName string, definition storage.ObjectDefinition, record storage.Record, currentID storage.ID) error {
	return e.uniqueConflict(objectName, definition, record, currentID, currentID != "")
}

// uniqueConflict finds another record with a unique value of record. With mayKeep a stored
// record keeps a value that it shares.
func (e *Engine) uniqueConflict(objectName string, definition storage.ObjectDefinition, record storage.Record, currentID storage.ID, mayKeep bool) error {
	uniqueFields := e.uniqueFieldNames(objectName, definition)
	if len(uniqueFields) == 0 || materializedDMLObject(objectName) == bundlePolicyObject { // validateBundlePolicyUnique
		return nil
	}
	for _, fieldName := range uniqueFields {
		field := definition.Fields[fieldName]
		if currentID != "" && !field.Unique {
			continue
		}
		value, ok := record.Fields[fieldName]
		if !ok || value.Kind == storage.ValueNull {
			continue
		}
		if mayKeep {
			// Two records of an older version can share the value. Each stays
			// editable as long as it keeps it.
			if old, ok := e.Org.Objects[objectName].Records[currentID].Fields[fieldName]; ok && storage.FieldValuesEqual(field, old, value) {
				continue
			}
		}
		index := e.uniqueIndexForField(objectName, definition, fieldName)
		for _, key := range uniqueValueKeys(field, value) {
			conflicts := make([]storage.ID, 0, len(index[key]))
			for id := range index[key] {
				if id == currentID {
					continue
				}
				if e.uniqueBatchIgnoresConflict(objectName, fieldName, currentID, id, key) {
					continue
				}
				conflicts = append(conflicts, id)
			}
			if len(conflicts) > 0 {
				if currentID == "" && objectName == "EmailTemplate" && fieldName == "DeveloperName" {
					return dmlErrorf("DUPLICATE_DEVELOPER_NAME", []string{fieldName}, "This Template Unique Name already exists or has been previously used.  Please choose a different name.")
				}
				sort.Slice(conflicts, func(i, j int) bool { return conflicts[i].String() < conflicts[j].String() })
				return dmlErrorf("DUPLICATE_VALUE", nil, "duplicate value found: %s duplicates value on record with id: %s", fieldName, conflicts[0])
			}
		}
	}
	return nil
}

type uniqueBatchContext struct {
	finalKeys map[string]map[storage.ID]map[string]bool
}

// Compute the keys of this run after before-save automation has edited them.
// NATIVE mixed_run_checks/org.tsv:4 and mixed_key_exchange/org.tsv:2-3.
func (e *Engine) beginUniqueBatchContext(records []storage.Record) func() {
	if e == nil || !e.Options.AllowBatchUniqueValueSwap || len(records) < 2 {
		return func() {}
	}
	previous := e.uniqueBatch
	e.uniqueBatch = e.newUniqueBatchContext(records)
	return func() {
		e.uniqueBatch = previous
	}
}

func (e *Engine) newUniqueBatchContext(records []storage.Record) *uniqueBatchContext {
	if e == nil || e.Org == nil {
		return nil
	}
	ctx := &uniqueBatchContext{finalKeys: make(map[string]map[storage.ID]map[string]bool)}
	for _, record := range records {
		objectName, ok := storage.ResolveObjectName(*e.Org, record.Object)
		if !ok {
			continue
		}
		object := e.Org.Objects[objectName]
		if len(e.uniqueFieldNames(objectName, object.Definition)) == 0 || record.ID == "" {
			continue
		}
		storedID, existing, ok := storage.LookupRecordByID(object.Records, record.ID)
		if !ok {
			continue
		}
		for _, fieldName := range e.uniqueFieldNames(objectName, object.Definition) {
			value, ok := batchFinalUniqueValue(record, existing, fieldName)
			if !ok || value.Kind == storage.ValueNull {
				continue
			}
			indexKey := uniqueIndexKey(objectName, fieldName)
			byID := ctx.finalKeys[indexKey]
			if byID == nil {
				byID = make(map[storage.ID]map[string]bool)
				ctx.finalKeys[indexKey] = byID
			}
			keys := byID[storedID]
			if keys == nil {
				keys = make(map[string]bool)
				byID[storedID] = keys
			}
			for _, key := range uniqueValueKeys(object.Definition.Fields[fieldName], value) {
				keys[key] = true
			}
		}
	}
	if len(ctx.finalKeys) == 0 {
		return nil
	}
	return ctx
}

func batchFinalUniqueValue(record storage.Record, existing storage.Record, fieldName string) (storage.Value, bool) {
	if record.HasExplicitNull(fieldName) {
		return storage.NullValue(), true
	}
	if value, ok := record.GetField(fieldName); ok {
		return value, true
	}
	return existing.GetField(fieldName)
}

func (e *Engine) uniqueBatchIgnoresConflict(objectName, fieldName string, currentID, conflictID storage.ID, key string) bool {
	if e == nil || e.uniqueBatch == nil || currentID == "" || conflictID == "" {
		return false
	}
	byID := e.uniqueBatch.finalKeys[uniqueIndexKey(objectName, fieldName)]
	if len(byID) == 0 {
		return false
	}
	if _, ok := byID[currentID]; !ok {
		return false
	}
	conflictKeys := byID[conflictID]
	if len(conflictKeys) == 0 {
		return false
	}
	return !conflictKeys[key]
}

func (e *Engine) uniqueIndexForField(objectName string, definition storage.ObjectDefinition, fieldName string) map[string]map[storage.ID]bool {
	if e.uniqueIndexes == nil {
		e.uniqueIndexes = make(map[string]map[string]map[storage.ID]bool)
	}
	key := uniqueIndexKey(objectName, fieldName)
	if index, ok := e.uniqueIndexes[key]; ok {
		return index
	}
	index := make(map[string]map[storage.ID]bool)
	field := definition.Fields[fieldName]
	object := e.Org.Objects[objectName]
	for id, stored := range object.Records {
		if stored.System.IsDeleted {
			continue
		}
		value, ok := stored.Fields[fieldName]
		if !ok || value.Kind == storage.ValueNull {
			continue
		}
		addUniqueIndexValue(index, field, value, id)
	}
	e.uniqueIndexes[key] = index
	return index
}

func (e *Engine) addUniqueIndexRecord(objectName string, definition storage.ObjectDefinition, record storage.Record) {
	if e == nil || e.uniqueIndexes == nil || len(e.uniqueIndexes) == 0 || record.ID == "" || record.System.IsDeleted {
		return
	}
	for _, fieldName := range e.uniqueFieldNames(objectName, definition) {
		index, ok := e.uniqueIndexes[uniqueIndexKey(objectName, fieldName)]
		if !ok {
			continue
		}
		value, ok := record.Fields[fieldName]
		if !ok || value.Kind == storage.ValueNull {
			continue
		}
		addUniqueIndexValue(index, definition.Fields[fieldName], value, record.ID)
	}
}

func (e *Engine) removeUniqueIndexRecord(objectName string, definition storage.ObjectDefinition, record storage.Record) {
	if e == nil || e.uniqueIndexes == nil || len(e.uniqueIndexes) == 0 || record.ID == "" {
		return
	}
	for _, fieldName := range e.uniqueFieldNames(objectName, definition) {
		index, ok := e.uniqueIndexes[uniqueIndexKey(objectName, fieldName)]
		if !ok {
			continue
		}
		value, ok := record.Fields[fieldName]
		if !ok || value.Kind == storage.ValueNull {
			continue
		}
		for _, key := range uniqueValueKeys(definition.Fields[fieldName], value) {
			ids := index[key]
			delete(ids, record.ID)
			if len(ids) == 0 {
				delete(index, key)
			}
		}
	}
}

func (e *Engine) clearUniqueIndexes() {
	if e != nil {
		e.uniqueIndexes = make(map[string]map[string]map[storage.ID]bool)
	}
}

func uniqueIndexKey(objectName, fieldName string) string {
	return strings.ToLower(strings.TrimSpace(objectName)) + "\x00" + strings.ToLower(strings.TrimSpace(fieldName))
}

func hasSuffixFold(value, suffix string) bool {
	if len(suffix) > len(value) {
		return false
	}
	return strings.EqualFold(value[len(value)-len(suffix):], suffix)
}

func addUniqueIndexValue(index map[string]map[storage.ID]bool, field storage.Field, value storage.Value, id storage.ID) {
	for _, key := range uniqueValueKeys(field, value) {
		ids := index[key]
		if ids == nil {
			ids = make(map[storage.ID]bool)
			index[key] = ids
		}
		ids[id] = true
	}
}

func uniqueValueKeys(field storage.Field, value storage.Value) []string {
	// Match reference lookup for both ID and string inputs. Text keys
	// keep their full value and the field's case policy.
	// NATIVE partial_insert_neighbors/org.tsv:2-5 resources, reverseResources.
	if field.Type == storage.FieldReference || field.Type == storage.FieldID {
		if id := idFromStorageValue(value); len(id) == 15 || len(id) == 18 {
			return []string{"id:" + string(storage.IDIdentityKey(id))}
		}
	}
	if number, ok := storage.NumberKey(value); ok {
		return []string{"number:" + number}
	}
	switch value.Kind {
	case storage.ValueString:
		keys := []string{"text:" + value.String}
		if !field.CaseSensitive {
			keys = append(keys, "text-fold:"+strings.ToLower(value.String))
		}
		keys = append(keys, "id:"+value.String)
		return keys
	case storage.ValueID:
		text := string(value.ID)
		return []string{"id:" + text, "text:" + text}
	case storage.ValueDate, storage.ValueDateTime, storage.ValueBlob:
		return []string{string(value.Kind) + ":" + value.String}
	case storage.ValueDecimal:
		return []string{"decimal:" + value.Decimal}
	case storage.ValueBoolean:
		return []string{"boolean:" + strconv.FormatBool(value.Boolean)}
	default:
		return nil
	}
}

func (e *Engine) validateValidationRules(objectName string, definition storage.ObjectDefinition, record storage.Record, prior *storage.Record, isNew bool) error {
	activeRules := e.activeValidationRules(objectName, definition)
	if len(activeRules) == 0 {
		return nil
	}
	for _, rule := range activeRules {
		if err := e.validationRuleError(rule, definition, record, prior, isNew, false); err != nil {
			return err
		}
	}
	return nil
}

// validationRuleError is the error with which a rule refuses a record, or nil.
func (e *Engine) validationRuleError(rule storage.ValidationRule, definition storage.ObjectDefinition, record storage.Record, prior *storage.Record, isNew, ownRollups bool) error {
	matches, ok := evaluateValidationRule(rule.ErrorConditionFormula, rule.Namespace, e.Org, definition, record, prior, isNew, ownRollups, e.systemUserID(), e.PermissionUserFields)
	if !ok || !matches {
		return nil
	}
	message := rule.ErrorMessage
	if message == "" {
		message = fmt.Sprintf("dml: validation rule %s failed", rule.Name)
	}
	message = validationRuleErrorMessage(message)
	fields := []string(nil)
	if rule.ErrorDisplayField != "" {
		field := rule.ErrorDisplayField
		// Main-project metadata may retain a local display field while
		// dependency imports qualify it. Resolve using the rule's owner
		// only when that exact qualified field is declared.
		if rule.Namespace != "" {
			qualified := storage.NamespaceTokenName(rule.Namespace, field)
			if _, ok := definition.Fields[qualified]; ok {
				field = qualified
			}
		}
		fields = []string{field}
	}
	return dmlError{code: "FIELD_CUSTOM_VALIDATION_EXCEPTION", fields: fields, message: message, retryPartialTriggers: !isNew && !ownRollups}
}

func validationRuleErrorMessage(message string) string {
	return strings.ReplaceAll(message, `"`, "&quot;")
}

func evaluateValidationFormula(formula string, record storage.Record) (bool, bool) {
	return evaluateRecordFormula(formula, record)
}

func evaluateValidationFormulaInOrg(formula string, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, prior *storage.Record, isNew bool) (bool, bool) {
	return evaluateRecordFormulaInOrgWithContext(formula, org, definition, record, prior, isNew)
}

func evaluateValidationFormulaInOrgWithNamespace(formula, namespace string, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, prior *storage.Record, isNew bool, userID storage.ID, permissionFields ...map[string]storage.Value) (bool, bool) {
	return evaluateCustomValidationFormulaInOrgWithNamespace(formula, namespace, org, definition, record, prior, isNew, userID, permissionFields...)
}
