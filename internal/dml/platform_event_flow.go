package dml

import (
	"errors"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// ApplyPlatformEventFlows runs subscribers on delivered event payloads, which
// are transient records rather than rows inserted into object storage.
func (e *Engine) ApplyPlatformEventFlows(records []storage.Record) error {
	if e == nil || e.Org == nil {
		return nil
	}
	// Each delivery group runs on its own engine. Keep the identities this one
	// issued, or the next group reissues them (native PE08G has two groups).
	defer func() { e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences) }()
	for len(records) > 0 {
		objectName, ok := storage.ResolveObjectName(*e.Org, records[0].Object)
		if !ok {
			records = records[1:]
			continue
		}
		n := 1
		for n < len(records) && strings.EqualFold(records[n].Object, records[0].Object) {
			n++
		}
		delivery := records[:n]
		records = records[n:]
		definition := e.Org.Objects[objectName].Definition
		behavior := definition.Metadata["publishBehavior"]
		if !strings.EqualFold(behavior, "PublishAfterCommit") && !strings.EqualFold(behavior, "PublishImmediately") {
			continue
		}
		// Finish each subscriber's writes before the next one looks up records.
		for _, rule := range sortedFlowRules(definition.FlowRules) {
			if !rule.Active || !strings.EqualFold(strings.TrimSpace(rule.TriggerType), "PlatformEvent") {
				continue
			}
			if err := e.applyPlatformEventFlowEffects(objectName, definition, rule, delivery); err != nil {
				return err
			}
		}
	}
	return nil
}

// A delivery can share terminal writes that have no consumer or fault
// connector. Earlier saves, actions and fault branches need the interview's
// own rollback point. Collections keep their atomicity and chunk boundaries.
func flowEventTerminalSave(steps []storage.FlowStep, targets map[string][]storage.FlowStep, templates map[string]string) bool {
	save := ""
	safe := flowStepsSatisfy(steps, targets, func(step storage.FlowStep, root bool) bool {
		if !root || len(step.FaultBranch) != 0 || step.FaultTarget != "" {
			return false
		}
		if save != "" {
			return save != "recordCreate" && flowFrameOnlyAssignment(step, templates)
		}
		switch step.Kind {
		case "assignment", "recordLookup":
		case "recordCreate", "recordUpdate", "recordDelete":
			save = step.Kind
		default:
			return false
		}
		return true
	})
	return safe && save != ""
}

func (e *Engine) applyPlatformEventFlowEffects(objectName string, definition storage.ObjectDefinition, rule storage.FlowRule, delivery []storage.Record) error {
	for len(delivery) > 0 {
		batch, err := e.prepareEventFlowAction(objectName, definition, rule, delivery)
		if err != nil {
			return err
		}
		if err := e.runEventFlowPass(objectName, definition, rule, delivery, &batch); err != nil {
			return err
		}
		if batch.rollback == nil || len(batch.survivors) == len(batch.frames) {
			return nil
		}
		// A later unhandled fault undoes the shared call too. Retry only
		// the interviews that finished (flow_batch_faults firstFault, lastFault).
		if err := batch.rollback(); err != nil {
			return err
		}
		delivery = batch.survivors
	}
	return nil
}

type eventFlowActionBatch struct {
	frames    map[int]*flowFrame
	rollback  func() error
	survivors []storage.Record
}

func (e *Engine) runEventFlowPass(objectName string, definition storage.ObjectDefinition, rule storage.FlowRule, delivery []storage.Record, batch *eventFlowActionBatch) error {
	var cohort *flowSaveCohort
	if len(delivery) > 1 && e.FlowDML != nil {
		cohort = &flowSaveCohort{independent: true}
	}
	for i, payload := range delivery {
		record := payload.Clone()
		record.Object = objectName
		matches, modeled := e.evaluateFlowRule(rule, record, definition)
		e.traceAutomation("apex.flow.rule", map[string]any{
			"flow": rule.Name, "object": objectName, "record": string(record.ID),
			"matched": modeled && matches, "modeled": modeled,
		})
		if !modeled || !matches {
			continue
		}
		steps, updates, actions, lookups, creates := rule.Steps, rule.FieldUpdates, rule.Actions, rule.RecordLookups, rule.RecordCreates
		if len(rule.Branches) > 0 {
			branch, matched, branchErr := e.selectFlowBranch(rule, record, definition)
			if branchErr != nil {
				return branchErr
			}
			e.traceAutomation("apex.flow.decision", map[string]any{
				"flow": rule.Name, "object": objectName, "record": string(record.ID),
				"branch": branch.Name, "default": branch.Default, "matched": matched,
			})
			if !matched {
				continue
			}
			steps, updates, actions, creates = branch.Steps, branch.FieldUpdates, branch.Actions, branch.RecordCreates
			lookups = append(append([]storage.FlowRecordLookup(nil), lookups...), branch.RecordLookups...)
		}
		if !flowTriggeredStepsSafe(rule, steps, "platform-event") {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: platform-event flow %s contains unsupported side-effect steps", rule.Name)
		}
		// Event payloads are transient. Execute the ordinary side effects without
		// writing the interview's $Record back into object storage.
		if err := e.runPlatformEventInterview(rule.Name, func() error {
			if cohort != nil && flowEventTerminalSave(steps, rule.StepTargets, rule.TextTemplates) {
				host := e.FlowDML
				defer func() { e.FlowDML = host }()
				e.FlowDML = func(op string, rows []storage.Record, options Options) ([]Result, error) {
					if len(rows) != 1 {
						return host(op, rows, options)
					}
					cohort.add(op, rule.Name, record.ID, rows, false)
					return nil, nil
				}
			}
			if frame := batch.frames[i]; frame != nil {
				_, err := e.applyFlowStepsWithFrame(rule.Name, objectName, &record, definition, steps, frame)
				if err == nil && batch.rollback != nil {
					batch.survivors = append(batch.survivors, payload)
				}
				return err
			}
			_, err := e.applyFlowEffects(rule.Name, objectName, &record, definition, steps, updates, actions, lookups, creates, rule.TextTemplates, rule.Variables)
			return err
		}); err != nil {
			return err
		}
	}
	if cohort != nil {
		return cohort.save(e)
	}
	return nil
}

// prepareEventFlowAction calls the Apex action that starts an event flow once
// for the interviews of a delivery, as for a record save (NATIVE
// flow-event-statics/org.tsv apexPair istest 50.0 62.0 67.0 68.0).
// NATIVE flow_batch_faults/org.tsv:2-5 istest 50.0 62.0 67.0 68.0.
// A thrown action leaves its fault in every frame. Only a successful
// action can have shared writes to undo after a later step fails.
func (e *Engine) prepareEventFlowAction(objectName string, definition storage.ObjectDefinition, rule storage.FlowRule, delivery []storage.Record) (eventFlowActionBatch, error) {
	if len(delivery) < 2 || len(delivery) > FlowSaveBatchSize || len(rule.Branches) != 0 ||
		e.FlowActionBatchInvoker == nil || e.BeginPlatformEventInterview == nil ||
		!flowTriggeredStepsSafe(rule, rule.Steps, "platform-event") {
		return eventFlowActionBatch{}, nil
	}
	action, supported := flowActionBatchEntry(rule)
	if !supported {
		return eventFlowActionBatch{}, nil
	}
	frames := make(map[int]*flowFrame)
	requests := make([]FlowActionRequest, 0, len(delivery))
	for i, payload := range delivery {
		record := payload.Clone()
		record.Object = objectName
		if matches, modeled := e.evaluateFlowRule(rule, record, definition); !modeled || !matches {
			continue
		}
		frame := e.newFlowStepFrame(rule.Name, &record, definition, rule.Steps, rule.TextTemplates, rule.Variables)
		prepared := &flowPreparedAction{name: flowFrameKey(action.Name)}
		frame.preparedAction = prepared
		context := e.flowActionContextFromFrame(frame)
		context.Output = func(value storage.Value) {
			prepared.output, prepared.hasOutput = value.Clone(), true
		}
		context.OutputFields = func(fields map[string]storage.Value) { prepared.fields, prepared.hasFields = fields, true }
		frames[i] = frame
		requests = append(requests, FlowActionRequest{Record: record.Clone(), Context: context})
	}
	if len(requests) < 2 {
		return eventFlowActionBatch{}, nil
	}
	rollback := e.BeginPlatformEventInterview()
	if rollback == nil {
		return eventFlowActionBatch{}, nil
	}
	previous := e.platformEventInterview
	e.platformEventInterview = true
	defer func() { e.platformEventInterview = previous }()
	if err := e.shareIDSequences(func() error { return e.FlowActionBatchInvoker(action, requests) }); err != nil {
		if rbErr := rollback(); rbErr != nil {
			return eventFlowActionBatch{}, rbErr
		}
		rollback = nil
		for _, frame := range frames {
			frame.preparedAction.err = err
		}
	}
	return eventFlowActionBatch{frames: frames, rollback: rollback}, nil
}

// runPlatformEventInterview runs one interview as its own transaction. Native
// rows (platform_event_flow_elements/extended PE06C, PE06D, PE06F; APIs 62.0 and
// 67.0, anonymous, deliver and stopTest routes): a fault that no fault
// connector handles rolls back everything the interview wrote, and neither the
// publisher nor the delivery call sees an error. Event records the interview
// creates publish only when it finishes (PE09A to PE09D).
func (e *Engine) runPlatformEventInterview(flowName string, run func() error) error {
	previousActive, previousPending := e.platformEventInterview, e.pendingInterviewEvents
	e.platformEventInterview, e.pendingInterviewEvents = true, nil
	defer func() { e.platformEventInterview, e.pendingInterviewEvents = previousActive, previousPending }()
	var rollback func() error
	if e.BeginPlatformEventInterview != nil {
		rollback = e.BeginPlatformEventInterview()
	}
	err := run()
	if err != nil {
		var fault *flowElementFault
		if rollback == nil || !errors.As(err, &fault) {
			return err
		}
		if rbErr := rollback(); rbErr != nil {
			return rbErr
		}
		e.traceAutomation("apex.flow.unhandled_fault", map[string]any{"flow": flowName, "error": err.Error()})
		return e.publishSurvivingInterviewEvents()
	}
	if events := e.pendingInterviewEvents; len(events) > 0 && e.PlatformEventPublisher != nil {
		e.pendingInterviewEvents = nil
		return e.PlatformEventPublisher(events)
	}
	return nil
}

// publishSurvivingInterviewEvents publishes the events a faulted interview
// created before it failed. Native E16 and E17 (APIs 62.0 and 67.0): an event
// does not roll back with the interview's records. A test run delivers every
// such event at the next deliver(); an anonymous run keeps only the
// publish-immediately events and drops the publish-after-commit ones.
func (e *Engine) publishSurvivingInterviewEvents() error {
	events := e.pendingInterviewEvents
	e.pendingInterviewEvents = nil
	if len(events) == 0 || e.PlatformEventPublisher == nil || e.Org == nil {
		return nil
	}
	var survivors []storage.Record
	for _, record := range events {
		behavior := e.Org.Objects[record.Object].Definition.Metadata["publishBehavior"]
		if e.flowFaultInTest() || strings.EqualFold(behavior, "PublishImmediately") {
			survivors = append(survivors, record)
		}
	}
	if len(survivors) == 0 {
		return nil
	}
	return e.PlatformEventPublisher(survivors)
}

// flowElementFault marks the failure of an element that a fault connector can
// catch: an Apex action that threw, or a Create Records that the save rejected.
// message is the $Flow.FaultMessage text.
type flowElementFault struct {
	err     error
	message string
	// verb, code and text name the failed Create, Update, Delete or Get Records
	// element when a fault text was captured; flowUnhandledDetail renders them
	// for a fault that no connector catches.
	verb, code, text string
	// inTest records that the element failed inside a test run. current marks
	// API 67.0 or later, which words an unhandled fault with the fault message
	// (native rows at 62.0 and 67.0; 63.0 to 66.0 are uncaptured).
	inTest, current bool
	// triggerException marks a Create Records element whose record's
	// trigger threw.
	triggerException bool
	triggerAddError  bool
	// notification marks a Send Custom Notification with inputs that are not valid.
	notification bool
	// generic marks a fault whose unhandled form names no element.
	generic bool
	// shared marks a fault of one operation for all the interviews of a save:
	// a partial save cannot retry the other rows.
	shared       bool
	participants []FlowActionRequest
	// rowTexts are the texts of the participants that failed for different reasons.
	rowTexts map[storage.ID]string
	// refused is the row error behind a fault without a captured text.
	refused     dmlError
	refusedVerb string
}

func (f *flowElementFault) Error() string { return f.err.Error() }
func (f *flowElementFault) Unwrap() error { return f.err }

// flowFaultMessage returns the $Flow.FaultMessage text of a failed element.
func flowFaultMessage(err error) string {
	var fault *flowElementFault
	if errors.As(err, &fault) && fault.message != "" {
		return fault.message
	}
	return err.Error()
}

// publishFlowEvent publishes an event record that a Create Records element
// created. An event-triggered interview holds it until the interview finishes
// (native PE09A to PE09D). Any other flow publishes it where the element runs,
// and a later fault in that flow does not take it back (native R16 and R18,
// APIs 62.0 and 67.0). It reports false for a record that is not an
// event.
func (e *Engine) publishFlowEvent(objectName string, record storage.Record) (bool, error) {
	if e.PlatformEventPublisher == nil || e.Org == nil {
		return false, nil
	}
	behavior := e.Org.Objects[objectName].Definition.Metadata["publishBehavior"]
	if !strings.EqualFold(behavior, "PublishAfterCommit") && !strings.EqualFold(behavior, "PublishImmediately") {
		return false, nil
	}
	if !e.platformEventInterview {
		if e.PlatformEventDirectPublisher == nil {
			return false, nil
		}
		return true, e.PlatformEventDirectPublisher([]storage.Record{record.Clone()})
	}
	e.pendingInterviewEvents = append(e.pendingInterviewEvents, record.Clone())
	return true, nil
}

func flowTriggeredStepsSafe(rule storage.FlowRule, steps []storage.FlowStep, label string) bool {
	if label != "platform-event" {
		if label == "before-save" && !flowBeforeSaveAssignedRecordLoopsSafe(rule, steps) {
			return false
		}
		return flowCoreTriggeredStepsSafe(rule, steps, label)
	}
	if len(steps) == 0 {
		return false
	}
	return flowStepsSatisfyWithLoopBodies(steps, rule.StepTargets, func(step storage.FlowStep, _ bool) bool {
		switch step.Kind {
		case "recordLookup", "assignment", "recordUpdate", "recordCreate", "recordDelete", "decision", "loop":
			return true
		case "action":
			return strings.EqualFold(step.Action.ActionType, "apex") || strings.EqualFold(step.Action.ActionType, "chatterPost")
		default:
			return false
		}
	}, true)
}

// flowActionError reports a failed Apex action. Inside an event-triggered
// interview a thrown exception is a fault the interview can handle or die on.
func (e *Engine) flowActionError(name string, err error) error {
	if unread := flowActionUnreadOf(err); unread != nil {
		return unread
	}
	if e.FlowFaultDetail == nil {
		return flowActionFailure(name, err)
	}
	var marked interviewStartApexFault
	if errors.As(err, &marked) && marked.InterviewStartApexFault() {
		if detail := e.FlowFaultDetail(err); detail != "" {
			return &flowInterviewApexFault{err: flowActionFailure(name, err), detail: unhandledFlowActionText(detail)}
		}
	}
	if e.startedByApex && e.recordTriggeredFlow == 0 && !e.platformEventInterview {
		// NATIVE flow_action_answers/org.tsv 4.Aq4_* and 4.anon_boom_nofault.
		// The fault connector receives the same final newline as getMessage().
		if detail := e.FlowFaultDetail(err); detail != "" {
			message := unhandledFlowActionText(detail)
			if !e.flowFaultInTest() {
				return &flowInterviewApexFault{err: flowActionFailure(name, err), detail: " An unhandled fault has occurred in this flow  " + flowUnhandledGeneric}
			}
			return &flowInterviewApexFault{err: flowActionFailureWithDetail(name, err, message), detail: message}
		}
	}
	if !e.platformEventInterview {
		var input *FlowActionInputError
		if errors.As(err, &input) && e.recordTriggeredFlow > 0 {
			return &flowElementFault{err: flowActionFailureError(name, err), message: unhandledFlowActionText(input.faultText()), verb: flowApexActionVerb, code: "CANNOT_EXECUTE_FLOW_TRIGGER", text: input.faultText(), inTest: e.flowFaultInTest()}
		}
		if detail := e.FlowFaultDetail(err); detail != "" && e.recordTriggeredFlow > 0 {
			// The text stays out of $Flow.FaultMessage, which keeps its earlier
			// wording; only the unhandled form reports it.
			code, message := "APEX_FAILED", ""
			inTest := e.flowFaultInTest()
			var refusal *FlowActionRefusal
			var rowTexts map[storage.ID]string
			if errors.As(err, &refusal) {
				code, message, rowTexts = refusal.Code, unhandledFlowActionText(detail), refusal.Records
			} else if inTest {
				toolingVersion := ""
				if e.Org != nil {
					toolingVersion = e.Org.TestToolingAPIVersion()
				}
				switch {
				case toolingVersion == "50.0":
					code = "CANNOT_EXECUTE_FLOW_TRIGGER"
				case toolingVersion == "" && (apexversion.Range{Since: 50, Until: 51}).Allows(e.SourceAPIVersion):
					code = "UNKNOWN_EXCEPTION"
				}
			}
			return &flowElementFault{err: flowActionFailureError(name, err), message: message, verb: flowApexActionVerb, code: code, text: detail, inTest: inTest, rowTexts: rowTexts}
		}
		return flowActionFailure(name, err)
	}
	return flowActionFailureWithDetail(name, err, e.FlowFaultDetail(err))
}

// shareIDSequences lets an Apex action and this engine issue identities from
// one sequence while an event-triggered interview runs: the action inserts
// through its own engine (native PE06I inserts after the interview's own
// Create Records element, APIs 62.0 and 67.0).
func (e *Engine) shareIDSequences(invoke func() error) error {
	if !e.platformEventInterview || e.Org == nil {
		return invoke()
	}
	e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences)
	err := invoke()
	e.IDs.Sequences = maxSequences(e.IDs.Sequences, e.Org.IDSequences)
	return err
}
