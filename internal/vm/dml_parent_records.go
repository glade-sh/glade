package vm

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// A save takes the lookup from the lookup field. A parent record beside it, as
// in new Contact(Account = acc), names the parent only through an external Id.
// With an Id of its own it is ignored: the contact is saved without an account.
// An insert in user mode refuses it instead. A detail record without another master is
// refused for its missing field. Captured for fields with one parent object; a lookup to
// several objects stays as it was.
//
// NATIVE internal/apextest/testdata/conformance/insert_with_whole_parent/org.tsv WprTV62, WprTV67, WprTV68 istest 68.0
// NATIVE internal/apextest/testdata/conformance/parent_key_of_a_master/org.tsv PkThree.det_*_insertedOnly istest 62.0
func (vm *VM) savedParentIsIgnored(object, lookup string, parent Value) bool {
	return parent.Kind == ValueObject && sObjectIDFromFields(parent.Fields) != "" && vm.lookupToOneObject(object, lookup)
}

// A parent record that a before trigger puts beside the lookup is ignored as
// in the save itself.
//
// NATIVE internal/apextest/testdata/conformance/save_of_a_record_ring/org.tsv RingT.triggerNamesItself, triggerNamesEachOther
func (vm *VM) withoutIgnoredParents(object string, item Value) Value {
	var kept map[string]Value
	for name, value := range item.Fields {
		if value.Kind != ValueObject || isInternalSObjectField(name) || strings.EqualFold(value.Type, "Id") {
			continue
		}
		if lookup, ok := vm.parentRelationshipField(object, name); ok && vm.savedParentIsIgnored(object, lookup, value) {
			if kept == nil {
				kept = maps.Clone(item.Fields)
			}
			delete(kept, name)
		}
	}
	if kept != nil {
		item.Fields = kept
	}
	return item
}

// An external reference cannot give a parent of its own beside other fields.
//
// NATIVE internal/apextest/testdata/conformance/save_of_a_record_ring/org.tsv RingT.insertOneNew, insertItself, RingItemT.itemsNewByRecord
func (vm *VM) holdsFieldsAndParent(object string, record Value) bool {
	fields, parents := false, false
	for name, value := range record.Fields {
		if value.Kind == ValueNull || isInternalSObjectField(name) || isDefaultedSObjectField(record, name) ||
			isSObjectSystemField(name) && !isExplicitSObjectField(record, name) {
			continue
		}
		if value.Kind == ValueObject && !strings.EqualFold(value.Type, "Id") {
			if _, ok := vm.parentRelationshipMetadata(object, name); ok {
				parents = true
				continue
			}
		}
		fields = true
	}
	return fields && parents
}

// lookupToOneObject leaves out the master of a detail for code saved before API 50, which
// gets no new refusals.
func (vm *VM) lookupToOneObject(object, lookup string) bool {
	_, field, ok := vm.sObjectFieldDefinition(object, lookup)
	return ok && len(field.ReferenceTo) == 1 && (!field.MasterDetail || vm.newRefusals())
}

// Conversion, validation and same-batch resolution share one view of stored
// parents. A nested save or retry starts with a fresh view.
type parentLookup struct {
	*VM
	traceOnly bool
	fields    map[parentColumn]parentIndex
	reader    string // The user whose sharing limits this save, if any.
	ambiguous bool   // A key of the save has several stored matches.
	ownRows   bool   // See dmlTriggerPass.
}

type parentColumn struct{ object, field string }

type parentIndex struct {
	token   storage.RecordsToken
	buckets map[string][]storage.ID
}

func (p *parentLookup) storedMatches(object storage.ObjectState, name string, field storage.Field, value storage.Value) []storage.ID {
	key := dml.NewUpsertKey(name, field, value)
	column := parentColumn{object.Definition.APIName, name}
	// Triggers, earlier upsert groups and rollbacks can change the table.
	token, tracked := object.RecordsToken()
	if !tracked && object.Records != nil {
		object.TrackRecords()
		p.Org.Objects[column.object] = object
		token, _ = object.RecordsToken()
	}
	index := p.fields[column]
	buckets := index.buckets
	if buckets == nil || token != index.token {
		if p.fields == nil {
			p.fields = make(map[parentColumn]parentIndex)
		}
		buckets = make(map[string][]storage.ID)
		p.fields[column] = parentIndex{token, buckets}
		if p.perfRecorder != nil {
			p.perfRecorder.dml.parentTableScans.Add(1)
		}
		for id, record := range object.Records {
			if p.perfRecorder != nil {
				p.perfRecorder.dml.parentRecordVisits.Add(1)
			}
			if record.System.IsDeleted {
				continue
			}
			if v, ok := record.GetField(name); ok && v.Kind != storage.ValueNull {
				bucket := dml.NewUpsertKey(name, field, v).Bucket()
				buckets[bucket] = append(buckets[bucket], id)
			}
		}
	}
	var matches []storage.ID
	for _, id := range buckets[key.Bucket()] {
		if candidate, ok := object.Records[id].GetField(name); ok && key.Names(candidate) {
			matches = append(matches, id)
		}
	}
	return matches
}

// Check parents before running triggers, once per save group.
func (vm *parentLookup) parentRecordFailures(op string, records []storage.Record, targets []*Value, allOrNone bool, options dml.Options) ([]dml.Result, error) {
	// Before 50.0 only an insert asks for the parent.
	if op != "insert" && !vm.newRefusals() {
		return nil, nil
	}
	// NATIVE parent_key_access/org.tsv:26-33 sibling updates name stored rows.
	pending := records
	if op == "update" {
		pending = nil
	}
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
			var failure dml.Result
			if op == "insert" {
				if message := vm.parentRecordInsertError(record.Object, name, *targets[i], options.ApexUserMode); message != "" {
					failure = dmlFailure("", message, "INVALID_FIELD", nil)
				}
			}
			if failure.Error == "" && vm.newRefusals() {
				if code, message := vm.unclearParentKey(record.Object, name, *targets[i]); code != "" {
					failure = dmlFailure("", message, code, nil)
				}
			}
			if failure.Error == "" {
				var err error
				var earlierUpdates []*Value
				if op == "update" && allOrNone && vm.dmlEntryKind == dmlEntryStatement {
					earlierUpdates = targets[:i]
				}
				// An existing child in a partial upsert names a stored parent.
				// NATIVE parent_key_more/org.tsv:94-101,202-209
				candidates := pending
				if op == "upsert" && !allOrNone && record.ID != "" {
					candidates = nil
				}
				failure, err = vm.externalIDParentFailure(op, candidates, earlierUpdates, record, name, *targets[i], options)
				if err != nil {
					return nil, err
				}
			}
			if failure.Error == "" {
				continue
			}
			// An exception identifies the existing child. A partial failure
			// of its external reference returns no Id.
			if allOrNone && op != "insert" {
				failure.ID = record.ID
			}
			if failures == nil {
				failures = make([]dml.Result, len(records))
				for j := range failures {
					failures[j].Success = true
				}
			}
			failures[i] = failure
			failures[i].RefusedByParent = true
			break
		}
	}
	return failures, nil
}

// NATIVE internal/apextest/testdata/conformance/parents_and_totals_rows/org.tsv TprDuoT istest 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/parent_by_shared_external_id/org.tsv ParentMatch istest 50.0, 62.0, 67.0, 68.0
func (vm *parentLookup) externalIDParentFailure(op string, records []storage.Record, earlierUpdates []*Value, record storage.Record, name string, target Value, options dml.Options) (dml.Result, error) {
	parent := target.Fields[name]
	lookup, ok := vm.parentRelationshipField(record.Object, name)
	if !ok || recordHasExplicitNullAlias(record, lookup) {
		return dml.Result{}, nil
	}
	key, value := vm.onlyParentKey(parent, op == "insert" || op == "update")
	if key == "" {
		return dml.Result{}, nil
	}
	if _, _, given := objectFieldValue(target, lookup); given {
		return dml.Result{}, nil
	}
	state, _ := vm.objectState(parent.Type)
	object := state.Definition.APIName
	if options.ApexUserMode && vm.externalReferenceFieldDenied(object, key, "isAccessible", options.UserModePermissionSetID) {
		message := fmt.Sprintf("Field name provided, %s, is not field for %s", key, object)
		// NATIVE parent_key_access/org.tsv:6-13. Legacy statements throw.
		if vm.dmlEntryKind == dmlEntryStatementUser && apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 58) {
			return dml.Result{}, newExceptionError("System.SecurityException", message)
		}
		// A denied write of the same key precedes the failed lookup.
		// NATIVE parent_key_access/org.tsv:28-29 siblingDefault
		for i, row := range earlierUpdates {
			if row == nil || !strings.EqualFold(row.Type, object) {
				continue
			}
			_, written, present := objectFieldValue(*row, key)
			if !present || !(isExplicitSObjectField(*row, key) || isUserSetSObjectFieldAlias(*row, key)) {
				continue
			}
			field := state.Definition.Fields[key]
			requested, err := storageValueFromVMForField(value, field)
			actual, writeErr := storageValueFromVMForField(written, field)
			if err == nil && writeErr == nil && dml.NewUpsertKey(key, field, requested).Same(dml.NewUpsertKey(key, field, actual)) && vm.externalReferenceFieldDenied(object, key, "isUpdateable", options.UserModePermissionSetID) {
				return dml.Result{}, userModeFieldDMLException("update", object, *row, []string{key}, i)
			}
		}
		return dmlFailure("", message, "INVALID_FIELD", nil), nil
	}
	// Conversion already filled the lookup for a single stored match.
	if recordHasFieldAlias(record, lookup) {
		return dml.Result{}, nil
	}
	i, id, duplicates, err := vm.parentReference(records, parent)
	if err != nil || i >= 0 || id != "" {
		return dml.Result{}, err
	}
	if len(duplicates) > 1 {
		if duplicates = vm.readableParents(object, duplicates); len(duplicates) < 2 {
			// settleHiddenParents has answered for this key. An update can have
			// left the master out again.
			return dml.Result{}, nil
		}
		if !state.Definition.Fields[key].ExternalID {
			// No native result for an ambiguous standard key.
			return dml.Result{}, nil
		}
		label := state.Definition.Fields[key].Label
		if label == "" {
			label = key
		}
		return dmlFailure("", dml.SeveralMatches(label, duplicates), "DUPLICATE_EXTERNAL_ID", []string{key}), nil
	}
	message := fmt.Sprintf("Foreign key external ID: %s not found for field %s in entity %s", value.String(), key, object)
	if !state.Definition.Fields[key].ExternalID && vm.dmlEntryKind == dmlEntryStatementUser && apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 58) {
		return dml.Result{}, newExceptionError("System.SecurityException", message)
	}
	return dmlFailure("", message, "INVALID_FIELD", nil), nil
}

// readableParents leaves out the records that sharing hides from the user.
func (vm *parentLookup) readableParents(object string, ids []string) []string {
	if vm.reader == "" {
		return ids
	}
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool {
		row, found := vm.sharingRecord(object, storage.ID(id))
		if !found {
			return false
		}
		read, _, known := vm.masterAccess(object, row, vm.reader, 0)
		return known && !read
	})
}

// settleHiddenParents chooses among the records of a shared key when the user
// can read at most one of them. That one is the parent. If all are hidden, the
// first of them goes through the same access check as a single match. No native
// row has hidden matches: v0.5.4 took any one, and naming them would show their Ids.
func (vm *parentLookup) settleHiddenParents(records []storage.Record, targets []*Value) error {
	type sharedKey struct{ object, field, value string }
	known := make(map[sharedKey]storage.ID) // Empty if the user can read several.
	defer vm.beginRecordAccessPass()()
	for i := range records {
		if i >= len(targets) || targets[i] == nil {
			continue
		}
		for name, parent := range targets[i].Fields {
			lookup, ok := vm.unresolvedDMLParentLookup(records[i], name, parent)
			if !ok {
				continue
			}
			field, value := vm.onlyExternalID(parent)
			if field == "" {
				continue
			}
			key := sharedKey{strings.ToLower(parent.Type), field, value.String()}
			id, seen := known[key]
			if !seen {
				_, _, ids, err := vm.parentReference(nil, parent)
				if err != nil {
					return err
				}
				if len(ids) > 1 {
					state, _ := vm.objectState(parent.Type)
					readable := vm.readableParents(state.Definition.APIName, ids)
					switch len(readable) {
					case 0:
						id = storage.ID(slices.Min(ids))
					case 1:
						id = storage.ID(readable[0])
					}
				}
				known[key] = id
			}
			if id == "" {
				continue
			}
			if records[i].Fields == nil {
				records[i].Fields = make(map[string]storage.Value)
			}
			records[i].Fields[lookup] = storage.IDValue(id)
		}
	}
	return nil
}

func (vm *VM) externalReferenceFieldDenied(object, field, permission, scope string) bool {
	return isCustomSchemaName(field) && (vm.adminFieldLacksEffectiveGrant(object, field, permission, scope, true) ||
		!vm.currentUserFieldPermissionWithScope(object, field, permission, scope))
}

// onlyExternalID gives the external Id of a parent record that holds nothing else.
func (vm *VM) onlyExternalID(parent Value) (string, Value) {
	return vm.onlyParentKey(parent, false)
}

// NATIVE parent_key_more/org.tsv:34-37,86-93,102-109,142-145,194-201,210-217
func standardParentKey(field storage.Field) bool {
	return field.IDLookup && field.Type == storage.FieldString && !field.AutoNumber && !isCustomSchemaName(field.APIName) && !isNameFieldDescribe(field)
}

func (vm *VM) onlyParentKey(parent Value, standard bool) (string, Value) {
	state, ok := vm.objectState(parent.Type)
	if !ok || sObjectIDFromFields(parent.Fields) != "" {
		return "", Null
	}
	for given, value := range parent.Fields {
		if value.Kind == ValueNull || isInternalSObjectField(given) {
			continue
		}
		name, ok := vm.resolveFieldName(state.Definition, given)
		if !ok {
			continue
		}
		field := state.Definition.Fields[name]
		if (field.ExternalID || standard && standardParentKey(field)) && onlyFieldPopulated(parent, given) {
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
	case vm.holdsFieldsAndParent(parentName, parent):
		if _, lookup, given := objectFieldValue(target, relation.Field); given && lookup.Kind != ValueNull {
			return "" // No row asks for both.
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

// unclearParentKey refuses a parent record without an Id that is no reference by one key.
// A parent with an Id is ignored: only the lookup field counts then.
//
// NATIVE parent_key_in_apex/org.tsv PkTest and PkTwo istest 50.0 and 62.0; parent_key_of_a_master/org.tsv
// istest 62.0, where a null that was only queried does not count either.
func (vm *VM) unclearParentKey(object, name string, target Value) (code, message string) {
	parent := target.Fields[name]
	relation, ok := vm.parentRelationshipMetadata(object, name)
	if !ok {
		return "", ""
	}
	if _, lookup, ok := vm.sObjectFieldDefinition(object, relation.Field); !ok || len(lookup.ReferenceTo) != 1 {
		return "", ""
	}
	state, ok := vm.objectState(parent.Type)
	if !ok || sObjectIDFromFields(parent.Fields) != "" || isParentProjectionSObject(parent) {
		return "", ""
	}
	var given []string
	for field, value := range parent.Fields {
		explicit := isExplicitSObjectField(parent, field)
		if isInternalSObjectField(field) || isDefaultedSObjectField(parent, field) || !explicit && (value.Kind == ValueNull || isSObjectSystemField(field)) {
			continue
		}
		if value.Kind == ValueObject && !strings.EqualFold(value.Type, "Id") {
			return "", "" // It names a parent of its own: parentRecordInsertError.
		}
		given = append(given, field)
	}
	parentName := state.Definition.APIName
	if _, lookup, set := objectFieldValue(target, relation.Field); set && (lookup.Kind != ValueNull || isExplicitSObjectField(target, relation.Field)) {
		return "INVALID_FIELD", fmt.Sprintf("Cannot specify both an external ID reference %s and a salesforce id, %s", relation.ParentRelationship, relation.Field)
	}
	switch len(given) {
	case 0:
		return "INVALID_FIELD", "No fields provided in an external foreign key reference in entity: " + parentName
	case 1:
	default:
		return "INVALID_FIELD", "More than 1 field provided in an external foreign key reference in entity: " + parentName
	}
	key, ok := vm.resolveFieldName(state.Definition, given[0])
	if !ok {
		return "", ""
	}
	field := state.Definition.Fields[key]
	custom := hasSuffixFold(parentName, "__c")
	switch {
	case !field.ExternalID && !field.IDLookup && !(custom && isNameFieldDescribe(field)):
		if !custom {
			return "", "" // The rows on standard parents are in parentRecordInsertError.
		}
		return "INVALID_FIELD", fmt.Sprintf("Field name provided, %s is not an External ID or indexed field for %s", key, parentName)
	case parent.Fields[given[0]].Kind == ValueNull:
		return "MISSING_ARGUMENT", key + " not specified"
	}
	return "", ""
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
