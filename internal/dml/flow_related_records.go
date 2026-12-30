package dml

import (
	"github.com/glade-sh/glade/internal/storage"
)

// Update Records on related records: "$Record.Account", "$Record.Contacts" and
// "$Record.Account.Contacts". The saved records share one query and one statement, and a
// record without related ones updates nothing, without an error.
//
// NATIVE flow_sort_related/org.tsv rel rows, istest 62.0.

// flowRelatedChildren says which lookup of the target object names the children of a
// related path, and the parent whose children they are. parent is empty when a lookup on
// the way is empty.
func (e *Engine) flowRelatedChildren(reference, target string, source storage.Record, definition storage.ObjectDefinition) (lookup string, parent storage.ID, ok bool) {
	path := storage.FlowRelatedPath(reference)
	if len(path) == 0 {
		return "", "", false
	}
	if _, own := storage.ParentLookup(definition, path[len(path)-1]); own && len(path) == 1 {
		return "", "", false
	}
	record, known := source, true
	parent = source.ID
	for _, relationship := range path[:len(path)-1] {
		field, found := storage.ParentLookup(definition, relationship)
		if !found {
			return "", "", false
		}
		object, found := storage.ResolveObjectName(*e.Org, field.ReferenceTo[0])
		if !found {
			return "", "", false
		}
		definition = e.Org.Objects[object].Definition
		parent = ""
		if known {
			value, _ := sourceRecordFieldValue(record, field.APIName)
			parent = idFromStorageValue(value)
			_, record, known = storage.LookupRecordByID(e.Org.Objects[object].Records, parent)
		}
	}
	field, found := storage.ChildLookup(e.Org.Objects[target].Definition, definition.APIName, path[len(path)-1])
	return field.APIName, parent, found
}

func (e *Engine) flowRelatedChildUpdates(update storage.FlowRecordUpdate, target, lookup string, parent storage.ID, source storage.Record, definition storage.ObjectDefinition, frame *flowFrame) ([]storage.Record, error) {
	if err := e.chargeFlowRelatedQuery(update, frame); err != nil {
		return nil, err
	}
	object := e.Org.Objects[target]
	var updates []storage.Record
	err := func() error {
		defer e.beginFlowRecordAccess(frame)()
		if parent == "" {
			return nil
		}
		key := storage.IDIdentityKey(parent)
		for _, candidate := range object.Records {
			value, _ := sourceRecordFieldValue(candidate, lookup)
			if id := idFromStorageValue(value); id == "" || storage.IDIdentityKey(id) != key || candidate.System.IsDeleted || !e.flowCriteriaVisible(frame, target, candidate) {
				continue
			}
			matches, ok := e.evaluateFlowRecordUpdateCriteria(update, candidate, object.Definition, source, definition, frame)
			if !ok {
				return e.flowFilterFailure("Update Records", update.Name, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s has unsupported criteria", update.Name))
			}
			if !matches {
				continue
			}
			record, ok := e.flowRecordUpdateRecord(update, candidate.ID, target, object.Definition, source, definition, frame, true)
			if !ok {
				return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s has unsupported assignment", update.Name)
			}
			updates = append(updates, record)
		}
		return nil
	}()
	if err != nil {
		return nil, err
	}
	if err := e.chargeFlowQueryRows(frame, "update", update.Name, flowRecordIDs(updates), false); err != nil {
		return nil, err
	}
	sortFlowRecords(updates)
	return updates, nil
}

// chargeFlowRelatedQuery counts the query for related records, one for the records that
// save together. Apex saved before API 50 keeps the counts of 0.5.4.
func (e *Engine) chargeFlowRelatedQuery(update storage.FlowRecordUpdate, frame *flowFrame) error {
	if e.EarlierRefusalsOnly {
		return nil
	}
	return e.chargeFlowQuery(frame, "update", update.Name)
}
