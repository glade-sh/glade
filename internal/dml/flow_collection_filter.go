package dml

import "github.com/glade-sh/glade/internal/storage"

// applyFlowCollectionFilter keeps the records for which the conditions hold, as a decision
// about each of them would decide. The input collection stays as it is.
func (e *Engine) applyFlowCollectionFilter(proc storage.FlowCollectionProcessor, records []storage.Record, source storage.Record, definition storage.ObjectDefinition, frame *flowFrame) error {
	key := flowFrameKey(proc.CurrentItem)
	before, held := frame.records[key]
	defer func() {
		if held {
			frame.records[key] = before
		} else {
			delete(frame.records, key)
		}
	}()
	conditions := storage.FlowBranch{Name: proc.Name, Criteria: proc.Criteria, CriteriaLogic: proc.CriteriaLogic}
	filtered := []storage.Record{}
	for _, record := range records {
		frame.records[key] = record
		fits, ok := e.evaluateFlowFrameBranch(conditions, source, definition, frame)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow collection filter %s has a condition that Glade cannot read", proc.Name)
		}
		if fits {
			filtered = append(filtered, record)
		}
	}
	frame.setCollection(proc.TargetCollection, filtered)
	if frame.filtered == nil {
		frame.filtered = make(map[string]bool)
	}
	frame.filtered[flowFrameKey(proc.TargetCollection)] = true
	return nil
}
