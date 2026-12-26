package vm

import (
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// A save takes the lookup from the lookup field. A parent record beside it, as
// in new Contact(Account = acc), names the parent only through an external Id.
// With an Id of its own it is ignored: the contact is saved without an account.
// An insert in user mode refuses it instead. Captured for lookups to one object;
// a master-detail or a lookup to several objects stays as it was.
//
// NATIVE internal/apextest/testdata/conformance/insert_with_whole_parent/org.tsv WprTV62, WprTV67, WprTV68 istest 68.0
func (vm *VM) savedParentIsIgnored(object, lookup string, parent Value) bool {
	return parent.Kind == ValueObject && sObjectIDFromFields(parent.Fields) != "" && vm.lookupToOneObject(object, lookup)
}

func (vm *VM) lookupToOneObject(object, lookup string) bool {
	_, field, ok := vm.sObjectFieldDefinition(object, lookup)
	return ok && !field.MasterDetail && len(field.ReferenceTo) == 1
}

// parentRecordInsertFailures lists the rows of a run that Salesforce refuses for
// the parent record they were given, before the triggers of the run.
func (vm *VM) parentRecordInsertFailures(records []storage.Record, targets []*Value, userMode bool) ([]dml.Result, error) {
	var failures []dml.Result
	for i, record := range records {
		if i >= len(targets) || targets[i] == nil {
			continue
		}
		var names []string
		for name, value := range targets[i].Fields {
			if value.Kind == ValueObject && !isInternalSObjectField(name) && !strings.EqualFold(value.Type, "Id") {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		for _, name := range names {
			message := vm.parentRecordInsertError(record.Object, name, *targets[i], userMode)
			if message == "" {
				var err error
				if message, err = vm.missingExternalIDError(records, record, name, targets[i].Fields[name]); err != nil {
					return nil, err
				}
			}
			if message == "" {
				continue
			}
			if failures == nil {
				failures = make([]dml.Result, len(records))
				for j := range failures {
					failures[j].Success = true
				}
			}
			failures[i] = dmlFailure("", message, "INVALID_FIELD", nil)
			failures[i].RefusedByParent = true
			break
		}
	}
	return failures, nil
}

// missingExternalIDError is the error of a row whose parent record names nobody:
// neither a stored record nor a row of the same run. A row of an earlier run is
// stored by then, unless it was refused.
//
// NATIVE internal/apextest/testdata/conformance/parents_and_totals_rows/org.tsv TprDuoT istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) missingExternalIDError(records []storage.Record, record storage.Record, name string, parent Value) (string, error) {
	if _, open := vm.unresolvedDMLParentLookup(record, name, parent); !open {
		return "", nil
	}
	key, value := vm.onlyExternalID(parent)
	if key == "" {
		return "", nil
	}
	if i, id, err := vm.parentReference(records, parent); err != nil || i >= 0 || id != "" {
		return "", err
	}
	state, _ := vm.objectState(parent.Type)
	return fmt.Sprintf("Foreign key external ID: %s not found for field %s in entity %s", value.String(), key, state.Definition.APIName), nil
}

// onlyExternalID gives the external Id of a parent record that holds nothing else.
func (vm *VM) onlyExternalID(parent Value) (string, Value) {
	state, ok := vm.objectState(parent.Type)
	if !ok || sObjectIDFromFields(parent.Fields) != "" {
		return "", Null
	}
	for given, value := range parent.Fields {
		if value.Kind == ValueNull || isInternalSObjectField(given) {
			continue
		}
		if name, ok := vm.resolveFieldName(state.Definition, given); ok && state.Definition.Fields[name].ExternalID && onlyFieldPopulated(parent, given) {
			return name, value
		}
	}
	return "", Null
}

func (vm *VM) parentRecordInsertError(object, name string, target Value, userMode bool) string {
	parent := target.Fields[name]
	relation, ok := vm.parentRelationshipMetadata(object, name)
	if !ok || !vm.lookupToOneObject(object, relation.Field) {
		return ""
	}
	state, ok := vm.objectState(parent.Type)
	if !ok {
		return ""
	}
	parentName := state.Definition.APIName
	key := ""
	switch hasID := sObjectIDFromFields(parent.Fields) != ""; {
	case hasID:
		if !userMode || vm.inheritedParentOnInsert(target, name, parent) {
			return ""
		}
		if onlyFieldPopulated(parent, "Id") {
			key = "Id"
		}
	case !hasSuffixFold(parentName, "__c"):
		if key = vm.nonIndexedParentNameKey(state.Definition, parent); key == "" || !onlyFieldPopulated(parent, key) {
			return ""
		}
	default:
		return "" // The Name of a custom object can name a record; no row asks for it.
	}
	if _, lookup, given := objectFieldValue(target, relation.Field); given && lookup.Kind != ValueNull {
		return fmt.Sprintf("Cannot specify both an external ID reference %s and a salesforce id, %s", relation.ParentRelationship, relation.Field)
	}
	if key != "" {
		return fmt.Sprintf("Field name provided, %s is not an External ID or indexed field for %s", key, parentName)
	}
	return "More than 1 field provided in an external foreign key reference in entity: " + parentName
}

// A parent selected by SOQL is carried along for reads. A plain anonymous
// insert also accepts a parent assigned on the original, unlike a saved class.
//
// NATIVE internal/apextest/testdata/conformance/save_of_a_record_ring/org.tsv:378-381 anonymous 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/save_of_a_record_ring/org.tsv:118-125 istest 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/insert_with_whole_parent/org.tsv:26 istest 68.0
func (vm *VM) inheritedParentOnInsert(target Value, name string, parent Value) bool {
	marks, ok := target.Fields[sobjectClonedParentsField]
	if !ok {
		return false
	}
	if _, copied := sobjectFieldMark(marks.Coll.GetMap(), name); !copied {
		return false
	}
	return isParentProjectionSObject(parent) && !isExplicitSObjectField(target, name) ||
		vm.inTopLevelAnonymousSource() && vm.dmlEntryKind == dmlEntryStatement
}

func onlyFieldPopulated(record Value, field string) bool {
	for name, value := range record.Fields {
		if value.Kind == ValueNull || strings.EqualFold(name, field) || isInternalSObjectField(name) || isDefaultedSObjectField(record, name) ||
			isSObjectSystemField(name) && !isExplicitSObjectField(record, name) {
			continue
		}
		return false
	}
	return true
}
