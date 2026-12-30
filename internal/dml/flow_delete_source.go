package dml

import (
	"reflect"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Update Records with $Record in a flow before a delete saves the record that is
// about to go, like every other update of a flow: its update triggers run and can
// refuse it, and later elements and flows read the new values from $Record. Apex
// saved before API 50 changes only $Record itself, as in v0.5.4.
//
// NATIVE delete_flow_order/org.tsv FoSelfTest istest 50.0 62.0 67.0 68.0.

const deletedRecordReference = "$Record"

// deletedRecordUpdate turns the step for such an element into a stored update.
func (e *Engine) deletedRecordUpdate(beforeDelete bool, object string, step storage.FlowStep) storage.FlowStep {
	if !beforeDelete || e.EarlierRefusalsOnly || e.FlowDML == nil || step.Kind != "fieldUpdate" || !updatesDeletedRecord(step.RecordUpdate) {
		return step
	}
	step.Kind = "recordUpdate"
	step.RecordUpdate.ObjectName = object
	return step
}

func updatesDeletedRecord(update storage.FlowRecordUpdate) bool {
	return update.Name != "" && strings.EqualFold(strings.TrimSpace(update.InputReference), deletedRecordReference)
}

// deletedRecordEdit is what the interview changed on $Record and did not store yet.
func (e *Engine) deletedRecordEdit(record storage.Record) storage.Record {
	edit := storage.Record{Object: record.Object, ID: record.ID, Fields: make(map[string]storage.Value), ExplicitNulls: make(map[string]bool)}
	_, stored, _ := storage.LookupRecordByID(e.Org.Objects[record.Object].Records, record.ID)
	for name, value := range record.Fields {
		if old, had := stored.Fields[name]; !had || !reflect.DeepEqual(old, value) {
			edit.Fields[name] = value
		}
	}
	for name, null := range record.ExplicitNulls {
		if _, had := stored.Fields[name]; null && had {
			edit.ExplicitNulls[name] = true
		}
	}
	return edit
}

// watchDeletedRecord remembers the stored record that $Record was made from, if a
// flow of the object can update it.
func (e *Engine) watchDeletedRecord(stored storage.Record) {
	if e.flowBatch.deleted == nil {
		e.flowBatch.deleted = make(map[storage.ID]storage.Record)
	}
	e.flowBatch.deleted[stored.ID] = stored.Clone()
}

// readDeletedRecord gives $Record the values that were stored since it was read
// last. What the interview assigned and did not store stays.
func (e *Engine) readDeletedRecord(record *storage.Record) {
	if e.flowBatch == nil {
		return
	}
	last, watched := e.flowBatch.deleted[record.ID]
	if !watched {
		return
	}
	_, stored, found := storage.LookupRecordByID(e.Org.Objects[record.Object].Records, record.ID)
	if !found {
		return
	}
	for name, value := range stored.Fields {
		if old, had := last.Fields[name]; !had || !reflect.DeepEqual(old, value) {
			record.Fields[name] = value
			delete(record.ExplicitNulls, name)
		}
	}
	for name := range last.Fields {
		if _, has := stored.Fields[name]; !has {
			delete(record.Fields, name)
			record.ExplicitNulls[name] = true
		}
	}
	e.flowBatch.deleted[record.ID] = stored.Clone()
}
