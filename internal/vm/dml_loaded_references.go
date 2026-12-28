package vm

import "github.com/glade-sh/glade/internal/storage"

// The snapshot is private typed state, outside Apex/JSON-addressable Fields.
// It is immutable after SOQL publishes it, so ordinary Value copies may share it.
type soqlProjectionMetadata struct {
	recordID   storage.ID
	references map[string]storage.ID
	// getPopulatedFieldsAsMap omits null toLabel aliases on an AggregateResult.
	nullLabelAliases map[string]struct{}
	// heapQuery numbers the query whose rows share their parents, and
	// heapLookupBytes prices the lookups it followed that the row does not show.
	heapQuery, heapLookupBytes int
	heapRoute                  heapQueryRoute
	heapParentRef              uint64
	heapNameOwner              uint64
	heapNameCount              int
	heapLookupOnly             string
	heapChildList              string
	heapLoopPage               bool
	heapSharedNames            int
}

// Only an unchanged SOQL view of a live, SetNull lookup contributes this input
// provenance. Visibility markers alone also occur after DML and on trigger rows.
func (vm *VM) markSOQLLoadedReferences(value *Value, record storage.Record, fields []loadedReferenceField) {
	if len(fields) == 0 || value == nil || value.Kind != ValueObject || record.ID == "" {
		return
	}
	snapshot := &soqlProjectionMetadata{recordID: record.ID, references: make(map[string]storage.ID)}
	for _, reference := range fields {
		field := reference.field
		raw, ok := record.GetField(field)
		if !ok {
			continue
		}
		id := storage.ID(storageValueIDText(raw))
		if id == "" {
			continue
		}
		for _, targetName := range reference.targets {
			target, ok := storage.ResolveObjectName(*vm.Org, targetName)
			if !ok {
				continue
			}
			_, parent, ok := storage.LookupRecordByID(vm.Org.Objects[target].Records, id)
			if ok && !parent.System.IsDeleted {
				snapshot.references[field] = id
				break
			}
		}
	}
	if len(snapshot.references) > 0 {
		value.soqlProjection = snapshot
	}
}

// loadedReferenceFields lists the lookups among the selected fields that the
// deletion of their target clears.
func (vm *VM) loadedReferenceFields(object string, plan *soqlRowPlan) []loadedReferenceField {
	if vm == nil || vm.Org == nil {
		return nil
	}
	objectName, ok := vm.resolveObjectName(object)
	if !ok {
		return nil
	}
	var fields []loadedReferenceField
	var row Value // holds the marker only
	definition := vm.Org.Objects[objectName].Definition
	for _, relation := range definition.Relations {
		if !relation.SetNullOnDelete {
			continue
		}
		if row.Fields == nil {
			row = Object(object)
			row.Fields[sobjectQueriedFieldsField] = plan.marker(object)
		}
		if !vm.queriedSObjectFieldsIncludes(row, relation.Field) {
			continue
		}
		if field, ok := storage.ResolveFieldName(definition, vm.OrgNamespace(), relation.Field); ok {
			fields = append(fields, loadedReferenceField{field: field, targets: definition.Fields[field].ReferenceTo})
		}
	}
	return fields
}

func (vm *VM) captureLoadedReferenceInput(value Value, record *storage.Record) {
	if record == nil || record.ID == "" || isUserSetSObjectFieldAlias(value, "Id") {
		return
	}
	for _, marker := range []string{sobjectDMLAccessibleField, sobjectTriggerField, sobjectCloneMarkerField} {
		if _, exists := value.Fields[marker]; exists {
			return
		}
	}
	snapshot := value.soqlProjection
	if snapshot == nil {
		return
	}
	if !storage.IDsEqual(record.ID, snapshot.recordID) {
		return
	}
	for field, raw := range record.Fields {
		if isUserSetSObjectFieldAlias(value, field) || !vm.queriedSObjectFieldsIncludes(value, field) {
			continue
		}
		loaded := snapshot.references[field]
		id := storage.ID(storageValueIDText(raw))
		if loaded == "" || id == "" || !storage.IDsEqual(loaded, id) {
			continue
		}
		if record.LoadedReferences == nil {
			record.LoadedReferences = make(map[string]storage.ID)
		}
		record.LoadedReferences[field] = id
	}
}

// Before-trigger records are views of the original DML input. Retain its
// provenance only for fields the trigger did not explicitly assign or change.
func preserveLoadedReferenceInput(record *storage.Record, original storage.Record, value Value) {
	if record == nil || !storage.IDsEqual(record.ID, original.ID) || isUserSetSObjectFieldAlias(value, "Id") {
		return
	}
	for field, id := range original.LoadedReferences {
		if isUserSetSObjectFieldAlias(value, field) || record.HasExplicitNull(field) {
			continue
		}
		current, ok := record.GetField(field)
		if !ok || !storage.IDsEqual(storage.ID(storageValueIDText(current)), id) {
			continue
		}
		if record.LoadedReferences == nil {
			record.LoadedReferences = make(map[string]storage.ID)
		}
		record.LoadedReferences[field] = id
	}
}
