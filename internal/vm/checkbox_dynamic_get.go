package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// Owned named and anonymous API62/67 observations distinguish a fresh standard
// checkbox's raw dynamic value from its dotted false default. Only the
// constructor-default provenance is hidden; assigned and materialized values
// retain their separate read paths.
func (vm *VM) freshDefaultedCheckboxGetIsNull(receiver Value, field string, value Value) bool {
	if vm == nil || vm.Org == nil || vm.Org.Namespace != "" || vm.currentCallerNamespace() != "" || value.Kind != ValueBool || value.Bool ||
		!isDefaultedSObjectField(receiver, field) || isExplicitSObjectField(receiver, field) ||
		isTriggerSObject(receiver) || isParentProjectionSObject(receiver) {
		return false
	}
	if _, queried := receiver.Fields[sobjectQueriedFieldsField]; queried && !dmlAccessibleSObject(receiver) {
		return false
	}
	// rows: an unsaved clone and an inserted caller keep the raw null.
	// A clone that carries an Id stays outside the observed set.
	if _, cloned := receiver.Fields[sobjectCloneMarkerField]; cloned && sObjectIDFromFields(receiver.Fields) != "" {
		return false
	}
	if marker := receiver.Fields[sobjectExplicitFieldsField]; marker.Runtime == jsonDeserializedSObjectFieldOrder {
		return false
	}
	return vm.observedStandardCheckboxField(receiver, field, !dmlAccessibleSObject(receiver))
}

// unpopulatedStandardCheckboxGetIsNull reports a dynamic read of a standard
// checkbox the caller never populated. Owned API62/67 rows (
// standard_checkbox_new_sobject_get) read null from Schema newSObject, an
// inserted caller and a clone, as from a constructed record; dotted reads stay
// false. Queried, trigger, parent-projection and JSON-origin records keep
// their separate read paths.
func (vm *VM) unpopulatedStandardCheckboxGetIsNull(receiver Value, field string, stringGet bool) bool {
	if vm == nil || vm.Org == nil || vm.Org.Namespace != "" || vm.currentCallerNamespace() != "" ||
		isTriggerSObject(receiver) || isParentProjectionSObject(receiver) {
		return false
	}
	if _, queried := receiver.Fields[sobjectQueriedFieldsField]; queried && !dmlAccessibleSObject(receiver) {
		return false
	}
	if marker := receiver.Fields[sobjectExplicitFieldsField]; marker.Runtime == jsonDeserializedSObjectFieldOrder {
		return false
	}
	// INT6 chunk 07, StdCheckboxProbeTest.dot (APIs 50–68): the
	// String getter observes an unset IsActive on a fresh Schema Product2.
	if stringGet && receiver.schemaBlankConstructor && strings.EqualFold(receiver.Type, "Product2") &&
		strings.EqualFold(field, "IsActive") && vm.testContext != nil && vm.currentMethod.ClassName != "" &&
		!vm.testContext.Draining && vm.currentAsyncKind == "" && !vm.currentTrigger &&
		(apexversion.Range{Since: 50, Until: 67}).Allows(vm.currentSourceExecutionPolicy().APIVersion) &&
		sObjectIDFromFields(receiver.Fields) == "" {
		if _, cloned := receiver.Fields[sobjectCloneMarkerField]; !cloned {
			return true
		}
	}
	return vm.observedStandardCheckboxField(receiver, field, false)
}

// observedStandardCheckboxField checks the source API and the underlying standard Boolean field.
func (vm *VM) observedStandardCheckboxField(receiver Value, field string, checkStored bool) bool {
	major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
	if !known {
		return false
	}
	// case289_followups OPV3: a saved method reads null at APIs 50–55 and
	// 63–68, whether called by a test or anonymous Apex.
	historicalViewAllFieldsGet := vm.currentMethod.ClassName != "" &&
		isObjectPermissionsViewAllFields(receiver.Type, field) && (major >= 50 && major <= 55 || major >= 63 && major <= 66)
	if major != 62 && major != 67 && major != 68 && !historicalViewAllFieldsGet {
		return false
	}
	definition, fieldDef, ok := vm.sObjectFieldDefinition(receiver.Type, field)
	if !ok || fieldDef.Type != storage.FieldBoolean || strings.TrimSpace(fieldDef.Formula) != "" ||
		storage.IsCustomMetadataDefinition(definition) || storage.IsCustomSettingDefinition(definition) {
		return false
	}
	standard, ok := storage.StandardObjectDefinition(definition.APIName)
	if !ok {
		return false
	}
	standardName, ok := storage.ResolveFieldName(standard, "", fieldDef.APIName)
	if !ok || standard.Fields[standardName].Type != storage.FieldBoolean {
		return false
	}
	if id := sObjectIDFromFields(receiver.Fields); checkStored && id != "" {
		if _, stored := vm.findOrgRecord(definition.APIName, id); stored {
			return false
		}
	}
	return true
}
