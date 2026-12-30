package dml

import (
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// A save phase owns its query charges. Subflow calls and successive loop
// iterations are distinct visits even when they use the same element.
type flowQueryKey struct{ path, kind, name string }

// saveKey names a data element of a flow before a delete for its statement
// charge. Other flows keep the charge of each save.
func (frame *flowFrame) saveKey(step storage.FlowStep) flowQueryKey {
	if !frame.beforeDelete {
		return flowQueryKey{}
	}
	switch step.Kind {
	case "recordCreate":
		return flowQueryKey{frame.savePath, "insert", step.RecordCreate.Name}
	case "recordUpdate":
		return flowQueryKey{frame.savePath, "update", step.RecordUpdate.Name}
	case "recordDelete":
		return flowQueryKey{frame.savePath, "delete", step.RecordDelete.Name}
	}
	return flowQueryKey{}
}

// joinFlowStatement reports that the rows belong to a statement already
// charged. The interviews of a delete share one statement for each element and
// 200 rows, even where an interview has to save its row on its own: a later
// element reads the created Id, or a refused record sends the others through
// their flows again. The rows are always charged. v0.5.4 charged none of this,
// so a statement for each record would end deletes that it accepted.
//
// NATIVE flow_batch_visits/org.tsv deleteMany istest 50.0 62.0 67.0 68.0.
func (e *Engine) joinFlowStatement(rows int) bool {
	key := e.flowElement
	if key.path == "" || rows == 0 {
		return false
	}
	if used := e.flowStatements[key]; used > 0 && used+rows <= FlowSaveBatchSize {
		e.flowStatements[key] = used + rows
		return true
	}
	e.countFlowStatement(key, rows)
	e.ownCharges[flowChargeStatements] += (rows + FlowSaveBatchSize - 1) / FlowSaveBatchSize
	return false
}

func (e *Engine) countFlowStatement(key flowQueryKey, rows int) {
	if e.flowStatements == nil {
		e.flowStatements = make(map[flowQueryKey]int)
	}
	e.flowStatements[key] = (rows-1)%FlowSaveBatchSize + 1
}

// NATIVE flow_parent_counter/org.tsv:2-13 istest 50.0 62.0 67.0 68.0.
// Complete a rule for all matching rows before the next rule reads the store.
func (e *Engine) ApplyRecordFlowBatch(records []storage.Record, workflowDone bool, after func(int, AutomationResult) error) (bool, error) {
	if len(records) < 2 || e.flowBatch == nil || e.Org == nil {
		return false, nil
	}
	name := records[0].Object
	def := e.Org.Objects[name].Definition
	needsRounds := func(rule storage.FlowRule) bool {
		return flowNeedsRounds(rule) || !e.EarlierRefusalsOnly && flowHasFaultWrite(rule) || e.flowCreatesNeedRounds(rule)
	}
	if len(def.FlowRules) == 0 || len(def.FlowRules) == 1 && !needsRounds(def.FlowRules[0]) {
		return false, nil
	}
	var rules []storage.FlowRule
	for _, r := range sortedFlowRules(def.FlowRules) {
		if !flowRuleIsProcess(r) && activeFlowForTrigger(r, "RecordAfterSave") {
			rules = append(rules, r)
		}
	}
	if len(rules) == 0 || len(rules) == 1 && len(def.FlowRules) > 1 && !needsRounds(rules[0]) {
		return false, nil
	}
	ids := make([]storage.ID, len(records))
	for i, row := range records {
		if row.Object != name || row.ID == "" {
			return false, nil
		}
		ids[i] = row.ID
	}
	created := e.CreatedAutomationIDs(ids)
	if !workflowDone && (len(def.AssignmentRules) > 0 || len(def.WorkflowRules) > 0 || e.Options.AssignmentRule != nil) {
		for i, id := range ids {
			changed, err := e.ApplyWorkflowPhase(name, id)
			if err != nil {
				return true, err
			}
			if changed {
				if err := after(i, AutomationResult{WorkflowUpdated: true}); err != nil {
					return true, err
				}
			}
		}
	}
	header := e.Options.AssignmentRule
	e.Options.AssignmentRule = nil
	defer func() { e.Options.AssignmentRule = header }()
	var refusals ProcessFailure
	// Interviews that fail at one element fail together. The round ends then,
	// and a partial save runs again without all of them.
	var faults []error
	endRound := func() error {
		if len(faults) == 0 {
			return e.finishFlowRound()
		}
		if len(refusals.Failed) > 0 {
			faults = append(faults, &refusals)
		}
		return JoinFlowRefusals(faults)
	}
	for j := range rules {
		e.RestoreCreatedAutomation(created)
		run := func(i int, yield func(struct{}) bool) error {
			if yield != nil {
				e.flowBatch.pause = e.flowPause(yield)
				defer func() { e.flowBatch.pause = nil }()
			}
			id := ids[i]
			if refusals.Failed[id] {
				return nil
			}
			restore := e.beginCreatedAutomation(id)
			changed, err := e.applyFlowFieldUpdates(name, id, rules[j])
			restore()
			if err != nil && refusals.CollectFlowCustomError(id, err) {
				return nil
			}
			if err == nil && changed {
				return after(i, AutomationResult{FlowUpdated: true})
			}
			if err != nil && yield != nil && err != errFlowStopped {
				if rows, ok := FlowRowFailure(err); ok && len(rows.Failed) == 1 && rows.Failed[id] {
					faults = append(faults, err)
					return nil
				}
			}
			return err
		}
		if needsRounds(rules[j]) {
			e.flowBatch.rounds = !e.EarlierRefusalsOnly
			err := runFlowRounds(len(ids), run, endRound, func(i int) bool { return e.flowBatch.faulted[ids[i]] })
			e.flowBatch.rounds = false
			if err != nil {
				return true, err
			}
		} else {
			for i := range ids {
				if err := run(i, nil); err != nil {
					return true, err
				}
			}
		}
		if err := e.SaveFlowTargets(); err != nil {
			return true, err
		}
	}
	e.syncOrgIDSequences()
	if len(refusals.Failed) > 0 {
		return true, &refusals
	}
	return true, nil
}

// HasRecordFlow reports whether this operation needs record flow phases.
func HasRecordFlow(def storage.ObjectDefinition, op string) bool {
	for i := range def.FlowRules {
		r := &def.FlowRules[i]
		if !r.Active {
			continue
		}
		if op == "delete" {
			if strings.EqualFold(r.TriggerType, beforeDeleteFlowTrigger) {
				return true
			}
		} else if strings.EqualFold(r.TriggerType, "RecordBeforeSave") || strings.EqualFold(r.TriggerType, "RecordAfterSave") {
			if op == "insert" && strings.EqualFold(r.RecordTriggerType, "Update") || op == "update" && strings.EqualFold(r.RecordTriggerType, "Create") {
				continue
			}
			return true
		}
	}
	return false
}

var errDeleteRowByRow = errors.New("dml: delete row by row")

// deleteWithFlowsFirst runs the before-delete interviews of all rows while the
// whole batch is still visible, then deletes the rows. A row can be refused by
// its interview, by the save of the writes the interviews hold, or by the delete
// after them. The attempt is then taken back and made again without the refused
// rows. Their flows do not run again: the attempt that refused a row gives its
// error. An atomic delete ends with the first attempt.
// NATIVE flow_refused_delete/org.tsv, flow_batch_visits/org.tsv deleteMany istest
// 50.0 62.0 67.0 68.0.
func (e *Engine) deleteWithFlowsFirst(rows []storage.Record, runs *SaveRuns, results []Result) {
	left := make([]int, len(rows))
	for i := range rows {
		left[i] = i
	}
	// Each stage can refuse rows: a flow, the save of its writes, the delete.
	for range 4 {
		refused := make(map[int]error)
		done := e.tryDelete(rows, left, runs, refused)
		if !done && len(refused) == 0 {
			break // The attempt cannot tell which row stood in the way.
		}
		for i, err := range refused {
			results[i] = resultFromError(rows[i].ID, err)
		}
		left = slices.DeleteFunc(left, func(i int) bool { return refused[i] != nil })
		if done || len(left) == 0 || e.Options.AtomicDelete {
			for _, i := range left {
				results[i] = Result{ID: rows[i].ID, Success: true}
			}
			return
		}
	}
	for _, i := range left {
		e.deleteEach(rows[i:i+1], runs, nil, results[i:i+1])
	}
}

// FlowCharges are the queries, aggregate queries, query rows, searches and
// statements of the Apex that an element starts.
type FlowCharges [5]int

const (
	flowChargeQueries    = 0
	flowChargeAggregates = 1
	flowChargeQueryRows  = 2
	flowChargeStatements = 4
)

// flowChargeKey names an element and, if its rows take several saves, which one.
type flowChargeKey struct {
	flowQueryKey
	save int
}

type flowChargeHost interface {
	// FlowChargeCounts points at the running counts of FlowCharges.
	FlowChargeCounts() [5]*int
}

// shareDeleteCharges makes the rows of a delete pay once for each element of
// their before-delete flows, also where refused rows split the list. Salesforce
// runs an element for all of them together (NATIVE flow_batch_visits/org.tsv
// deleteMany istest 50.0 62.0 67.0 68.0). The rows that an element saves always
// count. The result ends the sharing.
func (e *Engine) shareDeleteCharges(records []storage.Record) func() {
	if len(records) < 2 || e.FlowHost == nil || !hasActiveBeforeDeleteFlow(e.Org.Objects[records[0].Object].Definition) {
		return func() {}
	}
	previous, edits := e.sharedCharges, e.sharedEdits
	e.sharedCharges, e.sharedEdits = make(map[flowChargeKey]FlowCharges), &sharedEditLog{}
	return func() { e.sharedCharges, e.sharedEdits = previous, edits }
}

// shareElementSave tells which save of its element the rows belong to if the
// whole delete had run its flows together. Different edits of one target need a
// save each (NATIVE flow_save_order/org.tsv SaveOrderTest.repeated istest 50.0
// 62.0 67.0 68.0), and one more save than before opens a statement.
func (e *Engine) shareElementSave(op string, rows []storage.Record) int {
	if e.sharedCharges == nil || op != "update" || e.flowElement.path == "" {
		return 0
	}
	if e.sharedEdits == nil {
		e.sharedEdits = &sharedEditLog{}
	}
	save, last := e.sharedEdits.place(e.flowElement, rows)
	if save > last {
		delete(e.flowStatements, e.flowElement)
	}
	return save
}

// shareElementCharge begins an element that saves or calls Apex. What an earlier
// part of the delete paid for it is free before it runs, so the limit does not
// count it twice. The element's own query and statement are
// not in it.
func (e *Engine) shareElementCharge(element flowQueryKey, save int) func() {
	host, ok := e.FlowHost.(flowChargeHost)
	if !ok || element.path == "" || e.sharedCharges == nil {
		return func() {}
	}
	key := flowChargeKey{element, save}
	own := e.ownCharges
	paid := e.sharedCharges[key]
	counts := host.FlowChargeCounts()
	// Of the aggregate queries, those of flows have a count of their own. It must not
	// grow by more than the element pays.
	var ofFlows *int
	flowsBefore := 0
	if own, ok := e.FlowHost.(interface{ FlowAggregateCount() *int }); ok {
		ofFlows = own.FlowAggregateCount()
		flowsBefore = *ofFlows
	}
	var before FlowCharges
	for i, count := range counts {
		before[i] = *count
		*count -= paid[i]
	}
	return func() {
		for i, count := range counts {
			full := before[i] + e.ownCharges[i] - own[i]
			used := *count - (full - paid[i])
			*count = full + max(0, used-paid[i])
			paid[i] = max(paid[i], used)
		}
		if ofFlows != nil {
			added := max(0, *counts[flowChargeAggregates]-before[flowChargeAggregates])
			*ofFlows = min(*ofFlows, flowsBefore+added)
		}
		e.sharedCharges[key] = paid
	}
}

// flowsBeforeDeleteBatch reports rows whose flows before the delete can share a
// batch.
func (e *Engine) flowsBeforeDeleteBatch(rows []storage.Record) bool {
	// Apex saved before API 50 deletes row by row, as in v0.5.4. One row is a
	// batch too: a refused attempt charges nothing (NATIVE
	// flow_delete_parent_and_children/org.tsv fn_p_partial istest 50.0 62.0 67.0 68.0).
	if len(rows) == 0 || e.FlowDML == nil || e.EarlierRefusalsOnly {
		return false
	}
	name := rows[0].Object
	if !hasActiveBeforeDeleteFlow(e.Org.Objects[name].Definition) || strings.EqualFold(name, "FeedItem") || strings.EqualFold(name, "FeedComment") {
		return false
	}
	return !slices.ContainsFunc(rows, func(row storage.Record) bool { return row.Object != name })
}

// BatchesDeleteFlows reports rows whose flows before the delete can run together.
func (e *Engine) BatchesDeleteFlows(rows []storage.Record) bool {
	return e.flowsBeforeDeleteBatch(rows)
}

// RunDeleteFlows runs the flows before the delete of all rows for a host that has
// triggers on them, which come after the flows (NATIVE flow_refused_delete/org.tsv
// istest 50.0 62.0 67.0 68.0). The next delete with the same runs leaves the
// flows out. refused has a result for each row if one is refused. If the flows
// ended early, whole is false: the host takes them back, and makes the delete
// again without the refused rows. Without a refused row it cannot tell which one
// stood in the way, and leaves the flows to the delete.
func (e *Engine) RunDeleteFlows(rows []storage.Record, runs *SaveRuns) (refused []Result, whole bool) {
	e.touchSaveAttempt()
	e.syncOrgClock()
	defer e.shareDeleteCharges(rows)()
	all := make([]int, len(rows))
	for i := range rows {
		all[i] = i
	}
	errs := make(map[int]error)
	ctx := runs.deleteContext(e)
	whole = e.prepareDeleteFlows(rows, all, ctx, errs)
	if whole {
		runs.flowsDone = ctx.flowDone
	}
	if len(errs) == 0 {
		return nil, whole
	}
	refused = make([]Result, len(rows))
	for i, row := range rows {
		refused[i] = Result{ID: row.ID, Success: true}
		if err := errs[i]; err != nil {
			refused[i] = resultFromError(row.ID, err)
		}
	}
	return refused, whole
}

// RunMergeFlows runs the flows before a delete for the records that a merge takes
// away, before its triggers. Any refusal fails the whole merge, and the text of a
// Custom Error is lost. It returns that failure, if there is one. With whole false
// nobody knows which flow refused which record: the host takes the flows back and
// asks again with alone, which runs them record by record.
// NATIVE merge_delete_flows_text/org.tsv istest 62.0.
func (e *Engine) RunMergeFlows(rows []storage.Record, alone bool) (failure *Result, whole bool) {
	e.touchSaveAttempt()
	e.syncOrgClock()
	defer e.shareDeleteCharges(rows)()
	errs := make(map[int]error)
	ctx := new(SaveRuns).deleteContext(e)
	if alone {
		for i, row := range rows {
			_, stored, found := storage.LookupRecordByID(e.Org.Objects[row.Object].Records, row.ID)
			if !found || stored.System.IsDeleted {
				continue // The merge refuses it.
			}
			if err := e.applyBeforeDeleteFlowsWithReferences(row.Object, stored, ctx); err != nil {
				errs[i] = err
				break
			}
		}
	} else {
		all := make([]int, len(rows))
		for i := range rows {
			all[i] = i
		}
		if !e.prepareDeleteFlows(rows, all, ctx, errs) && len(errs) == 0 {
			return nil, false
		}
	}
	for i, row := range rows {
		err := errs[i]
		if err == nil {
			continue
		}
		var custom *flowCustomErrorFailure
		refused := resultFromError(row.ID, err)
		switch text := refused.Error; {
		case !errors.As(err, &custom):
			refused = failedResult(row.ID, text, "DELETE_FAILED", nil)
		case i == 0:
			refused = failedResult(row.ID, "Something went wrong. Tell your Salesforce admin that they can't use a Custom Error element in a flow that's triggered when a "+row.Object+" record is deleted.", "DELETE_FAILED", nil)
		default:
			refused = failedResult(row.ID, "Flow triggers have failed", "DELETE_FAILED", nil)
		}
		return &refused, true
	}
	return nil, true
}

// tryDelete deletes the rows at the places left with their flows, or none of
// them. refused gets the errors of the rows that stood in the way.
func (e *Engine) tryDelete(rows []storage.Record, left []int, runs *SaveRuns, refused map[int]error) (done bool) {
	publish := func(bool) {}
	if e.ChangeObserver != nil && e.ChangeCheckpoint == nil {
		publish = e.bufferChanges()
	}
	finish := e.beginDMLTransaction(e.IsolationJournal == nil, true)
	restoreHostEffects := func() {}
	if e.DeleteSideEffectCheckpoint != nil {
		restoreHostEffects = e.DeleteSideEffectCheckpoint()
	}
	end := func(bool) {}
	if e.BeginFlowAttempt != nil {
		end = e.BeginFlowAttempt()
	}
	outer := e.saveAttempt.Current(e.IsolationJournal)
	jobs := 0
	if outer != nil {
		jobs = outer.queueable
	}
	statements, queries, shared, edits := maps.Clone(e.flowStatements), maps.Clone(e.flowQueries), maps.Clone(e.sharedCharges), e.sharedEdits
	editsKept := edits.len()
	defer func() {
		var cause error
		if !done {
			cause = errDeleteRowByRow
			if outer.Open() {
				// The host refunds the jobs. A closing pass hands its count on.
				outer.queueable = jobs
			}
		}
		if err := finish(cause); err != nil {
			restoreHostEffects()
			// The rows run their flows again. Only that run counts.
			e.flowStatements, e.flowQueries, e.sharedCharges, e.sharedEdits = statements, queries, shared, edits
			edits.cut(editsKept)
		}
		end(done)
		publish(done)
	}()
	ctx := runs.deleteContext(e)
	if !e.prepareDeleteFlows(rows, left, ctx, refused) {
		return false
	}
	for _, i := range left {
		if refused[i] != nil {
			continue // A flow refused it, and the others go on.
		}
		if err := e.deleteOneWithContext(rows[i], ctx); err != nil {
			refused[i] = err
		}
	}
	return len(refused) == 0
}

// prepareDeleteFlows runs the direct rows' before-delete interviews and saves
// their held writes. Like the flows after a save, each flow finishes for all
// rows before the next one reads the store, and a row that one refuses takes no
// part in the next. It reports false if the attempt cannot go on. Cascades retain
// their own validation and flow callbacks.
func (e *Engine) prepareDeleteFlows(rows []storage.Record, left []int, ctx *deleteContext, refused map[int]error) bool {
	name := rows[0].Object
	object := e.Org.Objects[name]
	ctx.flowDone = make(map[storage.ID]bool, len(left))
	images := make([]storage.Record, 0, len(left))
	places := make([]int, 0, len(left)) // Of the images in the list.
	ids := make([]storage.ID, 0, len(left))
	for _, i := range left {
		id, stored, found := storage.LookupRecordByID(object.Records, rows[i].ID)
		if !found || stored.System.IsDeleted || stored.System.Locked && !e.canEditLockedRecord(name) || e.validateObjectID(object.Definition, rows[i]) != nil || ctx.flowDone[id] {
			continue // The delete below refuses it before its flows.
		}
		ctx.flowDone[id] = true
		images, places, ids = append(images, beforeDeleteImage(stored)), append(places, i), append(ids, id)
	}
	end, err := e.beginFlowDeleteRun(ids...)
	if err != nil {
		for _, i := range left {
			refused[i] = err
		}
		return false
	}
	defer end()
	outer, source := e.flowBatch, e.heldSource
	e.flowBatch = &flowWriteBatch{targets: &flowSaveCohort{recordTriggered: true}}
	defer func() { e.flowBatch, e.heldSource = outer, source }()
	if slices.ContainsFunc(object.Definition.FlowRules, func(rule storage.FlowRule) bool {
		return activeFlowForTrigger(rule, beforeDeleteFlowTrigger) && flowHasStep(rule, func(step storage.FlowStep) bool {
			return step.Kind == "recordUpdate" || updatesDeletedRecord(step.RecordUpdate)
		})
	}) {
		for _, image := range images {
			e.watchDeletedRecord(image)
		}
	}
	before := e.deleteReferenceTokens(ctx)
	stopped := make(map[int]bool) // Rows whose flow ended early at a refused write.
	for _, rule := range sortedFlowRules(object.Definition.FlowRules) {
		if !activeFlowForTrigger(rule, beforeDeleteFlowTrigger) {
			continue
		}
		var recursion error
		run := func(k int, yield func(struct{}) bool) error {
			if refused[places[k]] != nil && !stopped[places[k]] || recursion != nil {
				return nil
			}
			e.heldSource = images[k].ID
			e.readDeletedRecord(&images[k])
			ended := false
			if yield != nil {
				e.flowBatch.pause = func() bool {
					ended = !e.pauseDeleteFlow(yield)
					e.heldSource = images[k].ID
					return !ended
				}
				defer func() { e.flowBatch.pause = nil }()
			}
			err := e.applyTriggeredFlows(name, &images[k], beforeDeleteFlowTrigger, "before-delete", rule)
			if err == nil || ended {
				return nil
			}
			err = deleteFlowFault(rule, err)
			if refused[places[k]] == nil {
				refused[places[k]] = err
			}
			if flowDeleteRecursion(err) && e.Options.parentDeleteRun != nil {
				recursion = err
			}
			return nil
		}
		e.flowBatch.label = processFlowLabel(rule)
		err := e.runDeleteFlow(rule, len(images), run)
		if recursion != nil {
			// Inside the recursion no other row begins it again.
			for _, i := range left {
				refused[i] = recursion
			}
			return false
		}
		finished := err == nil
		if finished {
			err = e.SaveFlowTargets()
		}
		if err != nil {
			var failure *ProcessFailure
			if errors.As(err, &failure) {
				known := false
				for k := range images {
					if row, own := failure.RowResults[images[k].ID]; failure.Failed[images[k].ID] {
						if !own {
							row = failure.Result
						}
						known = true
						if refused[places[k]] == nil {
							refused[places[k]] = dmlError{code: row.StatusCode, fields: row.Fields, message: row.Error}
							// The flow ends here for all rows. The later flows run for
							// all of them, also for the refused ones (NATIVE
							// delete_flow_order/org.tsv FoSelfTest.*_upd_* istest 50.0
							// 62.0 67.0 68.0).
							stopped[places[k]] = !finished
						}
					}
				}
				if !known {
					return false
				}
				if !finished {
					e.flowBatch = &flowWriteBatch{targets: &flowSaveCohort{recordTriggered: true}, deleted: e.flowBatch.deleted}
				}
				// The attempt goes on with the other rows (NATIVE
				// flow_refused_delete_writes/org.tsv own_bad_partial
				// istest 50.0 62.0 67.0 68.0).
				continue
			}
			clear(refused)
			return false
		}
	}
	// The deletes below check their references against what the flows stored.
	e.refreshChangedReferences(ctx, before)
	return true
}
