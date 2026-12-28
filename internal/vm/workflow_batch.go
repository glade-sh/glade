package vm

import (
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE upsert_order workflowOne and workflowOld. Apply rules in save
// order, then refire once, with just the rows whose fields changed.
func (vm *VM) runWorkflowBatch(engine *dml.Engine, records, old []storage.Record, result *Result) error {
	created := engine.CreatedWorkflowRecords(records)
	defer engine.RestoreCreatedAutomation(created)
	return vm.refireWorkflowChanges(engine, records[0].Object, records, old, created, result)
}

func (vm *VM) refireWorkflowChanges(engine *dml.Engine, objectName string, cohort, old []storage.Record, created map[storage.ID]bool, result *Result) error {
	var updatedIDs []storage.ID
	var updatedOld []storage.Record
	// Trigger.old of the workflow refire is the record before the save, or on
	// create the record as workflow found it (bmp, ordsaves rows).
	for i, record := range cohort {
		if result != nil {
			appendTrace(result, "apex.automation.apply", "apex.automation", map[string]any{"object": objectName, "id": string(record.ID)})
		}
		found := record
		if i < len(old) {
			found = old[i]
		}
		if created[record.ID] {
			object := vm.Org.Objects[objectName]
			if _, stored, exists := storage.LookupRecordByID(object.Records, record.ID); exists {
				found = stored.Clone()
			}
		}
		updated, err := engine.ApplyWorkflowPhase(objectName, record.ID)
		if err != nil {
			return err
		}
		if updated {
			updatedIDs = append(updatedIDs, record.ID)
			updatedOld = append(updatedOld, found)
		}
	}
	return vm.refireAutomationUpdateTriggersFor(objectName, updatedIDs, updatedOld, result)
}

// A source field update belongs before its parents' roll-up triggers.
// Keep task collection local to this phase, as in applySaveAutomation.
func (vm *VM) workflowBeforeParents(engine *dml.Engine, records, old []storage.Record, allOrNone bool, rollback *dml.SaveAttempt, result *Result) error {
	var finish func() []dml.FlowCreateRow
	if vm.hasWorkflowTaskTriggers() {
		finish = engine.CollectWorkflowTasks()
	}
	err := vm.runWorkflowBatch(engine, records, old, result)
	if finish != nil {
		if tasks := finish(); err == nil && len(tasks) > 0 {
			return vm.saveFlowCreates(engine, [][]dml.FlowCreateRow{tasks}, allOrNone, rollback, result)
		}
	}
	if err != nil {
		return vm.failAutomationBatch(records[0].Object, len(records), err, allOrNone, rollback, result)
	}
	return nil
}
