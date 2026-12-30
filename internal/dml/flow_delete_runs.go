package dml

import (
	"errors"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowDeleteRun is a delete whose before-delete flows run now. A flow can delete
// another record, whose flow deletes the first one again, which is not marked
// deleted yet. Runs reach through the saves that flows make (Options).
type flowDeleteRun struct {
	outer *flowDeleteRun
	depth int
	ids   []storage.ID
}

const (
	maxFlowDeleteDepth = 100
	// One record's flows can run again inside themselves this often, as the
	// flows after a save.
	maxFlowDeleteReentry = 8

	flowDeleteRecursionText = "dml: flow record delete recursion limit exceeded"
)

// beginFlowDeleteRun reports an error if the flows of the records are part of a
// recursion without end. The result ends the run.
func (e *Engine) beginFlowDeleteRun(ids ...storage.ID) (func(), error) {
	outer := e.deleteRun
	if outer == nil {
		outer = e.Options.parentDeleteRun
	}
	run := &flowDeleteRun{outer: outer, depth: 1, ids: ids}
	if outer != nil {
		run.depth = outer.depth + 1
	}
	again := 0
	for r := outer; r != nil; r = r.outer {
		if r.holds(ids) {
			again++
		}
	}
	if run.depth > maxFlowDeleteDepth || again >= maxFlowDeleteReentry {
		return nil, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, flowDeleteRecursionText)
	}
	// A nested delete has its own interviews, even for the same Id.
	previous, saves := e.deleteRun, e.flowSaves
	e.deleteRun, e.flowSaves = run, nil
	return func() { e.deleteRun, e.flowSaves = previous, saves }, nil
}

func (r *flowDeleteRun) holds(ids []storage.ID) bool {
	for _, id := range ids {
		for _, own := range r.ids {
			if storage.IDsEqual(own, id) {
				return true
			}
		}
	}
	return false
}

// runDeleteFlow runs one flow before the delete for the rows. An action is called
// once for all interviews that reach it, also with more than 200 rows and for a row
// that the flow refuses afterwards. Only the records that it writes go in parts. A
// flow without an action or a fault path holds its writes and needs no rounds.
//
// NATIVE flow_refused_delete_effects/org.tsv action_mid calls=n3,n2 and
// delete-flow-order FoBigTest.act_201_none_partial istest 50.0 62.0 67.0 68.0.
func (e *Engine) runDeleteFlow(rule storage.FlowRule, rows int, run func(int, func(struct{}) bool) error) error {
	if (e.FlowActionBatchInvoker == nil || !flowHasGroupedAction(rule)) && !flowHasFaultWrite(rule) {
		for k := range rows {
			if err := run(k, nil); err != nil {
				return err
			}
		}
		return nil
	}
	element, creates := e.flowElement, e.heldCreates
	e.flowBatch.deleteRounds = true
	defer func() { e.flowElement, e.heldCreates, e.flowBatch.deleteRounds = element, creates, false }()
	return runFlowRounds(rows, run, e.finishFlowRound, func(k int) bool { return e.flowBatch.faulted[e.deleteRun.ids[k]] })
}

// pauseDeleteFlow lets the interviews of the other rows run. Unlike flowPause it
// has no source and depth to release: a flow before a delete does not count as one
// after a save.
func (e *Engine) pauseDeleteFlow(yield func(struct{}) bool) bool {
	version, rule, names := e.activeFlowAPIVersion, e.flowCreateRule, e.flowCreateNames
	frame, flow := e.flowBatch.frame, e.flowBatch.flow
	e.flowBatch.frame, e.flowBatch.flow = nil, ""
	e.activeFlowAPIVersion, e.flowCreateRule, e.flowCreateNames = "", nil, nil
	resume := yield(struct{}{})
	e.activeFlowAPIVersion, e.flowCreateRule, e.flowCreateNames = version, rule, names
	e.flowBatch.frame, e.flowBatch.flow = frame, flow
	return resume
}

func flowHasGroupedAction(rule storage.FlowRule) bool {
	return flowHasStep(rule, func(step storage.FlowStep) bool {
		return step.Kind == "action" && groupFlowAction(step.Action)
	})
}

func flowHasFaultWrite(rule storage.FlowRule) bool {
	return flowHasStep(rule, func(step storage.FlowStep) bool {
		return flowStepWrites(step) && flowStepHasFaultPath(step)
	})
}

func flowHasStep(rule storage.FlowRule, is func(storage.FlowStep) bool) bool {
	none := func(step storage.FlowStep, _ bool) bool { return !is(step) }
	if !flowStepsSatisfyWithLoopBodies(rule.Steps, rule.StepTargets, none, true) {
		return true
	}
	for _, branch := range rule.Branches {
		if !flowStepsSatisfyWithLoopBodies(branch.Steps, rule.StepTargets, none, true) {
			return true
		}
	}
	return false
}

// flowDeleteRecursion also knows the error after the host has turned it into a
// row's result.
func flowDeleteRecursion(err error) bool {
	return strings.Contains(err.Error(), flowDeleteRecursionText)
}

// deleteFlowFault words the failed element of a flow before a delete as that of a
// flow after a save (NATIVE flow_refused_delete_writes/org.tsv istest 50.0 62.0
// 67.0 68.0). A recursion keeps its error, which ends all runs around it.
func deleteFlowFault(rule storage.FlowRule, err error) error {
	if flowDeleteRecursion(err) {
		return err
	}
	var fault *flowElementFault
	if errors.As(err, &fault) {
		if cause, ok := fault.validationText(rule); ok {
			return cause
		}
	}
	rule.TriggerType = "RecordAfterSave"
	return flowCoreRecordTriggerError(rule, err)
}

// validationText is the unhandled error of an element whose record a validation
// rule or addError refused.
func (f *flowElementFault) validationText(rule storage.FlowRule) (error, bool) {
	cause, verb := f.refused, f.refusedVerb
	if f.triggerAddError {
		cause, verb = dmlError{code: f.code, message: f.text}, f.verb
	}
	if verb == "" || cause.code != "FIELD_CUSTOM_VALIDATION_EXCEPTION" {
		return nil, false
	}
	return dmlErrorf(cause.code, nil, "%s", processFailureMessage(rule, "CANNOT_EXECUTE_FLOW_TRIGGER: This error occurred when the flow tried to "+verb+
		" records: "+cause.code+": "+cause.message+". You can look up ExceptionCode values in the SOAP API Developer Guide.")), true
}

// deleteFlowRows deletes the records of one element without an Apex host. If one
// is refused, none of them is deleted, also if a fault path goes on.
func (e *Engine) deleteFlowRows(rows []storage.Record) (failed int, err error) {
	if len(rows) == 1 {
		return 0, e.deleteOne(rows[0])
	}
	var publish func(bool)
	if e.ChangeObserver != nil && e.ChangeCheckpoint == nil {
		publish = e.bufferChanges()
	}
	finish := e.beginDMLTransaction(e.IsolationJournal == nil, true)
	var restoreEffects func()
	if e.DeleteSideEffectCheckpoint != nil {
		restoreEffects = e.DeleteSideEffectCheckpoint()
	}
	for i, row := range rows {
		if err = e.deleteOne(row); err != nil {
			failed = i
			break
		}
	}
	err = finish(err)
	if err != nil && restoreEffects != nil {
		restoreEffects()
	}
	if publish != nil {
		publish(err == nil)
	}
	return failed, err
}

const flowSameRecordText = "Two or more items in this collection have the same ID value. Make sure each ID only appears once."

// flowSameRecordTwice fails an element whose collection holds a record twice,
// before it saves or deletes anything. NATIVE flow_same_record_twice/org.tsv
// istest 50.0 62.0 67.0 68.0. For Apex saved before API 50 a delete takes the
// record once and an update keeps its error, as in v0.5.4.
func (e *Engine) flowSameRecordTwice(frame *flowFrame, verb, name string, rows []storage.Record) error {
	if len(rows) < 2 || e.EarlierRefusalsOnly {
		return nil
	}
	seen := make(map[storage.ID]bool, len(rows))
	for _, row := range rows {
		id, ok := frame.flowRecordID(row)
		if !ok || id == "" {
			continue
		}
		key := storage.IDIdentityKey(id)
		if seen[key] {
			return &flowElementFault{
				err:     dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record %s %s failed: %s", verb, name, flowSameRecordText),
				message: flowSameRecordText, verb: verb, text: flowSameRecordText, generic: true, inTest: e.flowFaultInTest(), current: e.flowFaultCurrentAPI(),
			}
		}
		seen[key] = true
	}
	return nil
}
