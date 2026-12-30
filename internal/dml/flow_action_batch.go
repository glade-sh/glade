package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// ApplyFlowActionBatch handles the action-first Create interviews captured by
// flow_followups AO04 and AO07-AO14. Other graphs retain ordinary automation.
// Admission is read-only: a false result has consumed no creation events and
// has invoked neither Apex nor the completion callback.
func (e *Engine) ApplyFlowActionBatch(records []storage.Record, after func(int, AutomationResult) error, afterBatch ...func([]AutomationResult, storage.FlowRule) error) (bool, error) {
	if e == nil || e.Org == nil || e.FlowActionBatchInvoker == nil || len(records) < 2 || len(records) > 200 || e.Options.AssignmentRule != nil {
		return false, nil
	}
	objectName, exists := storage.ResolveObjectName(*e.Org, records[0].Object)
	if !exists {
		return false, nil
	}
	object := e.Org.Objects[objectName]
	definition := object.Definition
	for _, workflow := range definition.WorkflowRules {
		if workflow.Active {
			return false, nil
		}
	}
	var rule storage.FlowRule
	foundRule := false
	for _, candidate := range definition.FlowRules {
		if !candidate.Active {
			continue
		}
		trigger := strings.TrimSpace(candidate.TriggerType)
		if trigger == "" {
			return false, nil
		}
		if !strings.EqualFold(trigger, "RecordAfterSave") {
			continue
		}
		if foundRule || !strings.EqualFold(strings.TrimSpace(candidate.RecordTriggerType), "Create") || len(candidate.Paths) != 0 || len(candidate.Branches) != 0 {
			return false, nil
		}
		rule, foundRule = candidate, true
	}
	if !foundRule {
		return false, nil
	}
	action, supported := flowActionBatchEntry(rule)
	if !supported {
		return false, nil
	}
	// The rounds of ApplyRecordFlowBatch also save each create for all rows.
	creates := false
	visitFlowRuleCreates(rule, func(storage.FlowRecordCreate) { creates = true })
	if creates && !e.EarlierRefusalsOnly {
		return false, nil
	}
	previous := make([]storage.Record, len(records))
	seen := make(map[storage.ID]bool, len(records))
	for i, input := range records {
		name, found := storage.ResolveObjectName(*e.Org, input.Object)
		if !found || name != objectName || input.ID == "" || input.AssignmentRule != nil || !e.pendingCreatedAutomation[input.ID] || seen[input.ID] {
			return false, nil
		}
		_, stored, found := storage.LookupRecordByID(object.Records, input.ID)
		if !found || stored.System.IsDeleted || stored.AssignmentRule != nil {
			return false, nil
		}
		seen[input.ID] = true
		previous[i] = stored.Clone()
		previous[i].Object = objectName
	}
	return true, e.runFlowActionBatch(rule, action, objectName, definition, records, previous, after, afterBatch...)
}

func (e *Engine) runFlowActionBatch(rule storage.FlowRule, action storage.FlowAction, objectName string, definition storage.ObjectDefinition, records, previous []storage.Record, after func(int, AutomationResult) error, afterBatch ...func([]AutomationResult, storage.FlowRule) error) error {
	if e.flowDepth+e.Options.parentFlowDepth > 8 {
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow field update recursion limit exceeded")
	}
	e.flowDepth++
	defer func() { e.flowDepth-- }()

	var updates flowSaveCohort
	frames := make([]*flowFrame, len(records))
	working := make([]storage.Record, len(records))
	requests := make([]FlowActionRequest, 0, len(records))
	for i := range records {
		working[i] = e.automationRecord(objectName, previous[i])
		if working[i].Fields == nil {
			working[i].Fields = make(map[string]storage.Value)
		}
		if working[i].ExplicitNulls == nil {
			working[i].ExplicitNulls = make(map[string]bool)
		}
		restore := e.beginCreatedAutomation(records[i].ID)
		matches, modeled := e.evaluateFlowRule(rule, working[i], definition)
		e.traceAutomation("apex.flow.rule", map[string]any{
			"flow": rule.Name, "object": objectName, "record": string(records[i].ID),
			"matched": modeled && matches, "modeled": modeled,
		})
		if modeled && matches {
			endSource := e.beginRecordFlowSource(working[i].ID)
			frame := e.newFlowStepFrame(rule.Name, &working[i], definition, rule.Steps, rule.TextTemplates, rule.Variables)
			endSource()
			prepared := &flowPreparedAction{name: flowFrameKey(action.Name)}
			frame.preparedAction = prepared
			if e.FlowDML != nil {
				frame.targetSaves = &updates
			}
			frames[i] = frame
			context := e.flowActionContextFromFrame(frame)
			context.Output = func(value storage.Value) {
				prepared.output, prepared.hasOutput = value.Clone(), true
			}
			context.OutputFields = func(fields map[string]storage.Value) { prepared.fields, prepared.hasFields = fields, true }
			requests = append(requests, FlowActionRequest{Record: working[i].Clone(), Context: context})
		}
		restore()
	}
	batchActionFailed := false
	if len(requests) > 0 {
		err := e.FlowActionBatchInvoker(action, requests)
		batchActionFailed = err != nil
		for i, frame := range frames {
			if frame != nil {
				frame.preparedAction.err = flowActionErrorOf(err, working[i].ID)
			}
		}
	}
	// The native refire captures cover successful action inputs selected by an
	// unfiltered or String-prefix start, with Date and Datetime outputs. Delay
	// trigger refiring for that shape until all of those writes are stored.
	batchedRefire := len(afterBatch) == 1 && afterBatch[0] != nil && !batchActionFailed && len(requests) >= 2 && flowActionDateRefireShape(rule, definition, e.Org.Namespace) && flowActionDateRefireOutputs(frames)
	var outcomes []AutomationResult
	if batchedRefire {
		outcomes = make([]AutomationResult, len(records))
	}
	// A failed shared action can send multiple interviews to Custom Error.
	// Collect those errors by input index; the enclosing atomic DML rolls back.
	var batchFailure *flowActionBatchFailure
	var refusals ProcessFailure
	for i, frame := range frames {
		outcome := AutomationResult{}
		if frame != nil {
			changed, err := func() (bool, error) {
				defer e.beginRecordFlowSource(working[i].ID)()
				activeCreated := e.activeCreatedAutomationID
				e.activeCreatedAutomationID = working[i].ID
				defer func() { e.activeCreatedAutomationID = activeCreated }()
				changed, err := e.applyFlowStepsWithFrame(rule.Name, objectName, &working[i], definition, rule.Steps, frame)
				if err != nil {
					return false, flowCoreRecordTriggerError(rule, err)
				}
				// flow_action_fault_update/org.tsv (nofault): when the interview's own
				// row is written by a filtered record update, earlier assignments
				// to $Record are not persisted; only a $Record update stores them.
				// A field update after the filtered write keeps the prior path.
				if changed && (len(frame.batchUpdatedFields) == 0 || frame.batchLaterFieldUpdate) {
					if err := e.storeFlowFieldUpdates(rule, objectName, previous[i], working[i]); err != nil {
						return false, err
					}
				}
				return changed, nil
			}()
			if err != nil {
				failure, custom := FlowCustomErrorFailureResult(err)
				if custom && !batchActionFailed {
					id := working[i].ID
					if refusals.CollectFlowCustomError(id, withFlowRowSource(err, id)) {
						continue
					}
				}
				if !batchActionFailed || !custom {
					if batchFailure != nil {
						return batchFailure.cause
					}
					return err
				}
				if batchFailure == nil {
					batchFailure = &flowActionBatchFailure{cause: err, results: make([]Result, len(records))}
					for j := range batchFailure.results {
						batchFailure.results[j].Success = true
					}
				}
				batchFailure.results[i] = failure
				continue
			}
			// The hosted write of this interview's own row already runs
			// its triggers. Do not ask the caller to fire them again.
			outcome.FlowUpdated = changed && (frame.targetSaves == nil || len(frame.batchUpdatedFields) == 0 || frame.batchLaterFieldUpdate)
		}
		e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences)
		if batchedRefire {
			outcomes[i] = outcome
			continue
		}
		if after != nil && batchFailure == nil {
			// The ordinary route finishes Flow before refiring Apex triggers.
			// Nested DML in the callback therefore starts at the caller's depth.
			e.flowDepth--
			err := after(i, outcome)
			e.flowDepth++
			if err != nil {
				return err
			}
		}
	}
	if len(refusals.Failed) > 0 {
		return &refusals
	}
	if batchFailure == nil {
		if err := updates.save(e); err != nil {
			return flowCoreRecordTriggerError(rule, err)
		}
	}
	if batchedRefire {
		e.flowDepth--
		err := afterBatch[0](outcomes, rule)
		e.flowDepth++
		if err != nil {
			return err
		}
	}
	if batchFailure != nil {
		return batchFailure
	}
	return nil
}

// Only the captured direct action-output Date/Datetime write shape is batched;
// other graphs retain the existing per-record completion callback.
func flowActionDateRefireShape(rule storage.FlowRule, definition storage.ObjectDefinition, namespace string) bool {
	if len(rule.CriteriaGroups) != 0 || strings.TrimSpace(rule.Formula) != "" || len(rule.Criteria) > 1 {
		return false
	}
	if len(rule.Criteria) == 1 {
		criterion := rule.Criteria[0]
		field, ok := storage.ResolveFieldName(definition, namespace, criterion.Field)
		if !ok || definition.Fields[field].Type != storage.FieldString || !strings.EqualFold(criterion.Operation, "startsWith") || criterion.Value == "" || criterion.SourceField != "" {
			return false
		}
	}
	var steps []storage.FlowStep
	active := make(map[string]bool)
	var flatten func([]storage.FlowStep) bool
	flatten = func(input []storage.FlowStep) bool {
		for _, step := range input {
			if step.Kind != "reference" {
				steps = append(steps, step)
				continue
			}
			key := flowFrameKey(step.Target)
			target, ok := rule.StepTargets[key]
			if !ok || active[key] {
				return false
			}
			active[key] = true
			ok = flatten(target)
			delete(active, key)
			if !ok {
				return false
			}
		}
		return true
	}
	if !flatten(rule.Steps) || len(steps) < 2 || steps[0].Kind != "action" {
		return false
	}
	action := steps[0].Action.Name
	date, dateTime, count := false, false, 0
	for _, step := range steps[1:] {
		if step.Kind != "fieldUpdate" || step.FaultTarget != "" || len(step.FaultBranch) != 0 || len(step.RecordUpdate.Criteria) != 0 {
			return false
		}
		for _, update := range step.FieldUpdates {
			if action == "" || !strings.EqualFold(update.ActionOutput, action) {
				return false
			}
			field, ok := storage.ResolveFieldName(definition, namespace, update.Field)
			if !ok {
				return false
			}
			switch definition.Fields[field].Type {
			case storage.FieldDate:
				date = true
			case storage.FieldDateTime:
				dateTime = true
			default:
				return false
			}
			count++
		}
	}
	return count == 2 && date && dateTime
}

// The trigger-refire rows use a populated Datetime result for every action
// input; null or missing outputs retain the existing completion path.
func flowActionDateRefireOutputs(frames []*flowFrame) bool {
	count := 0
	for _, frame := range frames {
		if frame == nil {
			continue
		}
		if frame.preparedAction == nil || !frame.preparedAction.hasOutput || frame.preparedAction.output.Kind != storage.ValueDateTime {
			return false
		}
		count++
	}
	return count >= 2
}

// Inspect both success and fault graphs. Memoized summaries count repeated
// references separately while rejecting cycles and multiple action visits.
func flowActionBatchEntry(rule storage.FlowRule) (storage.FlowAction, bool) {
	type summary struct {
		first  string
		action storage.FlowAction
		count  int
	}
	active := make(map[string]bool)
	memo := make(map[string]summary)
	visitTargets := make(map[string]string)
	var walk func([]storage.FlowStep) (summary, bool)
	// A rule with a fault connector on its action saves every Create Records
	// on its own, so sharing the call loses no batch of creates.
	creates, faulted := false, false
	walk = func(steps []storage.FlowStep) (summary, bool) {
		var result summary
		for _, step := range steps {
			part := summary{first: step.Kind}
			switch step.Kind {
			case "reference":
				key := flowFrameKey(step.Target)
				target, found := rule.StepTargets[key]
				if !found || active[key] {
					return summary{}, false
				}
				if visit := flowFrameKey(step.VisitKey); visit != "" {
					if earlier, exists := visitTargets[visit]; exists && earlier != key {
						return summary{}, false
					}
					visitTargets[visit] = key
				}
				var cached bool
				part, cached = memo[key]
				if !cached {
					active[key] = true
					var ok bool
					part, ok = walk(target)
					delete(active, key)
					if !ok {
						return summary{}, false
					}
					memo[key] = part
				}
			case "action":
				if !strings.EqualFold(strings.TrimSpace(step.Action.ActionType), "apex") || flowFrameKey(step.Action.Name) == "" {
					return summary{}, false
				}
				part.action, part.count = step.Action, 1
				faulted = faulted || len(step.FaultBranch) != 0 || step.FaultTarget != ""
			case "fieldUpdate", "recordUpdate", "customError":
			case "recordCreate":
				creates = true
			default:
				return summary{}, false
			}
			if result.first == "" {
				result.first = part.first
			}
			if part.count > 0 {
				result.action = part.action
			}
			result.count += part.count
			fault, ok := walk(step.FaultBranch)
			if !ok || result.count+fault.count > 1 {
				return summary{}, false
			}
			result.count += fault.count
			if fault.count > 0 {
				result.action = fault.action
			}
		}
		return result, true
	}
	result, ok := walk(rule.Steps)
	return result.action, ok && result.first == "action" && result.count == 1 && (!creates || faulted)
}
