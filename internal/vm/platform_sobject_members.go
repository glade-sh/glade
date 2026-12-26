package vm

import (
	"errors"
	"fmt"
	"maps"
	"math/big"
	"math/bits"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/apexlang"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func apexDatetimeDisplayText(instant time.Time) string {
	utc := instant.UTC()
	if utc.Before(hybridYearEnd) {
		seconds := utc.Unix()
		days := seconds / 86400
		if seconds%86400 < 0 {
			days--
		}
		if year, month, day := hybridCivil(days); year >= 1 {
			clock := utc.Sub(time.Unix(days*86400, 0).UTC())
			return fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d", year, month, day, int(clock/time.Hour), int(clock/time.Minute)%60, int(clock/time.Second)%60)
		}
	}
	return utc.Format("2006-01-02 15:04:05")
}

// The saved Apex captures at source APIs 50–68 concatenate a single queried
// custom record as a typed list. Render its selected Datetime fields as Apex
// scalar text while retaining the query's field order and the original row.
func (vm *VM) queriedCustomDatetimeListForConcat(list Value) Value {
	if len(list.Coll.GetList()) != 1 || vm.testContext == nil || vm.currentTrigger ||
		!methodHasModifier(vm.currentMethod.Modifiers, "IsTest") ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) ||
		!list.Fields[soqlTypedInlineResultField].Bool {
		return list
	}
	row := list.Coll.GetList()[0]
	element, listTyped := collectionElementType(list.Type)
	if !listTyped || !strings.EqualFold(element, row.Type) || !vm.customObject(row.Type) {
		return list
	}
	var fields map[string]Value
	for name, value := range row.Fields {
		if (value.Kind != ValueNull && (value.Kind != ValueObject || !strings.EqualFold(value.Type, "Datetime"))) ||
			!isCustomSchemaName(name) || !vm.queriedSObjectFieldsIncludes(row, name) {
			continue
		}
		_, definition, found := vm.sObjectFieldDefinition(row.Type, name)
		if !found || (definition.Type != storage.FieldDateTime && value.Kind != ValueObject) {
			continue
		}
		if value.Kind == ValueNull {
			if fields == nil {
				fields = maps.Clone(row.Fields)
			}
			delete(fields, name)
			continue
		}
		instant, err := parsePlatformDatetime(value)
		if err != nil {
			continue
		}
		if fields == nil {
			fields = maps.Clone(row.Fields)
		}
		fields[name] = String(apexDatetimeDisplayText(instant))
	}
	if fields != nil {
		row.Fields = fields
		list.SetList([]Value{row})
	}
	return list
}

func (vm *VM) displayString(value Value, result *Result) (string, error) {
	converted, err := vm.displayStringValue(value, result)
	if err != nil {
		return "", err
	}
	return converted.String(), nil
}

func (vm *VM) displayStringValue(value Value, result *Result) (Value, error) {
	if value.Kind == ValueMap && value.mapKeySetSource != nil {
		value = value.currentFieldMapHolder()
	}
	if idText, ok := typedIDValueText(value); ok {
		return String(displayIDText(idText)), nil
	}
	if err := vm.brokenDecimalDisplayError(value); err != nil {
		return Null, err
	}
	switch value.Kind {
	case ValueList, ValueSet, ValueMap:
		text, err := vm.newClassObjectDisplay(result).text(value)
		return String(text), err
	case ValueObject:
	default:
		return String(value.String()), nil
	}
	if name, ok := dataWeaveScriptHandleName(value); ok {
		return String(name), nil
	}
	if value.Type == "Type" {
		if text := typeValueText(value); text != "" {
			if objectName, ok := vm.resolveObjectName(text); ok {
				return String(vm.sObjectTypeDisplayName(objectName)), nil
			}
			return String(text), nil
		}
	}
	if strings.EqualFold(value.Type, "UUID") {
		if text, err := platformScalarText(value, "UUID"); err == nil {
			return String(text), nil
		}
	}
	if strings.EqualFold(value.Type, "AccessLevel") {
		return String(accessLevelString(value)), nil
	}
	if strings.EqualFold(value.Type, "String") {
		if text, err := platformScalarText(value, "String"); err == nil {
			return String(text), nil
		}
	}
	if _, ok := stubProxyTypeName(value); ok {
		if _, declared, ambiguous := vm.resolveInstanceMethodForArgs(value.Type, "toString", nil); !declared && !ambiguous {
			return String(vm.stubProxyDisplayString(value, make(map[uint64]bool))), nil
		}
	}
	if strings.EqualFold(value.Type, "Date") {
		if text, err := platformScalarText(value, "Date"); err == nil {
			return String(text + " " + dateDisplayTimeComponent(value)), nil
		}
	}
	if strings.EqualFold(value.Type, "Datetime") {
		instant, err := parsePlatformDatetime(value)
		if err != nil {
			return Null, err
		}
		return String(apexDatetimeDisplayText(instant)), nil
	}
	if strings.EqualFold(value.Type, "Schema.SObjectField") {
		if fieldName, ok := value.Fields["field"]; ok && fieldName.Kind == ValueString {
			return String(fieldName.Text), nil
		}
	}
	if strings.EqualFold(value.Type, "Schema.SObjectType") {
		if objectName, ok := value.Fields["object"]; ok && objectName.Kind == ValueString {
			if name, ok := value.measuredTokenSpelling(objectName.Text); ok {
				return String(name), nil
			}
			if value.Fields[measuredGlobalInventoryField].Kind == ValueString {
				return objectName, nil
			}
			return String(vm.sObjectTypeDisplayName(objectName.Text)), nil
		}
	}
	if value.Type == "LoggingLevel" && isLoggingLevelName(value.Text) {
		return String(value.Text), nil
	}
	if value.Type == "RoundingMode" && isDecimalRoundingModeName(value.Text) {
		return String(value.Text), nil
	}
	if value.Type == "StatusCode" && value.Text != "" {
		return String(value.Text), nil
	}
	if class, ok := vm.classEntry(value.Type); ok && len(class.EnumValues) > 0 && value.Text != "" {
		return String(value.Text), nil
	}
	if value.Text != "" && strings.Contains(value.Type, ".") {
		return String(value.Text), nil
	}
	if isExceptionType(value.Type) {
		return String(vm.exceptionToString(value)), nil
	}
	if vm.connectAPIObjectValue(value) {
		return String(vm.connectAPIDisplayString(value, map[uint64]bool{})), nil
	}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(value.Type, "toString", nil)
	if ambiguous {
		return Null, vm.ambiguousOverloadError("toString", nil)
	}
	if !ok {
		text, err := vm.defaultObjectDisplay(value, result)
		return String(text), err
	}
	out, err := vm.callMethodWithReceiver(target, value, nil, result)
	if err != nil {
		return Null, err
	}
	// Native string conversion preserves a null override result. Text display
	// renders it as "null", while String.valueOf keeps the null String.
	if out.Kind == ValueNull {
		return out, nil
	}
	if out.Kind != ValueString {
		return Null, fmt.Errorf("%s returned %s, want String", target.Name, out.Kind)
	}
	return out, nil
}

func (vm *VM) defaultObjectDisplay(value Value, result *Result) (string, error) {
	if _, sale := vm.saleResponseString(value); !sale && vm.displaysDeclaredFields(value) {
		return vm.newClassObjectDisplay(result).object(value)
	}
	return vm.defaultObjectDisplayString(vm.displayedSObject(value)), nil
}

func (vm *VM) defaultObjectDisplayString(value Value) string {
	if text, ok := vm.saleResponseString(value); ok {
		return text
	}
	// TestBroker's passive public display is independent of fields.
	if value.Kind == ValueObject && !value.projectClass && strings.EqualFold(value.Type, "eventbus.TestBroker") {
		return "TestBroker:[]"
	}
	// Automation DTOs already have their native
	// short name, including when a generated platform class is registered.
	if text, ok := automationDTOString(value, make(map[uint64]bool)); ok {
		return text
	}
	if value.Kind != ValueObject || vm == nil {
		return value.String()
	}
	if _, ok := vm.classEntryRaw(value.Type); !ok {
		return value.String()
	}
	// Ordinary classes expose declared fields in
	// brackets, even when a field has a platform scalar's value/message name.
	// Synthetic objects with undeclared payload fields retain their scalar path.
	// The declared-field text replaces the generic object text, so the generic
	// walk over the same field graph runs only when it is the result.
	var text string
	switch {
	case !vm.hasDeclaredOrdinaryClassFields(value):
		text = value.String()
	case vm.typeMatches(value.Type, "StubProvider", nil):
		text = vm.stubProviderDisplayString(value, make(map[uint64]bool))
	default:
		fields := make([]string, 0, len(value.Fields))
		for name := range value.Fields {
			fields = append(fields, name)
		}
		sort.Strings(fields)
		parts := make([]string, 0, len(fields))
		for _, name := range fields {
			parts = append(parts, name+"="+valueStringWithSeen(value.Fields[name], map[uint64]bool{value.Ref: true}))
		}
		text = value.Type + ":[" + strings.Join(parts, ", ") + "]"
	}
	if !strings.Contains(value.Type, ".") {
		return text
	}
	// C025/K013-K024: ZipEntry names remain raw even when they resemble type names.
	if strings.EqualFold(value.Type, "compression.ZipEntry") {
		return text
	}
	shortName := value.Type[strings.LastIndex(value.Type, ".")+1:]
	return shortName + strings.TrimPrefix(text, value.Type)
}

// stubProviderDisplayString is the provider state inside native stub text.
// Field values use nestedDisplayString, so an object already being printed
// reads (already output) (NS312B).
func (vm *VM) stubProviderDisplayString(value Value, seen map[uint64]bool) string {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return "(already output)"
		}
		seen[value.Ref] = true
		defer delete(seen, value.Ref)
	}
	// Native R001/R002 (APIs 62/67): a provider that implements StubProvider
	// with no superclass shows its declared static state beside the instance
	// fields. No row covers a provider that extends another class, so that
	// shape keeps instance fields only. Read the live class view without adding
	// static fields to the provider object itself.
	values := make(map[string]Value, len(value.Fields))
	for name, field := range value.Fields {
		values[name] = field
	}
	if class, ok := vm.lookupClass(value.Type); ok && strings.TrimSpace(class.SuperClass) == "" {
		for name := range class.StaticFields {
			if field, _, ok := vm.lookupStaticField(value.Type, name); ok {
				values[name] = field.Value
			}
		}
	}
	fields := make([]string, 0, len(values))
	for name := range values {
		fields = append(fields, name)
	}
	sort.Strings(fields)
	parts := make([]string, 0, len(fields))
	for _, name := range fields {
		parts = append(parts, name+"="+vm.nestedDisplayString(values[name], seen))
	}
	return value.Type + ":[" + strings.Join(parts, ", ") + "]"
}

// Native namespace_RAW_VALUE/RAW_STRING and AFTER_FULL (APIs 62/67/68):
// the generated stub and its provider use local names in their owning org.
// This is a display label; resolved type tokens and field values stay intact.
func (vm *VM) stubObjectDisplayName(typeName string) string {
	if vm == nil || vm.Org == nil {
		return typeName
	}
	namespace := strings.TrimSpace(vm.Org.Namespace)
	if namespace != "" && hasPrefixFold(typeName, namespace+".") {
		return typeName[len(namespace)+1:]
	}
	return typeName
}

func (vm *VM) stubProxyDisplayTypeName(value Value) (string, bool) {
	stubbedType, ok := stubProxyTypeName(value)
	if !ok {
		return "", false
	}
	return vm.stubObjectDisplayName(stubbedType) + "__sfdc_ApexStub", true
}

// nestedDisplayString renders a field value inside an object's String.valueOf
// text. Only stubs and their providers recurse with the shared seen set,
// and a List prints as (...): native NS310A seen=() and NS312A calls=(add).
func (vm *VM) nestedDisplayString(value Value, seen map[uint64]bool) string {
	switch value.Kind {
	case ValueObject:
		// The declaredType provider field keeps its qualified Type text in
		// native namespace_RAW_VALUE and AFTER_FULL, unlike the stub label.
		if strings.EqualFold(value.Type, "Type") {
			if text := typeValueText(value); text != "" {
				return text
			}
		}
		if _, ok := stubProxyTypeName(value); ok {
			return vm.stubProxyDisplayString(value, seen)
		}
		if vm.hasDeclaredOrdinaryClassFields(value) && vm.typeMatches(value.Type, "StubProvider", nil) {
			text := vm.stubProviderDisplayString(value, seen)
			if strings.HasPrefix(text, value.Type+":") {
				return vm.stubObjectDisplayName(value.Type) + strings.TrimPrefix(text, value.Type)
			}
			return text
		}
	case ValueList:
		parts := make([]string, 0, len(value.Coll.GetList()))
		for _, item := range value.Coll.GetList() {
			parts = append(parts, vm.nestedDisplayString(item, seen))
		}
		return "(" + strings.Join(parts, ", ") + ")"
	}
	return valueStringWithSeen(value, seen)
}

// stubProxyDisplayString is String.valueOf of a Test.createStub proxy, in and
// out of the provider and through concatenation. Native NS310A, NS310B and
// NS320A: <Type>__sfdc_ApexStub:[stubProvider=<provider>], with the provider's
// current state; NS312A: the stubbed class's instance fields come first as
// <DeclaringClass>.<field>=<value>; NS312B: an object already being printed
// reads (already output).
func (vm *VM) stubProxyDisplayString(value Value, seen map[uint64]bool) string {
	return vm.stubProxyDisplayStringForOperation(value, seen, false)
}

// Generic display uses the owning-org display name. Explicit string conversion
// APIs opt into their separately captured provider text and local stub name.
func (vm *VM) stubProxyDisplayStringForOperation(value Value, seen map[uint64]bool, explicitString bool) string {
	stubbedType, _ := stubProxyTypeName(value)
	displayType, _ := vm.stubProxyDisplayTypeName(value)
	if value.Ref != 0 {
		if seen[value.Ref] {
			return "(already output)"
		}
		seen[value.Ref] = true
		defer delete(seen, value.Ref)
	}
	names := make([]string, 0, len(value.Fields))
	for name := range value.Fields {
		if !strings.HasPrefix(name, "__glade") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names)+1)
	for _, name := range names {
		owner := stubbedType
		if _, declaring, ok := vm.lookupField(stubbedType, name); ok && declaring != "" {
			owner = declaring
		}
		parts = append(parts, owner+"."+name+"="+vm.nestedDisplayString(value.Fields[name], seen))
	}
	provider := vm.currentStubProvider(value)
	if explicitString {
		parts = append(parts, "stubProvider="+vm.stubNamespaceProviderText(value, provider, seen))
		if localName, captured := vm.stubNamespaceFieldlessProxyName(value); captured {
			displayType = localName + "__sfdc_ApexStub"
		}
	} else {
		parts = append(parts, "stubProvider="+vm.nestedDisplayString(provider, seen))
	}
	return displayType + ":[" + strings.Join(parts, ", ") + "]"
}

func (vm *VM) hasDeclaredOrdinaryClassFields(value Value) bool {
	if value.Kind != ValueObject || vm == nil {
		return false
	}
	if _, ok := vm.classEntryRaw(value.Type); !ok || generatedPlatformTypeName(value.Type) || sObjectValueType(value.Type) {
		return false
	}
	for name := range value.Fields {
		if _, _, declared := vm.lookupField(value.Type, name); !declared {
			return false
		}
	}
	return true
}

// dateLeakedTimeField carries the leaked GMT hour text of a pre-54
// Date.valueOf(Datetime) conversion (api53_54_changes/org.tsv rows).
const dateLeakedTimeField = "gladeDateLeakedTime"

// Lightning Date arguments can carry a full UTC clock through boxing.
const dateActionTimeField = "gladeDateActionTime"

func stringValueOfDate(value Value) (string, error) {
	text, err := platformScalarText(value, "Date")
	if err != nil {
		return "", err
	}
	if clock := value.Fields[dateActionTimeField]; clock.Kind == ValueString && strings.EqualFold(canonicalRuntimePlatformType(value.Static), "Object") {
		return text + " " + clock.Text, nil
	}
	if strings.EqualFold(value.Static, "Object") {
		return text + " 00:00:00", nil
	}
	// Explicit String.valueOf(Date) omits the time component even when
	// implicit formatting retains it (review_date_string native rows).
	return text, nil
}

// dateDisplayTimeComponent reads the leaked GMT hour a pre-54
// Date.valueOf(Datetime) conversion carries (NATIVE
// api53_54_changes/org.tsv date_valueof rows); an ordinary Date has none
// and displays midnight.
func dateDisplayTimeComponent(value Value) string {
	if raw, ok := value.Fields[dateLeakedTimeField]; ok && raw.Kind == ValueString && raw.Text != "" {
		return raw.Text
	}
	return "00:00:00"
}

func (vm *VM) sObjectTypeDisplayName(typeName string) string {
	objectName := typeName
	// The text needs the name only. A map of every object must not install
	// each one it prints.
	if owed, ok := storage.LazyStandardObjectName(vm.Org, typeName); ok && !strings.Contains(owed, "__") {
		objectName = owed
	} else if resolved, ok := vm.resolveObjectName(typeName); ok {
		objectName = resolved
	}
	displayName := vm.describeObjectName(objectName)
	if vm.sObjectTypeDescribeShouldUseLocalName(objectName) {
		return localSchemaName(displayName)
	}
	return displayName
}

// Native List and Set text shows the first ten elements, then ", ..." in
// String.valueOf, concatenation, System.debug, String.format, assertion
// messages and Map-with-List-key JSON (record_type_shape list rows and the
// list_forms rows). Object.toString on a collection keeps the full text: no row.
const collectionDisplayLimit = 10

const (
	sobjectErrorsField                   = "__glade_errors"
	sobjectReadOnlyField                 = "__glade_readonly"
	sobjectEventSubscriberStorageIDField = "__glade_event_subscriber_storage_id"
	sobjectQuerySourceIDField            = "__glade_query_source_id"
	// Reserved internal field name; authored JSON values never grant loaded-reference authority.
	sobjectLoadedReferencesField             = "__glade_loaded_references"
	sobjectQueriedFieldsField                = "__glade_queried_fields"
	sobjectModifiedSinceQueryField           = "__glade_modified_since_query"
	sobjectSubqueryProjectionField           = "__glade_subquery_projection"
	sobjectChildLookupAliasField             = "__glade_child_lookup_alias"
	sobjectRejectChildLookupAliasField       = "__glade_reject_child_lookup_alias"
	sobjectExplicitFieldsField               = "__glade_explicit_fields"
	sobjectSavedReferenceFields              = "__glade_saved_reference_fields"
	sobjectSetFieldsField                    = "__glade_set_fields"
	sobjectUserSetFieldsField                = "__glade_user_set_fields"
	sobjectDefaultedFieldsField              = "__glade_defaulted_fields"
	sobjectLoadedDefaultsField               = "__glade_loaded_defaults"
	sobjectDMLOptionsField                   = "__glade_dml_options"
	sobjectDMLAccessibleField                = "__glade_dml_accessible"
	sobjectTriggerField                      = "__glade_trigger_record"
	sobjectParentProjectionField             = "__glade_parent_projection"
	sobjectStrippedChildRelationshipsField   = "__glade_stripped_child_relationships"
	sobjectPopulatedFieldsAliasContainsField = "__glade_populated_fields_alias_contains"
	sobjectPopulatedFieldsOrderField         = "__glade_populated_fields_order"
	sobjectCloneMarkerField                  = "__glade_clone"
	sobjectCloneSourceIDField                = "__glade_clone_source_id"
	sobjectClearedLoadedField                = "__glade_cleared_loaded"         // loaded record emptied by clear()
	sobjectClearedCopyField                  = "__glade_cleared_copy"           // copy of a cleared loaded record; the value names the copy form
	sobjectLoadedDeepCopyChainField          = "__glade_loaded_deep_copy_chain" // a deep copy is in the loaded record's clone chain
	sobjectLoadedClearedField                = "__glade_loaded_cleared"
	sobjectLoadedDeepCloneField              = "__glade_loaded_deep_clone"
	sobjectLoadedPutField                    = "__glade_loaded_put"
	sobjectEventOperationIDField             = "__glade_event_operation_id"
	sobjectPublishedEventIDField             = "__glade_published_event_id"
)

func isInternalSObjectField(field string) bool {
	if field == sobjectSavedReferenceFields || field == sobjectChildLookupAliasField || field == sobjectRejectChildLookupAliasField || field == sobjectPopulatedFieldsOrderField || field == sobjectEventSubscriberStorageIDField || field == sobjectQuerySourceIDField || field == sobjectPublishedEventIDField || field == jsonCapturedOwnerProjectionField || field == jsonSObjectQueryProjectionField || field == databaseAsyncLocatorField || isLexicalInstanceFieldStorage(field) {
		return true
	}
	return field == sobjectLoadedReferencesField || field == sobjectErrorsField || field == sobjectReadOnlyField || field == sobjectQueriedFieldsField || field == sobjectModifiedSinceQueryField || field == sobjectSubqueryProjectionField || field == sobjectExplicitFieldsField || field == sobjectSetFieldsField || field == sobjectUserSetFieldsField || field == sobjectDefaultedFieldsField || field == sobjectLoadedDefaultsField || field == sobjectDMLOptionsField || field == sobjectDMLAccessibleField || field == sobjectTriggerField || field == sobjectParentProjectionField || field == sobjectStrippedChildRelationshipsField || field == sobjectCloneMarkerField || field == sobjectCloneSourceIDField || field == sobjectLoadedClearedField || field == sobjectLoadedDeepCloneField || field == sobjectLoadedPutField || field == sobjectClearedLoadedField || field == sobjectClearedCopyField || field == sobjectLoadedDeepCopyChainField || field == sobjectEventOperationIDField
}

func markLoadedSObjectDefault(value *Value, field string) {
	markLoadedSObjectDefaultSource(value, field, Bool(true))
}

// Keep the existing true marker for schema-loaded values and tag values
// supplied by the saved-test insert capture with their own source.
func markLoadedSObjectDefaultSource(value *Value, field string, source Value) {
	selected, ok := value.Fields[sobjectLoadedDefaultsField]
	if !ok || selected.Kind != ValueMap {
		selected = Map()
	}
	key := String(strings.ToLower(field))
	selected.Coll.GetMap()[mapKey(key)] = source
	value.Fields[sobjectLoadedDefaultsField] = selected
}

func isLoadedSObjectDefault(value Value, field string) bool {
	selected, ok := value.Fields[sobjectLoadedDefaultsField]
	if !ok || selected.Kind != ValueMap {
		return false
	}
	_, loaded := selected.Coll.GetMap()[mapKey(String(strings.ToLower(field)))]
	return loaded
}

func isImplicitCapturedInsertDefault(record Value, field string) bool {
	source := record.Fields[sobjectLoadedDefaultsField].Coll.GetMap()[mapKey(String(strings.ToLower(field)))]
	return source.Kind == ValueString && source.Text == capturedInsertDefaultSource && !isExplicitSObjectField(record, field)
}

func vmImplicitDMLField(field storage.Field) bool {
	if vmCalculatedOrSummaryField(field) {
		return true
	}
	return !storage.FieldFlagValue(field.Createable, true) || !storage.FieldFlagValue(field.Updateable, true)
}

func vmImplicitDMLFieldForOperation(field storage.Field, create bool) bool {
	if vmCalculatedOrSummaryField(field) {
		return true
	}
	if create {
		return !storage.FieldFlagValue(field.Createable, true)
	}
	return !storage.FieldFlagValue(field.Updateable, true)
}

func vmImplicitDMLFieldDefaultValue(field storage.Field, value Value) bool {
	if vmCalculatedOrSummaryField(field) {
		return false
	}
	switch value.Kind {
	case ValueNull:
		return true
	case ValueBool:
		return !value.Bool
	case ValueInt:
		return value.Int == 0
	case ValueDecimal:
		return value.Decimal == 0
	case ValueString:
		return value.Text == ""
	default:
		return false
	}
}

func vmCalculatedOrSummaryField(field storage.Field) bool {
	return field.Type == storage.FieldCalculated || field.Type == storage.FieldSummary || strings.TrimSpace(field.Formula) != ""
}

func vmImplicitGeneratedFieldValue(field string, value Value) bool {
	if !strings.EqualFold(field, "RecordTypeId") {
		return false
	}
	if value.Kind == ValueString {
		return strings.HasPrefix(value.Text, "012")
	}
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
		id, ok := sObjectIDFromValue(value)
		return ok && strings.HasPrefix(string(id), "012")
	}
	return false
}

// These internal markers already encode the string field names in Map. Only
// markers whose readers use MapKeys (such as the user-set and queried markers)
// need a second map. Retain the ValueMap and its Ref for heap accounting.
func newSObjectFieldMarker() Value {
	return Value{Kind: ValueMap, Type: "Map<String,Boolean>", Coll: NewColl(Coll{Map: make(map[string]Value)}), Ref: newValueRef()}
}

func markExplicitSObjectField(value *Value, field string) {
	(*VM)(nil).markExplicitSObjectField(value, field)
}

func (vm *VM) markExplicitSObjectField(value *Value, field string) {
	if value == nil || value.Kind != ValueObject || strings.TrimSpace(field) == "" {
		return
	}
	if value.Fields == nil {
		value.Fields = make(map[string]Value)
	}
	selected, ok := value.Fields[sobjectExplicitFieldsField]
	if !ok || selected.Kind != ValueMap {
		selected = newSObjectFieldMarker()
	}
	name := strings.ToLower(field)
	encoded := "string:" + name
	_, alreadyExplicit := selected.Coll.GetMap()[encoded]
	vm.setSObjectMarkerEntry(value, sobjectExplicitFieldsField, &selected, encoded)
	if selected.Coll.GetMapKeys() != nil {
		selected.Coll.GetMapKeys()[encoded] = String(name)
	}
	// JSON preserves the first assignment position on update.
	if !alreadyExplicit {
		selected.AddMapOrder(encoded)
	}
	value.Fields[sobjectExplicitFieldsField] = selected
}

func isExplicitSObjectField(value Value, field string) bool {
	field = strings.TrimSpace(field)
	if value.Fields == nil || field == "" {
		return false
	}
	selected, ok := value.Fields[sobjectExplicitFieldsField]
	if !ok || selected.Kind != ValueMap {
		return false
	}
	flag, ok := selected.Coll.GetMap()["string:"+strings.ToLower(field)]
	return ok && flag.Kind == ValueBool && flag.Bool
}

func explicitSObjectFieldNames(value Value) []string {
	if value.Fields == nil {
		return nil
	}
	selected, ok := value.Fields[sobjectExplicitFieldsField]
	if !ok || selected.Kind != ValueMap {
		return nil
	}
	fields := make([]string, 0, len(selected.Coll.GetMap()))
	for _, key := range orderedValueMapKeys(selected) {
		flag := selected.Coll.GetMap()[key]
		if flag.Kind != ValueBool || !flag.Bool {
			continue
		}
		if strings.HasPrefix(key, "string:") {
			fields = append(fields, strings.TrimPrefix(key, "string:"))
		}
	}
	return fields
}

// explicitSObjectFieldNamesInInsertionOrder is the serialization counterpart
// to markExplicitSObjectField for custom metadata. Its marker preserves the
// first explicit assignment of each field and does not move it on update.
func explicitSObjectFieldNamesInInsertionOrder(value Value) []string {
	if value.Fields == nil {
		return nil
	}
	selected, ok := value.Fields[sobjectExplicitFieldsField]
	if !ok || selected.Kind != ValueMap {
		return nil
	}
	fields := make([]string, 0, len(selected.Coll.GetMap()))
	for _, key := range selected.Coll.GetMapOrder() {
		flag := selected.Coll.GetMap()[key]
		if flag.Kind != ValueBool || !flag.Bool || !strings.HasPrefix(key, "string:") {
			continue
		}
		fields = append(fields, strings.TrimPrefix(key, "string:"))
	}
	return fields
}

func unmarkExplicitSObjectField(value *Value, field string) {
	if value == nil || value.Kind != ValueObject || value.Fields == nil || strings.TrimSpace(field) == "" {
		return
	}
	selected, ok := value.Fields[sobjectExplicitFieldsField]
	if !ok || selected.Kind != ValueMap {
		return
	}
	delete(selected.Coll.GetMap(), mapKey(String(strings.ToLower(field))))
	if len(selected.Coll.GetMap()) == 0 && len(selected.Fields) == 0 {
		delete(value.Fields, sobjectExplicitFieldsField)
		return
	}
	value.Fields[sobjectExplicitFieldsField] = selected
}

// Each marker is a real Map in the retained record, including its first
// insertion into the record and subsequent insertions into that same Map.
func (vm *VM) setSObjectMarkerEntry(owner *Value, name string, marker *Value, key string) {
	if vm != nil {
		vm.noteHeapStaticWrite(*owner)
		vm.noteHeapStaticWrite(*marker)
	}
	if vm == nil || vm.heapAccount == nil {
		if vm != nil && vm.hb.valid {
			if old := owner.Fields[name]; old.Kind != ValueMap || old.Ref != marker.Ref {
				vm.heapBoundGrow(*owner, heapSlotSize+len(name), Value{}, *marker)
			}
			if _, exists := marker.Coll.GetMap()[key]; !exists {
				vm.heapBoundGrow(*marker, heapMapEntrySize+heapMapKeySize(key), Value{}, Bool(true))
			}
		}
		marker.Coll.GetMap()[key] = Bool(true)
		return
	}
	if old := owner.Fields[name]; old.Kind != ValueMap || old.Ref != marker.Ref {
		vm.heapFieldChange(*owner, name, *marker)
	}
	vm.setHeapMapEntry(*marker, key, Bool(true))
}

func (vm *VM) markAssignedSObjectField(value *Value, field string) {
	vm.markUnorderedSObjectField(value, sobjectSetFieldsField, field)
	vm.markUserSetSObjectField(value, field)
	vm.markQueriedSObjectField(value, field)
}

func markSetSObjectField(value *Value, field string) {
	(*VM)(nil).markUnorderedSObjectField(value, sobjectSetFieldsField, field)
}

func (vm *VM) markUnorderedSObjectField(value *Value, marker, field string) {
	if value == nil || value.Kind != ValueObject || strings.TrimSpace(field) == "" {
		return
	}
	if value.Fields == nil {
		value.Fields = make(map[string]Value)
	}
	selected, ok := value.Fields[marker]
	if !ok || selected.Kind != ValueMap {
		selected = newSObjectFieldMarker()
	}
	name := strings.ToLower(field)
	encoded := "string:" + name
	vm.setSObjectMarkerEntry(value, marker, &selected, encoded)
	if selected.Coll.GetMapKeys() != nil {
		selected.Coll.GetMapKeys()[encoded] = String(name)
	}
	value.Fields[marker] = selected
}

func markUserSetSObjectField(value *Value, field string) {
	(*VM)(nil).markUserSetSObjectField(value, field)
}

func (vm *VM) markUserSetSObjectField(value *Value, field string) {
	if value == nil || value.Kind != ValueObject || strings.TrimSpace(field) == "" {
		return
	}
	if value.Fields == nil {
		value.Fields = make(map[string]Value)
	}
	selected, ok := value.Fields[sobjectUserSetFieldsField]
	if !ok || selected.Kind != ValueMap {
		selected = Map()
		selected.Type = "Map<String,Boolean>"
	}
	keyValue := String(strings.ToLower(field))
	encoded := mapKey(keyValue)
	vm.setSObjectMarkerEntry(value, sobjectUserSetFieldsField, &selected, encoded)
	if selected.Coll.GetMapKeys() == nil {
		selected.SetMapKeys(make(map[string]Value))
	}
	selected.Coll.GetMapKeys()[encoded] = keyValue
	value.Fields[sobjectUserSetFieldsField] = selected
	vm.markSObjectModifiedSinceQuery(value)
}

func markDefaultedSObjectField(value *Value, field string) {
	(*VM)(nil).markUnorderedSObjectField(value, sobjectDefaultedFieldsField, field)
}

func isDefaultedSObjectField(value Value, field string) bool {
	if value.Fields == nil || strings.TrimSpace(field) == "" {
		return false
	}
	selected, ok := value.Fields[sobjectDefaultedFieldsField]
	if !ok || selected.Kind != ValueMap {
		return false
	}
	flag, ok := sobjectFieldMark(selected.Coll.GetMap(), field)
	return ok && flag.Kind == ValueBool && flag.Bool
}

// sobjectFieldMark finds a field in one of a record's marker maps, whose keys
// are mapKey of the lowered name. A heap reading asks for every field of every
// record it reaches, so a plain name builds its key on the stack.
func sobjectFieldMark(marks map[string]Value, field string) (Value, bool) {
	const prefix = string(ValueString) + ":"
	var buf [128]byte
	if len(marks) == 0 {
		return Value{}, false
	}
	if len(prefix)+len(field) > len(buf) {
		flag, ok := marks[mapKey(String(strings.ToLower(field)))]
		return flag, ok
	}
	key := append(buf[:0], prefix...)
	for i := 0; i < len(field); i++ {
		c := field[i]
		if c >= utf8.RuneSelf {
			flag, ok := marks[mapKey(String(strings.ToLower(field)))]
			return flag, ok
		}
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		key = append(key, c)
	}
	flag, ok := marks[string(key)]
	return flag, ok
}

func isUserSetSObjectField(value Value, field string) bool {
	if value.Fields == nil || strings.TrimSpace(field) == "" {
		return false
	}
	selected, ok := value.Fields[sobjectUserSetFieldsField]
	if !ok || selected.Kind != ValueMap {
		return false
	}
	flag, ok := selected.Coll.GetMap()[mapKey(String(strings.ToLower(field)))]
	return ok && flag.Kind == ValueBool && flag.Bool
}

func isSetSObjectField(value Value, field string) bool {
	if value.Fields == nil || strings.TrimSpace(field) == "" {
		return false
	}
	selected, ok := value.Fields[sobjectSetFieldsField]
	if !ok || selected.Kind != ValueMap {
		return false
	}
	flag, ok := selected.Coll.GetMap()[mapKey(String(strings.ToLower(field)))]
	return ok && flag.Kind == ValueBool && flag.Bool
}

func setExplicitSObjectField(value *Value, field string, fieldValue Value) {
	setExplicitSObjectFieldKeeping(value, field, fieldValue, nil)
}

// setExplicitSObjectFieldKeeping is setExplicitSObjectField with a predicate
// preserving alias candidates that are distinct namespace twins.
func setExplicitSObjectFieldKeeping(value *Value, field string, fieldValue Value, vm *VM) {
	if value == nil || value.Kind != ValueObject {
		return
	}
	if value.Fields == nil {
		value.Fields = make(map[string]Value)
	}
	clearScaleZeroNumberDynamicInput(value, field)
	if _, ok := value.Fields[sobjectSavedReferenceFields]; ok {
		vm.unmarkSObjectFieldMarker(value, sobjectSavedReferenceFields, field)
	}
	clearSObjectFieldAliasValues(value, field, vm)
	vm.unmarkSObjectFieldMarker(value, sobjectDefaultedFieldsField, field)
	if vm != nil {
		vm.heapFieldChange(*value, field, fieldValue)
	}
	value.Fields[field] = fieldValue
	vm.markExplicitSObjectField(value, field)
	if fieldValue.Kind == ValueNull {
		vm.markNullAddressStateCountryCounterpart(value, field)
	}
}

func clearSObjectFieldAliasValues(value *Value, field string, vm *VM) {
	if value == nil || value.Fields == nil || strings.TrimSpace(field) == "" {
		return
	}
	stripped := storage.StripAnyNamespaceToken(field)
	if stripped == "" {
		return
	}
	objectNamespace, _ := namespaceTokenPrefix(value.Type)
	fieldNamespace, fieldNamespaced := namespaceTokenPrefix(field)
	for candidate := range value.Fields {
		if candidate == field || isInternalSObjectField(candidate) {
			continue
		}
		if !strings.EqualFold(storage.StripAnyNamespaceToken(candidate), stripped) {
			continue
		}
		candidateNamespace, candidateNamespaced := namespaceTokenPrefix(candidate)
		switch {
		case fieldNamespaced && candidateNamespaced && !strings.EqualFold(fieldNamespace, candidateNamespace):
			continue
		case !fieldNamespaced && candidateNamespaced && objectNamespace != "" && !strings.EqualFold(objectNamespace, candidateNamespace):
			continue
		}
		if vm != nil {
			if keep := vm.sObjectNamespaceTwinPredicate(value, field); keep != nil && keep(candidate) {
				continue
			}
			vm.heapFieldChange(*value, candidate, Value{})
		}
		delete(value.Fields, candidate)
		vm.unmarkSObjectFieldMarker(value, sobjectExplicitFieldsField, candidate)
		vm.unmarkSObjectFieldMarker(value, sobjectSetFieldsField, candidate)
		vm.unmarkSObjectFieldMarker(value, sobjectUserSetFieldsField, candidate)
		vm.unmarkSObjectFieldMarker(value, sobjectDefaultedFieldsField, candidate)
		vm.unmarkSObjectFieldMarker(value, sobjectQueriedFieldsField, candidate)
	}
}

func namespaceTokenPrefix(name string) (string, bool) {
	first := strings.Index(name, "__")
	if first <= 0 || first+2 >= len(name) {
		return "", false
	}
	rest := name[first+2:]
	if !strings.Contains(rest, "__") {
		return "", false
	}
	return name[:first], true
}

func unmarkSObjectFieldMarker(value *Value, marker, field string) {
	(*VM)(nil).unmarkSObjectFieldMarker(value, marker, field)
}

func (vm *VM) unmarkSObjectFieldMarker(value *Value, marker, field string) {
	if value == nil || value.Fields == nil || strings.TrimSpace(field) == "" {
		return
	}
	selected, ok := value.Fields[marker]
	if !ok || selected.Kind != ValueMap {
		return
	}
	key := mapKey(String(strings.ToLower(field)))
	if vm != nil {
		vm.deleteHeapMapEntry(selected, key)
	} else {
		delete(selected.Coll.GetMap(), key)
	}
	delete(selected.Coll.GetMapKeys(), key)
	if len(selected.Coll.GetMap()) == 0 && len(selected.Fields) == 0 {
		if vm != nil {
			vm.heapFieldChange(*value, marker, Value{})
		}
		delete(value.Fields, marker)
		return
	}
	value.Fields[marker] = selected
}

func (vm *VM) markNullAddressStateCountryCounterpart(value *Value, field string) {
	counterpart := addressStateCountryCounterpartField(field)
	if counterpart == "" {
		return
	}
	if _, _, ok := objectFieldValue(*value, counterpart); !ok {
		return
	}
	if vm != nil {
		vm.heapFieldChange(*value, counterpart, Null)
	}
	value.Fields[counterpart] = Null
	vm.markExplicitSObjectField(value, counterpart)
	vm.markQueriedSObjectField(value, counterpart)
}

func addressStateCountryCounterpartField(field string) string {
	for _, suffix := range []string{"StateCode", "CountryCode"} {
		if strings.HasSuffix(field, suffix) {
			return strings.TrimSuffix(field, "Code")
		}
	}
	for _, suffix := range []string{"State", "Country"} {
		if strings.HasSuffix(field, suffix) && !strings.HasSuffix(field, suffix+"Code") {
			return field + "Code"
		}
	}
	return ""
}

func markTriggerSObject(value *Value) {
	if value == nil || value.Kind != ValueObject {
		return
	}
	if value.Fields == nil {
		value.Fields = make(map[string]Value)
	}
	value.Fields[sobjectTriggerField] = Bool(true)
}

func isTriggerSObject(value Value) bool {
	if value.Kind != ValueObject || value.Fields == nil {
		return false
	}
	marker, ok := value.Fields[sobjectTriggerField]
	return ok && marker.Kind == ValueBool && marker.Bool
}

func isParentProjectionSObject(value Value) bool {
	if value.Kind != ValueObject || value.Fields == nil {
		return false
	}
	marker, ok := value.Fields[sobjectParentProjectionField]
	return ok && marker.Kind == ValueBool && marker.Bool
}

func queriedSObjectFieldsValue(objectName string, fields map[string]bool) Value {
	value := Map()
	value.Type = "Map<String,Boolean>"
	value.Coll.GetMap()[mapKey(String("object"))] = String(objectName)
	value.Coll.GetMapKeys()[mapKey(String("object"))] = String("object")
	value.Coll.GetMap()[mapKey(String("id"))] = Bool(true)
	value.Coll.GetMapKeys()[mapKey(String("id"))] = String("id")
	for field := range fields {
		value.Coll.GetMap()[mapKey(String(field))] = Bool(true)
		value.Coll.GetMapKeys()[mapKey(String(field))] = String(field)
	}
	return value
}

func markQueriedSObjectField(value *Value, field string) {
	(*VM)(nil).markQueriedSObjectField(value, field)
}

func (vm *VM) markQueriedSObjectField(value *Value, field string) {
	if value == nil || value.Kind != ValueObject || value.Fields == nil || strings.TrimSpace(field) == "" {
		return
	}
	selected, ok := value.Fields[sobjectQueriedFieldsField]
	if !ok || selected.Kind != ValueMap {
		return
	}
	vm.setSObjectMarkerEntry(value, sobjectQueriedFieldsField, &selected, mapKey(String(strings.ToLower(field))))
	value.Fields[sobjectQueriedFieldsField] = selected
}

func unmarkQueriedSObjectField(value *Value, field string) {
	if value == nil || value.Kind != ValueObject || value.Fields == nil || strings.TrimSpace(field) == "" {
		return
	}
	deleteObjectField(value.Fields[jsonSObjectQueryProjectionField].Fields, field)
	selected, ok := value.Fields[sobjectQueriedFieldsField]
	if !ok || selected.Kind != ValueMap {
		return
	}
	delete(selected.Coll.GetMap(), mapKey(String(strings.ToLower(field))))
	value.Fields[sobjectQueriedFieldsField] = selected
}

func markStrippedChildRelationship(value *Value, field string) {
	if value == nil || value.Kind != ValueObject || strings.TrimSpace(field) == "" {
		return
	}
	if value.Fields == nil {
		value.Fields = make(map[string]Value)
	}
	selected, ok := value.Fields[sobjectStrippedChildRelationshipsField]
	if !ok || selected.Kind != ValueMap {
		selected = Map()
		selected.Type = "Map<String,Boolean>"
	}
	key := strings.ToLower(field)
	selected.Coll.GetMap()[mapKey(String(key))] = Bool(true)
	selected.Coll.GetMapKeys()[mapKey(String(key))] = String(key)
	value.Fields[sobjectStrippedChildRelationshipsField] = selected
}

func strippedChildRelationship(value Value, field string) bool {
	selected, ok := value.Fields[sobjectStrippedChildRelationshipsField]
	if !ok || selected.Kind != ValueMap {
		return false
	}
	got, ok := selected.Coll.GetMap()[mapKey(String(strings.ToLower(field)))]
	return ok && got.Kind == ValueBool && got.Bool
}

func dmlVisibleSObjectFields(value *Value) map[string]bool {
	fields := map[string]bool{"id": true, "lastmodifiedbyid": true}
	if value == nil || value.Kind != ValueObject {
		return fields
	}
	for field := range value.Fields {
		if isInternalSObjectField(field) || isSObjectSystemField(field) || isDefaultedSObjectField(*value, field) {
			continue
		}
		fields[strings.ToLower(field)] = true
	}
	return fields
}

func (vm *VM) unqueriedSObjectFieldError(receiver Value, field string, enforceDML bool) error {
	if receiver.Kind != ValueObject {
		return nil
	}
	if marker, ok := receiver.Fields[sobjectDMLAccessibleField]; ok && marker.Kind == ValueBool && marker.Bool {
		// Direct property reads on a caller-owned DML value may expose fields
		// already present on that value. The stricter "queried field" contract
		// applies to SObject.get()/getSObjects(), which pass enforceDML=true.
		if !enforceDML {
			return nil
		}
		if isDefaultedSObjectField(receiver, field) {
			return nil
		}
		// A caller-owned DML value has a deliberately narrow projection: ordinary
		// fields that were not assigned by the caller read as null, and calculated
		// or summary fields are not materialized until a query/trigger view. They
		// must not be mistaken for SOQL omissions. Platform-maintained fields are
		// the exception; their omission remains observable through get().
		if !isSObjectSystemField(field) {
			return nil
		}
	}
	selected, ok := receiver.Fields[sobjectQueriedFieldsField]
	if !ok || selected.Kind != ValueMap {
		return nil
	}
	if vm.queriedSObjectFieldsIncludes(receiver, field) {
		return nil
	}
	if isExplicitSObjectField(receiver, field) {
		return nil
	}
	if vm.legacyModifiedQueryCanReadNull(receiver, field) {
		return nil
	}
	if vm.loadedChildRelationshipForField(receiver, field) {
		return nil
	}
	if vm.loadedParentRelationshipForField(receiver, field) {
		return nil
	}
	// Omitted lookups and parents remain unavailable even when the stored
	// relationship is null. DML and trigger views retain their separate rules.
	if !isTriggerSObject(receiver) {
		if relation, exists := vm.parentRelationshipForName(receiver, field); exists {
			// Queried custom metadata and FieldDefinition rows must select their
			// named-metadata parents. Other virtual schema references retain their
			// existing resolver.
			_, reference, known := vm.sObjectFieldDefinition(receiver.Type, relation.Field)
			_, _, kind, custom := vm.customDataObject(receiver.Type)
			requiresSelectedParent := (custom && kind == "custom metadata") || strings.EqualFold(receiver.Type, "FieldDefinition")
			if requiresSelectedParent || (!known || !fieldReferencesNamedMetadata(reference)) && !isParentProjectionSObject(receiver) {
				return newExceptionError("SObjectException", fmt.Sprintf("SObject row was retrieved via SOQL without querying the requested field: %s.%s", receiver.Type, field))
			}
		}
	}
	if !isTriggerSObject(receiver) && !isParentProjectionSObject(receiver) {
		if _, definition, exists := vm.sObjectFieldDefinition(receiver.Type, field); exists && definition.Type == storage.FieldReference {
			return newExceptionError("SObjectException", fmt.Sprintf("SObject row was retrieved via SOQL without querying the requested field: %s.%s", receiver.Type, field))
		}
	}
	if vm.unqueriedLookupFieldCanDefaultNull(receiver, field) {
		return nil
	}
	if vm.unqueriedStoredMissingFieldCanDefaultNull(receiver, field) {
		return nil
	}
	if _, ok := vm.unqueriedStoredDefaultFieldValue(receiver, field); ok {
		return nil
	}
	if vm.unqueriedParentRelationshipCanDefaultNull(receiver, field) {
		return nil
	}
	if vm.unqueriedChildRelationshipOnParentProjectionCanDefaultEmpty(receiver, field) {
		return nil
	}
	if !enforceDML {
		if _, ok := vm.jsonSObjectChildRelationshipType(receiver.Type, field); ok {
			return nil
		}
	}
	return newExceptionError("SObjectException", fmt.Sprintf("SObject row was retrieved via SOQL without querying the requested field: %s.%s", receiver.Type, field))
}

func (vm *VM) unqueriedStoredDefaultFieldValue(receiver Value, field string) (Value, bool) {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject || receiver.Fields == nil {
		return Null, false
	}
	if marker, ok := receiver.Fields[sobjectDMLAccessibleField]; ok && marker.Kind == ValueBool && marker.Bool {
		return Null, false
	}
	objectName := receiver.Type
	if resolved, ok := vm.resolveObjectName(objectName); ok {
		objectName = resolved
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return Null, false
	}
	canonical := field
	if resolved, ok := storage.ResolveFieldName(object.Definition, vm.Org.Namespace, field); ok {
		canonical = resolved
	}
	fieldDef, ok := object.Definition.Fields[canonical]
	if !ok {
		return Null, false
	}
	// A stored custom Number field stays unqueried even if its value is
	// numerically equal to its configured default.
	if strings.HasSuffix(strings.ToLower(canonical), "__c") && fieldDef.Type == storage.FieldDecimal && strings.EqualFold(fieldDef.DisplayType, "DOUBLE") {
		return Null, false
	}
	if unqueriedStoredDefaultFieldMustRemainHidden(canonical) {
		return Null, false
	}
	// A stored, read-only derived value is not made selected by matching its
	// schema default. Its query projection remains authoritative.
	if !storage.FieldFlagValue(fieldDef.Createable, true) && !storage.FieldFlagValue(fieldDef.Updateable, true) {
		return Null, false
	}
	if strings.TrimSpace(fieldDef.DefaultValue) == "" {
		return Null, false
	}
	record := storage.Record{Object: objectName, Fields: map[string]storage.Value{}}
	id := sObjectIDFromFields(receiver.Fields)
	if id == "" {
		return Null, false
	}
	stored, ok := vm.findOrgRecord(objectName, id)
	if !ok {
		return Null, false
	}
	record = stored
	defaultValue, ok := vm.defaultValueForRecordField(object.Definition, record, fieldDef, false)
	if !ok || defaultValue.Kind == storage.ValueNull {
		return Null, false
	}
	if rawRecordTypeDefaultStorageValue(defaultValue, fieldDef) {
		return Null, false
	}
	if record.HasExplicitNull(canonical) {
		return Null, false
	}
	if current, ok := record.GetField(canonical); ok && !storageValuesEqualForVM(fieldDef, current, defaultValue) {
		return Null, false
	}
	if _, fieldValue, exists := objectFieldValue(receiver, field); exists {
		current, err := storageValueFromVMForField(fieldValue, fieldDef)
		if err != nil || !storageValuesEqualForVM(fieldDef, current, defaultValue) {
			return Null, false
		}
	}
	return vmValueFromStorage(defaultValue), true
}

func unqueriedStoredDefaultFieldMustRemainHidden(field string) bool {
	switch strings.ToLower(strings.TrimSpace(field)) {
	case "createddate", "createdbyid", "lastmodifieddate", "lastmodifiedbyid", "systemmodstamp", "isdeleted":
		return true
	default:
		return false
	}
}

func (vm *VM) unqueriedStoredMissingFieldCanDefaultNull(receiver Value, field string) bool {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject || receiver.Fields == nil {
		return false
	}
	objectName := receiver.Type
	if resolved, ok := vm.resolveObjectName(objectName); ok {
		objectName = resolved
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return false
	}
	canonical := field
	if resolved, ok := storage.ResolveFieldName(object.Definition, vm.Org.Namespace, field); ok {
		canonical = resolved
	}
	fieldDef, ok := object.Definition.Fields[canonical]
	if !ok {
		return false
	}
	if fieldDef.Type != storage.FieldReference {
		return false
	}
	if unqueriedStoredDefaultFieldMustRemainHidden(canonical) {
		return false
	}
	id := sObjectIDFromFields(receiver.Fields)
	if id == "" {
		return false
	}
	stored, ok := vm.findOrgRecord(objectName, id)
	if !ok {
		return false
	}
	if stored.HasExplicitNull(canonical) {
		return true
	}
	_, hasStored := stored.GetField(canonical)
	return !hasStored
}

func (vm *VM) unqueriedChildRelationshipOnParentProjectionCanDefaultEmpty(receiver Value, field string) bool {
	if receiver.Kind != ValueObject || receiver.Fields == nil {
		return false
	}
	marker, ok := receiver.Fields[sobjectParentProjectionField]
	if !ok || marker.Kind != ValueBool || !marker.Bool {
		return false
	}
	_, ok = vm.jsonSObjectChildRelationshipType(receiver.Type, field)
	return ok
}

func (vm *VM) lazyChildRelationshipValue(receiver Value, field string) (Value, bool) {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject || receiver.Fields == nil || strings.TrimSpace(receiver.Type) == "" || strings.TrimSpace(field) == "" {
		return Null, false
	}
	parentID := sObjectIDFromFields(receiver.Fields)
	if parentID == "" {
		return Null, false
	}
	parentObject, ok := vm.resolveObjectName(receiver.Type)
	if !ok {
		parentObject = receiver.Type
	}
	lookup := vm.lazyChildRelationshipLookup(parentObject, field)
	if !lookup.OK {
		return Null, false
	}
	children := []Value(nil)
	seen := map[storage.ID]bool{}
	for _, target := range lookup.Targets {
		childState, ok := vm.Org.Objects[target.ChildName]
		if !ok {
			continue
		}
		children = vm.appendLazyChildRelationshipRecords(children, seen, target.ChildName, childState, target.LookupField, parentID)
	}
	list := List(children...)
	list.Type = "List<" + lookup.ChildType + ">"
	return list, true
}

func (vm *VM) lazyChildRelationshipLookup(parentObject, field string) lazyChildRelationshipLookup {
	vm.ensureMetadataCacheGeneration()
	api := vm.currentSourceAPIVersion()
	key := strings.ToLower(strings.TrimSpace(parentObject)) + "\x00" + strings.ToLower(strings.TrimSpace(field)) + "\x00" + api
	if vm.lazyChildRelCache == nil {
		vm.lazyChildRelCache = newLazyChildRelationshipLookupCache()
	}
	if cached, ok := vm.lazyChildRelCache.load(key); ok {
		return cached
	}
	lookup := lazyChildRelationshipLookup{}
	childMatches := []string(nil)
	for _, childName := range vm.childRelationshipCandidateNames(parentObject) {
		childRelationshipScanVisits.Add(1)
		childState, ok := vm.Org.Objects[childName]
		if !ok || storage.IsChangeEventObject(childState.Definition) {
			continue
		}
		for _, relation := range childState.Definition.Relations {
			if !storage.PlatformChildRelationshipAvailableAtVersion(parentObject, childName, relation.Field, api) {
				continue
			}
			if !relationshipTargetsObject(relation, parentObject) || strings.TrimSpace(relation.Field) == "" {
				continue
			}
			childRelationshipName := relation.ChildRelationship
			if childRelationshipName == "" && canDeriveChildRelationshipName(parentObject, childName, relation) {
				childRelationshipName = derivedVMChildRelationshipName(childState.Definition, relation.Field)
			}
			if childRelationshipName == "" || !vmRelationshipNameMatches(vm.Org.Namespace, childRelationshipName, field) {
				continue
			}
			childMatches = appendUniqueStringFold(childMatches, childName)
			lookup.Targets = append(lookup.Targets, lazyChildRelationshipTarget{ChildName: childName, LookupField: relation.Field})
		}
		for fieldName, fieldDef := range childState.Definition.Fields {
			if fieldDef.Type != storage.FieldReference || len(fieldDef.ReferenceTo) == 0 {
				continue
			}
			if !relationshipTargetsObject(storage.Relationship{ParentObjects: fieldDef.ReferenceTo}, parentObject) {
				continue
			}
			if fieldDef.APIName == "" {
				fieldDef.APIName = fieldName
			}
			if !storage.PlatformChildRelationshipAvailableAtVersion(parentObject, childName, fieldDef.APIName, api) {
				continue
			}
			for _, childRelationshipName := range vmFieldChildRelationshipNames(childState.Definition, fieldDef) {
				if !vmRelationshipNameMatches(vm.Org.Namespace, childRelationshipName, field) {
					continue
				}
				childMatches = appendUniqueStringFold(childMatches, childName)
				lookup.Targets = append(lookup.Targets, lazyChildRelationshipTarget{ChildName: childName, LookupField: fieldDef.APIName})
			}
		}
	}
	if childType := vm.bestChildRelationshipObject(childMatches); childType != "" {
		lookup.ChildType = childType
		lookup.Targets = lazyChildRelationshipTargetsForChild(lookup.Targets, childType)
	}
	lookup.OK = lookup.ChildType != ""
	return vm.lazyChildRelCache.store(key, lookup)
}

func lazyChildRelationshipTargetsForChild(targets []lazyChildRelationshipTarget, childType string) []lazyChildRelationshipTarget {
	if childType == "" || len(targets) == 0 {
		return targets
	}
	out := targets[:0]
	for _, target := range targets {
		if strings.EqualFold(target.ChildName, childType) {
			out = append(out, target)
		}
	}
	return out
}

func (vm *VM) clearLazyChildRelationshipCache() {
	if vm.lazyChildRelCache != nil {
		vm.lazyChildRelCache = newLazyChildRelationshipLookupCache()
	}
}

func (vm *VM) appendLazyChildRelationshipRecords(out []Value, seen map[storage.ID]bool, childName string, childState storage.ObjectState, lookupField string, parentID storage.ID) []Value {
	if parentID == "" {
		return out
	}
	ids := make([]string, 0, len(childState.Records))
	if indexed, ok := storage.LookupIndex(childState, lookupField, storage.IDValue(parentID)); ok && len(indexed) > 0 {
		for _, id := range indexed {
			ids = append(ids, string(id))
		}
	} else {
		for id, record := range childState.Records {
			if record.System.IsDeleted {
				continue
			}
			value, ok := record.GetField(lookupField)
			if !ok || !storage.IDsEqual(storageIDFromValue(value), parentID) {
				continue
			}
			ids = append(ids, string(id))
		}
	}
	sort.Strings(ids)
	convertRecord := vm.recordConverterForOrg(vm.Org)
	for _, idText := range ids {
		id := storage.ID(idText)
		if seen[id] {
			continue
		}
		record, ok := childState.Records[id]
		if !ok || record.System.IsDeleted {
			continue
		}
		record.Object = childName
		out = append(out, convertRecord(record))
		seen[id] = true
	}
	return out
}

func (vm *VM) loadedChildRelationshipForField(receiver Value, field string) bool {
	_, _, ok := vm.loadedChildRelationshipValue(receiver, field)
	return ok
}

func (vm *VM) loadedChildRelationshipValue(receiver Value, field string) (string, Value, bool) {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject || strings.TrimSpace(receiver.Type) == "" || strings.TrimSpace(field) == "" {
		return "", Null, false
	}
	parentObject, ok := vm.resolveObjectName(receiver.Type)
	if !ok {
		parentObject = receiver.Type
	}
	lookup := vm.loadedChildRelationshipLookup(receiver.Type, parentObject, field)
	if len(lookup.ChildRelationshipNames) == 0 {
		return "", Null, false
	}
	parentRelationshipExists := lookup.ParentRelationshipExists
	for _, candidate := range lookup.CandidateNames {
		if actualName, value, ok := objectFieldValue(receiver, candidate); ok && loadedChildRelationshipRuntimeValue(value) {
			if parentRelationshipExists && value.Kind == ValueNull {
				continue
			}
			return actualName, value, true
		}
	}
	for actualName, value := range receiver.Fields {
		if !loadedChildRelationshipRuntimeValue(value) {
			continue
		}
		for _, childRelationshipName := range lookup.ChildRelationshipNames {
			if vmRelationshipNameMatches(vm.Org.Namespace, childRelationshipName, actualName) {
				if parentRelationshipExists && value.Kind == ValueNull {
					continue
				}
				return actualName, value, true
			}
		}
	}
	return "", Null, false
}

func (vm *VM) loadedChildRelationshipLookup(receiverType, parentObject, field string) loadedChildRelationshipLookup {
	vm.ensureMetadataCacheGeneration()
	api := vm.currentSourceAPIVersion()
	key := strings.ToLower(strings.TrimSpace(receiverType)) + "\x00" + strings.ToLower(strings.TrimSpace(parentObject)) + "\x00" + strings.ToLower(strings.TrimSpace(field)) + "\x00" + api
	if vm.loadedChildRelCache == nil {
		vm.loadedChildRelCache = newLoadedChildRelationshipLookupCache()
	}
	if cached, ok := vm.loadedChildRelCache.load(key); ok {
		return cached
	}
	lookup := loadedChildRelationshipLookup{
		ParentRelationshipExists: vm.sObjectParentRelationshipField(receiverType, field),
	}
	for _, childName := range vm.loadedChildRelationshipCandidateNames(parentObject) {
		childRelationshipScanVisits.Add(1)
		childState, ok := vm.Org.Objects[childName]
		if !ok || storage.IsChangeEventObject(childState.Definition) {
			continue
		}
		for _, relation := range childState.Definition.Relations {
			if !storage.PlatformChildRelationshipAvailableAtVersion(parentObject, childName, relation.Field, api) {
				continue
			}
			if !relationshipTargetsObject(relation, parentObject) {
				continue
			}
			childRelationshipName := relation.ChildRelationship
			if childRelationshipName == "" && canDeriveChildRelationshipName(parentObject, childName, relation) {
				childRelationshipName = derivedVMChildRelationshipName(childState.Definition, relation.Field)
			}
			if childRelationshipName == "" || !vmRelationshipNameMatches(vm.Org.Namespace, childRelationshipName, field) {
				continue
			}
			lookup.ChildRelationshipNames = appendUniqueStringFold(lookup.ChildRelationshipNames, childRelationshipName)
			if vm.Org.Namespace != "" {
				lookup.CandidateNames = appendUniqueStringFold(lookup.CandidateNames, storage.NamespaceTokenName(vm.Org.Namespace, childRelationshipName))
				lookup.CandidateNames = appendUniqueStringFold(lookup.CandidateNames, storage.NamespaceTokenName(vm.Org.Namespace, field))
			}
			lookup.CandidateNames = appendUniqueStringFold(lookup.CandidateNames, childRelationshipName)
			lookup.CandidateNames = appendUniqueStringFold(lookup.CandidateNames, field)
		}
	}
	if len(lookup.ChildRelationshipNames) == 0 {
		for _, child := range vm.contentChildRelationships(parentObject) {
			name := child.relationship.ChildRelationship
			if vmRelationshipNameMatches(vm.Org.Namespace, name, field) {
				lookup.ChildRelationshipNames = appendUniqueStringFold(lookup.ChildRelationshipNames, name)
				lookup.CandidateNames = appendUniqueStringFold(lookup.CandidateNames, name)
				lookup.CandidateNames = appendUniqueStringFold(lookup.CandidateNames, field)
			}
		}
	}
	return vm.loadedChildRelCache.store(key, lookup)
}

func loadedChildRelationshipRuntimeValue(value Value) bool {
	return value.Kind == ValueList || value.Kind == ValueNull
}

func (vm *VM) unqueriedParentRelationshipCanDefaultNull(receiver Value, field string) bool {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject || strings.TrimSpace(receiver.Type) == "" {
		return false
	}
	objectName, ok := vm.resolveObjectName(receiver.Type)
	if !ok {
		return false
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return false
	}
	for name, fieldDef := range object.Definition.Fields {
		apiName := fieldDef.APIName
		if apiName == "" {
			apiName = name
		}
		if fieldDef.Type == storage.FieldReference && vmParentRelationshipNameMatches(vm.Org.Namespace, apiName, field) {
			// Metadata relationships retain their metadata resolver; they do not
			// follow the ordinary record-lookup projection rule.
			if storage.IsCustomMetadataDefinition(object.Definition) || fieldReferencesNamedMetadata(fieldDef) {
				return true
			}
			// A populated ordinary lookup does not select its parent relationship.
			// Only a missing parent can default to null for an omitted projection.
			_, lookupValue, exists := objectFieldValue(receiver, apiName)
			if !exists {
				lookupValue, exists = vm.storedSObjectFieldValueIgnoringProjection(receiver, apiName)
			}
			return !exists || lookupValue.Kind == ValueNull
		}
	}
	return false
}

func (vm *VM) unqueriedLookupFieldCanDefaultNull(receiver Value, field string) bool {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject || strings.TrimSpace(receiver.Type) == "" {
		return false
	}
	objectName, ok := vm.resolveObjectName(receiver.Type)
	if !ok {
		return false
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return false
	}
	fieldName := vm.resolveSObjectFieldName(receiver.Type, field)
	fieldDef, ok := object.Definition.Fields[fieldName]
	return ok && fieldDef.Type == storage.FieldReference
}

func (vm *VM) loadedParentRelationshipForField(receiver Value, field string) bool {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject || strings.TrimSpace(receiver.Type) == "" {
		return false
	}
	// A materialized parent is a loaded relationship even when the selection
	// marker omits it, as with TYPEOF. A lookup Id alone is not a loaded parent.
	if relation, ok := vm.parentRelationshipForName(receiver, field); ok {
		for _, alias := range parentRelationshipFieldAliases(relation, field) {
			if _, value, exists := objectFieldValue(receiver, alias); exists && value.Kind == ValueObject {
				return true
			}
		}
	}
	objectName, ok := vm.resolveObjectName(receiver.Type)
	if !ok {
		return false
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return false
	}
	relationship, ok := vm.parentRelationshipNameForField(object.Definition, field)
	if !ok {
		if strings.HasSuffix(field, "__c") {
			relationship = strings.TrimSuffix(field, "__c") + "__r"
		} else if strings.HasSuffix(field, "Id") && len(field) > len("Id") {
			relationship = strings.TrimSuffix(field, "Id")
		}
	}
	if relationship == "" {
		return false
	}
	_, value, exists := objectFieldValue(receiver, relationship)
	return exists && value.Kind != ValueNull
}

func sobjectReadOnlyReason(value Value) (string, bool) {
	if value.Kind != ValueObject {
		return "", false
	}
	reason, ok := value.Fields[sobjectReadOnlyField]
	if !ok || reason.Kind != ValueString || reason.Text == "" {
		return "", false
	}
	return reason.Text, true
}

func addSObjectError(value *Value, message string, fields []string, replaceExisting bool) {
	if value.Fields == nil {
		value.Fields = make(map[string]Value)
	}
	errorValue := Object("Database.Error")
	errorValue.Fields["message"] = String(message)
	errorValue.Fields["statusCode"] = String("FIELD_CUSTOM_VALIDATION_EXCEPTION")
	fieldsList := List()
	for _, field := range fields {
		fieldsList.SetList(append(fieldsList.Coll.GetList(), String(field)))
	}
	errorValue.Fields["fields"] = fieldsList
	errorsList, ok := value.Fields[sobjectErrorsField]
	if !ok || errorsList.Kind != ValueList {
		errorsList = List()
	}
	if replaceExisting {
		for i, existing := range errorsList.Coll.GetList() {
			if existing.Kind != ValueObject {
				continue
			}
			existingFields, ok := existing.Fields["fields"]
			if !ok || existingFields.Kind != ValueList || len(existingFields.Coll.GetList()) != len(fields) {
				continue
			}
			matches := true
			for j, field := range fields {
				if existingFields.Coll.GetList()[j].String() != field {
					matches = false
					break
				}
			}
			if matches {
				errorsList.Coll.GetList()[i] = errorValue
				value.Fields[sobjectErrorsField] = errorsList
				return
			}
		}
	}
	errorsList.SetList(append(errorsList.Coll.GetList(), errorValue))
	value.Fields[sobjectErrorsField] = errorsList
}

func sobjectErrors(value Value) []Value {
	errorsList, ok := value.Fields[sobjectErrorsField]
	if !ok || errorsList.Kind != ValueList {
		return nil
	}
	return append([]Value(nil), errorsList.Coll.GetList()...)
}

func dmlResultsFromSObjectErrors(records []storage.Record, values []Value) []dml.Result {
	results := make([]dml.Result, len(records))
	for i, value := range values {
		if i >= len(results) {
			break
		}
		errors := sobjectErrors(value)
		if len(errors) == 0 {
			continue
		}
		dmlErrors := make([]dml.Error, 0, len(errors))
		messages := make([]string, 0, len(errors))
		aggregateFields := make([]string, 0, len(errors))
		for _, errValue := range errors {
			dmlError := dml.Error{
				Message:    "record blocked by addError",
				StatusCode: "FIELD_CUSTOM_VALIDATION_EXCEPTION",
			}
			if errValue.Kind == ValueObject {
				if value, ok := errValue.Fields["message"]; ok {
					dmlError.Message = value.String()
				}
				if value, ok := errValue.Fields["statusCode"]; ok {
					dmlError.StatusCode = value.String()
				}
				if value, ok := errValue.Fields["fields"]; ok && value.Kind == ValueList {
					for _, field := range value.Coll.GetList() {
						dmlError.Fields = append(dmlError.Fields, field.String())
					}
				}
			}
			messages = append(messages, dmlError.Message)
			aggregateFields = append(aggregateFields, dmlError.Fields...)
			dmlErrors = append(dmlErrors, dmlError)
		}
		results[i] = dml.Result{
			ID:         records[i].ID,
			Success:    false,
			Error:      strings.Join(messages, "; "),
			StatusCode: dmlErrors[0].StatusCode,
			Fields:     aggregateFields,
			Errors:     dmlErrors,
		}
	}
	return results
}

func databaseErrorsList(result dml.Result, resultType string) Value {
	errors := dmlResultErrors(result)
	if errors == nil && databaseResultTypeReturnsNullErrors(resultType) {
		return Null
	}
	values := make([]Value, 0, len(errors))
	for _, err := range errors {
		values = append(values, databaseErrorValue(err))
	}
	return List(values...)
}

func databaseResultTypeReturnsNullErrors(resultType string) bool {
	switch resultType {
	case "Database.EmptyRecycleBinResult", "Database.MergeResult", "Database.UndeleteResult":
		return true
	}
	return false
}

func dmlResultErrors(result dml.Result) []dml.Error {
	if len(result.Errors) > 0 {
		out := make([]dml.Error, len(result.Errors))
		copy(out, result.Errors)
		return out
	}
	if result.Error == "" {
		return nil
	}
	code := result.StatusCode
	if code == "" {
		code = "FIELD_CUSTOM_VALIDATION_EXCEPTION"
	}
	return []dml.Error{{
		Message:    result.Error,
		StatusCode: code,
		Fields:     append([]string(nil), result.Fields...),
	}}
}

func databaseErrorValue(err dml.Error) Value {
	if err.Duplicate != nil {
		return databaseDuplicateErrorValue(err)
	}
	value := Object("Database.Error")
	value.Fields["message"] = String(err.Message)
	code := err.StatusCode
	if code == "" {
		code = "FIELD_CUSTOM_VALIDATION_EXCEPTION"
	}
	value.Fields["statusCode"] = String(code)
	fields := List()
	for _, field := range err.Fields {
		fields.SetList(append(fields.Coll.GetList(), String(field)))
	}
	value.Fields["fields"] = fields
	value.Fields["extendedErrorDetails"] = List()
	return value
}

func dmlExceptionDetail(receiver Value, method string, args []Value) (Value, error) {
	if len(args) != 1 || args[0].Kind != ValueInt {
		return Null, fmt.Errorf("%s.%s expects Integer index", receiver.Type, method)
	}
	details, ok := receiver.Fields["__dmlErrors"]
	if !ok || details.Kind != ValueList {
		return Null, fmt.Errorf("%s.%s index out of bounds: %d", receiver.Type, method, args[0].Int)
	}
	index := int(args[0].Int)
	if index < 0 || index >= len(details.Coll.GetList()) {
		return Null, fmt.Errorf("%s.%s index out of bounds: %d", receiver.Type, method, args[0].Int)
	}
	detail := details.Coll.GetList()[index]
	if detail.Kind != ValueObject {
		return Null, fmt.Errorf("%s.%s detail is not available: %d", receiver.Type, method, args[0].Int)
	}
	return detail, nil
}

func (vm *VM) resolveObjectName(name string) (string, bool) {
	vm.ensureMetadataCacheGeneration()
	if vm == nil || vm.Org == nil {
		return "", false
	}
	return vm.resolveObjectNameForCaller(name, vm.currentCallerNamespace())
}

// resolveObjectNameForCaller is resolveObjectName for an already resolved
// caller namespace. The caller namespace is a pure function of the current
// frame, so one loop over many names may resolve it once.
func (vm *VM) resolveObjectNameForCaller(name, caller string) (string, bool) {
	vm.ensureMetadataCacheGeneration()
	if vm == nil || vm.Org == nil {
		return "", false
	}
	key := apexlang.LowerName(strings.TrimSpace(name))
	if key == "" {
		return "", false
	}
	if prefix, rest, ok := strings.Cut(strings.TrimSpace(name), "."); ok && strings.EqualFold(prefix, "Schema") {
		name = rest
		key = apexlang.LowerName(strings.TrimSpace(name))
	}
	if vm.Org.SuppressesSpreadObject(name) {
		return "", false
	}
	namespace := apexlang.LowerName(strings.TrimSpace(caller))
	cacheKey := objectNameLookupKey{Namespace: namespace, Name: key}
	if vm.objectNameCache == nil {
		vm.objectNameCache = make(map[objectNameLookupKey]objectNameLookup)
	}
	if cached, ok := vm.objectNameCache[cacheKey]; ok {
		return cached.Name, cached.OK
	}
	if resolved, ok := vm.resolveObjectNameInNamespace(name, caller); ok {
		vm.objectNameCache[cacheKey] = objectNameLookup{Name: resolved, OK: true}
		return resolved, true
	}
	held := len(vm.Org.Objects)
	resolved, ok := storage.ResolveObjectName(*vm.Org, name)
	if !ok {
		resolved, ok = vm.lazyStandardObject(name)
	}
	if len(vm.Org.Objects) > held && vm.Org.LazyStandardSpreadEnabled() {
		vm.lazySingleInstalls++
		if vm.lazySingleInstalls >= lazySingleInstallLimit {
			// Count afresh: a rollback can return the org to a lazy state, and
			// each bulk spread must be earned by a full run of single installs.
			vm.lazySingleInstalls = 0
			vm.materializeLazyStandardSpread()
		}
	}
	vm.objectNameCache[cacheKey] = objectNameLookup{Name: resolved, OK: ok}
	return resolved, ok
}

// Complete the spread before repeated single installs become quadratic.
const lazySingleInstallLimit = 128

func (vm *VM) resolveObjectNameInExecutionNamespace(name string) (string, bool) {
	if vm == nil || vm.Org == nil {
		return "", false
	}
	return vm.resolveObjectNameInNamespace(name, vm.currentCallerNamespace())
}

func (vm *VM) resolveObjectNameInNamespace(name, caller string) (string, bool) {
	if vm == nil || vm.Org == nil {
		return "", false
	}
	namespace := strings.TrimSpace(caller)
	if namespace == "" {
		return "", false
	}
	prefixed := storage.NamespaceTokenName(namespace, name)
	if prefixed == name {
		return "", false
	}
	if _, ok := vm.Org.Objects[prefixed]; ok {
		return prefixed, true
	}
	return storage.ObjectNameFolding(*vm.Org, prefixed)
}

// sObjectDefinitionForRead resolves catalog-only standard objects without adding
// them to the org. Definitions used by record reads must not change the schema
// generation shared by runtime clones. Installed org definitions take precedence.
func (vm *VM) sObjectDefinitionForRead(typeName string) (string, storage.ObjectDefinition, bool) {
	if vm == nil || vm.Org == nil {
		return "", storage.ObjectDefinition{}, false
	}
	if name, ok := vm.resolveObjectName(typeName); ok {
		return name, vm.Org.Objects[name].Definition, true
	}
	name, ok := storage.ResolveKnownStandardObjectName(typeName)
	if !ok {
		if vm.outboundTemplateStockRowType(typeName) {
			return storage.OutboundTemplateViewName, storage.OutboundTemplateViewDefinition(), true
		}
		return "", storage.ObjectDefinition{}, false
	}
	if definition, ok := vm.describeDefCache[strings.ToLower(name)]; ok {
		return name, definition, true
	}
	definition, _ := storage.StandardObjectDefinition(name)
	if vm.Org.Features != nil {
		storage.EnsureStandardObjectFieldsForFeatures(&definition, vm.Org.Features)
	}
	return name, vm.describePreparedDefinition(name, definition), true
}

func (vm *VM) resolveSObjectFieldName(typeName, field string) string {
	return vm.resolveSObjectFieldNameInNamespace(typeName, field, vm.OrgNamespace())
}

func (vm *VM) resolveSObjectFieldNameInNamespace(typeName, field, namespace string) string {
	if vm.Org == nil {
		return field
	}
	objectName, definition, ok := vm.sObjectDefinitionForRead(typeName)
	if !ok {
		return storage.StripNamespaceToken(namespace, field)
	}
	if dot := strings.LastIndex(field, "."); dot >= 0 && dot+1 < len(field) {
		prefix := field[:dot]
		if resolvedPrefix, prefixOK := vm.resolveObjectName(prefix); prefixOK && strings.EqualFold(resolvedPrefix, objectName) {
			field = field[dot+1:]
		}
	}
	if _, canonical, ok := vm.resolveDynamicField(definition, namespace, field); ok {
		return canonical
	}
	return storage.StripNamespaceToken(namespace, field)
}

func (vm *VM) hasSObjectField(typeName, field string) bool {
	_, _, ok := vm.sObjectFieldDefinition(typeName, field)
	return ok
}

func dmlAccessibleSObject(value Value) bool {
	if value.Kind != ValueObject {
		return false
	}
	marker, ok := value.Fields[sobjectDMLAccessibleField]
	return ok && marker.Kind == ValueBool && marker.Bool
}

// Currency formula values are materialized for trigger/query views. Reading a
// caller-owned DML input must not evaluate missing values from persisted state.
func isCurrencyFormulaField(field storage.Field) bool {
	return field.Type == storage.FieldCalculated &&
		strings.TrimSpace(field.Formula) != "" &&
		strings.EqualFold(strings.TrimSpace(field.DisplayType), "CURRENCY")
}

// Missing caller text formulas, like currency formulas, are materialized only
// by query/trigger views or explicit recalculation, not an ordinary field read.
func isTextFormulaField(field storage.Field) bool {
	return field.Type == storage.FieldCalculated && strings.TrimSpace(field.Formula) != "" &&
		(strings.EqualFold(field.DisplayType, "STRING") || strings.EqualFold(field.DisplayType, "TEXT"))
}

func shouldEvaluateSObjectFormulaField(value Value, field storage.Field) bool {
	if strings.TrimSpace(field.Formula) == "" {
		return false
	}
	if (isCurrencyFormulaField(field) || isTextFormulaField(field)) && !isTriggerSObject(value) {
		return false
	}
	if !dmlAccessibleSObject(value) {
		return true
	}
	switch strings.ToUpper(field.DisplayType) {
	case "STRING", "TEXT", "TEXTAREA", "URL", "EMAIL", "PHONE":
		return true
	default:
		return false
	}
}

func (vm *VM) sObjectFieldDefinition(typeName, field string) (storage.ObjectDefinition, storage.Field, bool) {
	if vm.Org == nil {
		return storage.ObjectDefinition{}, storage.Field{}, false
	}
	objectName, definition, ok := vm.sObjectDefinitionForRead(typeName)
	if !ok {
		// Change-event sObjects are standard platform types without ordinary
		// object-describe entries. Keep their known header field available to
		// the shared SObject member dispatcher.
		if strings.HasSuffix(strings.ToLower(strings.TrimSpace(typeName)), "changeevent") {
			objectName = typeName
		} else {
			return storage.ObjectDefinition{}, storage.Field{}, false
		}
	}
	definition = vm.describePreparedDefinition(objectName, definition)
	fieldName, ok := storage.ResolveFieldName(definition, vm.Org.Namespace, field)
	fieldDefinition, defined := definition.Fields[fieldName]
	if ok && !defined {
		fieldName, fieldDefinition, defined = storage.ResolveFieldDefinition(definition, vm.Org.Namespace, field)
	}
	if !defined && strings.EqualFold(field, "ChangeEventHeader") && strings.HasSuffix(strings.ToLower(objectName), "changeevent") {
		return definition, storage.Field{APIName: "ChangeEventHeader", Label: "Change Event Header", Type: storage.FieldString, DisplayType: "STRING"}, true
	}
	if !ok || !defined {
		if supplement := vm.capturedApexSchemaFields(objectName)[strings.ToLower(field)].StoredLookupField(); supplement != nil {
			return definition, *supplement, true
		}
		if systemField, systemOK := syntheticSObjectSystemField(field); systemOK {
			return definition, systemField, true
		}
		if isCustomObjectLikeName(objectName) {
			if synthetic := syntheticSchemaField(field); synthetic.APIName != "" {
				return definition, synthetic, true
			}
		}
		return storage.ObjectDefinition{}, storage.Field{}, false
	}
	return definition, fieldDefinition, true
}

func (vm *VM) missingSObjectFieldValue(receiver Value, field string) (Value, bool) {
	// An allowed legacy omission is null, without materializing a stored value,
	// schema default or formula after the omission error has been suppressed.
	if vm.legacyModifiedQueryCanReadNull(receiver, field) {
		return Null, true
	}
	if isExplicitSObjectField(receiver, field) {
		if _, fieldDef, ok := vm.sObjectFieldDefinition(receiver.Type, field); ok {
			if defaultValue, ok := storage.DefaultValueForField(fieldDef); ok {
				if rawRecordTypeDefaultStorageValue(defaultValue, fieldDef) {
					return storageFieldNullValue(fieldDef), true
				}
				return vmValueFromStorage(defaultValue), true
			}
			return storageFieldNullValue(fieldDef), true
		}
		return Null, true
	}
	if value, ok := vm.parentRelationshipValue(receiver, field); ok {
		return value, true
	}
	if value, ok := vm.parentRelationshipValueFromLookupID(receiver, field); ok {
		return value, true
	}
	_, hasQueriedFields := receiver.Fields[sobjectQueriedFieldsField]
	if relationshipType, ok := vm.jsonSObjectChildRelationshipType(receiver.Type, field); ok {
		children := List()
		children.Type = relationshipType
		return vm.childRowsRead(children), true
	}
	if !hasQueriedFields {
		if value, ok := vm.lazyChildRelationshipValue(receiver, field); ok {
			return vm.childRowsRead(value), true
		}
	}
	definition, fieldDef, ok := vm.sObjectFieldDefinition(receiver.Type, field)
	if !ok {
		if value, ok := vm.sObjectCompoundAddressValueByPrefix(receiver, field); ok {
			return value, true
		}
		if value, ok := vm.parentRelationshipValue(receiver, field); ok {
			return value, true
		}
		return Null, false
	}
	if fieldDef.Type == storage.FieldCalculated {
		if (isCurrencyFormulaField(fieldDef) || isTextFormulaField(fieldDef)) && !isTriggerSObject(receiver) {
			return storageFieldNullValue(fieldDef), true
		}
		if shouldEvaluateSObjectFormulaField(receiver, fieldDef) {
			if record, ok := vm.formulaRecordFromSObject(receiver); ok {
				if value, _, ok := dml.EvaluateRecordFormulaValueInOrgWithOptions(fieldDef.Formula, fieldDef, vm.Org, definition, record, vm.sObjectFormulaEvaluationOptions(receiver)); ok {
					formulaValue := vmValueFromStorage(value)
					if calculatedDateFormulaBlankValue(fieldDef, formulaValue) {
						return Null, true
					}
					return formulaValue, true
				}
			}
		}
		switch strings.ToUpper(fieldDef.DisplayType) {
		case "INTEGER":
			return Int(0), true
		case "DECIMAL", "DOUBLE", "CURRENCY", "PERCENT":
			return Decimal(0), true
		case "BOOLEAN":
			return Bool(false), true
		default:
			return Null, true
		}
	}
	if fieldDef.Type == storage.FieldSummary {
		if !isTriggerSObject(receiver) {
			return storageFieldNullValue(fieldDef), true
		}
		// A missing COUNT value on the supplied trigger snapshot denotes
		// its empty count, not a fresh read of the current child storage.
		if strings.EqualFold(fieldDef.SummaryOperation, "count") {
			if value, ok := emptySummaryStorageValue(fieldDef); ok {
				return vmValueFromStorage(value), true
			}
		}
		if dmlAccessibleSObject(receiver) {
			if value, ok := emptySummaryStorageValue(fieldDef); ok {
				return vmValueFromStorage(value), true
			}
			return storageFieldNullValue(fieldDef), true
		}
		if value, ok := vm.evaluateSummaryField(receiver, fieldDef); ok {
			return vmValueFromStorage(value), true
		}
		if value, ok := emptySummaryStorageValue(fieldDef); ok {
			return vmValueFromStorage(value), true
		}
		return storageFieldNullValue(fieldDef), true
	}
	if value, ok := vm.storedSObjectFieldValue(receiver, field); ok {
		// An ID-only caller or clone does not gain a stored checkbox default
		// until queried (linked_checkbox_review/org.tsv:8-10,19-21).
		if value.Kind == ValueBool && value.Bool && hasSuffixFold(definition.APIName, "__c") &&
			!storage.IsCustomSettingDefinition(definition) && observedCustomCheckboxField(fieldDef) &&
			strings.EqualFold(strings.TrimSpace(fieldDef.DefaultValue), "true") &&
			(!hasQueriedFields || dmlAccessibleSObject(receiver)) && !isTriggerSObject(receiver) &&
			!isParentProjectionSObject(receiver) {
			return Bool(false), true
		}
		return value, true
	}
	if value, ok := vm.unqueriedStoredDefaultFieldValue(receiver, field); ok {
		return value, true
	}
	if value, ok := vm.sObjectCompoundAddressValue(receiver, field); ok {
		return value, true
	}
	if fieldDef.Type == storage.FieldReference {
		if isExplicitSObjectField(receiver, field) {
			return Null, true
		}
		if value, ok := vm.lookupIDFromLoadedParentRelationship(receiver, definition, field); ok {
			return value, true
		}
	}
	if fieldDef.Type == storage.FieldBoolean {
		if strings.EqualFold(fieldDef.APIName, "IsDeleted") {
			return Value{Kind: ValueNull, Type: "Boolean"}, true
		}
		if storage.IsCustomSettingDefinition(definition) {
			// A freshly constructed custom setting, or the instance returned when
			// no row exists, reads an unset checkbox as false (C11 capture,
			// APIs 62 and 67). Stored rows keep the null view.
			_, cloned := receiver.Fields[sobjectCloneMarkerField]
			if !hasQueriedFields && !cloned && !isTriggerSObject(receiver) &&
				strings.TrimSpace(fieldDef.DefaultValue) != "" {
				return Bool(false), true
			}
			return Value{Kind: ValueNull, Type: "Boolean"}, true
		}
		return Bool(false), true
	}
	return storageFieldNullValue(fieldDef), true
}

func (vm *VM) unknownSObjectFieldError(receiver Value, field string, requireDeclared ...bool) error {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject {
		return nil
	}
	objectName, definition, ok := vm.sObjectDefinitionForRead(receiver.Type)
	if !ok {
		return nil
	}
	definition = vm.describePreparedDefinition(objectName, definition)
	if _, ok := storage.ResolveFieldName(definition, vm.Org.Namespace, field); ok {
		return nil
	}
	observed := vm.capturedApexSchemaFields(objectName)[strings.ToLower(field)]
	if observed.StoredLookupField() != nil {
		return nil
	}
	// Event metadata omits the platform's
	// ReplayId field, which remains readable and has a separate write guard.
	if vm.hasPlatformEventMetadata(objectName) && strings.EqualFold(field, "ReplayId") {
		return nil
	}
	if _, ok := syntheticSObjectSystemField(field); ok && !vm.recordTypeFieldAbsent(definition, field) {
		return nil
	}
	if _, queried := receiver.Fields[sobjectQueriedFieldsField]; !queried && isCustomObjectLikeName(objectName) && !vm.hasPlatformEventMetadata(objectName) && (len(requireDeclared) == 0 || !requireDeclared[0]) && !vm.recordTypeFieldAbsent(definition, field) {
		if synthetic := syntheticSchemaField(field); synthetic.APIName != "" {
			return nil
		}
	}
	return newExceptionError("SObjectException", fmt.Sprintf("Invalid field %s for %s", field, objectName))
}

// recordTypeFieldAbsent: get and put of an absent RecordTypeId raise
// "Invalid field RecordTypeId for <Object>" (dml.RecordTypeFieldAbsent).
func (vm *VM) recordTypeFieldAbsent(definition storage.ObjectDefinition, field string) bool {
	return strings.EqualFold(field, "RecordTypeId") && dml.RecordTypeFieldAbsent(vm.Org, definition)
}

func calculatedDateFormulaBlankValue(fieldDef storage.Field, value Value) bool {
	if !strings.EqualFold(fieldDef.DisplayType, "DATE") && !strings.EqualFold(fieldDef.DisplayType, "DATETIME") {
		return false
	}
	switch value.Kind {
	case ValueInt:
		return value.Int == 0
	case ValueDecimal:
		return value.Decimal == 0
	case ValueString:
		return strings.TrimSpace(value.Text) == "" || strings.TrimSpace(value.Text) == "0"
	case ValueObject:
		if !strings.EqualFold(value.Type, "Date") && !strings.EqualFold(value.Type, "Datetime") {
			return false
		}
		if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
			text := strings.TrimSpace(raw.Text)
			return text == "" || text == "0"
		}
		return false
	default:
		return false
	}
}

func (vm *VM) storedSObjectFieldValue(receiver Value, field string) (Value, bool) {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject {
		return Null, false
	}
	if marker, ok := receiver.Fields[sobjectTriggerField]; ok && marker.Kind == ValueBool && marker.Bool {
		return Null, false
	}
	if _, hasQueriedFields := receiver.Fields[sobjectQueriedFieldsField]; hasQueriedFields {
		return Null, false
	}
	if isExplicitSObjectField(receiver, "Id") && !isExplicitSObjectField(receiver, field) {
		_, fieldDef, ok := vm.sObjectFieldDefinition(receiver.Type, field)
		if !ok || strings.TrimSpace(fieldDef.DefaultValue) == "" {
			return Null, false
		}
	}
	id := sObjectIDFromFields(receiver.Fields)
	if id == "" {
		return Null, false
	}
	objectName, ok := vm.resolveObjectName(receiver.Type)
	if !ok {
		objectName = receiver.Type
	}
	record, ok := vm.findOrgRecord(objectName, id)
	if !ok {
		return Null, false
	}
	if record.HasExplicitNull(field) {
		if _, fieldDef, ok := vm.sObjectFieldDefinition(receiver.Type, field); ok {
			return storageFieldNullValue(fieldDef), true
		}
		return Null, true
	}
	if value, ok := record.GetField(field); ok {
		if _, fieldDef, ok := vm.sObjectFieldDefinition(receiver.Type, field); ok && rawRecordTypeDefaultStorageValue(value, fieldDef) {
			return storageFieldNullValue(fieldDef), true
		}
		return vmValueFromStorage(value), true
	}
	return Null, false
}

// Native CUSTOM_FRESH/INSERTED and CUSTOM_COMPONENTS rows: components alone
// do not materialize a custom Address. DML accessibility also marks unqueried
// records, so a selected-field marker by itself is insufficient.
func (vm *VM) customCompoundAddressSelected(receiver Value, field string) bool {
	return !strings.HasSuffix(strings.ToLower(field), "__c") ||
		(!dmlAccessibleSObject(receiver) && vm.queriedSObjectFieldsIncludes(receiver, field))
}

func (vm *VM) sObjectCompoundAddressValue(receiver Value, field string) (Value, bool) {
	if !vm.customCompoundAddressSelected(receiver, field) {
		return Null, false
	}
	definition, fieldDef, ok := vm.sObjectFieldDefinition(receiver.Type, field)
	if !ok {
		return vm.sObjectCompoundAddressValueByPrefix(receiver, field)
	}
	if fieldDef.Type != storage.FieldAddress {
		return Null, false
	}
	customCompound := storage.CustomAddressComponentName(fieldDef.APIName, "StateCode") != ""
	// Custom Address compounds read null until SOQL selects them (P02).
	if customCompound && !vm.queriedSObjectFieldsIncludes(receiver, fieldDef.APIName) {
		return Null, false
	}
	address := newSystemAddress()
	for componentName, component := range definition.Fields {
		if !strings.EqualFold(component.CompoundFieldName, fieldDef.APIName) && !strings.EqualFold(component.CompoundFieldName, field) {
			continue
		}
		value, ok := vm.sObjectComponentFieldValue(receiver, componentName)
		if !ok || value.Kind == ValueNull {
			continue
		}
		addressField, ok := compoundAddressComponentField(componentName, fieldDef.APIName)
		if !ok {
			continue
		}
		address.Fields[addressField] = value
	}
	if customCompound {
		if len(address.Fields) == 0 {
			return Null, false
		}
		customAddressStateCountryLabels(&address)
		// A custom Address always reports its code components in JSON.
		for _, code := range []string{"stateCode", "countryCode"} {
			if _, ok := address.Fields[code]; !ok {
				address.Fields[code] = Null
			}
		}
		return address, true
	}
	if len(address.Fields) == 0 {
		return vm.sObjectCompoundAddressValueByPrefix(receiver, field)
	}
	return address, true
}

// Custom Address fields store only State/Country codes. System.Address
// reports the matching State and Country picklist labels as state/country.
func customAddressStateCountryLabels(address *Value) {
	country, _ := address.Fields["countryCode"]
	if country.Kind != ValueString {
		return
	}
	if label, ok := storage.CustomAddressCountryLabel(country.Text); ok {
		address.Fields["country"] = String(label)
	}
	if state, _ := address.Fields["stateCode"]; state.Kind == ValueString {
		if label, ok := storage.CustomAddressStateLabel(country.Text, state.Text); ok {
			address.Fields["state"] = String(label)
		}
	}
}

func (vm *VM) sObjectCompoundAddressValueByPrefix(receiver Value, field string) (Value, bool) {
	if !vm.customCompoundAddressSelected(receiver, field) {
		return Null, false
	}
	prefix := strings.TrimSuffix(field, "Address")
	componentSuffix := ""
	if strings.HasSuffix(strings.ToLower(field), "__c") {
		// Custom compound components need not have separate field definitions.
		// Only a declared Address field owns these component names.
		_, definition, ok := vm.sObjectFieldDefinition(receiver.Type, field)
		if !ok || definition.Type != storage.FieldAddress {
			return Null, false
		}
		name := definition.APIName
		if !strings.HasSuffix(strings.ToLower(name), "__c") {
			name = field
		}
		prefix = name[:len(name)-len("__c")] + "__"
		componentSuffix = "__s"
	} else if prefix == field || prefix == "" {
		return Null, false
	}
	address := newSystemAddress()
	for _, component := range []struct {
		suffix string
		field  string
	}{
		{"Street", "street"},
		{"City", "city"},
		{"State", "state"},
		{"StateCode", "stateCode"},
		{"PostalCode", "postalCode"},
		{"Country", "country"},
		{"CountryCode", "countryCode"},
		{"Latitude", "latitude"},
		{"Longitude", "longitude"},
		{"GeocodeAccuracy", "geocodeAccuracy"},
	} {
		value, ok := vm.sObjectComponentFieldValue(receiver, prefix+component.suffix+componentSuffix)
		if !ok || value.Kind == ValueNull {
			continue
		}
		address.Fields[component.field] = value
	}
	if len(address.Fields) == 0 {
		return Null, false
	}
	return address, true
}

func (vm *VM) sObjectComponentFieldValue(receiver Value, field string) (Value, bool) {
	if _, value, ok := objectFieldValue(receiver, field); ok {
		return value, true
	}
	if value, ok := vm.storedSObjectFieldValueIgnoringProjection(receiver, field); ok {
		return value, true
	}
	return Null, false
}

func (vm *VM) storedSObjectFieldValueIgnoringProjection(receiver Value, field string) (Value, bool) {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject {
		return Null, false
	}
	id := sObjectIDFromFields(receiver.Fields)
	if id == "" {
		return Null, false
	}
	objectName, ok := vm.resolveObjectName(receiver.Type)
	if !ok {
		objectName = receiver.Type
	}
	record, ok := vm.findOrgRecord(objectName, id)
	if !ok {
		return Null, false
	}
	if record.HasExplicitNull(field) {
		return Null, true
	}
	if value, ok := record.GetField(field); ok {
		return vmValueFromStorage(value), true
	}
	return Null, false
}

func compoundAddressComponentField(componentName, compoundName string) (string, bool) {
	if key, ok := storage.CustomAddressComponentKey(compoundName, componentName); ok {
		return key, true
	}
	prefix := strings.TrimSuffix(compoundName, "Address")
	custom := strings.HasSuffix(strings.ToLower(compoundName), "__c")
	if custom {
		prefix = compoundName[:len(compoundName)-len("__c")] + "__"
	}
	if prefix == "" || !hasPrefixFold(componentName, prefix) {
		return "", false
	}
	suffix := componentName[len(prefix):]
	if custom {
		if !strings.HasSuffix(strings.ToLower(suffix), "__s") {
			return "", false
		}
		suffix = suffix[:len(suffix)-len("__s")]
	}
	switch strings.ToLower(suffix) {
	case "street":
		return "street", true
	case "city":
		return "city", true
	case "state":
		return "state", true
	case "statecode":
		return "stateCode", true
	case "postalcode":
		return "postalCode", true
	case "country":
		return "country", true
	case "countrycode":
		return "countryCode", true
	case "latitude":
		return "latitude", true
	case "longitude":
		return "longitude", true
	case "geocodeaccuracy":
		return "geocodeAccuracy", true
	default:
		return "", false
	}
}

func (vm *VM) emptyParentRelationshipShell(receiver Value, field string, relationship Value) bool {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject || relationship.Kind != ValueObject {
		return false
	}
	objectName, ok := vm.resolveObjectName(receiver.Type)
	if !ok {
		return false
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return false
	}
	if vm.firstParentRelation(&object.Definition, field) == len(object.Definition.Relations) {
		return false
	}
	for fieldName, value := range relationship.Fields {
		if isInternalSObjectField(fieldName) {
			continue
		}
		if value.Kind != ValueNull {
			return false
		}
	}
	return true
}

func (vm *VM) lookupIDFromLoadedParentRelationship(receiver Value, definition storage.ObjectDefinition, field string) (Value, bool) {
	relationship, ok := vm.parentRelationshipNameForField(definition, field)
	if !ok {
		if strings.HasSuffix(field, "__c") {
			relationship = strings.TrimSuffix(field, "__c") + "__r"
		} else if strings.HasSuffix(field, "Id") && len(field) > len("Id") {
			relationship = strings.TrimSuffix(field, "Id")
		}
	}
	if relationship == "" {
		return Null, false
	}
	if !vm.queriedSObjectFieldsIncludes(receiver, field) && !vm.queriedSObjectFieldsIncludes(receiver, relationship) {
		return Null, false
	}
	relationshipAliases := uniqueNonEmptyStrings([]string{relationship, lookupFieldRelationshipName(field)})
	var parent Value
	for _, alias := range relationshipAliases {
		if isExplicitSObjectField(receiver, alias) && !isExplicitSObjectField(receiver, field) {
			return Null, false
		}
		actualName, candidate, candidateOK := objectFieldValue(receiver, alias)
		if candidateOK && candidate.Kind == ValueObject && parent.Kind == "" {
			if isExplicitSObjectField(receiver, actualName) && !isExplicitSObjectField(receiver, field) {
				return Null, false
			}
			parent = candidate
		}
	}
	ok = parent.Kind == ValueObject
	if !ok || parent.Kind != ValueObject {
		return Null, false
	}
	if id := sObjectIDFromFields(parent.Fields); id != "" {
		return String(string(id)), true
	}
	return Null, false
}

func (vm *VM) queriedSObjectFieldsIncludes(receiver Value, field string) bool {
	selected, ok := receiver.Fields[sobjectQueriedFieldsField]
	if !ok || selected.Kind != ValueMap {
		return false
	}
	if queriedSObjectFieldsMapIncludes(selected, field) {
		return true
	}
	objectName := receiver.Type
	if rawObject, ok := selected.Coll.GetMap()[mapKey(String("object"))]; ok && rawObject.Kind == ValueString {
		objectName = rawObject.Text
	}
	if vm == nil || vm.Org == nil || strings.TrimSpace(objectName) == "" {
		return false
	}
	if canonicalObject, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonicalObject
	}
	if queriedSObjectFieldsMapIncludes(selected, storage.NamespaceTokenName(vm.Org.Namespace, field)) {
		return true
	}
	if vm.Org.Namespace != "" && queriedSObjectFieldsMapIncludes(selected, storage.StripNamespaceToken(vm.Org.Namespace, field)) {
		return true
	}
	if object, ok := vm.Org.Objects[objectName]; ok {
		if storage.IsCustomMetadataDefinition(object.Definition) && customMetadataSyntheticFieldCanDefaultNull(field) {
			return true
		}
		if canonical, ok := storage.ResolveFieldName(object.Definition, vm.Org.Namespace, field); ok {
			if storage.IsCustomMetadataDefinition(object.Definition) && customMetadataSyntheticFieldCanDefaultNull(canonical) {
				return true
			}
			return queriedSObjectFieldsMapIncludes(selected, canonical) ||
				queriedSObjectFieldsMapIncludes(selected, storage.NamespaceTokenName(vm.Org.Namespace, canonical)) ||
				queriedSObjectFieldsMapIncludes(selected, storage.StripAnyNamespaceToken(canonical)) ||
				queriedSObjectFieldsMapIncludes(selected, storage.StripAnyNamespaceToken(field)) ||
				(vm.Org.Namespace != "" && queriedSObjectFieldsMapIncludes(selected, storage.StripNamespaceToken(vm.Org.Namespace, canonical)))
		}
	}
	return false
}

func customMetadataSyntheticFieldCanDefaultNull(field string) bool {
	switch strings.ToLower(strings.TrimSpace(field)) {
	case "name", "ownerid", "isdeleted", "createddate", "createdbyid", "lastmodifieddate", "lastmodifiedbyid", "systemmodstamp":
		return true
	default:
		return false
	}
}

func queriedSObjectFieldsMapIncludes(selected Value, field string) bool {
	_, ok := selected.Coll.GetMap()[mapKey(String(strings.ToLower(field)))]
	return ok
}

func (vm *VM) parentRelationshipValue(receiver Value, relationshipName string) (Value, bool) {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject {
		return Null, false
	}
	_, definition, ok := vm.sObjectDefinitionForRead(receiver.Type)
	if !ok {
		return Null, false
	}
	for _, relation := range definition.Relations[vm.firstParentRelation(&definition, relationshipName):] {
		if !vmRelationshipNameMatches(vm.Org.Namespace, relation.ParentRelationship, relationshipName) &&
			!vmParentRelationshipNameMatches(vm.Org.Namespace, relation.Field, relationshipName) {
			continue
		}
		return vm.parentRelationshipValueForRelationName(receiver, relation, relationshipName), true
	}
	if relation, ok := vm.syntheticParentRelationship(definition, relationshipName); ok {
		return vm.parentRelationshipValueForRelationName(receiver, relation, relationshipName), true
	}
	return Null, false
}

func (vm *VM) typedParentRelationshipFieldValue(receiver Value, relationshipName string, value Value) (Value, bool) {
	if vm == nil || value.Kind != ValueObject || !vm.isSObjectLikeType(receiver.Type) {
		return Null, false
	}
	relation, ok := vm.parentRelationshipForName(receiver, relationshipName)
	if !ok {
		return Null, false
	}
	return vm.parentRelationshipValueForRelationName(receiver, relation, relationshipName), true
}

func (vm *VM) parentRelationshipForName(receiver Value, relationshipName string) (storage.Relationship, bool) {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject {
		return storage.Relationship{}, false
	}
	_, definition, ok := vm.sObjectDefinitionForRead(receiver.Type)
	if !ok {
		return storage.Relationship{}, false
	}
	for _, relation := range definition.Relations {
		if vmRelationshipNameMatches(vm.Org.Namespace, relation.ParentRelationship, relationshipName) {
			return relation, true
		}
	}
	return vm.syntheticParentRelationship(definition, relationshipName)
}

func (vm *VM) hydrateQueriedRecordTypeRelationships(value Value) {
	if vm == nil || vm.Org == nil || value.Kind != ValueObject {
		return
	}
	objectName, ok := vm.resolveObjectName(value.Type)
	if !ok {
		objectName = value.Type
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return
	}
	for _, relation := range object.Definition.Relations {
		if !relationReferencesObject(relation, "RecordType") ||
			!vm.queriedSObjectFieldsIncludes(value, relation.ParentRelationship) {
			continue
		}
		_, lookupValue, lookupOK := objectFieldValue(value, relation.Field)
		if (!lookupOK || lookupValue.Kind == ValueNull) && value.Kind == ValueObject {
			if storedValue, storedOK := vm.storedSObjectFieldValueIgnoringProjection(value, relation.Field); storedOK {
				lookupValue = storedValue
				lookupOK = true
			}
		}
		if !lookupOK || lookupValue.Kind == ValueNull {
			continue
		}
		lookupID, idOK := sObjectIDFromValue(lookupValue)
		if !idOK {
			continue
		}
		if recordType, ok := vm.recordTypeRelationshipValue(object.Definition, lookupID); ok {
			if _, projected, exists := objectFieldValue(value, relation.ParentRelationship); exists && projected.Kind == ValueObject {
				for field, selected := range projected.Fields {
					if _, _, hydrated := objectFieldValue(recordType, field); !hydrated {
						recordType.Fields[field] = selected
					}
				}
			}
			value.Fields[relation.ParentRelationship] = recordType
		}
	}
}

func (vm *VM) parentRelationshipValueForRelation(receiver Value, relation storage.Relationship) Value {
	return vm.parentRelationshipValueForRelationName(receiver, relation, relation.ParentRelationship)
}

func (vm *VM) parentRelationshipValueForRelationName(receiver Value, relation storage.Relationship, relationshipName string) Value {
	for _, alias := range parentRelationshipFieldAliases(relation, relationshipName) {
		if _, relationship, ok := objectFieldValue(receiver, alias); ok && relationship.Kind == ValueObject {
			if parentRelationshipObjectIsMissing(relationship) {
				return vm.parentRelationshipTypedNull(relation)
			}
			if !vm.isSObjectLikeType(relationship.Type) && len(relation.ParentObjects) > 0 {
				relationship.Type = relation.ParentObjects[0]
			}
			return relationship
		}
	}
	if _, relationship, ok := objectFieldValue(receiver, relation.ParentRelationship); ok && relationship.Kind == ValueObject {
		if parentRelationshipObjectIsMissing(relationship) {
			return vm.parentRelationshipTypedNull(relation)
		}
		if !vm.isSObjectLikeType(relationship.Type) && len(relation.ParentObjects) > 0 {
			relationship.Type = relation.ParentObjects[0]
		}
		return relationship
	}
	_, lookupValue, ok := objectFieldValue(receiver, relation.Field)
	if (!ok || lookupValue.Kind == ValueNull) && receiver.Kind == ValueObject {
		if storedValue, storedOK := vm.storedSObjectFieldValueIgnoringProjection(receiver, relation.Field); storedOK {
			lookupValue = storedValue
			ok = true
		}
	}
	if !ok || lookupValue.Kind == ValueNull {
		return vm.parentRelationshipTypedNull(relation)
	}
	if relationReferencesObject(relation, "EntityDefinition") || relationReferencesObject(relation, "FieldDefinition") {
		if _, _, kind, custom := vm.customDataObject(receiver.Type); custom && kind == "custom metadata" {
			// Cached accessors resolve parents; queried records select them explicitly.
			// Fresh scalar references do not populate an in-memory parent graph.
			_, cached := sobjectReadOnlyReason(receiver)
			if !cached && !vm.queriedSObjectFieldsIncludes(receiver, relation.ParentRelationship) {
				return vm.parentRelationshipTypedNull(relation)
			}
		}
	}
	if value, ok := vm.namedMetadataParentRelationshipValue(relation, lookupValue); ok {
		return value
	}
	if relationReferencesObject(relation, "RecordType") && !vm.queriedSObjectFieldsIncludes(receiver, relation.ParentRelationship) {
		return vm.parentRelationshipTypedNull(relation)
	}
	return vm.parentRelationshipTypedNull(relation)
}

func (vm *VM) namedMetadataParentRelationshipValue(relation storage.Relationship, lookupValue Value) (Value, bool) {
	name := strings.TrimSpace(stringValue(lookupValue))
	if name == "" {
		return Null, false
	}
	switch {
	case relationReferencesObject(relation, "EntityDefinition"):
		value := Object("EntityDefinition")
		value.Fields["DurableId"] = String(name)
		value.Fields["QualifiedApiName"] = String(name)
		value.Fields["DeveloperName"] = String(name)
		value.Fields["Label"] = String(name)
		return value, true
	case relationReferencesObject(relation, "FieldDefinition"):
		value := Object("FieldDefinition")
		value.Fields["DurableId"] = String(name)
		value.Fields["QualifiedApiName"] = String(fieldDefinitionQualifiedName(name))
		value.Fields["DeveloperName"] = String(fieldDefinitionQualifiedName(name))
		if objectName, ok := fieldDefinitionEntityName(name); ok {
			value.Fields["EntityDefinitionId"] = String(objectName)
			entity := Object("EntityDefinition")
			entity.Fields["DurableId"] = String(objectName)
			entity.Fields["QualifiedApiName"] = String(objectName)
			value.Fields["EntityDefinition"] = entity
		}
		return value, true
	default:
		return Null, false
	}
}

func fieldDefinitionEntityName(name string) (string, bool) {
	objectName, _, ok := strings.Cut(strings.TrimSpace(name), ".")
	if !ok || strings.TrimSpace(objectName) == "" {
		return "", false
	}
	return strings.TrimSpace(objectName), true
}

func fieldDefinitionQualifiedName(name string) string {
	_, fieldName, ok := strings.Cut(strings.TrimSpace(name), ".")
	if !ok || strings.TrimSpace(fieldName) == "" {
		return strings.TrimSpace(name)
	}
	return strings.TrimSpace(fieldName)
}

func parentRelationshipFieldAliases(relation storage.Relationship, relationshipName string) []string {
	aliases := []string{relationshipName, relation.ParentRelationship, lookupFieldRelationshipName(relation.Field)}
	return uniqueNonEmptyStrings(aliases)
}

func (vm *VM) syntheticParentRelationship(definition storage.ObjectDefinition, relationshipName string) (storage.Relationship, bool) {
	if storage.IsCustomSettingDefinition(definition) && strings.EqualFold(relationshipName, "SetupOwner") {
		return storage.Relationship{
			Field:              "SetupOwnerId",
			ParentObjects:      []string{"Organization", "Profile", "User"},
			ParentRelationship: "SetupOwner",
			Polymorphic:        true,
		}, true
	}
	if strings.EqualFold(definition.APIName, "RelationshipDomain") {
		switch strings.ToLower(strings.TrimSpace(relationshipName)) {
		case "childsobject":
			return storage.Relationship{Field: "ChildSobjectId", ParentObjects: []string{"EntityDefinition"}, ParentRelationship: "ChildSobject"}, true
		case "field":
			return storage.Relationship{Field: "FieldId", ParentObjects: []string{"FieldDefinition"}, ParentRelationship: "Field"}, true
		}
	}
	if key, ok := vm.referenceFieldFor(&definition, relationshipName); ok {
		field := definition.Fields[key]
		apiName := fieldAPIName(key, &field)
		parentRelationship := vm.parentRelationshipNameForReferenceField(definition, field)
		return storage.Relationship{Field: apiName, ParentObjects: append([]string(nil), field.ReferenceTo...), ParentRelationship: parentRelationship, Polymorphic: len(field.ReferenceTo) > 1}, true
	}
	for _, fieldName := range []string{relationshipName + "Id", lookupFieldRelationshipName(relationshipName)} {
		fieldName = strings.TrimSpace(fieldName)
		if fieldName == "" {
			continue
		}
		_, field, ok := vm.sObjectFieldDefinition(definition.APIName, fieldName)
		if !ok || field.Type != storage.FieldReference || len(field.ReferenceTo) == 0 {
			continue
		}
		parentRelationship := vm.parentRelationshipNameForReferenceField(definition, field)
		if !vmRelationshipNameMatches(vm.Org.Namespace, parentRelationship, relationshipName) {
			continue
		}
		return storage.Relationship{Field: field.APIName, ParentObjects: append([]string(nil), field.ReferenceTo...), ParentRelationship: parentRelationship, Polymorphic: len(field.ReferenceTo) > 1}, true
	}
	return storage.Relationship{}, false
}

func (vm *VM) parentRelationshipValueFromLookupID(receiver Value, relationshipName string) (Value, bool) {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject {
		return Null, false
	}
	objectName, ok := vm.resolveObjectName(receiver.Type)
	if !ok {
		objectName = receiver.Type
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return Null, false
	}
	for _, relation := range object.Definition.Relations[vm.firstParentRelation(&object.Definition, relationshipName):] {
		if !vmRelationshipNameMatches(vm.Org.Namespace, relation.ParentRelationship, relationshipName) &&
			!vmParentRelationshipNameMatches(vm.Org.Namespace, relation.Field, relationshipName) {
			continue
		}
		if marker, ok := receiver.Fields[sobjectDMLAccessibleField]; ok && marker.Kind == ValueBool && marker.Bool {
			return vm.parentRelationshipTypedNull(relation), true
		}
		_, lookupValue, ok := objectFieldValue(receiver, relation.Field)
		if (!ok || lookupValue.Kind == ValueNull) && receiver.Kind == ValueObject {
			if storedValue, storedOK := vm.storedSObjectFieldValueIgnoringProjection(receiver, relation.Field); storedOK {
				lookupValue = storedValue
				ok = true
			}
		}
		if !ok || lookupValue.Kind == ValueNull {
			return Null, false
		}
		if sObjectIDFromFields(receiver.Fields) == "" {
			return Null, false
		}
		return vm.parentRelationshipShellFromLookupID(relation, lookupValue)
	}
	if relation, ok := vm.syntheticParentRelationship(object.Definition, relationshipName); ok {
		_, lookupValue, ok := objectFieldValue(receiver, relation.Field)
		if !ok || lookupValue.Kind == ValueNull {
			return Null, false
		}
		return vm.parentRelationshipShellFromLookupID(relation, lookupValue)
	}
	return Null, false
}

func (vm *VM) parentRelationshipShellFromLookupID(relation storage.Relationship, lookupValue Value) (Value, bool) {
	if vm == nil || vm.Org == nil {
		return Null, false
	}
	lookupID, ok := sObjectIDFromValue(lookupValue)
	if !ok || lookupID == "" {
		return Null, false
	}
	for _, parentName := range relation.ParentObjects {
		parentObject, ok := vm.resolveObjectName(parentName)
		if !ok {
			parentObject = parentName
		}
		if strings.TrimSpace(parentObject) == "" {
			continue
		}
		if _, ok := vm.findOrgRecord(parentObject, lookupID); !ok {
			continue
		}
		parent := Object(parentObject)
		parent.Fields["Id"] = platformScalar("Id", string(lookupID))
		vm.applyCurrentUserRelationshipFields(&parent, parentObject, lookupID)
		return parent, true
	}
	return Null, false
}

func (vm *VM) recordTypeRelationshipValue(definition storage.ObjectDefinition, id storage.ID) (Value, bool) {
	if id == "" {
		return Null, false
	}
	for _, recordType := range definition.RecordTypes {
		if recordType.ID != "" && !apexIDTextEqual(string(recordType.ID), string(id)) {
			continue
		}
		value := Object("RecordType")
		value.Fields["Id"] = platformScalar("Id", string(id))
		name := recordType.Name
		if name == "" {
			name = recordType.DeveloperName
		}
		value.Fields["Name"] = String(name)
		value.Fields["DeveloperName"] = String(recordType.DeveloperName)
		value.Fields["SObjectType"] = String(definition.APIName)
		return value, true
	}
	return Null, false
}

func (vm *VM) parentRelationshipTypedNull(relation storage.Relationship) Value {
	if vm == nil || vm.Org == nil || len(relation.ParentObjects) == 0 {
		return Null
	}
	parentObject, ok := vm.resolveObjectName(relation.ParentObjects[0])
	if !ok {
		parentObject = relation.ParentObjects[0]
	}
	value := Null
	value.Type = parentObject
	value.Runtime = relationshipNullRuntime
	return value
}

func (vm *VM) parentRelationshipTypedShell(relation storage.Relationship) Value {
	if vm == nil || vm.Org == nil || len(relation.ParentObjects) == 0 {
		return Null
	}
	parentObject, ok := vm.resolveObjectName(relation.ParentObjects[0])
	if !ok {
		parentObject = relation.ParentObjects[0]
	}
	if strings.TrimSpace(parentObject) == "" {
		return Null
	}
	return Object(parentObject)
}

func (vm *VM) parentRelationshipShell(receiver Value, relationshipName string) (Value, bool) {
	if vm == nil || vm.Org == nil || receiver.Kind != ValueObject {
		return Null, false
	}
	_, definition, ok := vm.sObjectDefinitionForRead(receiver.Type)
	if !ok {
		return Null, false
	}
	for _, relation := range definition.Relations[vm.firstParentRelation(&definition, relationshipName):] {
		if !vmRelationshipNameMatches(vm.Org.Namespace, relation.ParentRelationship, relationshipName) &&
			!vmParentRelationshipNameMatches(vm.Org.Namespace, relation.Field, relationshipName) {
			continue
		}
		for _, parentName := range relation.ParentObjects {
			parentObject, ok := vm.resolveObjectName(parentName)
			if !ok {
				parentObject = parentName
			}
			return Object(parentObject), true
		}
		return Null, false
	}
	if relation, ok := vm.syntheticParentRelationship(definition, relationshipName); ok {
		for _, parentName := range relation.ParentObjects {
			parentObject, ok := vm.resolveObjectName(parentName)
			if !ok {
				parentObject = parentName
			}
			return Object(parentObject), true
		}
		return Null, false
	}
	return Null, false
}

func (vm *VM) findOrgRecord(objectName string, id storage.ID) (storage.Record, bool) {
	if vm == nil || vm.Org == nil || id == "" {
		return storage.Record{}, false
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return storage.Record{}, false
	}
	if record, ok := object.Records[id]; ok {
		return record, true
	}
	for candidateID, record := range object.Records {
		if apexIDTextEqual(string(candidateID), string(id)) {
			return record, true
		}
	}
	return storage.Record{}, false
}

func (vm *VM) formulaRecordFromSObject(value Value) (storage.Record, bool) {
	triggerRecord := isTriggerSObject(value)
	if triggerRecord {
		if _, readOnly := sobjectReadOnlyReason(value); readOnly {
			// Formula reads must not inherit DML's write restriction. Keep the
			// original Trigger record readonly while
			// preserving the admitted Decimal lifecycle's after-trigger reads.
			value = vm.cloneValuePreserveRefs(value)
			delete(value.Fields, sobjectReadOnlyField)
		}
	}
	record, err := vm.recordFromValue(&value)
	if err != nil {
		return storage.Record{}, false
	}
	// A trigger record is a complete snapshot: Trigger.old holds the old
	// values and a before-update Trigger.new the new inputs merged over them,
	// so a formula is computed from the snapshot alone. Filling its null
	// fields from the current stored row read the wrong values after a flip
	// (blank_text_formula).
	if triggerRecord && vm.Org != nil {
		vm.addTriggerSnapshotFields(&record, value)
	}
	if vm.Org == nil || record.ID == "" || triggerRecord {
		return record, true
	}
	objectName, ok := vm.resolveObjectName(record.Object)
	if !ok {
		return record, true
	}
	if persisted, ok := vm.Org.Objects[objectName].Records[record.ID]; ok {
		for field, fieldValue := range persisted.Fields {
			if _, exists := record.GetField(field); !exists && !record.HasExplicitNull(field) {
				record.Fields[field] = fieldValue.Clone()
			}
		}
	}
	return record, true
}

// addTriggerSnapshotFields adds the fields of a trigger record that a save
// leaves out but a formula reads: its roll-ups, and a master-detail field that
// cannot change.
//
// NATIVE two_parent_rollup/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (vm *VM) addTriggerSnapshotFields(record *storage.Record, value Value) {
	for name, field := range vm.Org.Objects[record.Object].Definition.Fields {
		if field.Type != storage.FieldSummary && field.Type != storage.FieldReference {
			continue
		}
		if _, exists := record.GetField(name); exists || record.HasExplicitNull(name) {
			continue
		}
		snapshot, ok := value.Fields[name]
		if !ok || snapshot.Kind == ValueNull || snapshot.Kind == ValueObject && !strings.EqualFold(snapshot.Type, "Id") {
			continue
		}
		if converted, err := storageValueFromVMForField(snapshot, field); err == nil {
			record.Fields[name] = converted
		}
	}
}

func (vm *VM) evaluateSummaryField(receiver Value, fieldDef storage.Field) (storage.Value, bool) {
	operation := strings.ToLower(strings.TrimSpace(fieldDef.SummaryOperation))
	if vm.Org == nil || (operation != "sum" && operation != "count") {
		return storage.Value{}, false
	}
	parent, ok := vm.formulaRecordFromSObject(receiver)
	if !ok || parent.ID == "" {
		return storage.Value{}, false
	}
	childObject, childField := splitQualifiedField(fieldDef.SummarizedField)
	fkObject, fkField := splitQualifiedField(fieldDef.SummaryForeignKey)
	if childObject == "" && operation == "count" {
		childObject = fkObject
	}
	if childObject == "" || fkObject == "" || fkField == "" || !strings.EqualFold(childObject, fkObject) {
		return storage.Value{}, false
	}
	if operation != "count" && childField == "" {
		return storage.Value{}, false
	}
	canonicalChild, ok := vm.resolveObjectName(childObject)
	if !ok {
		return storage.Value{}, false
	}
	childState := vm.Org.Objects[canonicalChild]
	childFieldName := ""
	if childField != "" {
		var ok bool
		childFieldName, ok = storage.ResolveFieldName(childState.Definition, vm.Org.Namespace, childField)
		if !ok {
			return storage.Value{}, false
		}
	}
	fkFieldName, ok := storage.ResolveFieldName(childState.Definition, vm.Org.Namespace, fkField)
	if !ok {
		return storage.Value{}, false
	}
	count := int64(0)
	total := 0.0
	matched := false
	for _, child := range childState.Records {
		if child.System.IsDeleted {
			continue
		}
		if !apexIDTextEqual(storageValueIDText(child.Fields[fkFieldName]), string(parent.ID)) {
			continue
		}
		if !vm.summaryFiltersMatch(childState.Definition, child, fieldDef.SummaryFilterItems) {
			continue
		}
		if operation == "count" {
			count++
			matched = true
			continue
		}
		value, ok := vm.summaryRecordFieldValue(childState.Definition, child, childFieldName)
		if !ok {
			continue
		}
		number, ok := storageNumericValue(value)
		if !ok {
			continue
		}
		total += number
		matched = true
	}
	if operation == "count" {
		return storage.IntegerValue(count), true
	}
	if !matched {
		return storage.DecimalValue("0"), true
	}
	return storage.DecimalValue(strconv.FormatFloat(total, 'f', -1, 64)), true
}

func emptySummaryStorageValue(fieldDef storage.Field) (storage.Value, bool) {
	switch strings.ToLower(strings.TrimSpace(fieldDef.SummaryOperation)) {
	case "count":
		return storage.IntegerValue(0), true
	case "sum":
		return storage.DecimalValue("0"), true
	default:
		return storage.Value{}, false
	}
}

func splitQualifiedField(name string) (string, string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ""
	}
	parts := strings.Split(name, ".")
	if len(parts) < 2 {
		return "", name
	}
	return strings.Join(parts[:len(parts)-1], "."), parts[len(parts)-1]
}

func (vm *VM) summaryFiltersMatch(definition storage.ObjectDefinition, record storage.Record, filters []storage.SummaryFilterItem) bool {
	for _, filter := range filters {
		_, fieldName := splitQualifiedField(filter.Field)
		if fieldName == "" {
			fieldName = filter.Field
		}
		canonical, ok := storage.ResolveFieldName(definition, vm.Org.Namespace, fieldName)
		if !ok {
			return false
		}
		value, ok := vm.summaryRecordFieldValue(definition, record, canonical)
		if !ok {
			value = storage.NullValue()
		}
		if !summaryFilterMatches(value, filter) {
			return false
		}
	}
	return true
}

func (vm *VM) summaryRecordFieldValue(definition storage.ObjectDefinition, record storage.Record, fieldName string) (storage.Value, bool) {
	if value, ok := record.GetField(fieldName); ok {
		return value, true
	}
	fieldDef, ok := definition.Fields[fieldName]
	if !ok || fieldDef.Type != storage.FieldCalculated || strings.TrimSpace(fieldDef.Formula) == "" {
		return storage.Value{}, false
	}
	value, _, ok := dml.EvaluateRecordFormulaValueInOrgWithOptions(fieldDef.Formula, fieldDef, vm.Org, definition, record, dml.FormulaEvaluationOptions{SetupUserID: storage.ID(vm.currentUserID())})
	return value, ok
}

func summaryFilterMatches(value storage.Value, filter storage.SummaryFilterItem) bool {
	switch strings.ToLower(strings.TrimSpace(filter.Operation)) {
	case "", "equals":
		return storageValueMatchesText(value, filter.Value)
	default:
		return false
	}
}

func storageValueMatchesText(value storage.Value, text string) bool {
	for _, candidate := range strings.Split(text, ",") {
		if storageValueMatchesSingleText(value, candidate) {
			return true
		}
	}
	return false
}

func storageValueMatchesSingleText(value storage.Value, text string) bool {
	text = strings.TrimSpace(text)
	switch value.Kind {
	case storage.ValueBoolean:
		return strings.EqualFold(strconv.FormatBool(value.Boolean), text)
	case storage.ValueString:
		return strings.EqualFold(value.String, text)
	case storage.ValueID:
		return apexIDTextEqual(string(value.ID), text)
	case storage.ValueInteger:
		parsed, err := strconv.ParseInt(text, 10, 64)
		return err == nil && value.Integer == parsed
	case storage.ValueDecimal:
		return strings.TrimRight(strings.TrimRight(value.Decimal, "0"), ".") == strings.TrimRight(strings.TrimRight(text, "0"), ".")
	case storage.ValueNull:
		return strings.EqualFold(text, "null") || text == ""
	default:
		return false
	}
}

func storageNumericValue(value storage.Value) (float64, bool) {
	switch value.Kind {
	case storage.ValueInteger:
		return float64(value.Integer), true
	case storage.ValueDecimal:
		parsed, err := strconv.ParseFloat(value.Decimal, 64)
		return parsed, err == nil
	case storage.ValueString:
		parsed, err := strconv.ParseFloat(value.String, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

func (vm *VM) sObjectFieldArg(receiverType string, value Value) (string, error) {
	if value.Kind == ValueString {
		return value.Text, nil
	}
	if value.Kind == ValueObject && isSObjectFieldTokenType(value.Type) {
		if objectValue, ok := value.Fields["object"]; ok && objectValue.Kind == ValueString && receiverType != "" && !strings.EqualFold(receiverType, "SObject") {
			receiverObject, receiverOK := vm.describeObjectTokenName(receiverType)
			tokenObject, tokenOK := vm.describeObjectTokenName(objectValue.Text)
			if receiverOK && tokenOK && !strings.EqualFold(tokenObject, receiverObject) {
				return "", fmt.Errorf("%w: field token belongs to %s, not %s", errSObjectFieldTokenWrongObject, objectValue.Text, receiverType)
			}
		}
		field, ok := value.Fields["field"]
		if !ok || field.Kind != ValueString {
			return "", fmt.Errorf("field token missing field name")
		}
		return field.Text, nil
	}
	if value.Kind == ValueNull && isSObjectFieldTokenType(value.Type) {
		return "", errSObjectFieldTokenNull
	}
	return "", fmt.Errorf("expected field name")
}

func (vm *VM) sObjectChildRelationshipNameForFieldToken(receiverType string, value Value) (string, bool) {
	if vm == nil || vm.Org == nil || value.Kind != ValueObject || !isSObjectFieldTokenType(value.Type) {
		return "", false
	}
	receiverObject, receiverOK := vm.describeObjectTokenName(receiverType)
	objectValue, objectOK := value.Fields["object"]
	fieldValue, fieldOK := value.Fields["field"]
	if !receiverOK || !objectOK || objectValue.Kind != ValueString || !fieldOK || fieldValue.Kind != ValueString {
		return "", false
	}
	_, definition, ok := vm.describeObjectDefinition(objectValue.Text)
	if !ok {
		return "", false
	}
	fieldName, ok := storage.ResolveFieldName(definition, vm.Org.Namespace, fieldValue.Text)
	if !ok {
		return "", false
	}
	for _, relationship := range definition.Relations {
		if strings.EqualFold(relationship.Field, fieldName) && relationshipTargetsObject(relationship, receiverObject) && relationship.ChildRelationship != "" {
			return relationship.ChildRelationship, true
		}
	}
	return "", false
}

var errSObjectFieldTokenWrongObject = errors.New("field token belongs to another SObject type")

func (vm *VM) describeObjectTokenName(objectName string) (string, bool) {
	if vm == nil {
		if definition, ok := storage.StandardObjectDefinition(objectName); ok {
			return definition.APIName, true
		}
		return "", false
	}
	resolved, _, ok := vm.describeObjectDefinition(objectName)
	return resolved, ok
}

var errSObjectFieldTokenNull = errors.New("field token is null")

func isSObjectFieldTokenType(typeName string) bool {
	return strings.EqualFold(typeName, "Schema.SObjectField") || strings.EqualFold(typeName, "SObjectField")
}

// Equal SObjects hash their visible field values, not the record map's address.
// Internal selection/error/clone markers do not participate in value equality.
func sObjectHashCode(value Value, seen map[uint64]bool) int32 {
	return sObjectHashCodeEnv(hashEnv{}, value, seen)
}

func sObjectHashCodeEnv(env hashEnv, value Value, seen map[uint64]bool) int32 {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return 0
		}
		seen[value.Ref] = true
		defer delete(seen, value.Ref)
	}
	// Native hash rows (surf_collections_strings hs02): the sum, over assigned
	// fields, of fieldName.hashCode() ^ fieldValue.hashCode(). The object type
	// does not take part, and an empty record hashes to 0.
	var hash int32
	for field, child := range value.Fields {
		// Preserve the legacy hash for record shapes outside the captured
		// System.hashCode rule, even when equality retains an explicit null Id.
		if strings.EqualFold(field, "Id") && child.Kind == ValueNull {
			continue
		}
		if !sObjectEqualityFieldIncluded(value, field, child) {
			continue
		}
		if child.Kind == ValueList {
			// Native hs5 (surf_collections_strings cs20-cs21): a child
			// relationship list contributes its size, and nothing when empty.
			if len(child.Coll.GetList()) == 0 {
				continue
			}
			hash += javaStringHashCode(field) ^ int32(len(child.Coll.GetList()))
			continue
		}
		hash += javaStringHashCode(field) ^ sObjectFieldHashCode(env, env.readField(value, field, child), seen)
	}
	return hash
}

func sObjectFieldHashCode(env hashEnv, value Value, seen map[uint64]bool) int32 {
	if text, ok := typedIDValueText(value); ok {
		return javaStringHashCode(displayIDText(text))
	}
	if isRelationshipNull(value) || sObjectHashMissingRelationship(value, seen) {
		return 0
	}
	if value.Kind == ValueObject && sObjectValueType(value.Type) {
		return sObjectHashCodeEnv(env, value, seen)
	}
	if value.Kind != ValueList && value.Kind != ValueSet && value.Kind != ValueMap {
		return valueHashCodeEnv(env, value)
	}
	if value.Ref != 0 {
		if seen[value.Ref] {
			return 0
		}
		seen[value.Ref] = true
		defer delete(seen, value.Ref)
	}
	var hash int32
	switch value.Kind {
	case ValueList:
		hash = 1
		for _, item := range value.Coll.GetList() {
			hash = 31*hash + sObjectFieldHashCode(env, item, seen)
		}
	case ValueSet:
		for _, item := range value.Coll.GetSet() {
			hash += sObjectFieldHashCode(env, item, seen)
		}
	case ValueMap:
		for key, item := range value.Coll.GetMap() {
			hash += javaStringHashCode(key) ^ sObjectFieldHashCode(env, item, seen)
		}
	}
	return hash
}

// Mirror the null-projection equality rule while bounding cyclic relationships.
func sObjectHashMissingRelationship(value Value, seen map[uint64]bool) bool {
	if value.Kind != ValueObject || value.Fields == nil {
		return false
	}
	if value.Ref != 0 {
		if seen[value.Ref] {
			return false
		}
		seen[value.Ref] = true
		defer delete(seen, value.Ref)
	}
	if _, id, ok := objectFieldValue(value, "Id"); ok && id.Kind != ValueNull {
		return false
	}
	seenField := false
	for field, child := range value.Fields {
		if isInternalSObjectField(field) {
			continue
		}
		seenField = true
		if isExplicitSObjectField(value, field) {
			return false
		}
		if child.Kind != ValueNull && !sObjectHashMissingRelationship(child, seen) {
			return false
		}
	}
	return seenField
}

// javaBigDecimalHashCode mirrors java.math.BigDecimal.hashCode: 31 times the
// unscaled value's BigInteger hash, plus the scale. The native row hs02 pins
// the scale-0 case (a Decimal field set to 1 hashes to 31); other scales follow
// the same Java rule.
func javaBigDecimalHashCode(value Value) int32 {
	text := strings.TrimSpace(value.Text)
	if text == "" {
		text = strconv.FormatFloat(value.Decimal, 'f', -1, 64)
	}
	negative := false
	if strings.HasPrefix(text, "-") {
		negative = true
		text = text[1:]
	} else if strings.HasPrefix(text, "+") {
		text = text[1:]
	}
	exponent := 0
	if at := strings.IndexAny(text, "eE"); at >= 0 {
		parsed, err := strconv.Atoi(strings.TrimPrefix(text[at+1:], "+"))
		if err != nil {
			return valueHashCode(value)
		}
		exponent = parsed
		text = text[:at]
	}
	scale := 0
	if dot := strings.IndexByte(text, '.'); dot >= 0 {
		scale = len(text) - dot - 1
		text = text[:dot] + text[dot+1:]
	}
	scale -= exponent
	unscaled, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return valueHashCode(value)
	}
	var hash int32
	if unscaled.Sign() != 0 {
		words := unscaled.Bits()
		var mag []uint32
		for i := len(words) - 1; i >= 0; i-- {
			word := uint64(words[i])
			if bits.UintSize == 64 {
				mag = append(mag, uint32(word>>32), uint32(word))
			} else {
				mag = append(mag, uint32(word))
			}
		}
		for len(mag) > 0 && mag[0] == 0 {
			mag = mag[1:]
		}
		for _, word := range mag {
			hash = 31*hash + int32(word)
		}
		if negative {
			hash = -hash
		}
	}
	return 31*hash + int32(scale)
}

// hashEnv carries the VM context a hash needs: the declared scale a queried
// Decimal reads back with (native cs13, cs25: a Number(18,2) holding 1.5 hashes
// as 1.50 directly, in a List or Set, and as a nested parent) and the user's
// locale, which sets the Datetime calendar term. The zero value hashes with
// stored values and the en_US term.
type hashEnv struct {
	vm *VM
}

func (vm *VM) hashEnv() hashEnv { return hashEnv{vm: vm} }

func (env hashEnv) readField(owner Value, field string, child Value) Value {
	if env.vm == nil || child.Kind != ValueDecimal || isInternalSObjectField(field) {
		return child
	}
	_, fieldDef, ok := env.vm.sObjectFieldDefinition(owner.Type, field)
	if !ok {
		return child
	}
	if read := coerceReadSObjectFieldRuntimeValue(owner, child, fieldDef); read.Kind == ValueDecimal {
		return read
	}
	return child
}

// calendarTerm is the XOR term of the Datetime hash. Native Datetime.hashCode
// is Long.hashCode(millis) XOR (calendarHashBase ^ weekTerm(locale)), the
// java.util.Calendar hash shape (firstDayOfWeek<<1) ^ (minimalDaysInFirstWeek<<4)
// on top of a fitted base. The base, 577755 ^ 18 = 577609, carries the lenient
// bit and the zone part and is FITTED, not derived: the time zone never changed
// the term (Los Angeles, Kolkata, Auckland), and no clean Calendar
// decomposition of it exists. The week term follows the user's locale
// (surf_collections_strings cs28-cs44). KNOWN GAP: a locale without a region
// uses the en_US term, and region data outside the captured set is unverified.
func (env hashEnv) calendarTerm() int32 {
	return env.localeCalendarTerm()
}

// calendarHashBase is the fitted base of the Datetime hash term (see calendarTerm).
const calendarHashBase = 577755 ^ 18

// localeCalendarTerm is the term of the user running now. A Datetime carries the
// term of its construction instead (Value.datetimeWeekTerm).
func (env hashEnv) localeCalendarTerm() int32 {
	const base = calendarHashBase
	locale := "en_US"
	if env.vm != nil {
		locale = env.vm.currentUserInfoField("LocaleSidKey", "en_US")
	}
	return base ^ calendarWeekTerm(locale)
}

// calendarWeekTerm returns (firstDayOfWeek<<1) ^ (minimalDaysInFirstWeek<<4)
// with Calendar.SUNDAY = 1 through SATURDAY = 7. The region sets are the public
// CLDR supplemental weekData (firstDay and minDays by territory); regions not
// listed use the CLDR default of Monday and one day. Captured regions: US, CA,
// BR, IN, CN, KR, JP, PT (Sunday); GB, FR, DE, ES, RU (Monday, minDays 4); AU
// (Monday, 1); AE (Saturday, 1). PT is Sunday with minDays 4, as CLDR lists it.
func calendarWeekTerm(locale string) int32 {
	if cached, ok := calendarWeekTerms.Load(locale); ok {
		return cached.(int32)
	}
	term := calendarWeekTermUncached(locale)
	calendarWeekTerms.Store(locale, term)
	return term
}

// calendarWeekTerms memoizes calendarWeekTerm by locale; a Datetime stamps its
// term on every construction, so the lookup must not allocate.
var calendarWeekTerms sync.Map

func calendarWeekTermUncached(locale string) int32 {
	parts := strings.Split(locale, "_")
	if len(parts) < 2 || parts[1] == "" {
		// A language-only locale takes its CLDR likely region (native dth_loc_a_de
		// and dth_loc_b_fr: de and fr hash as Monday with four days). A language
		// outside the table keeps the earlier en_US term.
		region, ok := likelyLocaleRegion[strings.ToLower(parts[0])]
		if !ok {
			return 1<<1 ^ 1<<4
		}
		parts = []string{parts[0], region}
	}
	region := strings.ToUpper(parts[1])
	has := func(set string) bool { return strings.Contains(" "+set+" ", " "+region+" ") }
	first := int32(2) // Monday
	switch {
	case has("AE AF BH DJ DZ EG IQ IR JO KW LY OM QA SD SY"):
		first = 7
	case has("MV"):
		first = 6
	case has("AG AS BD BR BS BT BW BZ CA CN CO DM DO ET GT GU HK HN ID IL IN JM JP KE KH KR LA MH MM MO MT MX MZ NI NP PA PE PH PK PR PT PY SA SG SV TH TT TW UM US VE VI WS YE ZA ZW"):
		first = 1
	}
	min := int32(1)
	if has("AD AN AT AX BE BG CH CZ DE DK EE ES FI FJ FO FR GB GF GG GI GP GR HU IE IM IS IT JE LI LT LU MC MQ NL NO PL PT RE RU SE SJ SK SM VA") {
		min = 4
	}
	return first<<1 ^ min<<4
}

// likelyLocaleRegion maps a language to its CLDR likely-subtags region (the
// public supplemental likelySubtags data). Only de and fr are captured.
var likelyLocaleRegion = map[string]string{
	"af": "ZA", "am": "ET", "ar": "EG", "az": "AZ", "be": "BY", "bg": "BG", "bn": "BD", "bs": "BA", "ca": "ES", "cs": "CZ",
	"cy": "GB", "da": "DK", "de": "DE", "el": "GR", "en": "US", "es": "ES", "et": "EE", "eu": "ES", "fa": "IR", "fi": "FI",
	"fr": "FR", "ga": "IE", "gl": "ES", "gu": "IN", "he": "IL", "iw": "IL", "hi": "IN", "hr": "HR", "hu": "HU", "hy": "AM",
	"id": "ID", "in": "ID", "is": "IS", "it": "IT", "ja": "JP", "ka": "GE", "kk": "KZ", "km": "KH", "kn": "IN", "ko": "KR",
	"lt": "LT", "lv": "LV", "mk": "MK", "ml": "IN", "mn": "MN", "mr": "IN", "ms": "MY", "mt": "MT", "my": "MM", "nb": "NO",
	"ne": "NP", "nl": "NL", "no": "NO", "pa": "IN", "pl": "PL", "pt": "BR", "ro": "RO", "ru": "RU", "sk": "SK", "sl": "SI",
	"sq": "AL", "sr": "RS", "sv": "SE", "sw": "TZ", "ta": "IN", "te": "IN", "th": "TH", "tl": "PH", "tr": "TR", "uk": "UA",
	"ur": "PK", "uz": "UZ", "vi": "VN", "zh": "CN", "zu": "ZA",
}
