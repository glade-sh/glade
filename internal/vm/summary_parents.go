package vm

import (
	"cmp"
	"errors"
	"maps"
	"slices"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// summaryTriggerError is an exception of the triggers that a roll-up runs on its
// parents.
type summaryTriggerError struct {
	error
	cause error
}

func (e *summaryTriggerError) Unwrap() error { return e.error }

// summaryRefusals are the parents that a statement could not update, by object
// and Id, with the errors that their children get.
type summaryRefusals struct {
	phases   []*summaryRefusals
	source   string
	sources  saveRows
	failures []saveFailure
	objects  []string
	byID     map[string]map[storage.ID]dml.Result
}

func (r *summaryRefusals) add(object string, refused map[storage.ID]dml.Result) {
	if len(refused) == 0 {
		return
	}
	if r.byID == nil {
		r.byID = make(map[string]map[storage.ID]dml.Result)
	}
	if known := r.byID[object]; known != nil {
		maps.Copy(known, refused)
		return
	}
	r.objects = append(r.objects, object)
	r.byID[object] = refused
}

func (r *summaryRefusals) clone() summaryRefusals {
	copied := summaryRefusals{objects: slices.Clone(r.objects), byID: make(map[string]map[storage.ID]dml.Result, len(r.byID))}
	for object, refused := range r.byID {
		copied.byID[object] = maps.Clone(refused)
	}
	return copied
}

// summaryParentRun updates the parents of a statement whose roll-ups changed.
type summaryParentRun struct {
	vm        *VM
	engine    *dml.Engine
	landing   *dml.SummaryLanding
	result    *Result
	allOrNone bool
	order     []string
	byObject  map[string][]dml.SummaryUpdate
	// Refusals can cancel the update above them, but an unrelated row
	// may still ask for an update even when the total stays the same.
	undone map[storage.ID]bool
	// loose are refused parents over parents that no parent of their turn belongs
	// to. A later object leads to them.
	loose summaryRefusals
}

// runSummaryUpdateTriggers runs the before triggers, validation rules, after
// triggers and automation of the parents whose roll-ups a statement changed: the
// first master with the parents over it, then the next one. A refused parent
// takes its change back and the other parents of its object run again without it,
// with the parents over them. A parent over a parent refuses that one too. The
// caller gives the errors to the children, whose statement fails like one with
// refused rows of its own.
//
// NATIVE parent_refusal/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (vm *VM) runSummaryUpdateTriggers(engine *dml.Engine, op string, records []storage.Record, allOrNone bool, rollback *dml.SaveAttempt, result *Result) (*summaryRefusals, error) {
	if engine == nil {
		return nil, nil
	}
	updates := engine.TakeSummaryUpdates()
	if len(updates) == 0 {
		return nil, nil
	}
	landed := updates[:0]
	for _, update := range updates {
		if update.Object == "" || update.Before.ID == "" || update.After.ID == "" {
			continue
		}
		objectName, ok := vm.resolveObjectName(update.Object)
		if !ok {
			objectName = update.Object
		}
		update.Object = objectName
		update.Before.Object = objectName
		update.After.Object = objectName
		if object, ok := vm.Org.Objects[objectName]; ok {
			if _, stored, ok := storage.LookupRecordByID(object.Records, update.After.ID); ok {
				// A child deleted before its parent gets the parent's turn even
				// for an unchanged total. NATIVE parents_and_totals_rows childParentZero.
				if stored.System.IsDeleted && !update.Changed() && !update.FromChildDelete() {
					continue
				}
				update.After = stored.Clone()
				update.After.Object = objectName
			}
		}
		landed = append(landed, update)
	}
	landed = engine.OwnSummaryUpdates(landed)
	if phases := engine.SummaryPhases(op, records, landed); phases != nil {
		all := &summaryRefusals{}
		for _, phase := range phases {
			landing, end := phase.Begin()
			refusals, err := vm.landSummaryUpdates(engine, landing, phase.Updates, allOrNone, rollback, result)
			end()
			if err != nil {
				return nil, err
			}
			if refusals != nil {
				refusals.source = phase.Source
				all.phases = append(all.phases, refusals)
			}
		}
		if len(all.phases) == 0 {
			return nil, nil
		}
		return all, nil
	}
	return vm.landSummaryUpdates(engine, engine.BeginSummaryLanding(landed), landed, allOrNone, rollback, result)
}

// landSummaryUpdates runs the parents, object by object, and ends the landing.
func (vm *VM) landSummaryUpdates(engine *dml.Engine, landing *dml.SummaryLanding, landed []dml.SummaryUpdate, allOrNone bool, rollback *dml.SaveAttempt, result *Result) (*summaryRefusals, error) {
	defer landing.Remove()
	run := &summaryParentRun{vm: vm, engine: engine, landing: landing, result: result, allOrNone: allOrNone, byObject: make(map[string][]dml.SummaryUpdate)}
	for _, update := range landed {
		if !slices.Contains(run.order, update.Object) {
			run.order = append(run.order, update.Object)
		}
		run.byObject[update.Object] = append(run.byObject[update.Object], update)
	}
	run.orderPending(0)
	refusals := &summaryRefusals{}
	for turn := 0; turn < len(run.order); {
		object := run.order[turn]
		refused, next, err := run.object(turn)
		if err != nil {
			// An exception that names no parent rolls back the child statement
			// even when Database allOrNone is false, like an unhandled
			// after-trigger failure on the child.
			if rollbackErr := vm.restoreSaveAttempt(rollback); rollbackErr != nil {
				return nil, rollbackErr
			}
			return nil, err
		}
		refusals.add(object, refused)
		turn = next
	}
	for _, object := range run.loose.objects {
		refusals.add(object, run.loose.byID[object])
	}
	if len(refusals.objects) == 0 {
		return nil, nil
	}
	return refusals, nil
}

// object updates the parents of one object and the parents over them. It
// returns the refused ones and the turn of the next object.
func (r *summaryParentRun) object(turn int) (map[storage.ID]dml.Result, int, error) {
	if !r.mayRefuse(turn) {
		return r.attempt(turn, nil, false)
	}
	vm := r.vm
	order, byObject, undone := slices.Clone(r.order), maps.Clone(r.byObject), maps.Clone(r.undone)
	unland, start, loose := r.landing.Mark(), turn, r.loose.clone()
	point := vm.beginDMLRollbackPoint(true, false)
	var refused map[storage.ID]dml.Result
	for {
		failures, next, err := r.attempt(turn, refused, true)
		if err != nil || len(failures) == 0 {
			vm.finishDMLRollbackPoint(point)
			return refused, next, err
		}
		if err := vm.restoreSaveAttempt(point); err != nil {
			return nil, next, err
		}
		if refused == nil {
			refused = make(map[storage.ID]dml.Result, len(failures))
		}
		for id, failure := range failures {
			refused[id] = failure
		}
		r.order, r.undone, r.loose = slices.Clone(order), maps.Clone(undone), loose.clone()
		r.byObject = maps.Clone(byObject)
		unland()
		point = vm.beginDMLRollbackPoint(true, false)
		for _, update := range r.byObject[order[turn]] {
			if _, no := refused[storage.IDIdentityKey(update.After.ID)]; no {
				r.undo(update)
			}
		}
		if len(refused) == len(r.byObject[order[turn]]) {
			// Nothing is left to run again.
			for turn++; turn < len(r.order) && r.over(r.order[turn], order[start]); {
				turn++
			}
			vm.finishDMLRollbackPoint(point)
			return refused, turn, nil
		}
	}
}

// attempt runs the parents of one object that are not refused yet, and the
// parents over them. It returns the ones that this run refuses. again says that
// another run may follow, which starts from the same updates.
func (r *summaryParentRun) attempt(turn int, refused map[storage.ID]dml.Result, again bool) (map[storage.ID]dml.Result, int, error) {
	objectName := r.order[turn]
	var group []dml.SummaryUpdate
	for _, update := range r.byObject[objectName] {
		if _, no := refused[storage.IDIdentityKey(update.After.ID)]; no {
			continue
		}
		if len(r.undone) > 0 && !r.landing.Changed(update.Before) && update.CausedOnlyBy(r.undone) {
			continue
		}
		if again {
			update.Before, update.After = update.Before.Clone(), update.After.Clone()
			r.refresh(&update)
		}
		r.landing.Show(&update)
		if r.landing.Idle(update) {
			r.landing.Land(update)
			continue
		}
		group = append(group, update)
	}
	failures := make(map[storage.ID]dml.Result)
	if len(group) > 0 {
		var err error
		if group, err = r.save(turn, group, failures); err != nil {
			return nil, turn + 1, err
		}
	}
	turn++
	for turn < len(r.order) && r.over(r.order[turn], objectName) {
		above := r.order[turn]
		no, next, err := r.object(turn)
		if err != nil {
			return nil, next, err
		}
		turn = next
		if len(no) == 0 {
			continue
		}
		found := false
		for _, update := range group {
			if failure := r.vm.refusalOver(r.engine, objectName, above, no, nil, update.Before, update.After); failure.Error != "" {
				failures[storage.IDIdentityKey(update.After.ID)] = failure
				found = true
			}
		}
		if !found {
			r.loose.add(above, no)
		}
	}
	return failures, turn, nil
}

// refresh gives an update the fields that a trigger has saved on the parent since
// the statement changed its roll-ups.
//
// NATIVE two_parent_rollup/org.tsv inAAInsertRule and inABInsertRule, @IsTest at
// 50.0, 62.0, 67.0 and 68.0
func (r *summaryParentRun) refresh(update *dml.SummaryUpdate) {
	object := r.vm.Org.Objects[update.Object]
	_, stored, ok := storage.LookupRecordByID(object.Records, update.After.ID)
	if !ok {
		return
	}
	set := func(record *storage.Record, name string, value storage.Value, has bool) {
		if has && record.Fields == nil {
			record.Fields = make(map[string]storage.Value)
		}
		if has {
			record.Fields[name] = value.Clone()
			delete(record.ExplicitNulls, name)
		} else {
			delete(record.Fields, name)
		}
	}
	for name, value := range stored.Fields {
		if known, has := update.After.Fields[name]; object.Definition.Fields[name].Type != storage.FieldSummary && (!has || !storage.ValuesEqual(known, value)) {
			set(&update.Before, name, value, true)
			set(&update.After, name, value, true)
		}
	}
	for name := range update.After.Fields {
		if _, has := stored.Fields[name]; !has && object.Definition.Fields[name].Type != storage.FieldSummary {
			set(&update.Before, name, storage.Value{}, false)
			set(&update.After, name, storage.Value{}, false)
		}
	}
}

// save runs the triggers, rules and automation of a group of parents. It puts
// the refused ones in failures and returns the others.
func (r *summaryParentRun) save(turn int, group []dml.SummaryUpdate, failures map[storage.ID]dml.Result) ([]dml.SummaryUpdate, error) {
	vm, objectName := r.vm, r.order[turn]
	before := make([]storage.Record, 0, len(group))
	records := make([]storage.Record, 0, len(group))
	for _, update := range group {
		before = append(before, update.Before)
		records = append(records, update.After)
	}
	records = vm.hydrateUpdateTriggerRecords(records, before)
	// drop leaves the refused parents out of the rest of the run.
	drop := func(rows []dml.Result) {
		if !hasDMLFailures(rows) {
			return
		}
		kept := 0
		for i, update := range group {
			if i < len(rows) && !rows[i].Success && rows[i].Error != "" {
				failure := rows[i]
				failure.ID = ""
				failures[storage.IDIdentityKey(update.After.ID)] = failure
				r.undo(update)
				continue
			}
			group[kept], before[kept], records[kept] = group[i], before[i], records[i]
			kept++
		}
		group, before, records = group[:kept], before[:kept], records[:kept]
	}
	// A parent whose own before update trigger runs cannot take a new roll-up.
	//
	// NATIVE parent_self_update/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0
	drop(vm.preflightTriggerSelfReferenceFailures("update", records, nil))
	if vm.hasBeforeSaveFlowForDML(records) {
		drop(vm.applyParentBeforeSaveFlows(records, r.result, r.engine))
	}
	rows, err := vm.runTriggers(triggerTimingBefore, "update", records, before, r.result)
	if err != nil {
		return nil, &summaryTriggerError{error: dmlExceptionFromTriggerError("update", err), cause: err}
	}
	for _, update := range group {
		r.landing.Land(update)
	}
	drop(rows)
	r.landing.Start(group)
	if r.engine.MayRefuseSummaryUpdate(objectName) {
		rows = make([]dml.Result, len(group))
		for i, update := range group {
			rows[i] = r.engine.ValidateSummaryUpdate(update, records[i])
		}
		drop(rows)
	}
	if vm.isolationJournal != nil {
		for _, record := range records {
			if id, stored, ok := storage.LookupRecordByID(vm.Org.Objects[objectName].Records, record.ID); ok {
				vm.isolationJournal.RecordUpdate(objectName, id, stored)
			}
		}
	}
	if err := vm.storeTriggerRecords(objectName, records); err != nil {
		return nil, err
	}
	r.landing.ParentEdits(group)
	rows, err = vm.runTriggers(triggerTimingAfter, "update", records, before, r.result)
	if err != nil {
		return nil, &summaryTriggerError{error: dmlExceptionFromTriggerError("update", err), cause: err}
	}
	drop(rows)
	// A flow that runs on updates only knows an update by its prior record.
	prior := r.engine.PriorRecords
	r.engine.PriorRecords = dmlPriorRecordsByID(before)
	defer func() { r.engine.PriorRecords = prior }()
	rows, err = r.automate(records, before)
	if err != nil {
		return nil, err
	}
	drop(rows)
	// NATIVE ancestor_workflow_score/org.tsv:26-49,138-161.
	// Reconcile from the provisional trigger edits, including a move
	// or a workflow that put a value back. Finish drops reverted totals.
	if vm.hasAutomationForDML(records) {
		for i := range group {
			group[i].After = records[i]
		}
		r.landing.ParentEdits(group)
	}
	// Merge a whole level before choosing the next parent. A waiting
	// row keeps its earliest before image. Show reads the latest totals.
	var added []string
	for _, update := range r.landing.Finish() {
		updates, waiting := r.byObject[update.Object]
		if !waiting {
			added = append(added, update.Object)
		}
		known := func(other dml.SummaryUpdate) bool { return other.After.ID == update.After.ID }
		if !slices.ContainsFunc(updates, known) {
			updates = append(slices.Clone(updates), update)
			slices.SortStableFunc(updates, func(a, b dml.SummaryUpdate) int { return cmp.Compare(a.After.ID, b.After.ID) })
			r.byObject[update.Object] = updates
		}
	}
	if len(added) > 0 {
		r.order = slices.Insert(r.order, turn+1, added...)
		r.orderPending(turn + 1)
	}
	return group, nil
}

// automate runs the after-save automation of a group of parents. The caller
// restores the outer checkpoint, so automation does not. The rows returned are
// the ones that a flow refuses.
//
// NATIVE parent_refusal/org.tsv flowa methods, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (r *summaryParentRun) automate(records, before []storage.Record) ([]dml.Result, error) {
	vm := r.vm
	flows := len(records) > 0 && len(vm.Org.Objects[records[0].Object].Definition.FlowRules) > 0
	var point *dml.SaveAttempt
	if flows {
		point = vm.beginDMLRollbackPoint(true, false)
	}
	err := vm.applyDeferredAutomation(0, r.engine, records, before, r.allOrNone, nil, r.result)
	if err == nil {
		vm.finishDMLRollbackPoint(point)
		return nil, nil
	}
	rows := make([]dml.Result, len(records))
	for i, record := range records {
		rows[i] = dml.Result{ID: record.ID, Success: true}
	}
	if refused, ok := processFailureDMLResults("update", rows, records, err); ok {
		vm.finishDMLRollbackPoint(point)
		return refused, nil
	}
	if _, custom := flowRefusal(err); !custom || !flows {
		vm.finishDMLRollbackPoint(point)
		return nil, err
	}
	// A custom error does not say which parent it refuses, so they run one by one.
	if err := vm.restoreSaveAttempt(point); err != nil {
		return nil, err
	}
	for i := range records {
		point := vm.beginDMLRollbackPoint(true, false)
		err := vm.applyDeferredAutomation(0, r.engine, records[i:i+1], before[i:i+1], r.allOrNone, nil, r.result)
		if err == nil {
			vm.finishDMLRollbackPoint(point)
			continue
		}
		failure, custom := flowRefusal(err)
		if !custom {
			vm.finishDMLRollbackPoint(point)
			return nil, err
		}
		if err := vm.restoreSaveAttempt(point); err != nil {
			return nil, err
		}
		rows[i] = failure
	}
	return rows, nil
}

// applyParentBeforeSaveFlows runs the before-save flows of parents. Their custom
// errors refuse a parent before its triggers run. A flow that fails in another
// way leaves its parent as it was.
//
// NATIVE parent_refusal/org.tsv flowb methods, and parent_self_update/org.tsv flow_long and
// flow_small, where a value that does not fit refuses all parents of the save, @IsTest at
// 50.0, 62.0, 67.0 and 68.0
func (vm *VM) applyParentBeforeSaveFlows(records []storage.Record, result *Result, engine *dml.Engine) []dml.Result {
	rows := make([]dml.Result, len(records))
	for i := range rows {
		rows[i].Success = true
	}
	for i := 0; i < len(records); i++ {
		changed := []storage.Record{records[i].Clone()}
		var part string
		if err := vm.applyBeforeSaveFlows(changed, result, func(_ int, reason string) { part = reason }); err == nil {
			engine.ContinueFlowSave(changed[0].ID, part)
			records[i] = changed[0]
		} else if failure, custom := dml.FlowCustomErrorFailureResult(err); custom {
			if rows[i] = failure; dml.FlowRefusesWholeSave(err) {
				i = refuseSaveBatch(rows, i, failure)
			}
		}
	}
	return rows
}

// undo takes back a refused parent and its part of the roll-ups over it.
func (r *summaryParentRun) undo(update dml.SummaryUpdate) {
	// The run works on copies that show what the triggers read.
	for _, stored := range r.byObject[update.Object] {
		if stored.After.ID == update.After.ID {
			update = stored
			break
		}
	}
	if id, stored, ok := storage.LookupRecordByID(r.vm.Org.Objects[update.Object].Records, update.After.ID); ok && r.vm.isolationJournal != nil {
		r.vm.isolationJournal.RecordUpdate(update.Object, id, stored)
	}
	r.landing.UndoSummaryUpdate(update)
	if r.undone == nil {
		r.undone = make(map[storage.ID]bool)
	}
	r.undone[update.After.ID] = true
}

// orderPending keeps master order among ready objects. An ancestor waits
// for every descendant in this save, even across two different masters.
func (r *summaryParentRun) orderPending(start int) {
	for pending := r.order[start:]; len(pending) > 1; pending = pending[1:] {
		for i, candidate := range pending {
			if slices.ContainsFunc(pending, func(other string) bool {
				return candidate != other && r.over(candidate, other)
			}) {
				continue
			}
			copy(pending[1:i+1], pending[:i])
			pending[0] = candidate
			break
		}
	}
}

// over reports whether rows of child roll up to object, directly or through
// the parents between them.
func (r *summaryParentRun) over(object, child string) bool {
	return r.reaches(object, child, map[string]bool{child: true})
}

func (r *summaryParentRun) reaches(object, child string, seen map[string]bool) bool {
	for _, parent := range r.engine.SummaryParents(child) {
		if parent == object {
			return true
		}
		if !seen[parent] {
			seen[parent] = true
			if r.reaches(object, parent, seen) {
				return true
			}
		}
	}
	return false
}

// mayRefuse reports whether an object of the turn, or one over it, has anything
// that can refuse an update. The others need no way back.
func (r *summaryParentRun) mayRefuse(turn int) bool {
	object := r.order[turn]
	if r.vm.summaryParentMayRefuse(r.engine, object) {
		return true
	}
	for next := turn + 1; next < len(r.order) && r.over(r.order[next], object); next++ {
		if r.vm.summaryParentMayRefuse(r.engine, r.order[next]) {
			return true
		}
	}
	return false
}

func (vm *VM) summaryParentMayRefuse(engine *dml.Engine, object string) bool {
	return engine.MayRefuseSummaryUpdate(object) ||
		len(vm.triggersForOperation(object, triggerTimingBefore, "update")) > 0 ||
		len(vm.triggersForOperation(object, triggerTimingAfter, "update")) > 0 ||
		len(vm.Org.Objects[object].Definition.FlowRules) > 0
}

// NATIVE parent_refusal sumBad, upsert_order oneKindSave and
// parents_and_totals_rows refusedLine. One detail type reaches its
// parent's update triggers with the rows that passed validation. So does a delete
// whose flows run before its triggers (delete_flow_order/org.tsv FoSumTest istest
// 50.0 62.0 67.0 68.0); other deletes have no captured row.
func (vm *VM) parentTurnBeforeRetry(engine *dml.Engine, op string, flowsFirst bool, input []storage.Record, results []dml.Result) bool {
	if (op != "insert" && op != "update" && !flowsFirst) || !recordsShareSingleObject(input) {
		return false
	}
	for _, row := range results {
		if !row.Success && row.StatusCode != "FIELD_CUSTOM_VALIDATION_EXCEPTION" {
			return false
		}
	}
	for _, update := range engine.PeekSummaryUpdates() {
		if len(vm.triggersForOperation(update.Object, triggerTimingBefore, "update")) > 0 ||
			len(vm.triggersForOperation(update.Object, triggerTimingAfter, "update")) > 0 {
			return true
		}
	}
	return false
}

// summaryParentsMayRefuse reports whether a parent that rows of an object roll
// up to can refuse them.
func (vm *VM) summaryParentsMayRefuse(op string, records []storage.Record) bool {
	if op == "delete" || op == "undelete" {
		// Rows that go or come back with these can have other parents.
		return true
	}
	if len(records) == 0 || !vm.hasSummarySideEffectsForDML(records) {
		return false
	}
	engine := &dml.Engine{Org: vm.Org, SummaryByChild: vm.dmlSummaryByChild}
	seen := map[string]bool{}
	var refuses func(object string) bool
	refuses = func(object string) bool {
		if seen[object] {
			return false
		}
		seen[object] = true
		for _, parent := range engine.SummaryParents(object) {
			if vm.summaryParentMayRefuse(engine, parent) || refuses(parent) {
				return true
			}
		}
		return false
	}
	for i, record := range records {
		if i > 0 && record.Object == records[i-1].Object {
			continue
		}
		object := record.Object
		if canonical, ok := vm.resolveObjectName(object); ok {
			object = canonical
		}
		if refuses(object) {
			return true
		}
	}
	return false
}

// summaryRefusalOf is the error of the refused parent that one of the versions
// of a row belongs to.
func summaryRefusalOf(refused map[storage.ID]dml.Result, fields []string, origin *saveFailure, versions ...storage.Record) dml.Result {
	for _, field := range fields {
		for _, record := range versions {
			value, ok := record.GetField(field)
			if !ok {
				continue
			}
			if failure, no := refused[storage.IDIdentityKey(storageIDFromValue(value))]; no {
				if origin != nil {
					origin.parent, origin.field = storageIDFromValue(value), field
				}
				return failure
			}
		}
	}
	return dml.Result{Success: true}
}

// refusalOver is the error of a refused parent of object that one of the versions
// of a row belongs to, directly or through the parents between them.
func (vm *VM) refusalOver(engine *dml.Engine, child, object string, refused map[storage.ID]dml.Result, origin *saveFailure, versions ...storage.Record) dml.Result {
	if canonical, ok := vm.resolveObjectName(child); ok {
		child = canonical
	}
	if failure := summaryRefusalOf(refused, engine.SummaryForeignKeys(child, object), origin, versions...); failure.Error != "" {
		return failure
	}
	for _, parent := range engine.SummaryParents(child) {
		if parent == object || parent == child {
			continue
		}
		for _, field := range engine.SummaryForeignKeys(child, parent) {
			for _, record := range versions {
				value, ok := record.GetField(field)
				if !ok {
					continue
				}
				if _, stored, ok := storage.LookupRecordByID(vm.Org.Objects[parent].Records, storageIDFromValue(value)); ok {
					if failure := vm.refusalOver(engine, parent, object, refused, origin, stored); failure.Error != "" {
						return failure
					}
				}
			}
		}
	}
	return dml.Result{Success: true}
}

// refuseChildren gives the rows of a statement the errors of their refused
// parents, one after the other for a row with two. before holds the stored rows,
// if any.
//
// NATIVE parent_refusal/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (vm *VM) refuseChildren(engine *dml.Engine, op string, refusals *summaryRefusals, records, before []storage.Record, results []dml.Result) []dml.Result {
	out := slices.Clone(results)
	found := false
	phases := refusals.phases
	if len(phases) == 0 {
		phases = []*summaryRefusals{refusals}
	}
	for _, phase := range phases {
		for _, object := range phase.objects {
			refused := phase.byID[object]
			for i, saved := range results {
				if i >= len(records) || !saved.Success {
					continue
				}
				versions := []storage.Record{records[i]}
				if i < len(before) {
					versions = append(versions, before[i])
				}
				id := cmp.Or(saved.ID, records[i].ID)
				if _, stored, ok := storage.LookupRecordByID(vm.Org.Objects[records[i].Object].Records, id); ok {
					versions = append(versions, stored)
				}
				origin := saveFailure{slot: refusals.sources.slot(i), stage: "parent", detail: id}
				var failure dml.Result
				// A shared parent can reject one source and accept the next.
				if phase.source == "" || phase.source == records[i].Object {
					failure = vm.refusalOver(engine, records[i].Object, object, refused, &origin, versions...)
				}
				if failure.Error == "" && (op == "delete" || op == "undelete") {
					failure = vm.cascadedRefusal(engine, records[i].Object, id, object, refused, op == "delete", phase.source, 0, &origin)
				}
				if failure.Error == "" {
					continue
				}
				origin.errors = dmlResultErrors(failure)
				refusals.failures = append(refusals.failures, origin)
				found = true
				if !out[i].Success {
					out[i].Errors = append(slices.Clone(dmlResultErrors(out[i])), dmlResultErrors(failure)...)
					continue
				}
				failure.ID = ""
				if op != "insert" && !(op == "upsert" && saved.Created) {
					failure.ID = id
				}
				failure.RefusedByParent = true
				failure.UpsertCreated = saved.UpsertCreated || saved.Created
				out[i] = failure
			}
		}
	}
	if found {
		return out
	}
	// The parent belongs to none of the rows, so no row can go on without it.
	refused := phases[0].byID[phases[0].objects[0]]
	first := refused[slices.Min(slices.Collect(maps.Keys(refused)))]
	for i := range out {
		if out[i].Success {
			id := cmp.Or(out[i].ID, records[i].ID)
			out[i] = first
			out[i].RefusedByParent = true
			if op != "insert" {
				out[i].ID = id
			}
		}
	}
	return out
}

// cascadedRefusal looks for a refused parent of the rows that go or come back
// with their master.
//
// NATIVE parent_refusal/org.tsv other methods, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (vm *VM) cascadedRefusal(engine *dml.Engine, master string, id storage.ID, object string, refused map[storage.ID]dml.Result, deleted bool, source string, depth int, origin *saveFailure) dml.Result {
	none := dml.Result{Success: true}
	if canonical, ok := vm.resolveObjectName(master); ok {
		master = canonical
	}
	if id == "" || depth > 3 {
		return none
	}
	key := storage.IDIdentityKey(id)
	for name, child := range vm.Org.Objects {
		var links []string
		for field, definition := range child.Definition.Fields {
			if definition.MasterDetail && slices.Contains(definition.ReferenceTo, master) {
				links = append(links, field)
			}
		}
		if len(links) == 0 {
			continue
		}
		fields := engine.SummaryForeignKeys(name, object)
		for _, row := range child.Records {
			// A detail deleted separately gets its own refusal. Its master
			// can still be deleted and take it along on the retry.
			// NATIVE parents_and_totals_rows childParentFivePartialRefusing.
			if deleted && !storage.IDsEqual(row.System.CascadeDeletedByID, id) {
				continue
			}
			if row.System.IsDeleted != deleted || !slices.ContainsFunc(links, func(link string) bool {
				return storage.IDIdentityKey(storageIDFromValue(row.Fields[link])) == key
			}) {
				continue
			}
			var failure dml.Result
			if source == "" || source == name {
				failure = summaryRefusalOf(refused, fields, origin, row)
			}
			if failure.Error == "" {
				failure = vm.cascadedRefusal(engine, name, row.ID, object, refused, deleted, source, depth+1, origin)
			}
			if failure.Error != "" {
				return failure
			}
		}
	}
	return none
}

// summaryTriggerException is the exception of a parent's trigger, nil if err is
// another error.
func summaryTriggerException(err error) error {
	var parents *summaryTriggerError
	if errors.As(err, &parents) {
		return parents.cause
	}
	return nil
}

// flowRefusal is the error with which a flow refuses the parent it runs for.
func flowRefusal(err error) (dml.Result, bool) {
	if failure, custom := dml.FlowCustomErrorFailureResult(err); custom {
		return failure, true
	}
	return dml.FlowSourceRefusal(err)
}

// NATIVE sibling_delete_refusal/org.tsv:18-145. Independent detail
// types finish their delete and parent turns in order. Keep a shared
// delete context for a master and its details or linked input types.
func (vm *VM) siblingDeleteGroups(records []storage.Record) [][]int {
	if len(records) < 2 || recordsShareSingleObject(records) {
		return nil
	}
	groups := groupedRecordIndicesByObject(records, 0)
	engine := dml.Engine{Org: vm.Org, SummaryByChild: vm.dmlSummaryByChild}
	input := map[string]bool{}
	for _, group := range groups {
		input[records[group[0]].Object] = true
	}
	seen := map[string]bool{}
	shared := false
	for name := range input {
		for _, rel := range vm.Org.Objects[name].Definition.Relations {
			for _, parent := range rel.ParentObjects {
				if parent != name && input[parent] {
					return nil
				}
			}
		}
		for _, parent := range engine.SummaryParents(name) {
			if input[parent] {
				return nil
			}
			shared = shared || seen[parent]
			seen[parent] = true
		}
	}
	if !shared {
		return nil
	}
	return groups
}
