package vm

import (
	"reflect"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE upsert_order workflowOne and workflowOld. Apply rules in save
// order, then refire once, with just the rows whose fields changed.
func (vm *VM) runWorkflowBatch(engine *dml.Engine, records, old []storage.Record, result *Result) (*dml.ProcessFailure, error) {
	created := engine.CreatedWorkflowRecords(records)
	defer engine.RestoreCreatedAutomation(created)
	return vm.refireWorkflowChanges(engine, records[0].Object, records, old, created, result)
}

func (vm *VM) refireWorkflowChanges(engine *dml.Engine, objectName string, cohort, old []storage.Record, created map[storage.ID]bool, result *Result) (*dml.ProcessFailure, error) {
	var updatedIDs []storage.ID
	var updatedOld, prior, others []storage.Record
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
		_, stored, _ := storage.LookupRecordByID(vm.Org.Objects[objectName].Records, record.ID)
		release := engine.HoldRefusals()
		updated, err := engine.ApplyWorkflowPhase(objectName, record.ID)
		release()
		if err != nil {
			return nil, err
		}
		if updated {
			updatedIDs = append(updatedIDs, record.ID)
			updatedOld = append(updatedOld, found)
			prior = append(prior, stored)
		} else {
			others = append(others, stored.Clone())
		}
	}
	engine.LandAutomationTotals()
	refused, err := vm.refireWorkflowTriggers(engine, objectName, updatedIDs, updatedOld, prior, result)
	if err == nil && len(updatedIDs) > 0 && !engine.EarlierRefusalsOnly {
		for _, record := range others {
			if _, stored, ok := storage.LookupRecordByID(vm.Org.Objects[objectName].Records, record.ID); ok && !reflect.DeepEqual(stored.Fields, record.Fields) {
				record.Object = objectName
				engine.KeepFlowEntry(record)
			}
		}
	}
	return refused, err
}

// refireWorkflowTriggers is the save of the rows that workflow rules changed.
// addError in one of its update triggers refuses that row with its own error, in
// an all-or-none save too. The other rows of the workflow save run their triggers
// again without it, as in a partial save, and go on to the rest of the automation
// before the caller gives up its pass. A third attempt that refuses a row fails
// every row that is left. prior holds the rows as the workflow found them, to
// take back what it wrote to a refused one. The failure returned names the
// refused rows; the caller owns the rollback of the save.
//
// NATIVE workflow_refusal/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0, for both
// triggers and the attempts, workflow_process_flow_turns/org.tsv TurnProbe.refire0
// to refire3 and ancestor_workflow_score/org.tsv refire1 rows. Code saved before
// API 50 keeps the answers of v0.5.4.
func (vm *VM) refireWorkflowTriggers(engine *dml.Engine, objectName string, ids []storage.ID, old, prior []storage.Record, result *Result) (*dml.ProcessFailure, error) {
	if engine.EarlierRefusalsOnly {
		return nil, vm.refireAutomationUpdateTriggersFor(engine, objectName, ids, old, result)
	}
	rows, before := vm.automationRefireRows(objectName, ids, old)
	// One row has nobody left to run again, so it needs no way back.
	mayRepeat := len(rows) > 1 && vm.hasTriggersForDML("update", rows)
	var refused *dml.ProcessFailure
	for attempt := 1; len(rows) > 0; attempt++ {
		var point *dml.SaveAttempt
		if mayRepeat {
			point = vm.beginDMLRollbackPoint(true, false)
		}
		failures, err := vm.saveWorkflowRows(engine, rows, before, prior, result)
		if err != nil {
			// An exception of a trigger ends the save for every row.
			vm.finishDMLRollbackPoint(point)
			return nil, err
		}
		if len(failures) == 0 {
			vm.finishDMLRollbackPoint(point)
			break
		}
		now := &dml.ProcessFailure{Failed: refusedRowIDs(failures), RowResults: failures, Result: firstRefusal(rows, failures)}
		objectName = rows[0].Object
		rows, before = withoutRefusedRows(now, rows, before)
		if attempt == 3 {
			for _, row := range rows {
				id := storage.IDIdentityKey(row.ID)
				now.Failed[id], now.RowResults[id] = true, dmlFailure("", tooManyPartialRetries, "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil)
			}
			rows = nil
		}
		refused = joinRowRefusals(refused, now)
		if len(rows) == 0 {
			vm.finishDMLRollbackPoint(point)
			break
		}
		if err := vm.restoreSaveAttempt(point); err != nil {
			return nil, err
		}
		vm.takeWorkflowBack(engine, objectName, now, prior)
	}
	return refused, nil
}

// takeWorkflowBack gives the refused rows the values from before the workflow, so
// that the other rows do not find what was refused.
func (vm *VM) takeWorkflowBack(engine *dml.Engine, objectName string, refused *dml.ProcessFailure, prior []storage.Record) {
	storage.EnsureMutableObjectRecords(vm.Org, objectName)
	object := vm.Org.Objects[objectName]
	for _, row := range prior {
		if !refused.Failed[storage.IDIdentityKey(row.ID)] {
			continue
		}
		if id, stored, ok := storage.LookupRecordByID(object.Records, row.ID); ok {
			vm.isolationJournal.RecordUpdate(objectName, id, stored)
			object.PutRecord(id, row.Clone())
			engine.NoteAutomationWrite(objectName, stored, row)
		}
	}
	vm.Org.Objects[objectName] = object
	engine.LandAutomationTotals()
}

// saveWorkflowRows runs the update triggers of one attempt and returns the
// errors of the rows that they refuse. While the before triggers run, a query
// finds the rows as they were before the workflow.
//
// NATIVE workflow_many/org.tsv istest 50.0 62.0 67.0 68.0.
func (vm *VM) saveWorkflowRows(engine *dml.Engine, rows, before, prior []storage.Record, result *Result) (map[storage.ID]dml.Result, error) {
	objectName := rows[0].Object
	records := vm.hydrateUpdateTriggerRecords(rows, before)
	vm.applyBeforeDMLDerivedFields(records)
	show := func() {}
	if len(prior) > 0 && vm.hasTriggerForDML(triggerTimingBefore, "update", records) {
		show = vm.hideWorkflowValues(objectName, rows, prior)
	}
	failures, err := vm.runTriggers(triggerTimingBefore, "update", records, before, result)
	show()
	if err != nil {
		return nil, dmlExceptionFromTriggerError("update", err)
	}
	var refused map[storage.ID]dml.Result
	refuse := func(failures []dml.Result) {
		for i, failure := range failures {
			if failure.Success || failure.Error == "" {
				continue
			}
			if refused == nil {
				refused = make(map[storage.ID]dml.Result)
			}
			failure.ID = ""
			refused[storage.IDIdentityKey(records[i].ID)] = failure
		}
	}
	failures = refuseHeldValues(engine, records, failures)
	if hasDMLFailures(failures) {
		refuse(failures)
		if records, before, _ = filterDMLInputs(records, before, nil, failures); len(records) == 0 {
			return refused, nil
		}
	}
	if err := vm.storeAutomationTriggerRecords(engine, objectName, records); err != nil {
		return nil, err
	}
	failures, err = vm.runTriggers(triggerTimingAfter, "update", records, before, result)
	if err != nil {
		return nil, dmlExceptionFromTriggerError("update", err)
	}
	refuse(failures)
	return refused, nil
}

// hideWorkflowValues puts the rows back as the workflow found them, and returns what
// stores its values again. A row that a trigger has saved in between keeps the other
// fields of that save.
func (vm *VM) hideWorkflowValues(objectName string, rows, prior []storage.Record) func() {
	type hidden struct{ prior, written storage.Record }
	changed := make(map[storage.ID]hidden, len(rows))
	wanted := make(map[storage.ID]bool, len(rows))
	for _, row := range rows {
		wanted[storage.IDIdentityKey(row.ID)] = true
	}
	put := func(id storage.ID, stored, next storage.Record) {
		storage.EnsureMutableObjectRecords(vm.Org, objectName)
		object := vm.Org.Objects[objectName]
		vm.isolationJournal.RecordUpdate(objectName, id, stored)
		object.PutRecord(id, next)
		vm.Org.Objects[objectName] = object
	}
	for _, row := range prior {
		if !wanted[storage.IDIdentityKey(row.ID)] {
			continue
		}
		if id, stored, ok := storage.LookupRecordByID(vm.Org.Objects[objectName].Records, row.ID); ok {
			changed[id] = hidden{prior: row, written: stored}
			put(id, stored, row.Clone())
		}
	}
	return func() {
		for id, row := range changed {
			_, stored, ok := storage.LookupRecordByID(vm.Org.Objects[objectName].Records, id)
			if !ok || stored.System.IsDeleted {
				continue
			}
			next := row.written
			if !reflect.DeepEqual(stored.Fields, row.prior.Fields) || !reflect.DeepEqual(stored.System, row.prior.System) {
				next = stored.Clone()
				if next.ExplicitNulls == nil {
					next.ExplicitNulls = make(map[string]bool)
				}
				for name, value := range row.written.Fields {
					if before, had := row.prior.Fields[name]; !had || !storage.ValuesEqual(before, value) {
						next.Fields[name] = value
						delete(next.ExplicitNulls, name)
					}
				}
				for name := range row.written.ExplicitNulls {
					if _, had := row.prior.Fields[name]; had {
						delete(next.Fields, name)
						next.ExplicitNulls[name] = true
					}
				}
			}
			put(id, stored, next)
		}
	}
}

// refuseHeldValues adds the rows whose value the before update triggers left as the
// workflow or the flow wrote it, although the field cannot keep it.
func refuseHeldValues(engine *dml.Engine, records []storage.Record, failures []dml.Result) []dml.Result {
	for i, record := range records {
		refused, ok := engine.RefuseHeldValue(record)
		if !ok || i < len(failures) && !failures[i].Success && failures[i].Error != "" {
			continue
		}
		for len(failures) < len(records) {
			failures = append(failures, dml.Result{Success: true})
		}
		failures[i] = refused
	}
	return failures
}

// storeAutomationTriggerRecords stores what the before update triggers of an
// automation save left, and tells the engine when that changes a total.
func (vm *VM) storeAutomationTriggerRecords(engine *dml.Engine, objectName string, records []storage.Record) error {
	object := vm.Org.Objects[objectName]
	totals := len(engine.SummaryParents(objectName)) > 0
	var found []storage.Record
	for _, record := range records {
		if id, stored, ok := storage.LookupRecordByID(object.Records, record.ID); ok {
			vm.isolationJournal.RecordUpdate(objectName, id, stored)
			if totals {
				found = append(found, stored)
			}
		}
	}
	if err := vm.storeTriggerRecords(objectName, records); err != nil {
		return err
	}
	for _, prior := range found {
		if _, stored, ok := storage.LookupRecordByID(vm.Org.Objects[objectName].Records, prior.ID); ok {
			engine.NoteAutomationWrite(objectName, prior, stored)
		}
	}
	engine.LandAutomationTotals()
	return nil
}

func refusedRowIDs(failures map[storage.ID]dml.Result) map[storage.ID]bool {
	ids := make(map[storage.ID]bool, len(failures))
	for id := range failures {
		ids[id] = true
	}
	return ids
}

func firstRefusal(rows []storage.Record, failures map[storage.ID]dml.Result) dml.Result {
	for _, row := range rows {
		if failure, ok := failures[storage.IDIdentityKey(row.ID)]; ok {
			return failure
		}
	}
	return dml.Result{}
}

// joinRowRefusals adds the refused rows of a later phase of the same save. A row
// keeps its first error.
func joinRowRefusals(refused, later *dml.ProcessFailure) *dml.ProcessFailure {
	if refused == nil {
		return later
	}
	for row, failed := range later.Failed {
		id := storage.IDIdentityKey(row)
		if !failed || refused.Failed[id] {
			continue
		}
		failure, ok := later.RowResults[row]
		if !ok {
			failure = later.Result
		}
		refused.Failed[id], refused.RowResults[id] = true, failure
	}
	return refused
}

// rowRefusals is nil for a failure that names no row yet.
func rowRefusals(failure *dml.ProcessFailure) *dml.ProcessFailure {
	if len(failure.Failed) == 0 {
		return nil
	}
	return failure
}

// finishRefusedPass ends a pass whose workflow save refused rows. The records that
// the flows of the other rows create are saved first: their triggers run in this
// pass too, although it is given up.
//
// NATIVE workflow_process_flow_turns/org.tsv refire2 and refire3 rows (the F
// turns), @IsTest at 50.0, 62.0, 67.0 and 68.0
func (vm *VM) finishRefusedPass(engine *dml.Engine, refused *dml.ProcessFailure, records, old []storage.Record, err error, result *Result) error {
	if err == nil {
		// One insert for each object, as at the end of a pass that is kept.
		batches := engine.TakeFlowCreates()
		if len(batches) != 0 && len(old) == len(records) {
			orderUpdateFlowCreates(batches, records, old)
		}
		err = vm.saveFlowCreates(engine, batches, false, nil, result)
	}
	return workflowRefusal(refused, err)
}

// workflowRefusal is the outcome of a pass whose workflow save refused rows and
// whose other rows ended with err. An error that names no row stands alone.
func workflowRefusal(refused *dml.ProcessFailure, err error) error {
	if refused == nil {
		return err
	}
	if err != nil {
		later, ok := dml.FlowRowFailure(err)
		if !ok {
			return err
		}
		refused = joinRowRefusals(refused, later)
	}
	return refused
}

// withoutRefusedRows leaves the refused rows out of what follows in the pass.
// old may be shorter than records or empty.
func withoutRefusedRows(refused *dml.ProcessFailure, records, old []storage.Record) ([]storage.Record, []storage.Record) {
	if refused == nil {
		return records, old
	}
	kept, keptOld := make([]storage.Record, 0, len(records)), make([]storage.Record, 0, len(old))
	for i, record := range records {
		if refused.Failed[storage.IDIdentityKey(record.ID)] {
			continue
		}
		kept = append(kept, record)
		if i < len(old) {
			keptOld = append(keptOld, old[i])
		}
	}
	return kept, keptOld
}

// automationBeforeParents reports whether the automation of saved rows runs ahead
// of the parents that sum them: every workflow rule, process and after-save flow,
// whatever it writes. It depends on the object alone, so each way to save a row
// gives its parents the same view. Salesforce documents the roll-up as the step
// after all of these, and it is: the records that a flow creates run their
// triggers before the parent does.
//
// NATIVE workflow_total/org.tsv, for an insert, an update and an upsert, and
// upsert_order/org.tsv workflowOne and flowAfter, @IsTest at 50.0, 62.0, 67.0 and
// 68.0. Code saved before API 50 keeps the order it had.
func (vm *VM) automationBeforeParents(engine *dml.Engine, records []storage.Record) bool {
	if engine.EarlierRefusalsOnly {
		return false
	}
	for i, record := range records {
		if i > 0 && record.Object == records[i-1].Object {
			continue
		}
		definition := vm.Org.Objects[record.Object].Definition
		if (len(definition.WorkflowRules) > 0 || len(definition.FlowRules) > 0) && len(engine.SummaryParents(record.Object)) > 0 {
			return true
		}
	}
	return false
}

// automateSources is the one place where a save runs its automation before its
// parents have their turn. Whatever changed a summed field on the way, a rule, a
// flow or a trigger that one of them started, is in the totals afterwards.
//
// When rows are refused, the parents of the others have their turn here and an
// atomic statement is taken back, with all that its flows charged.
//
// NATIVE refused_pass/org.tsv and many.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (vm *VM) automateSources(op string, insertSize int, engine *dml.Engine, records, old []storage.Record, allOrNone bool, rollback *dml.SaveAttempt, result *Result) error {
	err := vm.runSourceAutomation(insertSize, engine, records, old, allOrNone, rollback, result)
	if !refusesRows(err) {
		return err
	}
	if op == "insert" || op == "update" {
		if thrown := vm.parentsWithoutRefused(engine, op, records, old, err, allOrNone, rollback, result); thrown != nil {
			return thrown
		}
	}
	if allOrNone && !engine.EarlierRefusalsOnly {
		if rollbackErr := vm.restoreSaveAttempt(rollback); rollbackErr != nil {
			return rollbackErr
		}
	}
	return err
}

func (vm *VM) runSourceAutomation(insertSize int, engine *dml.Engine, records, old []storage.Record, allOrNone bool, rollback *dml.SaveAttempt, result *Result) error {
	defer engine.BeginSourceAutomation()()
	outer := vm.sourceSave
	vm.sourceSave = &sourceSave{engine: engine, records: records, rollback: rollback}
	defer func() { vm.sourceSave = outer }()
	err := vm.applyRemainingAutomation(insertSize, engine, records, old, allOrNone, rollback, result, false)
	if err == nil || refusesRows(err) {
		engine.LandAutomationTotals()
	}
	return err
}

func refusesRows(err error) bool {
	failure, ok := dml.FlowRowFailure(err)
	return ok && len(failure.Failed) > 0
}

// restoreAutomation takes back a save that ends with err. automateSources does it
// for its own save if err refuses single rows, after the turn of the parents.
// The captured atomic rows show a refused create of a flow (upsert_order fx) and
// refusals by a flow itself (refused_pass). No atomic row shows a refused update of
// the saved record by its own flow, nor the path that runs record by record; they
// follow the same rule because a partial save does.
func (vm *VM) restoreAutomation(rollback *dml.SaveAttempt, err error, refund bool) error {
	// An upserted list gets here at every version. Code saved before API 50 keeps
	// the charges of Glade 0.5.4 for it.
	if save := vm.sourceSave; save != nil && !save.engine.EarlierRefusalsOnly && rollback != nil && save.rollback == rollback && refusesRows(err) {
		return nil
	}
	// Without a parent the save ends here. An atomic statement whose flows refuse
	// rows does not pay for them either.
	//
	// NATIVE refused_pass_fault/org.tsv noFault_13_atomic and noFault_14_atomic,
	// @IsTest at 50.0, 62.0, 67.0 and 68.0
	if refund || refusesRows(err) && vm.newRefusals() {
		return vm.restoreSaveAttempt(rollback)
	}
	return vm.restoreDMLRollbackPoint(rollback)
}

// parentsWithoutRefused gives the parents their turn in a pass whose automation
// refused rows, with the totals of the rows that are left. The pass is taken back
// afterwards, so what the parents refuse in it counts in the next one.
//
// NATIVE refused_pass/org.tsv lateStopGood and noteMany, and stop, which has no
// row left and no turn, and refused_pass_upsert/org.tsv new13 and both13, @IsTest at
// 50.0, 62.0, 67.0 and 68.0
func (vm *VM) parentsWithoutRefused(engine *dml.Engine, op string, records, old []storage.Record, refused error, allOrNone bool, rollback *dml.SaveAttempt, result *Result) error {
	failure, ok := dml.FlowRowFailure(refused)
	// Code saved before API 50 keeps the turns it had, also in an upsert.
	if !ok || len(failure.Failed) == 0 || engine.EarlierRefusalsOnly {
		return nil
	}
	failed, _ := processFailureIdentities(failure)
	failures, left := make([]dml.Result, len(records)), make([]storage.Record, 0, len(records))
	for i, record := range records {
		if failed[storage.IDIdentityKey(record.ID)] {
			failures[i].Error = "refused"
			continue
		}
		failures[i].Success = true
		left = append(left, record)
	}
	if len(left) == 0 {
		return nil
	}
	vm.takeRowsBack(engine, op, records, failures, recordsBeforeSave(old))
	if _, err := vm.runSummaryUpdateTriggers(engine, op, left, allOrNone, rollback, result); err != nil && summaryTriggerException(err) == nil {
		return err
	}
	return nil
}

// sourceSave is a save that runs its automation, with the rows it has saved.
type sourceSave struct {
	engine   *dml.Engine
	records  []storage.Record
	rollback *dml.SaveAttempt
	ids      map[storage.ID]bool
}

// saveOfSources is the save that a process or flow update belongs to: the running
// one, if the update writes nothing but its rows.
func (vm *VM) saveOfSources(op string, rows []storage.Record) *dml.Engine {
	save := vm.sourceSave
	if save == nil || op != "update" || len(rows) == 0 || !recordsShareSingleObject(rows) {
		return nil
	}
	if save.ids == nil {
		save.ids = make(map[storage.ID]bool, len(save.records))
		for _, record := range save.records {
			save.ids[storage.IDIdentityKey(record.ID)] = true
		}
	}
	for _, row := range rows {
		if !save.ids[storage.IDIdentityKey(row.ID)] {
			return nil
		}
	}
	return save.engine
}
