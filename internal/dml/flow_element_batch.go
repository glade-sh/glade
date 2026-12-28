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

func (e *Engine) chargeFlowQuery(frame *flowFrame, kind, name string) error {
	// An interview that Apex starts counts no query, as in v0.5.4: a flow over
	// the limit fails there with a catchable FlowException, which Glade does
	// not raise (flow_lookup_null_assignment/shapes/org.tsv).
	if e.FlowHost == nil || frame != nil && frame.autolaunched {
		return nil
	}
	if frame != nil && frame.savePath != "" {
		key := flowQueryKey{frame.savePath, kind, name}
		if e.flowQueries[key] {
			return nil
		}
		if e.flowQueries == nil {
			e.flowQueries = make(map[flowQueryKey]bool)
		}
		e.flowQueries[key] = true
	}
	return e.FlowHost.ChargeFlowQuery()
}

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
	if len(def.FlowRules) == 0 || len(def.FlowRules) == 1 && !flowNeedsRounds(def.FlowRules[0]) {
		return false, nil
	}
	var rules []storage.FlowRule
	for _, r := range sortedFlowRules(def.FlowRules) {
		if !flowRuleIsProcess(r) && activeFlowForTrigger(r, "RecordAfterSave") {
			rules = append(rules, r)
		}
	}
	if len(rules) == 0 || len(rules) == 1 && len(def.FlowRules) > 1 && !flowNeedsRounds(rules[0]) {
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
			return err
		}
		if flowNeedsRounds(rules[j]) {
			if err := runFlowRounds(len(ids), run, e.finishFlowRound); err != nil {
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
// after them, and a refused row keeps nothing of its flows. So the attempt is
// taken back and split at the refused rows. Each of them is deleted at its own
// place in the list, as the rows after it can be what refuses it, and the rows
// between them stay together for the triggers on the flows' writes.
//
// The interviews of a batch without a refusal all see the batch undeleted.
// NATIVE flow_batch_visits/org.tsv deleteMany istest 50.0 62.0 67.0 68.0.
func (e *Engine) deleteWithFlowsFirst(rows []storage.Record, runs *SaveRuns, results []Result) {
	refused := make(map[int]bool)
	if len(rows) > 1 && e.tryDelete(rows, runs, refused) {
		for i, row := range rows {
			results[i] = Result{ID: row.ID, Success: true}
		}
		return
	}
	if len(refused) == 0 {
		e.deleteEach(rows, runs, nil, results)
		return
	}
	start := 0
	for i := range rows {
		if !refused[i] {
			continue
		}
		if start < i {
			e.deleteWithFlowsFirst(rows[start:i], runs, results[start:i])
		}
		e.deleteEach(rows[i:i+1], runs, nil, results[i:i+1])
		start = i + 1
	}
	if start < len(rows) {
		e.deleteWithFlowsFirst(rows[start:], runs, results[start:])
	}
}

// flowsBeforeDeleteBatch reports rows whose flows before the delete can share a
// batch.
func (e *Engine) flowsBeforeDeleteBatch(rows []storage.Record) bool {
	if len(rows) < 2 || e.FlowDML == nil {
		return false
	}
	name := rows[0].Object
	if !hasActiveBeforeDeleteFlow(e.Org.Objects[name].Definition) || strings.EqualFold(name, "FeedItem") || strings.EqualFold(name, "FeedComment") {
		return false
	}
	return !slices.ContainsFunc(rows, func(row storage.Record) bool { return row.Object != name })
}

// tryDelete deletes the rows with their flows, or none of them. refused gets
// the rows that stood in the way.
func (e *Engine) tryDelete(rows []storage.Record, runs *SaveRuns, refused map[int]bool) (done bool) {
	publish := func(bool) {}
	if e.ChangeObserver != nil && e.ChangeCheckpoint == nil {
		publish = e.bufferChanges()
	}
	finish := e.beginDMLTransaction(e.IsolationJournal == nil, true)
	restoreHostEffects := func() {}
	if e.DeleteSideEffectCheckpoint != nil {
		restoreHostEffects = e.DeleteSideEffectCheckpoint()
	}
	end, stands := func(bool) {}, func() bool { return true }
	if e.BeginFlowAttempt != nil {
		end, stands = e.BeginFlowAttempt()
	}
	outer := e.saveAttempt.Current(e.IsolationJournal)
	jobs := 0
	if outer != nil {
		jobs = outer.queueable
	}
	statements, queries := maps.Clone(e.flowStatements), maps.Clone(e.flowQueries)
	defer func() {
		var cause error
		if !stands() {
			done = false
			clear(refused)
		}
		if !done {
			cause = errDeleteRowByRow
		}
		if err := finish(cause); err != nil {
			restoreHostEffects()
			// The rows run their flows again. Only that run counts.
			e.flowStatements, e.flowQueries = statements, queries
			if outer.Open() {
				outer.queueable = jobs
			}
		}
		end(done)
		publish(done)
	}()
	ctx := runs.deleteContext(e)
	if !e.prepareDeleteFlows(rows, ctx, refused) {
		return false
	}
	for i, row := range rows {
		if e.deleteOneWithContext(row, ctx) != nil {
			refused[i] = true
		}
	}
	return len(refused) == 0
}

// prepareDeleteFlows runs the direct rows' before-delete interviews and saves
// their held writes. Like the flows after a save, each flow finishes for all
// rows before the next one reads the store. It reports false if a row cannot go
// or an interview fails. Cascades retain their own validation and flow callbacks.
func (e *Engine) prepareDeleteFlows(rows []storage.Record, ctx *deleteContext, refused map[int]bool) bool {
	name := rows[0].Object
	object := e.Org.Objects[name]
	ctx.flowDone = make(map[storage.ID]bool, len(rows))
	images := make([]storage.Record, len(rows))
	for i, row := range rows {
		id, stored, found := storage.LookupRecordByID(object.Records, row.ID)
		if !found || stored.System.IsDeleted || stored.System.Locked && !e.canEditLockedRecord(name) || e.validateObjectID(object.Definition, row) != nil || ctx.flowDone[id] ||
			e.validateDeleteTarget(name, id, id, map[string]bool{name + ":" + string(id): true}, ctx, nil) != nil {
			refused[i] = true
			continue
		}
		ctx.flowDone[id] = true
		images[i] = beforeDeleteImage(stored)
	}
	if len(refused) != 0 {
		return false
	}
	outer, source := e.flowBatch, e.heldSource
	e.flowBatch = &flowWriteBatch{targets: &flowSaveCohort{recordTriggered: true}}
	defer func() { e.flowBatch, e.heldSource = outer, source }()
	before := e.deleteReferenceTokens(ctx)
	for _, rule := range sortedFlowRules(object.Definition.FlowRules) {
		if !activeFlowForTrigger(rule, beforeDeleteFlowTrigger) {
			continue
		}
		for i := range images {
			e.heldSource = images[i].ID
			if e.applyTriggeredFlows(name, &images[i], beforeDeleteFlowTrigger, "before-delete", rule) != nil {
				refused[i] = true
			}
		}
		if len(refused) != 0 {
			return false
		}
		if err := e.SaveFlowTargets(); err != nil {
			var failure *ProcessFailure
			if errors.As(err, &failure) {
				for i := range images {
					if failure.Failed[images[i].ID] {
						refused[i] = true
					}
				}
			}
			return false
		}
	}
	// The deletes below check their references against what the flows stored.
	e.refreshChangedReferences(ctx, before)
	return true
}
