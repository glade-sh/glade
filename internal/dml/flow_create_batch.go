package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// FlowCreateRow is a Create Records row that an after-save Flow interview
// staged for the one insert of its object in the save's batch.
type FlowCreateRow struct {
	Object string
	Record storage.Record
	// Source is the triggering record of the interview that staged the row.
	Source storage.ID
	fault  func(Result) error
}

// Fault is the error the row's interview reports for a failed insert result,
// the same Flow fault as an element that saved the row on its own.
func (r FlowCreateRow) Fault(result Result) error {
	if r.fault == nil {
		return dmlError{code: result.StatusCode, fields: append([]string(nil), result.Fields...), message: result.Error}
	}
	return r.fault(result)
}

// CollectFlowCreates makes the after-save Flow interviews of one save batch
// stage their Create Records rows instead of saving each one. The host saves
// the rows of each object with one insert after the interviews ran. The
// returned function ends the collection and returns the rows grouped by
// object, in the order of each object's first row.
//
// NATIVE-UNCAPTURED: record-triggered Flows are bulkified. Salesforce runs
// the interviews of a save batch (up to 200 records) together and performs
// one DML statement per Create Records element for all of them, so a
// 200-row save whose after-save Flow creates one record each uses 1 DML
// statement and 200 DML rows, and the created object's triggers run once
// for the 200 rows ("Flow Bulkification in Transactions", Salesforce Help).
// No captured row pins the counts. Interviews run one after another here, so
// only interviews whose later elements cannot observe the created record
// stage it (flowRuleCreatesBatchable); others save each row at once.
func (e *Engine) CollectFlowCreates() func() [][]FlowCreateRow {
	outer := e.flowCreates
	collected := []FlowCreateRow{}
	e.flowCreates = &collected
	return func() [][]FlowCreateRow {
		e.flowCreates = outer
		var batches [][]FlowCreateRow
		index := make(map[string]int)
		for _, row := range collected {
			key := strings.ToLower(row.Object)
			at, found := index[key]
			if !found {
				at = len(batches)
				index[key] = at
				batches = append(batches, nil)
			}
			batches[at] = append(batches[at], row)
		}
		return batches
	}
}

// WithSharedIDSequences runs fn, which saves through the host's DML, with
// this engine and the org drawing Ids from one sequence.
func (e *Engine) WithSharedIDSequences(fn func() error) error {
	e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences)
	err := fn()
	e.IDs.Sequences = maxSequences(e.IDs.Sequences, e.Org.IDSequences)
	// Host DML can also claim unique values in another engine.
	e.clearUniqueIndexes()
	return err
}

// beginFlowCreateRule marks the interview of rule as one whose Create Records
// rows may join the save's batch.
func (e *Engine) beginFlowCreateRule(rule storage.FlowRule) func() {
	previous := e.flowCreateRule
	e.flowCreateRule = nil
	if e.flowCreates != nil && e.flowDepth == 1 && flowRuleCreatesBatchable(rule) {
		e.flowCreateRule = &rule
	}
	return func() { e.flowCreateRule = previous }
}

// stageFlowCreate adds a Create Records row to the save's batch. It reports
// false when the row must be saved at once.
func (e *Engine) stageFlowCreate(create storage.FlowRecordCreate, targetName string, record storage.Record) bool {
	if e.flowCreates == nil || e.flowCreateRule == nil || e.flowDepth != 1 || e.recordTriggeredFlow == 0 || e.InvocableFlowRecordCreator == nil || len(e.flowSourceRecords) == 0 || !flowCreateBatchable(create) {
		return false
	}
	rule := *e.flowCreateRule
	version := e.activeFlowAPIVersion
	*e.flowCreates = append(*e.flowCreates, FlowCreateRow{
		Object: targetName,
		Record: record.Clone(),
		Source: e.flowSourceRecords[len(e.flowSourceRecords)-1],
		fault: func(result Result) error {
			previous := e.activeFlowAPIVersion
			e.activeFlowAPIVersion = version
			defer func() { e.activeFlowAPIVersion = previous }()
			cause := &invocableFlowActionInsertError{cause: dmlError{code: result.StatusCode, fields: append([]string(nil), result.Fields...), message: result.Error}, triggerException: result.TriggerException}
			return flowCoreRecordTriggerError(rule, e.flowCreateError(invocableFlowActionRecordCreateError(targetName, create.Name, cause), cause))
		},
	})
	return true
}

func flowCreateBatchable(create storage.FlowRecordCreate) bool {
	return strings.TrimSpace(create.InputReference) == "" && strings.TrimSpace(create.AssignRecordIDToReference) == "" && !create.StoreOutputAutomatically
}

// flowRuleCreatesBatchable admits a rule whose interview only assigns,
// decides and creates records it never reads back: no element after a
// Create Records can observe whether the row is saved yet, and no fault
// connector handles the create.
func flowRuleCreatesBatchable(rule storage.FlowRule) bool {
	if len(rule.Paths) != 0 || len(rule.FieldUpdates) != 0 || len(rule.Actions) != 0 || len(rule.RecordLookups) != 0 || len(rule.RecordDeletes) != 0 || len(rule.CustomErrors) != 0 || len(rule.ApexPlugins) != 0 {
		return false
	}
	creates := len(rule.RecordCreates)
	for _, create := range rule.RecordCreates {
		if !flowCreateBatchable(create) {
			return false
		}
	}
	step := func(step storage.FlowStep, _ bool) bool {
		switch step.Kind {
		case "assignment", "decision":
			return true
		case "recordCreate":
			creates++
			return step.FaultTarget == "" && len(step.FaultBranch) == 0 && flowCreateBatchable(step.RecordCreate)
		}
		return false
	}
	if !flowStepsSatisfy(rule.Steps, rule.StepTargets, step) {
		return false
	}
	for _, branch := range rule.Branches {
		if len(branch.FieldUpdates) != 0 || len(branch.Actions) != 0 || len(branch.RecordLookups) != 0 || len(branch.RecordDeletes) != 0 {
			return false
		}
		for _, create := range branch.RecordCreates {
			if !flowCreateBatchable(create) {
				return false
			}
			creates++
		}
		if !flowStepsSatisfy(branch.Steps, rule.StepTargets, step) {
			return false
		}
	}
	return creates > 0
}
