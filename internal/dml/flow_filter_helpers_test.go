package dml

import "github.com/glade-sh/glade/internal/storage"

// One filter of each element, for the tests that compare it with one record.

func (e *Engine) evaluateFlowLookupCriteria(item storage.WorkflowCriteriaItem, target storage.Record, targetDefinition storage.ObjectDefinition, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) (bool, bool) {
	return e.flowFiltersHold("", []storage.WorkflowCriteriaItem{item}, true, target, targetDefinition, source, sourceDefinition, frame)
}

func (e *Engine) evaluateFlowRecordUpdateCriterion(item storage.WorkflowCriteriaItem, candidate storage.Record, targetDefinition storage.ObjectDefinition, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) (bool, bool) {
	return e.evaluateFlowRecordUpdateCriteria(storage.FlowRecordUpdate{Criteria: []storage.WorkflowCriteriaItem{item}}, candidate, targetDefinition, source, sourceDefinition, frame)
}

func (e *Engine) flowRecordFilterHolds(item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (bool, bool) {
	return e.flowFiltersHold("", []storage.WorkflowCriteriaItem{item}, false, record, definition, record, definition, frame)
}
