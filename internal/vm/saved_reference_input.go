package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// The field inventory supplies the API interval and target. A write probe
// establishes assignment independently of dynamic read or persistence.
const requestInfoObject materializedDMLObject = "DevopsRequestInfo"
const requestParentField = "ParentRequestInfoId"

func (vm *VM) savedReferenceInput(object, name string) (storage.Field, bool) {
	if !strings.EqualFold(object, string(requestInfoObject)) || !strings.EqualFold(name, requestParentField) {
		return storage.Field{}, false
	}
	api := vm.savedRequestAPI()
	if api == "" {
		return storage.Field{}, false
	}
	_, def, ok := vm.sObjectDefinitionForRead(object)
	if !ok || def.CompleteFieldSnapshot || storage.SavedLookupFieldIsConfigured(def, name) {
		return storage.Field{}, false
	}
	if _, declared := storage.ResolveFieldName(def, vm.Org.Namespace, name); declared {
		return storage.Field{}, false
	}
	if len(def.FlowRules) != 0 || len(vm.triggersForOperation(def.APIName, triggerTimingBefore, "insert")) != 0 ||
		len(vm.triggersForOperation(def.APIName, triggerTimingAfter, "insert")) != 0 {
		return storage.Field{}, false
	}
	input, found := storage.SavedDeveloperFieldDetail(def.APIName, name, api)
	return input, found && input.Type == storage.FieldReference && storage.FieldFlagValue(input.Createable, false)
}

// The saved insert trace assigns null or an Id of a row already created in
// the captured reference target. An arbitrary string is not an Id input.
func (vm *VM) savedReferenceValue(field storage.Field, value Value) bool {
	if value.Kind == ValueNull {
		return storage.FieldFlagValue(field.Nillable, false)
	}
	id, ok := typedIDValueText(value)
	if !ok || len(field.ReferenceTo) != 1 || validateApexIDShape(id) != nil {
		return false
	}
	record, ok := vm.findOrgRecord(field.ReferenceTo[0], storage.ID(id))
	return ok && !record.System.IsDeleted
}

// savedRequestAPI is the isolated saved API of a test class that runs
// without sharing or omits it. The captures ran without sharing; a class
// declared with or inherited sharing keeps the merge-base path.
func (vm *VM) savedRequestAPI() string {
	if class, ok := vm.classEntry(vm.currentClass); ok &&
		(methodHasModifier(class.Modifiers, "with sharing") || methodHasModifier(class.Modifiers, "inherited sharing")) {
		return ""
	}
	return vm.isolatedSavedAPI()
}

// savedReferenceInsertAPI keys the insert on the captured routes: a
// default-mode insert statement, or Database.insert(row) and
// Database.insert(row, false) for one row or a one-row list. Explicit
// access levels, DMLOptions and Database.insert(rows, true) have no row and
// keep the merge-base insert, which rejects the undeclared field.
func (vm *VM) savedReferenceInsertAPI(args []Value, statement bool) string {
	if !statement {
		if len(args) == 0 || len(args) > 2 || len(args) == 2 && (args[1].Kind != ValueBool || args[1].Bool) {
			return ""
		}
		if args[0].Kind != ValueObject && (args[0].Kind != ValueList || len(args[0].Coll.GetList()) != 1) {
			return ""
		}
	}
	return vm.savedRequestAPI()
}

// Targets and records are aligned after the VM filters failed rows. Only a
// row shaped like the captures supplies the input: a clone or a row with its
// own DMLOptions keeps the merge-base insert.
func savedInsertReferenceInputs(targets []*Value) map[int]string {
	var inputs map[int]string
	for i, target := range targets {
		if target == nil || !hasSavedReferenceInput(*target, requestParentField) {
			continue
		}
		if _, cloned := target.Fields[sobjectCloneMarkerField]; cloned {
			continue
		}
		if isDatabaseDMLOptionsValue(target.Fields[sobjectDMLOptionsField]) {
			continue
		}
		if inputs == nil {
			inputs = make(map[int]string)
		}
		inputs[i] = requestParentField
	}
	return inputs
}

// savedReferenceReadCaptured is the captured dynamic read: the exact field
// name on the original row, before insert, after a parent Id was assigned.
// A null input, a clone or another spelling keeps the merge-base rejection.
func savedReferenceReadCaptured(row Value, arg Value) bool {
	if arg.Kind != ValueString || arg.Text != requestParentField || sObjectIDFromFields(row.Fields) != "" {
		return false
	}
	if _, cloned := row.Fields[sobjectCloneMarkerField]; cloned {
		return false
	}
	value, ok := row.Fields[requestParentField]
	return ok && value.Kind != ValueNull
}

func hasSavedReferenceInput(row Value, field string) bool {
	marker, ok := row.Fields[sobjectSavedReferenceFields]
	return ok && marker.Coll.GetMap()["string:"+strings.ToLower(field)].Bool
}
