package dml

import (
	"errors"
	"fmt"
	"html"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

type AutomationResult struct {
	WorkflowUpdated bool
	// TaskOnly is a workflow that created a task and left the record alone.
	TaskOnly    bool
	FlowUpdated bool
}

// Automation reloads any trigger edits from storage. Pending summaries
// still have the values that this phase showed the parent trigger.
func (e *Engine) automationRecord(object string, stored storage.Record) storage.Record {
	record := stored.Clone()
	ShowHeldSummaries(e.Org, object, &record)
	return record
}

// A workflow or Flow can write other fields while a summary is held.
// Keep the live total for the later phase.
func (e *Engine) putAutomationRecord(name string, object *storage.ObjectState, record storage.Record) {
	for _, hold := range e.Org.SummaryHolds {
		for _, field := range hold.Fields[strings.ToLower(name)] {
			if _, held := hold.Values[summaryHoldKey(name, record.ID, field)]; !held {
				continue
			}
			if value, ok := object.Records[record.ID].Fields[field]; ok {
				record.Fields[field] = value
			} else {
				delete(record.Fields, field)
			}
		}
	}
	e.noteAutomationTotals(name, object.Records[record.ID], record)
	object.PutRecord(record.ID, record)
}

// ApprovalEntryMatches uses the same criterion as a workflow on this object.
// NATIVE save_ends_values/org.tsv:38-40 istest 62.0.
func (e *Engine) ApprovalEntryMatches(record storage.Record, field, value string) (bool, bool) {
	def := e.Org.Objects[record.Object].Definition
	if def.Fields[field].Type != storage.FieldString {
		return false, false
	}
	rule := storage.WorkflowRule{Criteria: []storage.WorkflowCriteriaItem{{Field: field, Operation: "equals", Value: value}}}
	return evaluateWorkflowRuleWithUser(rule, record, def, e.Org, e.systemUserID(), e.PermissionUserFields)
}

// ApplyApprovalFieldUpdate runs only the named action, independent of the
// criteria of any workflow that also references that action.
func (e *Engine) ApplyApprovalFieldUpdate(record storage.Record, name string) (bool, error) {
	def := e.Org.Objects[record.Object].Definition
	for _, rule := range def.WorkflowRules {
		for _, update := range rule.FieldUpdates {
			if !strings.EqualFold(update.Name, name) {
				continue
			}
			field := def.Fields[update.Field]
			switch {
			case field.Type == storage.FieldString && update.Formula != "" && isSingleLineTextField(field):
			case field.Type == storage.FieldDecimal && field.Scale == 0 && strings.EqualFold(field.DisplayType, "DOUBLE") && update.Formula != "":
			case field.Type == storage.FieldPicklist && field.RestrictedPicklist && inactivePicklistValue(field, storage.StringValue(update.LiteralValue)):
			default:
				return false, nil
			}
			action := storage.WorkflowRule{Active: true, FieldUpdates: []storage.WorkflowFieldUpdate{update}}
			return e.applyWorkflowFieldUpdates(record.Object, record.ID, action)
		}
	}
	return false, nil
}

func (e *Engine) applyWorkflowFieldUpdates(objectName string, id storage.ID, rules ...storage.WorkflowRule) (bool, error) {
	if e.workflowDepth > 8 {
		return false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: workflow field update recursion limit exceeded")
	}
	e.workflowDepth++
	defer func() {
		e.workflowDepth--
	}()

	object := e.Org.Objects[objectName]
	named := rules != nil // The one action of an approval step.
	if !named {
		rules = object.Definition.WorkflowRules
	}
	if len(rules) == 0 {
		return false, nil
	}
	record, ok := object.Records[id]
	if !ok || record.System.IsDeleted {
		return false, nil
	}
	recordChanged := false
	taskCreated := false
	e.workflowTaskOnly = false
	previous := record
	record = e.automationRecord(objectName, record)
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	if record.ExplicitNulls == nil {
		record.ExplicitNulls = make(map[string]bool)
	}
	for at, rule := range rules {
		if !rule.Active || !named && e.workflowRuleHasRun(id, at) {
			continue
		}
		matches, ok := evaluateWorkflowRuleWithUser(rule, record, object.Definition, e.Org, e.systemUserID(), e.PermissionUserFields)
		if !ok || !matches {
			continue
		}
		if !named {
			e.noteWorkflowRule(id, at)
		}
		for _, update := range rule.FieldUpdates {
			fieldName, ok := storage.ResolveFieldName(object.Definition, e.Org.Namespace, update.Field)
			if !ok || fieldName == "Id" {
				return false, dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{update.Field}, "dml: workflow field update %s targets unknown or read-only field %s.%s", update.Name, objectName, update.Field)
			}
			if isCalculatedOrSummaryField(object.Definition.Fields[fieldName]) {
				return false, dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{fieldName}, "dml: workflow field update %s targets calculated field %s.%s", update.Name, objectName, fieldName)
			}
			value, explicitNull, ok := workflowUpdateValue(object.Definition.Fields[fieldName], record, update, object.Definition, e.Org, e.setupFormulaEvaluationOptions())
			if !ok {
				return false, dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{fieldName}, "dml: workflow field update %s has unsupported value expression", update.Name)
			}
			if update.SourceField == "" && update.Formula != "" {
				value = e.workflowFormulaNumber(object.Definition, update.Formula, object.Definition.Fields[fieldName], value)
			}
			if err := refusesEmptyName(object.Definition, fieldName, update, value, record.ID); err != nil {
				return false, err
			}
			if explicitNull {
				delete(record.Fields, fieldName)
				record.ExplicitNulls[fieldName] = true
			} else {
				record.Fields[fieldName] = value
				delete(record.ExplicitNulls, fieldName)
			}
			recordChanged = true
		}
		for _, alert := range rule.EmailAlerts {
			if e.WorkflowEmailer == nil {
				continue
			}
			if err := e.WorkflowEmailer(alert, record); err != nil {
				return false, err
			}
		}
		for _, task := range rule.Tasks {
			if err := e.createWorkflowTask(objectName, record, task); err != nil {
				return false, err
			}
			taskCreated = true
		}
	}
	// Only a field update refires the source's update triggers, not an
	// alert or a task.
	//
	// NATIVE workflow_alert_retry_granted/org.tsv and
	// workflow_task_and_assigned_lead/org.tsv.
	if !recordChanged {
		e.workflowTaskOnly = taskCreated
		return taskCreated, nil
	}
	if err := e.checkAutomationValues(workflowWriter, storage.FlowRule{}, object.Definition, previous, &record); err != nil {
		return false, err
	}
	if err := validateRequired(object.Definition, record); err != nil {
		// Only the row whose rule emptied the field fails, NATIVE
		// emptied_required_fields/org.tsv wf_Must_* istest 50.0 62.0.
		return false, &ProcessFailure{Result: resultFromError("", err), Failed: map[storage.ID]bool{record.ID: true}}
	}
	if err := e.validateReferences(object.Definition, record); err != nil {
		return false, err
	}
	record = storage.WithStoredStatusFlags(e.Org, record)
	e.applyCaseClosedDate(&record, &previous)
	priorRecord := e.priorRecordForValidation(id, previous)
	if err := e.validateValidationRules(objectName, object.Definition, record, &priorRecord, false); err != nil {
		return false, err
	}
	if err := e.validateAutomationUnique(objectName, object.Definition, record); err != nil {
		// Only the row whose rule wrote the used value fails (L2Bz.workflow).
		return false, &ProcessFailure{Result: resultFromError("", err), Failed: map[storage.ID]bool{record.ID: true}}
	}
	if _, cloned := storage.EnsureMutableObjectRecords(e.Org, objectName); cloned {
		object = e.Org.Objects[objectName]
	}
	stamp := e.systemTimestamp()
	record.System.LastModifiedDate = stamp
	record.System.SystemModstamp = stamp
	record.System.LastModifiedByID = e.systemUserID()
	e.putAutomationRecord(objectName, &object, record)
	e.Org.Objects[objectName] = object
	e.removeUniqueIndexRecord(objectName, object.Definition, previous)
	e.addUniqueIndexRecord(objectName, object.Definition, record)
	return true, nil
}

// CollectWorkflowTasks lets the host run Task triggers once per source batch.
func (e *Engine) CollectWorkflowTasks() func() []FlowCreateRow {
	outer := e.workflowTasks
	var rows []FlowCreateRow
	e.workflowTasks = &rows
	return func() []FlowCreateRow {
		e.workflowTasks = outer
		return rows
	}
}

func (e *Engine) createWorkflowTask(objectName string, record storage.Record, task storage.WorkflowTask) error {
	storage.EnsureStandardObject(e.Org, "Task")
	if e.IDs.Prefixes["Task"] == "" {
		e.IDs.Prefixes["Task"] = e.Org.Objects["Task"].Definition.KeyPrefix
	}
	fields := map[string]storage.Value{
		"Subject":     storage.StringValue(task.Subject),
		"Status":      storage.StringValue(task.Status),
		"Priority":    storage.StringValue(task.Priority),
		"Description": storage.StringValue(task.Description),
	}
	if task.HasDueDateOffset {
		dueDate := e.Now().AddDate(0, 0, task.DueDateOffset).Format("2006-01-02")
		fields["ActivityDate"] = storage.DateValue(dueDate)
	}
	if task.AssignedToType != "" {
		switch {
		case strings.EqualFold(task.AssignedToType, "owner"):
			ownerID := record.System.OwnerID
			if ownerID == "" {
				ownerID = e.systemUserID()
			}
			fields["OwnerId"] = storage.IDValue(ownerID)
		case strings.EqualFold(task.AssignedToType, "creator"):
			fields["OwnerId"] = storage.IDValue(e.systemUserID())
		}
	}
	if strings.EqualFold(objectName, "Contact") || strings.EqualFold(objectName, "Lead") {
		fields["WhoId"] = storage.IDValue(record.ID)
	} else {
		fields["WhatId"] = storage.IDValue(record.ID)
	}
	taskRecord := storage.Record{Object: "Task", Fields: fields}
	if e.workflowTasks != nil {
		// NATIVE workflow_task_and_assigned_lead/org.tsv:354-449.
		// Only the source of the rejected task fails.
		*e.workflowTasks = append(*e.workflowTasks, FlowCreateRow{
			Record: taskRecord, Object: "Task", Source: record.ID, Seq: len(*e.workflowTasks),
			fault: func(failed Result) error {
				return &ProcessFailure{Result: failed, Failed: map[storage.ID]bool{record.ID: true}}
			},
		})
	} else if _, err := e.insertOne(taskRecord, nil); err != nil {
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: workflow task %s creation failed: %v", task.Name, err)
	}
	e.traceAutomation("apex.workflow.task", map[string]any{
		"task":    task.Name,
		"object":  objectName,
		"record":  string(record.ID),
		"subject": task.Subject,
	})
	return nil
}

func (e *Engine) ApplyAutomation(objectName string, id storage.ID, inputs ...storage.Record) (AutomationResult, error) {
	if !e.DeferAutomation {
		defer func() { delete(e.flowSaves, id) }()
	}
	restoreEvent := e.beginCreatedAutomation(id)
	defer restoreEvent()
	var result AutomationResult
	input := storage.Record{Object: objectName, ID: id}
	if len(inputs) > 0 {
		input.AssignmentRule = inputs[0].AssignmentRule
	}
	if err := e.ApplyAssignmentRules(input); err != nil {
		return result, err
	}
	// Descendant automation writes do not inherit the caller's DML header.
	assignment := e.Options.AssignmentRule
	e.Options.AssignmentRule = nil
	defer func() { e.Options.AssignmentRule = assignment }()
	var before map[string]storage.Value
	compare := !e.EarlierRefusalsOnly && len(e.Org.Objects[objectName].Definition.WorkflowRules) > 0
	if compare {
		before = e.storedRecordFields(objectName, id)
	}
	workflowUpdated, err := e.applyWorkflowFieldUpdates(objectName, id)
	if err != nil {
		return result, err
	}
	if compare && workflowUpdated && !e.workflowTaskOnly && sameStoredFields(before, e.storedRecordFields(objectName, id)) {
		// As in ApplyWorkflowPhase, a value that stays the same is no update.
		// NATIVE ancestor_workflow_score/org.tsv quiet1 rows.
		workflowUpdated = false
	}
	result.WorkflowUpdated, result.TaskOnly = workflowUpdated, e.workflowTaskOnly
	// A save within a running process cohort still runs the record's other automation.
	if !slices.Contains(e.runningProcessRecords, id) && e.HasActiveProcess(objectName) {
		if err := e.runProcessesForRecord(objectName, id); err != nil {
			return result, err
		}
	}
	flowUpdated, err := e.applyFlowFieldUpdates(objectName, id)
	if err != nil {
		return result, err
	}
	result.FlowUpdated = flowUpdated
	e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences)
	return result, nil
}

// BatchWorkflow reports whether the run has field updates. Process Builder
// already handles its own workflow phase.
func (e *Engine) BatchWorkflow(records []storage.Record) bool {
	if len(records) == 0 {
		return false
	}
	name := records[0].Object
	for _, rule := range e.Org.Objects[name].Definition.WorkflowRules {
		if rule.Active && len(rule.FieldUpdates) != 0 {
			for _, row := range records {
				if row.Object != name || row.ID == "" {
					return false
				}
			}
			return !e.HasActiveProcess(name)
		}
	}
	return false
}

// ApplyRemainingFlows resumes a save after the batch workflow phase.
func (e *Engine) ApplyRemainingFlows(objectName string, id storage.ID) (AutomationResult, error) {
	restore := e.beginCreatedAutomation(id)
	defer restore()
	assignment := e.Options.AssignmentRule
	e.Options.AssignmentRule = nil
	defer func() { e.Options.AssignmentRule = assignment }()
	updated, err := e.applyFlowFieldUpdates(objectName, id)
	e.syncOrgIDSequences()
	return AutomationResult{FlowUpdated: updated}, err
}

func (e *Engine) ApplyBeforeSaveFlows(records []storage.Record) error {
	if e == nil || e.Org == nil {
		return nil
	}
	for i := range records {
		if _, err := e.BeforeSaveFlow(&records[i]); err != nil {
			return err
		}
	}
	return nil
}

const beforeDeleteFlowTrigger = "RecordBeforeDelete"

func activeFlowForTrigger(rule storage.FlowRule, triggerType string) bool {
	return rule.Active && strings.EqualFold(strings.TrimSpace(rule.TriggerType), triggerType)
}

func (e *Engine) applyBeforeDeleteFlows(objectName string, record storage.Record) error {
	if e == nil || e.Org == nil {
		return nil
	}
	if strings.EqualFold(objectName, "FeedItem") || strings.EqualFold(objectName, "FeedComment") {
		return nil
	}
	r := beforeDeleteImage(record)
	return e.applyTriggeredFlows(objectName, &r, beforeDeleteFlowTrigger, "before-delete")
}

// beforeDeleteImage is the $Record that the flows before a delete share.
func beforeDeleteImage(record storage.Record) storage.Record {
	r := record.Clone()
	if r.Fields == nil {
		r.Fields = make(map[string]storage.Value)
	}
	if r.ExplicitNulls == nil {
		r.ExplicitNulls = make(map[string]bool)
	}
	return r
}

func (e *Engine) applyBeforeSaveFlowFieldUpdates(record *storage.Record) error {
	if record == nil || record.Object == "" {
		return nil
	}
	objectName, ok := storage.ResolveObjectName(*e.Org, record.Object)
	if !ok {
		return nil
	}
	object := e.Org.Objects[objectName]
	if len(object.Definition.FlowRules) == 0 {
		return nil
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	if record.ExplicitNulls == nil {
		record.ExplicitNulls = make(map[string]bool)
	}
	record.Object = objectName
	return e.applyTriggeredFlows(objectName, record, "RecordBeforeSave", "before-save")
}

func (e *Engine) applyTriggeredFlows(objectName string, record *storage.Record, triggerType, label string, rules ...storage.FlowRule) error {
	object := e.Org.Objects[objectName]
	if len(rules) == 0 {
		rules = sortedFlowRules(object.Definition.FlowRules)
	}
	for _, rule := range rules {
		if !activeFlowForTrigger(rule, triggerType) {
			continue
		}
		matches, ok := e.evaluateFlowRule(rule, *record, object.Definition)
		e.traceAutomation("apex.flow.rule", map[string]any{
			"flow":    rule.Name,
			"object":  objectName,
			"record":  string(record.ID),
			"matched": ok && matches,
			"modeled": ok,
		})
		if !ok {
			e.noteFlowRule(rule, record.ID, "the start condition")
		}
		if !ok || !matches {
			continue
		}
		e.noteFlowRule(rule, record.ID, rule.PassedOver)
		before := *record
		beforeSave := triggerType == "RecordBeforeSave"
		if beforeSave {
			before.Fields = maps.Clone(record.Fields)
		}
		if len(rule.Branches) > 0 {
			branch, matched, branchErr := e.selectFlowBranch(rule, *record, object.Definition)
			if branchErr != nil {
				return branchErr
			}
			e.traceAutomation("apex.flow.decision", map[string]any{
				"flow":    rule.Name,
				"object":  objectName,
				"record":  string(record.ID),
				"branch":  branch.Name,
				"default": branch.Default,
				"matched": matched,
			})
			if !matched {
				continue
			}
			if !flowTriggeredStepsSafe(rule, branch.Steps, label) {
				return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: %s flow %s contains unsupported side-effect steps", label, rule.Name)
			}
			branchLookups := append([]storage.FlowRecordLookup(nil), rule.RecordLookups...)
			branchLookups = append(branchLookups, branch.RecordLookups...)
			if _, err := e.applyFlowEffects(rule.Name, objectName, record, object.Definition, branch.Steps, branch.FieldUpdates, nil, branchLookups, nil, rule.TextTemplates, rule.Variables); err != nil {
				return flowBeforeSaveFault(rule, err)
			}
			if beforeSave {
				if err := e.checkAutomationValues(beforeSaveFlowWriter, rule, object.Definition, before, record); err != nil {
					return err
				}
			}
			continue
		}
		if !flowTriggeredStepsSafe(rule, rule.Steps, label) {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: %s flow %s contains unsupported side-effect steps", label, rule.Name)
		}
		if _, err := e.applyFlowEffects(rule.Name, objectName, record, object.Definition, rule.Steps, rule.FieldUpdates, nil, rule.RecordLookups, nil, rule.TextTemplates, rule.Variables); err != nil {
			return flowBeforeSaveFault(rule, err)
		}
		if beforeSave {
			if err := e.checkAutomationValues(beforeSaveFlowWriter, rule, object.Definition, before, record); err != nil {
				return err
			}
		}
	}
	return nil
}

// flowStepsSatisfy follows compact targets once per structural level. References
// are transparent to predicates. Only path-tracked backedges have bounded
// execution; untracked serialized cycles remain invalid.
func flowStepsSatisfy(steps []storage.FlowStep, targets map[string][]storage.FlowStep, predicate func(storage.FlowStep, bool) bool) bool {
	return flowStepsSatisfyWithLoopBodies(steps, targets, predicate, false)
}

func flowStepsSatisfyWithLoopBodies(steps []storage.FlowStep, targets map[string][]storage.FlowStep, predicate func(storage.FlowStep, bool) bool, includeLoops bool) bool {
	type targetVisit struct {
		name string
		root bool
	}
	state := make(map[targetVisit]uint8)
	activeVisitKeys := make(map[string]string)
	var walk func([]storage.FlowStep, bool) bool
	walk = func(steps []storage.FlowStep, root bool) bool {
		for _, step := range steps {
			if step.Kind == "reference" {
				key := targetVisit{name: flowFrameKey(step.Target), root: root}
				target, found := targets[key.name]
				if !found {
					return false
				}
				visitKey := flowFrameKey(step.VisitKey)
				if entryVisitKey, active := activeVisitKeys[key.name]; active {
					if visitKey != "" && entryVisitKey == visitKey {
						continue
					}
					return false
				}
				if state[key] == 2 {
					continue
				}
				state[key] = 1
				activeVisitKeys[key.name] = visitKey
				valid := walk(target, root)
				delete(activeVisitKeys, key.name)
				if !valid {
					return false
				}
				state[key] = 2
				continue
			}
			if !predicate(step, root) {
				return false
			}
			if includeLoops && step.Kind == "loop" && !walk(step.Loop.Steps, false) {
				return false
			}
			for _, branch := range step.Branches {
				if !walk(branch.Steps, false) {
					return false
				}
			}
		}
		return true
	}
	return walk(steps, true)
}

func flowStepsBeforeSaveSafe(steps []storage.FlowStep, allowApexActions bool) bool {
	return flowStepsBeforeSaveSafeWithTargets(steps, allowApexActions, false, nil)
}

func flowStepsBeforeSaveSafeWithTargets(steps []storage.FlowStep, allowApexActions, allowDeleteEffects bool, targets map[string][]storage.FlowStep) bool {
	// Without a lookup, explicit before-delete flows can create records on
	// either decision branch. Get Records followed by a decision additionally
	// requires a supported criterion on the returned record.
	nestedCreates := allowDeleteEffects && (flowDeleteLookupDecisionSupported(steps, targets) ||
		flowStepsSatisfyWithLoopBodies(steps, targets, func(step storage.FlowStep, _ bool) bool {
			return step.Kind != "recordLookup"
		}, true))
	return flowStepsSatisfyWithLoopBodies(steps, targets, func(step storage.FlowStep, root bool) bool {
		switch step.Kind {
		case "fieldUpdate", "assignment", "recordLookup", "customError", "decision":
			return true
		case "loop":
			// Native coverage permits loops in before-save flows. Preserve the
			// existing before-delete boundary until that route is captured.
			return !allowApexActions && !allowDeleteEffects && strings.TrimSpace(step.Loop.CollectionReference) != "" && strings.EqualFold(strings.TrimSpace(step.Loop.IterationOrder), "Asc") && len(step.Loop.Steps) > 0
		case "action":
			return allowApexActions && strings.EqualFold(strings.TrimSpace(step.Action.ActionType), "apex")
		case "recordCreate", "recordDelete":
			// NATIVE flow_refused_delete_writes/org.tsv log and gone istest 50.0 62.0 67.0 68.0
			return allowDeleteEffects && (root || nestedCreates)
		case "recordUpdate", "subflow":
			return allowDeleteEffects
		default:
			return false
		}
	}, true)
}

func hasObjectAutomation(definition storage.ObjectDefinition) bool {
	if len(definition.AssignmentRules) > 0 {
		return true
	}
	return len(definition.WorkflowRules) > 0 || len(definition.FlowRules) > 0
}

func hasComplexActiveAutomation(definition storage.ObjectDefinition) bool {
	for _, rule := range definition.WorkflowRules {
		if !rule.Active {
			continue
		}
		// Workflow email alerts and tasks are external side effects and should use full rollback path.
		if len(rule.EmailAlerts) > 0 || len(rule.Tasks) > 0 {
			return true
		}
	}
	for _, rule := range definition.FlowRules {
		if !rule.Active {
			continue
		}
		if len(rule.Actions) > 0 || len(rule.RecordCreates) > 0 {
			return true
		}
		if len(rule.StepTargets) > 0 {
			steps := append([]storage.FlowStep(nil), rule.Steps...)
			for _, branch := range rule.Branches {
				steps = append(steps, branch.Steps...)
			}
			if !flowStepsSatisfy(steps, rule.StepTargets, func(step storage.FlowStep, _ bool) bool {
				return step.Kind != "action" && step.Kind != "recordCreate"
			}) {
				return true
			}
		}
		for _, branch := range rule.Branches {
			if len(branch.Actions) > 0 || len(branch.RecordCreates) > 0 {
				return true
			}
		}
	}
	return false
}

func objectCacheKey(objectName string) string {
	key := strings.ToLower(strings.TrimSpace(objectName))
	if key == "" {
		key = "__anon__"
	}
	return key
}

func (e *Engine) hasUniqueFields(definition storage.ObjectDefinition) bool {
	return len(e.uniqueFieldNames(definition.APIName, definition)) > 0
}

func (e *Engine) hasActiveValidationRules(definition storage.ObjectDefinition) bool {
	return len(e.activeValidationRules(definition.APIName, definition)) > 0
}

func (e *Engine) uniqueFieldNames(objectName string, definition storage.ObjectDefinition) []string {
	if e != nil {
		key := objectCacheKey(objectName)
		if cached, ok := e.uniqueFields[key]; ok {
			return cached
		}
	}
	out := make([]string, 0)
	insertKey := standardInsertKeys[materializedDMLObject(objectName)]
	if e != nil && e.EarlierRefusalsOnly {
		insertKey = ""
	}
	for fieldName, field := range definition.Fields {
		if field.Unique || fieldName == insertKey {
			out = append(out, fieldName)
		}
	}
	// A row can break several unique fields. Salesforce hides the field it names
	// (upsert_order unique rows); the first by name keeps the message stable.
	slices.Sort(out)
	if e != nil {
		if e.uniqueFieldMap == nil {
			e.uniqueFieldMap = make(map[string]bool)
		}
		key := objectCacheKey(objectName)
		e.uniqueFieldMap[key] = len(out) > 0
		if e.uniqueFields == nil {
			e.uniqueFields = make(map[string][]string)
		}
		e.uniqueFields[key] = out
	}
	return out
}

func (e *Engine) activeValidationRules(objectName string, definition storage.ObjectDefinition) []storage.ValidationRule {
	out := make([]storage.ValidationRule, 0)
	for _, rule := range definition.ValidationRules {
		if rule.Active {
			out = append(out, rule)
		}
	}
	if e != nil {
		if e.activeValRules == nil {
			e.activeValRules = make(map[string]bool)
		}
		e.activeValRules[objectCacheKey(objectName)] = len(out) > 0
	}
	return out
}

func (e *Engine) hasActiveObjectAutomationFor(objectName string, definition storage.ObjectDefinition) bool {
	if e == nil {
		return hasObjectAutomation(definition)
	}
	key := objectCacheKey(objectName)
	if e.automationRoll != nil {
		if cached, ok := e.automationRoll[key]; ok {
			return cached
		}
	} else {
		e.automationRoll = make(map[string]bool)
	}
	active := false
	for _, rule := range definition.WorkflowRules {
		if !rule.Active {
			continue
		}
		if len(rule.FieldUpdates) > 0 || len(rule.EmailAlerts) > 0 || len(rule.Tasks) > 0 {
			active = true
			break
		}
	}
	if !active {
		for _, rule := range definition.FlowRules {
			if !rule.Active {
				continue
			}
			active = true
			break
		}
	}
	e.automationRoll[key] = active
	return active
}

// applyAfterSaveFlowRule runs one matched after-save Flow rule's interview on
// record. A rule with branches runs the effects of its selected branch.
func (e *Engine) applyAfterSaveFlowRule(rule storage.FlowRule, objectName string, record *storage.Record, definition storage.ObjectDefinition) (bool, error) {
	if flowRuleObservesCreatesOutsideSteps(rule) {
		// A decision-routed or step-less rule runs its lookups, actions,
		// updates and deletes outside applyFlowStep, so the rows earlier
		// interviews and flows staged are saved first: a later flow's Get
		// Records counts an earlier flow's created record (NATIVE
		// flow_core/ordering.json F1_001 62.0 67.0 68.0; r6c-probes
		// org.tsv:14-17 p4_anon, p4d_anon 62.0 67.0).
		if err := e.showFlowCreates(); err != nil {
			return false, flowCoreRecordTriggerError(rule, err)
		}
	}
	if len(rule.Branches) > 0 {
		branch, matched, branchErr := e.selectFlowBranch(rule, *record, definition)
		if branchErr != nil {
			return false, flowCoreRecordTriggerError(rule, branchErr)
		}
		e.traceAutomation("apex.flow.decision", map[string]any{
			"flow":    rule.Name,
			"object":  objectName,
			"record":  string(record.ID),
			"branch":  branch.Name,
			"default": branch.Default,
			"matched": matched,
		})
		if !matched {
			return false, nil
		}
		branchLookups := append([]storage.FlowRecordLookup(nil), rule.RecordLookups...)
		branchLookups = append(branchLookups, branch.RecordLookups...)
		changed, err := e.applyFlowEffects(rule.Name, objectName, record, definition, branch.Steps, branch.FieldUpdates, branch.Actions, branchLookups, branch.RecordCreates, rule.TextTemplates, rule.Variables)
		if err != nil {
			return false, flowCoreRecordTriggerError(rule, err)
		}
		return changed, nil
	}
	changed, err := e.applyFlowEffects(rule.Name, objectName, record, definition, rule.Steps, rule.FieldUpdates, rule.Actions, rule.RecordLookups, rule.RecordCreates, rule.TextTemplates, rule.Variables)
	if err != nil {
		return false, flowCoreRecordTriggerError(rule, err)
	}
	return changed, nil
}

// Each record interview owns its source, including after a shared action.
// NATIVE flow_batch_faults/org.tsv:10-13 istest 50.0 62.0 67.0 68.0.
func (e *Engine) beginRecordFlowSource(id storage.ID) func() {
	e.recordTriggeredFlow++
	e.flowSourceRecords = append(e.flowSourceRecords, id)
	return func() {
		e.recordTriggeredFlow--
		e.flowSourceRecords = e.flowSourceRecords[:len(e.flowSourceRecords)-1]
	}
}

func (e *Engine) applyFlowFieldUpdates(objectName string, id storage.ID, rules ...storage.FlowRule) (bool, error) {
	// A running after-save Flow's write to its own source record does not run
	// record-triggered Flows again.
	if e.Options.flowSources[storage.IDIdentityKey(id)] ||
		slices.ContainsFunc(e.flowReentryGuard, func(guarded storage.ID) bool { return storage.IDsEqual(guarded, id) }) {
		return false, nil
	}
	if e.flowDepth+e.Options.parentFlowDepth > 8 {
		return false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow field update recursion limit exceeded")
	}
	e.flowDepth++
	defer func() { e.flowDepth-- }()
	defer e.beginRecordFlowSource(id)()

	object := e.Org.Objects[objectName]
	if len(object.Definition.FlowRules) == 0 {
		return false, nil
	}
	record, ok := object.Records[id]
	if !ok || record.System.IsDeleted {
		return false, nil
	}
	changed := false
	var changedRule storage.FlowRule
	var deferred []storage.FlowRule
	previous := record
	record = e.automationRecord(objectName, record)
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	if record.ExplicitNulls == nil {
		record.ExplicitNulls = make(map[string]bool)
	}
	if len(rules) == 0 {
		rules = sortedFlowRules(object.Definition.FlowRules)
	}
	for _, rule := range rules {
		triggerType := strings.TrimSpace(rule.TriggerType)
		if !rule.Active || flowRuleIsProcess(rule) || (triggerType != "" && !strings.EqualFold(triggerType, "RecordAfterSave")) {
			continue
		}
		matches, ok := e.evaluateFlowRule(rule, record, object.Definition)
		if entry, kept := e.flowEntries[storage.IDIdentityKey(id)]; kept && ok && matches {
			matches, ok = e.evaluateFlowRule(rule, entry, object.Definition)
		}
		e.traceAutomation("apex.flow.rule", map[string]any{
			"flow":    rule.Name,
			"object":  objectName,
			"record":  string(record.ID),
			"matched": ok && matches,
			"modeled": ok,
		})
		if !ok {
			e.noteFlowRule(rule, record.ID, "the start condition")
		}
		if !ok || !matches {
			continue
		}
		e.noteFlowRule(rule, id, rule.PassedOver)
		if len(rule.Paths) > 0 && (e.FlowPathEnqueuer != nil || e.FlowHost != nil) {
			deferred = append(deferred, rule)
		}
		// A later flow can read a previous flow's writes, from this row or an
		// earlier one.
		if e.flowBatch != nil && e.flowBatch.targets != nil && (e.flowBatch.targets.lastSource == record.ID || e.flowBatch.targets.otherFlowPending(rule.Name)) {
			if err := e.SaveFlowTargets(); err != nil {
				return false, err
			}
		}
		endCreateRule := e.beginFlowCreateRule(rule)
		ruleChanged, err := e.applyAfterSaveFlowRule(rule, objectName, &record, object.Definition)
		endCreateRule()
		if err != nil {
			return false, withFlowRowSource(err, record.ID)
		}
		changed = changed || ruleChanged
		if ruleChanged {
			changedRule = rule
		}
	}
	if !changed {
		e.enqueueFlowPaths(objectName, id, deferred)
		return false, nil
	}
	if err := e.storeFlowFieldUpdates(changedRule, objectName, previous, record); err != nil {
		var fault *flowElementFault
		if errors.As(err, &fault) {
			return false, withFlowRowSource(flowCoreRecordTriggerError(changedRule, err), record.ID)
		}
		return false, err
	}
	e.enqueueFlowPaths(objectName, id, deferred)
	return true, nil
}

// storeFlowFieldUpdates completes a selected interview using the same checks
// and audit fields for individual and batched action execution. written names the fields
// of a single element.
func (e *Engine) storeFlowFieldUpdates(rule storage.FlowRule, objectName string, previous, record storage.Record, written ...string) error {
	object := e.Org.Objects[objectName]
	if err := e.checkAutomationValues(ownRecordFlowWriter, rule, object.Definition, previous, &record, written...); err != nil {
		return err
	}
	if err := validateRequired(object.Definition, record); err != nil {
		return flowSelfUpdateRefusal(rule, record.ID, err) // emptied_required_fields/org.tsv fa_Must_*
	}
	if err := e.validateReferences(object.Definition, record); err != nil {
		return err
	}
	record = storage.WithStoredStatusFlags(e.Org, record)
	e.applyCaseClosedDate(&record, &previous)
	priorRecord := e.priorRecordForValidation(record.ID, previous)
	if err := e.validateValidationRules(objectName, object.Definition, record, &priorRecord, false); err != nil {
		return flowSelfUpdateRefusal(rule, record.ID, err)
	}
	taken := false
	if err := e.validateAutomationUnique(objectName, object.Definition, record); err != nil {
		taken = e.uniqueConflict(objectName, object.Definition, record, record.ID, false) != nil && e.holdRefusal(record.ID, heldRefusal{writer: ownRecordFlowWriter, rule: rule})
		if !taken {
			return withFlowRowSource(e.flowUniqueUpdateFailure(rule, err), record.ID)
		}
	}
	if err := e.recordFlowDuplicateUpdate(record, priorRecord); err != nil {
		return err
	}
	if _, cloned := storage.EnsureMutableObjectRecords(e.Org, objectName); cloned {
		object = e.Org.Objects[objectName]
	}
	stamp := e.systemTimestamp()
	record.System.LastModifiedDate = stamp
	record.System.SystemModstamp = stamp
	record.System.LastModifiedByID = e.systemUserID()
	e.putAutomationRecord(objectName, &object, record)
	e.Org.Objects[objectName] = object
	e.removeUniqueIndexRecord(objectName, object.Definition, previous)
	if !taken {
		e.addUniqueIndexRecord(objectName, object.Definition, record)
	}
	return nil
}

func sortedFlowRules(rules []storage.FlowRule) []storage.FlowRule {
	if len(rules) < 2 {
		return rules
	}
	ordered := true
	for i := 1; i < len(rules); i++ {
		if flowRuleLess(rules[i], rules[i-1]) {
			ordered = false
			break
		}
	}
	if ordered {
		return rules
	}
	sorted := make([]storage.FlowRule, len(rules))
	copy(sorted, rules)
	sort.SliceStable(sorted, func(i, j int) bool { return flowRuleLess(sorted[i], sorted[j]) })
	return sorted
}

func flowRuleLess(left, right storage.FlowRule) bool {
	if left.TriggerOrder != right.TriggerOrder {
		return left.TriggerOrder < right.TriggerOrder
	}
	return left.Name < right.Name
}

func (e *Engine) selectFlowBranch(rule storage.FlowRule, record storage.Record, definition storage.ObjectDefinition) (storage.FlowBranch, bool, error) {
	var defaultBranch storage.FlowBranch
	hasDefault := false
	for _, branch := range rule.Branches {
		if branch.Default {
			if !hasDefault {
				defaultBranch = branch
				hasDefault = true
			}
			continue
		}
		profileAfterCreate := false
		if !strings.EqualFold(strings.TrimSpace(rule.TriggerType), "RecordBeforeSave") || !strings.EqualFold(strings.TrimSpace(rule.RecordTriggerType), "CreateAndUpdate") {
			for _, item := range branch.Criteria {
				if flowGlobalDecisionReference(item.Field) {
					if flowAfterSaveProfileRule(rule) {
						if _, _, handled := e.flowAfterCreateProfileRecordCriterion(item, record, definition, strings.EqualFold(strings.TrimSpace(rule.RecordTriggerType), "Create"), rule.APIVersion); handled {
							profileAfterCreate = true
							continue
						}
					}
					return storage.FlowBranch{}, false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow decision branch %s has unsupported criteria", branch.Name)
				}
			}
		}
		e.flowBranchBeforeSave = strings.EqualFold(strings.TrimSpace(rule.TriggerType), "RecordBeforeSave")
		matches, ok := e.evaluateFlowBranchWithProfileAfterCreate(branch, record, definition, flowRuleHasSaveDecisions(rule), profileAfterCreate, strings.EqualFold(strings.TrimSpace(rule.RecordTriggerType), "Create"), rule.APIVersion)
		e.flowBranchBeforeSave = false
		if !ok {
			e.noteFlowRule(rule, record.ID, branch.Name)
			for _, item := range branch.Criteria {
				reference := strings.TrimSpace(item.Field)
				if strings.EqualFold(reference, "$Profile.Name") || strings.EqualFold(reference, "$User.Id") || len(reference) > len("$Permission.") && strings.EqualFold(reference[:len("$Permission.")], "$Permission.") {
					return storage.FlowBranch{}, false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow decision branch %s has unsupported criteria", branch.Name)
				}
			}
		}
		if ok && matches {
			return branch, true, nil
		}
	}
	if hasDefault {
		return defaultBranch, true, nil
	}
	return storage.FlowBranch{}, false, nil
}

func (e *Engine) applyFlowEffects(flowName, objectName string, record *storage.Record, definition storage.ObjectDefinition, steps []storage.FlowStep, updates []storage.WorkflowFieldUpdate, actions []storage.FlowAction, lookups []storage.FlowRecordLookup, creates []storage.FlowRecordCreate, textTemplates map[string]string, variables []storage.FlowVariable) (bool, error) {
	changed := false
	if len(steps) > 0 {
		return e.applyFlowSteps(flowName, objectName, record, definition, steps, textTemplates, variables)
	}
	var lookupFrame *flowFrame
	if len(lookups) != 0 {
		for _, rule := range definition.FlowRules {
			if rule.Name == flowName && rule.HasUpdateOrDelete && *e.flowRuleSave(rule, record.ID) != "" {
				lookupFrame = e.newFlowStepFrame(flowName, record, definition, nil, textTemplates, variables)
				break
			}
		}
	}
	var updateLookups []storage.FlowRecordLookup
	for _, lookup := range lookups {
		bound, err := e.flowBindStep(flowName, storage.FlowStep{Kind: "recordLookup", RecordLookup: lookup}, *record, definition, lookupFrame)
		if err != nil {
			return changed, err
		}
		lookup = bound.RecordLookup
		name := strings.TrimSpace(lookup.Name)
		for _, update := range updates {
			source := strings.TrimSpace(update.SourceField)
			if name != "" && len(source) > len(name)+1 && source[len(name)] == '.' && strings.EqualFold(source[:len(name)], name) {
				updateLookups = append(updateLookups, lookup)
				break
			}
		}
	}
	var updateFrame *flowFrame
	if len(updateLookups) > 0 {
		outputs, _, err := e.flowRecordLookupOutputs(updateLookups, *record, definition)
		if err != nil {
			return changed, err
		}
		updateFrame = &flowFrame{lookupOutputs: outputs}
	}
	for _, update := range updates {
		stepChanged, err := e.applyFlowFieldUpdate(flowName, objectName, record, definition, update, updateFrame)
		if err != nil {
			return changed, err
		}
		changed = changed || stepChanged
	}
	var lookupOutputs map[string]flowLookupOutput
	if len(creates) > 0 || flowActionsNeedLookupOutputs(actions) {
		var err error
		// The lookups are read again after the field updates: their filters decide their
		// comparison for each record (flowFilterAnswer).
		lookupOutputs, _, err = e.flowRecordLookupOutputs(lookups, *record, definition)
		if err != nil {
			return changed, err
		}
	}
	for _, action := range actions {
		e.traceAutomation("apex.flow.action", map[string]any{
			"flow":   flowName,
			"action": action.Name,
			"object": objectName,
			"record": string(record.ID),
		})
		if handled, err := e.applyBuiltinFlowAction(flowName, action, *record, definition, lookupOutputs, nil); handled {
			if err != nil {
				return changed, err
			}
			continue
		}
		if e.FlowActionInvoker == nil {
			return changed, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow action %s requires Apex action execution support", action.Name)
		}
		if err := e.FlowActionInvoker(action, record.Clone()); err != nil {
			return changed, e.flowActionError(action.Name, err)
		}
	}
	for _, create := range creates {
		createdID, err := e.executeFlowRecordCreate(create, *record, definition, lookupOutputs)
		if err != nil {
			return changed, err
		}
		e.traceAutomation("apex.flow.record_create", map[string]any{
			"flow":      flowName,
			"create":    create.Name,
			"object":    create.ObjectName,
			"sourceId":  string(record.ID),
			"createdId": string(createdID),
		})
	}
	return changed, nil
}

func (e *Engine) applyFlowSteps(flowName, objectName string, record *storage.Record, definition storage.ObjectDefinition, steps []storage.FlowStep, textTemplates map[string]string, variables []storage.FlowVariable) (bool, error) {
	frame := e.newFlowStepFrame(flowName, record, definition, steps, textTemplates, variables)
	start := *record
	if frame.conditional {
		start = record.Clone()
	}
	changed, err := e.applyFlowStepsWithFrame(flowName, objectName, record, definition, steps, frame)
	if err == nil && frame.conditional && (frame.written != nil || frame.skippedUpdate) {
		return frame.dropUnwritten(record, start, e.storesFlowSource(*record)), nil
	}
	return changed, err
}

func (e *Engine) newFlowStepFrame(flowName string, record *storage.Record, definition storage.ObjectDefinition, steps []storage.FlowStep, textTemplates map[string]string, variables []storage.FlowVariable) *flowFrame {
	frame := newFlowFrame()
	frame.flow, frame.savePath = flowName, flowName+"."
	if e.recordTriggeredFlow > 0 {
		frame.flowStartContext = e.flowStart(FlowInterviewInput{}, "", "")
		if e.flowBatch != nil && e.flowDepth == 1 {
			frame.targetSaves = e.flowBatch.targets
			frame.pause = e.flowBatch.pause
		}
	}
	for _, rule := range definition.FlowRules {
		if rule.Name == flowName {
			if frame.beforeDelete = activeFlowForTrigger(rule, beforeDeleteFlowTrigger); frame.beforeDelete && e.flowBatch != nil {
				frame.targetSaves = e.flowBatch.targets
				frame.heldCreates = e.batchableCreates(rule)
				if record.ID == e.heldSource {
					frame.pause = e.flowBatch.pause
				}
			}
			frame.apiVersion = rule.APIVersion
			frame.passedOver = e.flowRuleSave(rule, record.ID)
			frame.guardGets = rule.HasUpdateOrDelete
			frame.passOver(rule.PassedOver)
			frame.saveLabel = processFlowLabel(rule)
			frame.stepTargets = rule.StepTargets
			frame.templateAPIFormulas = rule.TemplateAPIFormulas
			frame.beforeSave = strings.EqualFold(strings.TrimSpace(rule.TriggerType), "RecordBeforeSave")
			if !e.InvocableFlow && rule.Active && strings.EqualFold(rule.TriggerType, "RecordAfterSave") && strings.EqualFold(rule.RecordTriggerType, "Update") {
				frame.declareLoopLookupCollections(rule.RecordLookups)
			}
			frame.apiTemplateEnabled = strings.EqualFold(rule.TriggerType, "RecordAfterSave") && (strings.EqualFold(rule.RecordTriggerType, "Create") || strings.EqualFold(rule.RecordTriggerType, "Update"))
			break
		}
	}
	frame.saveDecisions, frame.priorDecisions, frame.beforeSaveDecisions = flowSaveDecisionMode(flowName, definition)
	frame.scalarBeforeSave = flowBeforeSaveScalarUpdateMode(flowName, definition)
	frame.afterSaveWriteBack = flowAfterSaveScalarWriteBackMode(flowName, definition)
	frame.createDecision = record.ID != "" && record.ID == e.activeCreatedAutomationID
	frame.recordCreations = e.RecordCreations
	frame.textTemplates = cloneFlowTextTemplates(textTemplates)
	flowCoreSeedScalarDefaults(variables, frame)
	// Mark the captured record-triggered route without changing shared frame values.
	if !e.InvocableFlow {
		for _, rule := range definition.FlowRules {
			if rule.Name == flowName && strings.EqualFold(rule.RecordTriggerType, "Create") && flowRuleHasSaveDecisions(rule) {
				frame.capturedFormulaBindings = true
				frame.capturedBeforeCreate = strings.EqualFold(rule.TriggerType, "RecordBeforeSave")
				frame.capturedAfterCreate = strings.EqualFold(rule.TriggerType, "RecordAfterSave")
				break
			}
		}
	}
	if !e.InvocableFlow {
		for _, rule := range definition.FlowRules {
			if rule.Name == flowName {
				if flowAfterSaveProfileRule(rule) {
					frame.afterSaveTrigger = strings.TrimSpace(rule.RecordTriggerType)
				}
				frame.conditional = strings.EqualFold(strings.TrimSpace(rule.TriggerType), "RecordAfterSave") && e.flowUpdatesRecordOnCondition(steps, frame.stepTargets)
				break
			}
		}
	}
	seedFlowFrame(e, record, frame)
	e.seedFlowDecisionPrior(flowName, *record, definition, steps, frame)
	return frame
}

// flowAfterSaveProfileRule reports the captured after-save create and update
// record triggers whose $Profile.Name decisions compare natively.
func flowAfterSaveProfileRule(rule storage.FlowRule) bool {
	return strings.EqualFold(strings.TrimSpace(rule.TriggerType), "RecordAfterSave") &&
		(strings.EqualFold(strings.TrimSpace(rule.RecordTriggerType), "Create") || strings.EqualFold(strings.TrimSpace(rule.RecordTriggerType), "Update"))
}

type flowRecordCollection struct {
	records    []storage.Record
	definition storage.ObjectDefinition
}

type flowFrame struct {
	interviewGUID           string
	apiVersion              string
	processInterview        bool
	processUnmodeled        bool
	processOutcomes         map[string]bool
	capturedFormulaBindings bool
	capturedBeforeCreate    bool
	capturedAfterCreate     bool
	// afterSaveTrigger is Create or Update for an after-save record-triggered
	// Flow interview and empty otherwise.
	afterSaveTrigger string
	// conditional marks a flow after a save with a filter on an update of $Record.
	// skippedUpdate is set when such a filter did not hold, and written is the record as
	// the last update left it.
	conditional, skippedUpdate bool
	// respelled is set when a write to $Record has dropped another spelling of its
	// field, so the copy that the interview holds is taken anew.
	respelled            bool
	written              *storage.Record
	pathVisited          map[string]bool
	stepTargets          map[string][]storage.FlowStep
	activeTargets        map[string]bool
	recordCreations      *RecordCreations
	saveDecisions        bool
	priorDecisions       bool
	beforeSaveDecisions  bool
	beforeSave           bool // The flow runs before the save of its record.
	scalarBeforeSave     bool
	afterSaveWriteBack   bool
	createDecision       bool
	lookupOutputs        map[string]flowLookupOutput
	subflowInputs        map[string]flowLookupOutput
	lookupCollections    map[string]flowRecordCollection
	pendingLoopLookups   map[string]bool
	matchedObjects       map[string]bool
	variables            map[string]storage.FlowVariable
	passedOver           *string // Shared with called flows and later interviews of this save.
	guardGets            bool
	scalars              map[string]storage.Value
	records              map[string]storage.Record
	nullRecordDefaults   map[string]bool
	collections          map[string][]storage.Record
	createdLookupOutputs map[string]storage.ID
	textTemplates        map[string]string
	templateAPIFormulas  map[string]string
	apiTemplateEnabled   bool
	apiTemplateRendering bool
	priorCollections     map[string]bool
	assigned             map[string]bool
	// apexDates names the collections of dates and times that Apex passed in.
	apexDates map[string]bool
	// returned holds the fields that each Apex action returned, by the name of the
	// action. An action that returned no object has an entry without a map, and one that
	// failed or returned null has none.
	returned map[string]map[string]storage.Value
	// failed names the actions that threw or returned no result, and says which.
	// Salesforce fails a later element that uses a field of the output which such an
	// action stores by itself.
	failed map[string]string
	// unkept names the other elements that ran and whose output the frame does not hold.
	unkept map[string]bool
	// filtered names the outputs of Collection Filters.
	filtered map[string]bool
	// autolaunched preserves Email Alert's interview-origin logging behavior.
	autolaunched bool
	// apexInterview marks the frame of an interview that Apex started; a
	// subflow frame does not carry it.
	apexInterview bool
	apex          FlowApexObjects
	// clearedLookupOutputs names Get Records outputs that a null record
	// assignment replaced with null in this interview.
	clearedLookupOutputs map[string]bool
	flowStartContext
	outputAssignmentLookups map[string]bool
	// Automatic single-output Apex results belong to this interview.
	actionOutputs         map[string]storage.Value
	preparedAction        *flowPreparedAction
	targetSaves           *flowSaveCohort
	queryVisits           map[flowQueryKey]int // How often the interview reached a query.
	foundRows             *[]storage.ID        // Takes each match of the running query.
	faultRound            bool                 // The running write has a fault path and waits for the round.
	pause                 func() bool
	savePath              string
	flow                  string // The name of the flow, for an error.
	heldCreates           map[string]bool
	beforeDelete          bool
	saveLabel             string
	batchUpdatedFields    map[string]bool
	batchLaterFieldUpdate bool
}

// Children inherit the running interview's access and DML host.
// An explicit system mode replaces the inherited access.
type flowStartContext struct {
	interviewStart bool
	interview      bool // An interview without a record that started it, and its subflows.
	userMode       bool
	lookupSharing  flowLookupSharing
}

func (s flowStartContext) child(mode string) flowStartContext {
	mode = strings.TrimSpace(mode)
	if s.interviewStart && strings.EqualFold(mode, "UserMode") {
		mode = "DefaultMode"
	}
	if mode != "" && !strings.EqualFold(mode, "DefaultMode") {
		s.userMode = false
	}
	s.lookupSharing = s.lookupSharing.forMode(mode)
	return s
}

// flowLookupSharing records the effective Get Records policy for an interview.
type flowLookupSharing struct {
	visible  func(objectName string, record storage.Record) bool
	enforced bool
}

func (sharing flowLookupSharing) forMode(runInMode string) flowLookupSharing {
	switch strings.ToLower(strings.TrimSpace(runInMode)) {
	case "systemmodewithsharing":
		sharing.enforced = sharing.visible != nil
	case "", "defaultmode":
		// A default-mode flow inherits the caller's effective mode.
	default:
		sharing.enforced = false
	}
	return sharing
}

// A prepared result is consumed once by the original action node. Nested
// interviews and subsequent visits cannot reuse another invocation's result.
type flowPreparedAction struct {
	name      string
	output    storage.Value
	hasOutput bool
	fields    map[string]storage.Value
	hasFields bool
	err       error
}

func newFlowFrame() *flowFrame {
	return &flowFrame{
		passedOver:         new(string),
		activeTargets:      make(map[string]bool),
		lookupOutputs:      make(map[string]flowLookupOutput),
		subflowInputs:      make(map[string]flowLookupOutput),
		lookupCollections:  make(map[string]flowRecordCollection),
		matchedObjects:     make(map[string]bool),
		variables:          make(map[string]storage.FlowVariable),
		scalars:            make(map[string]storage.Value),
		records:            make(map[string]storage.Record),
		nullRecordDefaults: make(map[string]bool),
		collections:        make(map[string][]storage.Record),
		textTemplates:      make(map[string]string),
		priorCollections:   make(map[string]bool),
		assigned:           make(map[string]bool),
	}
}

func seedFlowFrame(e *Engine, record *storage.Record, frame *flowFrame) {
	if frame == nil || record == nil {
		return
	}
	frame.records[flowFrameKey("$Record")] = record.Clone()
	if prior := e.flowPriorRecord(record.ID); prior != nil {
		frame.records[flowFrameKey("$Record__Prior")] = prior.Clone()
		return
	}
	// Salesforce exposes a null prior item on create/upsert flows. Keep the
	// reference resolvable so assigning it to a collection preserves that
	// observable null instead of raising an unknown-record error.
	frame.records[flowFrameKey("$Record__Prior")] = storage.Record{}
}

func (e *Engine) flowActionContextFromFrame(frame *flowFrame) FlowActionContext {
	context := FlowActionContext{
		frame:             frame,
		Records:           make(map[string]storage.Record),
		Collections:       make(map[string][]storage.Record),
		PriorCollections:  make(map[string]bool),
		Scalars:           make(map[string]storage.Value),
		LookupOutputs:     make(map[string]storage.Record),
		LookupCollections: make(map[string][]storage.Record),
	}
	if frame == nil {
		return context
	}
	if !e.EarlierRefusalsOnly {
		context.Formula = func(expression string) (storage.Value, bool) {
			return e.flowActionFormula(expression, frame)
		}
		context.Read = e.flowActionReader(frame)
	}
	context.saves = !frame.interview
	context.unread = func(input storage.WorkflowFieldUpdate) (string, bool) {
		record, definition := e.flowActionRecord(frame)
		return e.flowActionInputWhat(input, record, definition, frame)
	}
	for key, record := range frame.records {
		context.Records[key] = record.Clone()
	}
	for key, records := range frame.collections {
		context.Collections[key] = cloneFlowRecords(records)
	}
	for key, prior := range frame.priorCollections {
		if prior {
			context.PriorCollections[key] = true
		}
	}
	for key, value := range frame.scalars {
		context.Scalars[key] = value.Clone()
	}
	// Text templates are Flow resources and are addressable by the same
	// elementReference syntax used by Apex action inputs. Materialize them
	// into the action scalar context after ordinary scalars so an explicit
	// variable keeps precedence. Resolution uses the existing recursive
	// renderer, preserving null, unresolved, and cyclic template semantics.
	for key := range frame.textTemplates {
		if _, exists := context.Scalars[key]; exists {
			continue
		}
		if value, ok := e.flowFrameReferenceValueWithTemplates(key, frame, make(map[string]bool)); ok {
			context.Scalars[key] = value.Clone()
		}
	}
	for key, output := range frame.lookupOutputs {
		context.LookupOutputs[key] = output.record.Clone()
	}
	for key, collection := range frame.lookupCollections {
		context.LookupCollections[key] = cloneFlowRecords(collection.records)
	}
	if frame.apexInterview && frame.interviewStart && !e.InvocableFlow && e.recordTriggeredFlow == 0 && !e.platformEventInterview {
		context.InterviewStartAPI = frame.apiVersion
	}
	return context
}

func cloneFlowRecords(records []storage.Record) []storage.Record {
	cloned := make([]storage.Record, 0, len(records))
	for _, record := range records {
		cloned = append(cloned, record.Clone())
	}
	return cloned
}

// A trailing assignment can run from the frame alone. The loader also
// represents Boolean and numeric literals as formulas.
func flowFrameOnlyAssignment(step storage.FlowStep, templates map[string]string) bool {
	if step.Kind != "assignment" || step.FaultTarget != "" || len(step.FaultBranch) != 0 {
		return false
	}
	a := step.Assignment
	_, template := templates[flowFrameKey(a.SourceField)]
	return !template && len(a.Merge) == 0 && !strings.Contains(a.SourceField, ".") &&
		(a.Formula == "" || len(FormulaReferencedFields(a.Formula, false)) == 0)
}

func (e *Engine) applyFlowStepsWithFrame(flowName, objectName string, record *storage.Record, definition storage.ObjectDefinition, steps []storage.FlowStep, frame *flowFrame) (bool, error) {
	changed := false
	last := len(steps) - 1
	if frame.targetSaves != nil {
		for last >= 0 && flowStepsSatisfy(steps[last:last+1], frame.stepTargets, func(step storage.FlowStep, root bool) bool {
			return root && flowFrameOnlyAssignment(step, frame.textTemplates)
		}) {
			last--
		}
	}
	for i := 0; i < len(steps); i++ {
		step := e.deletedRecordUpdate(frame.beforeDelete, objectName, steps[i])
		// A consumer or a fault connector needs the save immediately.
		updates := frame.targetSaves
		round := frame.faultRound
		frame.faultRound = e.flowBatch.roundFaults(frame, step)
		if i < last && frame.pause == nil || flowStepHasFaultPath(step) && !frame.faultRound {
			frame.targetSaves = nil
		}
		element := e.flowElement
		e.flowElement = frame.saveKey(step)
		held := e.heldCreates
		e.heldCreates = nil
		if step.Kind == "recordCreate" && frame.targetSaves != nil && frame.heldCreates[flowFrameKey(step.RecordCreate.Name)] {
			e.heldCreates = frame.targetSaves
		}
		batch := e.flowBatch
		var running *flowFrame
		if batch != nil {
			running, batch.frame = batch.frame, frame
		}
		var endCharge func()
		if e.sharedCharges != nil && step.Kind == "action" && frame.beforeDelete && (frame.pause == nil || !groupFlowAction(step.Action)) {
			endCharge = e.shareElementCharge(flowQueryKey{frame.savePath, "action", step.Action.Name}, 0)
		}
		stepChanged, err := e.applyFlowStep(flowName, objectName, record, definition, step, frame)
		if endCharge != nil {
			endCharge()
		}
		if batch != nil {
			batch.frame = running
		}
		frame.noteOutput(step, err)
		e.flowElement, e.heldCreates = element, held
		batchWrite := frame.targetSaves != nil && flowStepWrites(step)
		faultRound := frame.faultRound
		frame.targetSaves, frame.faultRound = updates, round
		if err == errFlowStopped || err == nil && batchWrite && frame.pause != nil && !e.flowBatch.await(frame.pause) {
			return false, errFlowStopped
		}
		if err == nil && frame.beforeDelete && flowStepWrites(step) {
			e.readDeletedRecord(record)
			frame.records[flowFrameKey("$Record")] = record.Clone()
		}
		if err == nil && faultRound {
			err = e.flowBatch.takeFault(frame.savePath+flowWriteName(step), record.ID)
		}
		if err != nil {
			if flowStagedCreateFailed(err) {
				// Another interview's staged row failed: its own fault, never
				// this element's fault connector.
				return changed, err
			}
			if _, system := FlowSystemError(err); system || flowDeleteRecursion(err) {
				// No fault path goes on after an internal error or inside a recursion
				// without end.
				return changed, err
			}
			if len(step.FaultBranch) > 0 {
				// Fault paths can read the Salesforce global fault message. Keep it
				// in the same frame so a following assignment can materialize it in
				// an output error SObject.
				frame.scalars[flowFrameKey("$Flow.FaultMessage")] = storage.StringValue(flowFaultMessage(err))
				e.traceAutomation("apex.flow.fault", map[string]any{
					"flow":   flowName,
					"object": objectName,
					"record": string(record.ID),
					"target": step.FaultTarget,
					"error":  err.Error(),
				})
				faultChanged, faultErr := e.applyFlowStepsWithFrame(flowName, objectName, record, definition, step.FaultBranch, frame)
				if faultErr != nil {
					return changed, faultErr
				}
				changed = changed || faultChanged
				return changed, nil
			}
			if step.FaultTarget != "" {
				faultIdx := flowStepIndexByName(steps, step.FaultTarget)
				if faultIdx >= 0 && faultIdx > i {
					frame.scalars[flowFrameKey("$Flow.FaultMessage")] = storage.StringValue(flowFaultMessage(err))
					i = faultIdx - 1
					e.traceAutomation("apex.flow.fault", map[string]any{
						"flow":   flowName,
						"object": objectName,
						"record": string(record.ID),
						"target": step.FaultTarget,
						"error":  err.Error(),
					})
					continue
				}
			}
			return changed, err
		}
		changed = changed || stepChanged
	}
	return changed, nil
}

func flowStepIndexByName(steps []storage.FlowStep, name string) int {
	name = strings.ToLower(strings.TrimSpace(name))
	for i, step := range steps {
		stepName := strings.ToLower(strings.TrimSpace(flowStepDisplayName(step)))
		if stepName == name {
			return i
		}
	}
	return -1
}

func flowStepDisplayName(step storage.FlowStep) string {
	switch step.Kind {
	case "fieldUpdate":
		if len(step.FieldUpdates) > 0 {
			return step.FieldUpdates[0].Name
		}
	case "recordLookup":
		return step.RecordLookup.Name
	case "recordCreate":
		return step.RecordCreate.Name
	case "recordUpdate":
		return step.RecordUpdate.Name
	case "recordDelete":
		return step.RecordDelete.Name
	case "subflow":
		return step.Subflow.Name
	case "action":
		return step.Action.Name
	case "assignment":
		return step.Assignment.Name
	case "loop":
		return step.Loop.Name
	case "customError":
		return step.CustomError.Name
	case "transform":
		return step.Transform.Name
	case "collectionProcessor":
		return step.CollectionProcessor.Name
	}
	return ""
}

func (e *Engine) applyFlowStep(flowName, objectName string, record *storage.Record, definition storage.ObjectDefinition, step storage.FlowStep, frame *flowFrame) (bool, error) {
	previousVersion := e.activeFlowAPIVersion
	e.activeFlowAPIVersion = frame.apiVersion
	defer func() { e.activeFlowAPIVersion = previousVersion }()
	if flowStepObservesCreates(step.Kind) {
		if err := e.showFlowCreates(); err != nil {
			return false, err
		}
	}
	// The values are read after the records of the elements before are saved: a trigger
	// of theirs can change what a filter compares with.
	step, err := e.flowBindStep(flowName, step, *record, definition, frame)
	if err != nil {
		return false, err
	}
	switch step.Kind {
	case "reference":
		key := flowFrameKey(step.Target)
		target, found := frame.stepTargets[key]
		if !found {
			return false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow %s references unknown step target %q", flowName, step.Target)
		}
		if visitKey := flowFrameKey(step.VisitKey); visitKey != "" {
			if frame.pathVisited[visitKey] {
				return false, nil
			}
			if frame.pathVisited == nil {
				frame.pathVisited = make(map[string]bool)
			}
			frame.pathVisited[visitKey] = true
		}
		if frame.activeTargets[key] {
			return false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow %s contains cyclic step target %q", flowName, step.Target)
		}
		frame.activeTargets[key] = true
		defer delete(frame.activeTargets, key)
		return e.applyFlowStepsWithFrame(flowName, objectName, record, definition, target, frame)
	case "fieldUpdate":
		if applies, err := e.flowRecordUpdateApplies(flowName, step, *record, definition, frame); err != nil || !applies {
			frame.skippedUpdate = true
			if err == nil && e.storesFlowSource(*record) {
				e.skipFlowSourceUpdate(*record)
			}
			return false, err
		}
		if len(frame.batchUpdatedFields) > 0 {
			frame.batchLaterFieldUpdate = true
		}
		updates, err := e.flowBindRecordWrites(flowName, step.FieldUpdates, *record, definition, frame)
		if err != nil {
			return false, err
		}
		step.FieldUpdates = updates
		changed := false
		takeBack := func() {}
		recovers := flowStepHasFaultPath(step) && !e.EarlierRefusalsOnly
		if recovers && step.RecordUpdate.Name != "" && e.storesFlowSource(*record) {
			takeBack = frame.keepSource(record) // The fault path goes on without the refused values.
		}
		for _, update := range step.FieldUpdates {
			// Assignment changes the in-memory $Record. A later Update
			// saves the checkbox as false. Direct writes still refuse it.
			if step.RecordUpdate.Name == "" && frame.afterSaveTrigger != "" && emptyFlowBoolean(update, frame) {
				if field, ok := storage.ResolveFieldName(definition, e.Org.Namespace, update.Field); ok && e.flowRefusesEmptyCheckbox(definition.Fields[field]) {
					update.SourceField, update.LiteralValue = "", "false"
				}
			}
			stepChanged, err := e.applyFlowFieldUpdate(flowName, objectName, record, definition, update, frame)
			if err != nil {
				takeBack()
				return changed, err
			}
			changed = changed || stepChanged
		}
		if frame.conditional && step.RecordUpdate.Name != "" {
			written := record.Clone()
			frame.written = &written
		}
		// A later element reads the record as it is now.
		if frame.respelled {
			frame.records[flowFrameKey("$Record")], frame.respelled = record.Clone(), false
		} else {
			frame.records[flowFrameKey("$Record")] = flowRecordWithWritten(frame.records[flowFrameKey("$Record")], *record, definition, e.Org.Namespace, step.FieldUpdates)
		}
		if step.RecordUpdate.Name != "" && e.storesFlowSource(*record) {
			err := e.storeFlowSourceElement(flowName, definition, *record, step.FieldUpdates, recovers)
			if err != nil && recovers {
				takeBack()
				err = e.flowOwnUpdateFault(err, record.ID)
			}
			return false, err
		}
		return changed, nil
	case "recordLookup":
		if err := e.applyFlowRecordLookupStep(step.RecordLookup, *record, definition, frame); err != nil {
			return false, err
		}
	case "recordCreate":
		if strings.TrimSpace(step.RecordCreate.InputReference) != "" {
			if inputRecord, ok := frame.records[flowFrameKey(step.RecordCreate.InputReference)]; ok {
				createdID, err := e.executeFlowRecordCreateRecord(step.RecordCreate, inputRecord)
				if err != nil {
					return false, err
				}
				stored := inputRecord.Clone()
				stored.ID = createdID
				frame.records[flowFrameKey(step.RecordCreate.InputReference)] = stored
				delete(frame.nullRecordDefaults, flowFrameKey(step.RecordCreate.InputReference))
				frame.scalars[flowFrameKey(step.RecordCreate.Name)] = storage.IDValue(createdID)
				e.traceAutomation("apex.flow.record_create", map[string]any{
					"flow":      flowName,
					"create":    step.RecordCreate.Name,
					"object":    step.RecordCreate.ObjectName,
					"sourceId":  string(record.ID),
					"createdId": string(createdID),
				})
				return false, nil
			}
			created, err := e.executeFlowRecordCreateCollection(step.RecordCreate, frame)
			if err != nil {
				return false, err
			}
			e.traceAutomation("apex.flow.record_create", map[string]any{
				"flow":      flowName,
				"create":    step.RecordCreate.Name,
				"object":    step.RecordCreate.ObjectName,
				"sourceId":  string(record.ID),
				"createdId": "",
				"count":     created,
			})
			return false, nil
		}
		recoverable := len(step.FaultBranch) > 0 && e.flowBatch != nil && e.flowCreateRule != nil && terminalCreateRecovery(*e.flowCreateRule)
		var start int
		if recoverable {
			start = len(e.flowBatch.creates)
		}
		createdID, err := e.flowCoreRecordCreateWithFrame(step.RecordCreate, *record, definition, frame)
		if err != nil {
			return false, err
		}
		if recoverable && len(e.flowBatch.creates) > start {
			e.attachCreateRecovery(step, record.Clone(), definition, frame)
		}
		frame.scalars[flowFrameKey(step.RecordCreate.Name)] = storage.IDValue(createdID)
		if frame.afterSaveTrigger == "Create" && step.RecordCreate.StoreOutputAutomatically && strings.EqualFold(step.RecordCreate.ObjectName, objectName) {
			if frame.createdLookupOutputs == nil {
				frame.createdLookupOutputs = make(map[string]storage.ID)
			}
			frame.createdLookupOutputs[flowFrameKey(step.RecordCreate.Name)] = createdID
		}
		if output := strings.TrimSpace(step.RecordCreate.AssignRecordIDToReference); output != "" {
			if name, field, dotted := strings.Cut(output, "."); dotted && strings.EqualFold(field, "Id") && !flowApexRecord(frame.records[flowFrameKey(name)]) {
				key := flowFrameKey(name)
				created := frame.records[key]
				if created.Object == "" {
					created.Object = frame.variables[key].ObjectType
				}
				created.ID = createdID
				frame.records[key] = created
				delete(frame.scalars, key)
				delete(frame.nullRecordDefaults, key)
			} else {
				frame.setScalar(output, storage.IDValue(createdID))
			}
			frame.assigned[flowFrameKey(output)] = true
		}
		e.traceAutomation("apex.flow.record_create", map[string]any{
			"flow":      flowName,
			"create":    step.RecordCreate.Name,
			"object":    step.RecordCreate.ObjectName,
			"sourceId":  string(record.ID),
			"createdId": string(createdID),
		})
	case "recordUpdate":
		if err := e.validateFlowRelationshipUpdate(flowName, step, *record, definition); err != nil {
			return false, err
		}
		if frame.beforeDelete && updatesDeletedRecord(step.RecordUpdate) {
			// The filter and the values are those of an update of $Record after a save.
			if applies, err := e.flowRecordUpdateApplies(flowName, step, *record, definition, frame); err != nil || !applies {
				return false, err
			}
			updates, err := e.flowBindRecordWrites(flowName, step.FieldUpdates, *record, definition, frame)
			if err != nil {
				return false, err
			}
			for _, update := range updates {
				if _, err := e.applyFlowFieldUpdate(flowName, objectName, record, definition, update, frame); err != nil {
					return false, err
				}
			}
		}
		updated, err := e.executeFlowRecordUpdate(step.RecordUpdate, *record, definition, frame)
		if err != nil {
			return false, err
		}
		e.traceAutomation("apex.flow.record_update", map[string]any{
			"flow":   flowName,
			"update": step.RecordUpdate.Name,
			"object": step.RecordUpdate.ObjectName,
			"record": string(record.ID),
			"count":  updated,
		})
	case "action":
		e.traceAutomation("apex.flow.action", map[string]any{
			"flow":   flowName,
			"action": step.Action.Name,
			"object": objectName,
			"record": string(record.ID),
		})
		if frame.pause != nil && e.flowBatch != nil && !e.flowBatch.deferred && e.FlowActionBatchInvoker != nil && groupFlowAction(step.Action) {
			return false, e.awaitFlowAction(flowName, step.Action, *record, definition, frame)
		}
		if handled, err := e.applyBuiltinFlowAction(flowName, step.Action, *record, definition, frame.lookupOutputs, frame); handled {
			if err != nil {
				return false, err
			}
			return false, nil
		}
		if prepared := frame.preparedAction; prepared != nil && prepared.name == flowFrameKey(step.Action.Name) {
			frame.preparedAction = nil
			receive := frame.actionOutputReceiver(step.Action.Name)
			if prepared.hasOutput {
				receive(prepared.output)
			}
			if receive := frame.actionOutputFieldReceiver(step.Action); prepared.hasFields {
				receive(prepared.fields)
			}
			if prepared.err != nil {
				return false, e.flowActionError(step.Action.Name, prepared.err)
			}
			return false, nil
		}
		if e.FlowActionInvokerWithContext != nil {
			context := e.flowActionContextFromFrame(frame)
			context.Output = frame.actionOutputReceiver(step.Action.Name)
			context.OutputFields = frame.actionOutputFieldReceiver(step.Action)
			if err := e.shareIDSequences(func() error { return e.FlowActionInvokerWithContext(step.Action, record.Clone(), context) }); err != nil {
				return false, e.flowActionError(step.Action.Name, err)
			}
			return false, nil
		}
		if e.FlowActionInvoker == nil {
			return false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow action %s requires Apex action execution support", step.Action.Name)
		}
		if err := e.shareIDSequences(func() error { return e.FlowActionInvoker(step.Action, record.Clone()) }); err != nil {
			return false, e.flowActionError(step.Action.Name, err)
		}
	case "assignment":
		if err := e.flowRefuseCopy(flowName, step.Assignment, *record, definition, frame); err != nil {
			return false, err
		}
		if err := e.applyFlowAssignmentStep(step.Assignment, frame); err != nil {
			return false, err
		}
		e.flowCarry(step.Assignment, *record, definition, frame)
		if target, _, dotted := strings.Cut(strings.TrimSpace(step.Assignment.Target), "."); dotted && strings.EqualFold(target, "$Record") {
			if updated, ok := frame.records[flowFrameKey("$Record")]; ok {
				*record = updated.Clone()
			}
		}
	case "loop":
		if frame.beforeSaveDecisions {
			key := flowFrameKey(step.Loop.CollectionReference)
			variable, declared := frame.variables[key]
			if !declared || !variable.IsCollection || !strings.EqualFold(variable.DataType, "SObject") || !frame.assigned[key] {
				return false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: before-save flow loop %s requires an assigned record collection", step.Loop.Name)
			}
		}
		if handled, changed, err := e.flowCorePrimitiveLoop(flowName, objectName, record, definition, step.Loop, frame); handled {
			return changed, err
		}
		collection, ok := frame.flowCollection(step.Loop.CollectionReference)
		if !ok {
			if frame.pendingLoopLookups[flowFrameKey(step.Loop.CollectionReference)] {
				return false, nil
			}
			return false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow loop %s references unknown collection %s", step.Loop.Name, step.Loop.CollectionReference)
		}
		currentItem := strings.TrimSpace(step.Loop.CurrentItemReference)
		if currentItem == "" {
			currentItem = step.Loop.Name
		}
		key := flowFrameKey(currentItem)
		previous, hadPrevious := frame.records[key]
		previousDefault := frame.nullRecordDefaults[key]
		changed := false
		desc := strings.EqualFold(step.Loop.IterationOrder, "Desc")
		for i := range collection {
			path := frame.savePath
			frame.savePath = path + step.Loop.Name + "[" + strconv.Itoa(i) + "]."
			if desc {
				i = len(collection) - 1 - i
			}
			frame.records[key] = collection[i].Clone()
			delete(frame.nullRecordDefaults, key)
			stepChanged, err := e.applyFlowLoopBody(flowName, objectName, record, definition, step.Loop.Steps, frame)
			frame.savePath = path
			if err != nil {
				return changed, err
			}
			changed = changed || stepChanged
		}
		if hadPrevious {
			frame.records[key] = previous
		} else {
			delete(frame.records, key)
		}
		if previousDefault {
			frame.nullRecordDefaults[key] = true
		}
		return changed, nil
	case "decision":
		branch, ok, err := e.selectFlowStepBranch(step.Branches, *record, definition, frame)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
		return e.applyFlowStepsWithFrame(flowName, objectName, record, definition, branch.Steps, frame)
	case "recordDelete":
		deleted, err := e.executeFlowRecordDelete(step.RecordDelete, *record, definition, frame)
		if err != nil {
			return false, err
		}
		e.traceAutomation("apex.flow.record_delete", map[string]any{
			"flow":   flowName,
			"delete": step.RecordDelete.Name,
			"object": step.RecordDelete.ObjectName,
			"record": string(record.ID),
			"count":  deleted,
		})
	case "subflow":
		if err := e.executeFlowSubflow(step.Subflow, *record, definition, frame); err != nil {
			return false, err
		}
		e.traceAutomation("apex.flow.subflow", map[string]any{
			"flow":    flowName,
			"subflow": step.Subflow.FlowName,
			"record":  string(record.ID),
		})
	case "wait":
		return false, e.pauseFlowInterview(flowName, step, frame)
	case "customError":
		msg := ""
		var numberConstants map[string]string
		if len(step.CustomError.Messages) > 0 {
			msg = step.CustomError.Messages[0].Message
			numberConstants = step.CustomError.Messages[0].NumberConstants
		}
		if msg == "" {
			msg = step.CustomError.Description
		}
		if msg == "" {
			msg = step.CustomError.Name
		}
		var formulas, resources map[string]string
		var fields []string
		if len(step.CustomError.Messages) > 0 {
			formulas = step.CustomError.Messages[0].Formulas
			resources = step.CustomError.Messages[0].ResourceFormulas
			if field := step.CustomError.Messages[0].Field; field != "" {
				fields = []string{field}
			}
		}
		capturedFormula := flowCapturedCustomErrorFormula(msg, formulas, frame)
		var rendered, fault = e.renderFlowCustomErrorMessageForAPI(msg, frame, numberConstants, formulas, resources, step.CustomError.APIVersion)
		if fault {
			return false, flowMergeUnhandledFault{}
		}
		msg = rendered
		return false, &flowCustomErrorFailure{cause: dmlErrorf("FIELD_CUSTOM_VALIDATION_EXCEPTION", fields, "%s", msg), capturedFormula: capturedFormula}
	case "transform":
		if err := e.applyFlowTransformStep(step.Transform, frame); err != nil {
			return false, err
		}
	case "collectionProcessor":
		if err := e.applyFlowCollectionProcessorStep(step.CollectionProcessor, *record, definition, frame); err != nil {
			return false, err
		}
	default:
		return false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow step kind %q is not supported", step.Kind)
	}
	return false, nil
}

func flowFrameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// Only loops can consume an unexecuted automatic Get Records collection.
func (f *flowFrame) declareLoopLookupCollections(lookups []storage.FlowRecordLookup) {
	for _, lookup := range lookups {
		key := flowFrameKey(lookup.Name)
		if !lookup.StoreOutputAutomatically || lookup.GetFirstRecordOnly || key == "" {
			continue
		}
		if f.pendingLoopLookups == nil {
			f.pendingLoopLookups = make(map[string]bool)
		}
		f.pendingLoopLookups[key] = true
	}
}

func (f *flowFrame) flowCollection(name string) ([]storage.Record, bool) {
	key := flowFrameKey(name)
	if records, ok := f.collections[key]; ok {
		return records, true
	}
	if collection, ok := f.lookupCollections[key]; ok {
		return collection.records, true
	}
	if field, ok := f.apexField(name); ok {
		return field.Items, field.Items != nil
	}
	return nil, false
}

func (e *Engine) applyFlowAssignmentStep(assignment storage.FlowAssignment, frame *flowFrame) error {
	operator := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(assignment.Operator), " ", ""))
	if operator == "" {
		operator = "assign"
	}
	target := strings.TrimSpace(assignment.Target)
	if target == "" {
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s has empty target", assignment.Name)
	}
	if operator != "add" && frame.apexDates != nil {
		// The target takes the place of its old entries, also those from Apex.
		delete(frame.apexDates, flowFrameKey(target))
		if frame.apexDates[flowFrameKey(assignment.SourceField)] {
			frame.apexDates[flowFrameKey(target)] = true
		}
	}
	if handled, err := e.flowRecordNumericArithmetic(assignment, operator, frame); handled {
		return err
	}
	if handled, err := e.flowCoreApplyDeclaredAssignment(assignment, operator, frame); handled {
		return err
	}
	if handled, err := e.flowCoreApplyPrimitiveAssignment(assignment, operator, frame); handled {
		return err
	}
	switch operator {
	case "assigncount":
		records, ok := frame.flowCollection(assignment.SourceField)
		size := len(records)
		if !ok {
			size, ok = flowDeclaredCollectionSize(assignment.SourceField, frame)
		}
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s references unknown collection %s", assignment.Name, assignment.SourceField)
		}
		count := storage.IntegerValue(int64(size))
		// A field of a record takes the count, as with an ordinary assignment.
		// NATIVE flow-query-rows/org.tsv bAll_1 and bAll_3 istest 50.0 62.0 67.0 68.0.
		// Apex saved before API 50 keeps the empty field of v0.5.4.
		if name, field, dotted := strings.Cut(target, "."); dotted && !strings.Contains(field, ".") && !e.EarlierRefusalsOnly {
			if record, found := frame.records[flowFrameKey(name)]; !flowApexRecord(record) && (found || flowFrameSObjectVariable(frame, flowFrameKey(name))) {
				frame.records[flowFrameKey(name)], _ = frame.writeField(record.Clone(), strings.TrimSpace(field), FlowApexField{Scalar: count})
				return nil
			}
		}
		frame.setScalar(target, count)
		return nil
	case "add", "addatstart":
		source, ok := frame.assignmentSource(assignment.SourceField)
		if output, found := frame.lookupOutputs[flowFrameKey(assignment.SourceField)]; !ok && found && output.record.ID != "" {
			// The one record of a Get Records.
			// NATIVE flow_same_record_twice/org.tsv DeleteSingle istest 50.0 62.0 67.0 68.0
			source, ok = output.record, true
		}
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s references unknown record %s", assignment.Name, assignment.SourceField)
		}
		key := flowFrameKey(target)
		items := frame.collections[key]
		if field, nested := frame.apexField(target); nested {
			items = field.Items
		}
		item := frame.assignmentRecord(source)
		if operator == "addatstart" {
			items = append([]storage.Record{item}, items...)
		} else {
			items = append(items, item)
		}
		frame.setCollection(target, items)
		if flowApexRecord(source) {
			frame.assigned[key] = true
		}
		if operator == "add" && flowFrameKey(assignment.SourceField) == flowFrameKey("$Record__Prior") {
			frame.priorCollections[key] = true
		}
		return nil
	case "assign", "equalto":
		if e.assignFlowApexField(assignment, frame) {
			return nil
		}
		dot := strings.LastIndex(target, ".")
		if dot <= 0 || dot == len(target)-1 {
			if variable, declared := frame.variables[flowFrameKey(target)]; declared && !variable.IsCollection && flowVariableRecordCollection(variable) {
				delete(frame.subflowInputs, flowFrameKey(target))
				if flowClearedLookupOutputCopied(assignment, variable, frame) {
					return nil
				}
				if output, found := frame.lookupOutputs[flowFrameKey(assignment.SourceField)]; found {
					frame.records[flowFrameKey(target)] = output.record.Clone()
					delete(frame.scalars, flowFrameKey(target))
					delete(frame.nullRecordDefaults, flowFrameKey(target))
					frame.assigned[flowFrameKey(target)] = true
					return nil
				}
				// A record input supplied as scalar null (or defaulted null) keeps the
				// scalar-null route below; only a present record is copied by value.
				sourceKey := flowFrameKey(assignment.SourceField)
				_, sourceScalar := frame.scalars[sourceKey]
				if record, found := frame.assignmentSource(assignment.SourceField); found && !sourceScalar && !frame.nullRecordDefaults[sourceKey] {
					frame.records[flowFrameKey(target)] = frame.assignmentRecord(record)
					delete(frame.scalars, flowFrameKey(target))
					delete(frame.nullRecordDefaults, flowFrameKey(target))
					frame.assigned[flowFrameKey(target)] = true
					return nil
				}
				if e.flowNullRecordVariableAssigned(assignment, operator, variable, frame) {
					return nil
				}
			}
			// Collection variables are stored separately from scalar values in a
			// Flow frame. Salesforce permits assigning one SObject collection to
			// another, including a collection supplied to an Apex interview.
			// Preserve that shape before resolving scalar references.
			if sourceRecords, ok := frame.flowCollection(assignment.SourceField); ok {
				frame.setCollection(target, frame.assignmentRecords(sourceRecords))
				frame.assigned[flowFrameKey(target)] = true
				return nil
			}
			value, ok, handled := e.flowRecordTextAssignmentValue(assignment, frame)
			if !handled {
				value, ok = e.flowStringAssignmentValue(assignment, frame)
			}
			if variable, declared := frame.variables[flowFrameKey(target)]; declared && !variable.IsCollection && strings.EqualFold(strings.TrimSpace(variable.DataType), "String") && (!ok || value.Kind != storage.ValueString || assignment.FormulaType != "" && assignment.LiteralValue != "") {
				value, ok = e.flowTextSource(assignment, value, ok, frame)
			} else if declared && !variable.IsCollection && ok {
				value = flowDayOrTime(value, variable.DataType)
			}
			if !ok {
				return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s has unsupported value", assignment.Name)
			}
			frame.scalars[flowFrameKey(target)] = value
			frame.assigned[flowFrameKey(target)] = true
			return nil
		}
		recordName := flowFrameKey(target[:dot])
		fieldName := strings.TrimSpace(target[dot+1:])
		value, ok := e.flowFrameValue(assignment, frame)
		value = flowPlain(value)
		// Metadata lowers a triggering record's parent reference to a relative
		// path. A parent is read from the org, rather than an interview record.
		if !ok && e.Org != nil && strings.Count(assignment.SourceField, ".") == 1 {
			if source, present := frame.records[flowFrameKey("$Record")]; present {
				if objectName, modeled := storage.ResolveObjectName(*e.Org, source.Object); modeled {
					value, ok = e.flowRefsRelationshipValue(assignment.SourceField, source, e.Org.Objects[objectName].Definition)
				}
			}
		}
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s has unsupported value", assignment.Name)
		}
		record := frame.records[recordName]
		output, lookupTarget := frame.lookupOutputs[recordName]
		if lookupTarget {
			record = output.record.Clone()
		}
		record, _ = frame.writeField(record, fieldName, FlowApexField{Scalar: value})
		if id := idFromStorageValue(value); strings.EqualFold(fieldName, "Id") && value.Kind == storage.ValueID && id != "" && !lookupTarget && flowFrameSObjectVariable(frame, recordName) {
			// An Id assigned to an SObject variable is its record Id; a later
			// {!Var.Id} reads it (flow_criteria_shapes/org.tsv pb rows).
			record.ID = id
		}
		frame.records[recordName] = record
		if lookupTarget {
			output.record = record
			frame.lookupOutputs[recordName] = output
		}
		delete(frame.nullRecordDefaults, recordName)
		frame.assigned[flowFrameKey(target)] = true
		return nil
	case "additem":
		dot := strings.LastIndex(target, ".")
		if dot <= 0 || dot == len(target)-1 {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s AddItem requires record.field target", assignment.Name)
		}
		recordName := flowFrameKey(target[:dot])
		fieldName := strings.TrimSpace(target[dot+1:])
		item, ok := e.flowFrameValue(assignment, frame)
		item = flowPlain(item)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s has unsupported value", assignment.Name)
		}
		if key, path, apex := frame.apexPath(target); apex {
			recordName, fieldName = key, path
		}
		record := frame.records[recordName]
		existing, _ := frame.scalarField(record, fieldName)
		itemStr := strings.TrimSpace(workflowValueString(item))
		if e.InvocableFlow {
			// Scratch-org rows (API 62): an unsaved record keeps the raw text.
			// Null plus item is the item, null plus null is "", a present
			// value (even "") gets "; item", and a null item leaves it as is.
			switch {
			case existing.Kind != storage.ValueString:
				existing = storage.StringValue(itemStr)
			case itemStr != "":
				existing = storage.StringValue(existing.String + "; " + itemStr)
			}
			frame.records[recordName], _ = frame.writeField(record, fieldName, FlowApexField{Scalar: existing})
			delete(frame.nullRecordDefaults, recordName)
			return nil
		}
		if existing.Kind != storage.ValueString {
			existing = storage.StringValue("")
		}
		if itemStr != "" {
			if existing.String == "" {
				existing = storage.StringValue(itemStr)
			} else {
				existing = storage.StringValue(existing.String + ";" + itemStr)
			}
		}
		frame.records[recordName], _ = frame.writeField(record, fieldName, FlowApexField{Scalar: existing})
		delete(frame.nullRecordDefaults, recordName)
		return nil
	case "subtract":
		left, ok := e.flowFrameReferenceValue(target, frame)
		if !ok {
			left = storage.IntegerValue(0)
		}
		right, ok := e.flowFrameValue(assignment, frame)
		if !ok {
			right = storage.IntegerValue(0)
		}
		if left.Kind == storage.ValueInteger && right.Kind == storage.ValueInteger {
			frame.setScalar(target, storage.IntegerValue(left.Integer-right.Integer))
			return nil
		}
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s Subtract operator requires numeric operands", assignment.Name)
	case "removefirst":
		records, ok := frame.flowCollection(target)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s references unknown collection %s", assignment.Name, target)
		}
		if len(records) > 0 {
			records = records[1:]
		}
		frame.setCollection(target, records)
		return nil
	case "removeall":
		if !frame.setApexField(target, FlowApexField{Items: []storage.Record{}}) {
			delete(frame.collections, flowFrameKey(target))
		}
		return nil
	case "removeafterfirst":
		records, ok := frame.flowCollection(target)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s references unknown collection %s", assignment.Name, target)
		}
		if len(records) > 0 {
			frame.setCollection(target, records[:1])
		}
		return nil
	case "removebeforefirst":
		records, ok := frame.flowCollection(target)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s references unknown collection %s", assignment.Name, target)
		}
		if len(records) > 0 {
			frame.setCollection(target, records[len(records)-1:])
		}
		return nil
	case "removeposition":
		records, ok := frame.flowCollection(target)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s references unknown collection %s", assignment.Name, target)
		}
		posValue, ok := e.flowFrameValue(assignment, frame)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s RemovePosition has unsupported position value", assignment.Name)
		}
		pos := int(posValue.Integer)
		if pos >= 0 && pos < len(records) {
			frame.setCollection(target, append(records[:pos], records[pos+1:]...))
		}
		return nil
	case "removeuncommon":
		targetRecords, ok := frame.flowCollection(target)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s references unknown collection %s", assignment.Name, target)
		}
		sourceRecords, ok := frame.flowCollection(assignment.SourceField)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s references unknown source collection %s", assignment.Name, assignment.SourceField)
		}
		sourceSet := make(map[string]bool, len(sourceRecords))
		for _, r := range sourceRecords {
			if id, ok := frame.flowRecordID(r); ok {
				sourceSet[string(id)] = true
			}
		}
		filtered := make([]storage.Record, 0, len(targetRecords))
		for _, r := range targetRecords {
			id, ok := frame.flowRecordID(r)
			if !ok || !sourceSet[string(id)] {
				filtered = append(filtered, r)
			}
		}
		frame.setCollection(target, filtered)
		return nil
	default:
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s operator %q is not supported", assignment.Name, assignment.Operator)
	}
}

func (e *Engine) flowFrameValue(assignment storage.FlowAssignment, frame *flowFrame) (storage.Value, bool) {
	if text, ok := e.flowMergedText(assignment.Merge, frame); ok {
		return storage.StringValue(text), true
	}
	if strings.TrimSpace(assignment.SourceField) != "" {
		if value, ok := e.flowFrameReferenceValue(assignment.SourceField, frame); ok {
			return value, true
		}
		// A field of the record that started the flow, of the type of the variable.
		return e.flowAssignedRecordValue(assignment, frame)
	}
	if strings.TrimSpace(assignment.Formula) != "" {
		return e.flowContextFormulaValue(assignment.Formula, frame)
	}
	if strings.TrimSpace(assignment.LiteralValue) != "" {
		return storage.StringValue(assignment.LiteralValue), true
	}
	return storage.NullValue(), true
}

func cloneFlowTextTemplates(templates map[string]string) map[string]string {
	if len(templates) == 0 {
		return nil
	}
	cloned := make(map[string]string, len(templates))
	for name, text := range templates {
		cloned[flowFrameKey(name)] = text
	}
	return cloned
}

func flowFrameFormulaValue(expression string, frame *flowFrame) (storage.Value, bool) {
	if frame == nil {
		return storage.Value{}, false
	}
	value, _, ok := evaluateFlowFormulaParser(formulaParser{tokens: tokenizeFormula(html.UnescapeString(expression)), record: flowFrameFormulaRecord(frame), preserveNumericNull: !frame.processInterview, flowNumberNulls: !frame.processInterview, flowReference: frame.apexFormulaReference})
	return value, ok
}

// Scalar-consuming Flow operations retain their existing frame binding and
// text semantics while evaluating globals for the current principal.
func (e *Engine) flowFrameFormulaValue(expression string, frame *flowFrame, captured bool) (storage.Value, bool) {
	if frame == nil {
		return storage.Value{}, false
	}
	record := flowFrameFormulaRecord(frame)
	if captured {
		record = flowFrameCapturedFormulaRecord(frame, expression)
	}
	e.flowFormulaIDs(&record, frame)
	value, _, ok := evaluateFlowFormulaParser(formulaParser{tokens: tokenizeFormula(html.UnescapeString(expression)), record: record, org: e.Org, userID: e.systemUserID(), permissionUserFields: e.PermissionUserFields, permissionSources: e.formulaPermissionSources, preserveNumericNull: !frame.processInterview, flowNumberNulls: !frame.processInterview, flowReference: frame.apexFormulaReference})
	return value, ok
}

func flowFrameFormulaRecord(frame *flowFrame) storage.Record {
	return flowFrameFormulaRecordWithCurrentRecord(frame, nil)
}

func flowFrameFormulaRecordWithCurrentRecord(frame *flowFrame, currentRecord *storage.Record) storage.Record {
	record := storage.Record{Fields: make(map[string]storage.Value)}
	for name, value := range frame.scalars {
		record.Fields[name] = value.Clone()
	}
	for name, source := range frame.records {
		if flowApexRecord(source) {
			continue
		}
		if name == flowFrameKey("$Record") {
			if currentRecord != nil {
				source = *currentRecord
			}
			flowFrameFormulaRecordOwner(record.Fields, "", source)
			for field, value := range source.Fields {
				record.Fields[field] = value.Clone()
			}
			if source.ID != "" {
				record.Fields["Id"] = storage.IDValue(source.ID)
			}
		}
		flowFrameFormulaRecordFields(record.Fields, name, source)
	}
	for name, output := range frame.lookupOutputs {
		flowFrameFormulaRecordFields(record.Fields, name, output.record)
	}
	return record
}

func flowFrameCapturedFormulaRecord(frame *flowFrame, expression string) storage.Record {
	record := flowFrameFormulaRecord(frame)
	if !frame.capturedFormulaBindings {
		return record
	}
	for _, token := range tokenizeFormula(html.UnescapeString(expression)) {
		if token.typ != formulaTokenIdent || strings.Contains(token.text, ".") {
			continue
		}
		name := flowFrameKey(token.text)
		variable, declared := frame.variables[name]
		if !declared || variable.IsCollection || !strings.EqualFold(variable.DataType, "String") {
			continue
		}
		value, present := frame.scalars[name]
		if !present {
			if variable.DefaultValue != nil {
				continue
			}
			value = storage.NullValue()
		}
		for field := range record.Fields {
			if strings.EqualFold(field, name) {
				delete(record.Fields, field)
			}
		}
		record.Fields[name] = value.Clone()
	}
	return record
}

func evaluateFlowFormulaValue(expression string, record storage.Record) (storage.Value, bool, bool) {
	return evaluateFlowFormulaTokens(tokenizeFormula(html.UnescapeString(expression)), record)
}

func evaluateFlowFormulaTokens(tokens []formulaToken, record storage.Record) (storage.Value, bool, bool) {
	parser := formulaParser{tokens: tokens, record: record}
	return evaluateFlowFormulaParser(parser)
}

func evaluateFlowFormulaParser(parser formulaParser) (storage.Value, bool, bool) {
	value, ok := parser.parseExpression()
	if !ok || parser.peek().typ != formulaTokenEOF {
		return storage.Value{}, false, false
	}
	if value.kind == formulaNull {
		return storage.NullValue(), true, true
	}
	switch value.kind {
	case formulaBool:
		return storage.BooleanValue(value.bool), false, true
	case formulaNumber:
		text := value.asString()
		if !strings.ContainsAny(text, ".eE") {
			if integer, err := strconv.ParseInt(text, 10, 64); err == nil {
				return storage.IntegerValue(integer), false, true
			}
		}
		return storage.DecimalValue(text), false, true
	case formulaDate:
		if formulaDateTextIncludesTime(value.text) {
			return storage.DateTimeValue(value.text), false, true
		}
		return storage.DateValue(value.text), false, true
	default:
		// A finished flow formula reads BR() as a line feed (org capture
		// flow_br_surfaces, API 62 and 67).
		return storage.StringValue(renderFormulaBR(value, true).asString()), false, true
	}
}

func flowFrameFormulaRecordFields(fields map[string]storage.Value, prefix string, source storage.Record) {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return
	}
	flowFrameFormulaRecordOwner(fields, prefix+".", source)
	if source.ID != "" {
		fields[prefix+".Id"] = storage.IDValue(source.ID)
	}
	for name, value := range source.Fields {
		fields[prefix+"."+name] = value.Clone()
	}
}

func flowFrameFormulaRecordOwner(fields map[string]storage.Value, prefix string, source storage.Record) {
	// Persisted standard owners live in System; explicit Flow values retain
	// precedence, including null and differently cased field names.
	if _, explicit := source.GetField("OwnerId"); !explicit && !source.HasExplicitNull("OwnerId") && source.System.OwnerID != "" {
		fields[prefix+"OwnerId"] = storage.IDValue(source.System.OwnerID)
	}
}

func (e *Engine) flowFrameReferenceValue(reference string, frame *flowFrame) (storage.Value, bool) {
	return e.flowFrameReferenceValueWithTemplates(reference, frame, make(map[string]bool))
}

// flowFrameReferenceValueWithTemplates is the generic frame resolver used by
// assignments, decisions, formulas, templates, Create and Delete Records. It
// never applies the audit fallback: no native row observes a system-only
// LastModifiedDate through those readers, so it stays null as before.
func (e *Engine) flowFrameReferenceValueWithTemplates(reference string, frame *flowFrame, templateStack map[string]bool) (storage.Value, bool) {
	return e.flowFrameReferenceValueAudit(reference, frame, templateStack, false)
}

// flowFrameReferenceValueAudit resolves a frame reference. With audit set,
// the triggering $Record's system LastModifiedDate answers a reference that
// carries no explicit value. Only flowRecordUpdateAuditSourceValue sets it.
func (e *Engine) flowFrameReferenceValueAudit(reference string, frame *flowFrame, templateStack map[string]bool, audit bool) (storage.Value, bool) {
	if frame == nil {
		return storage.Value{}, false
	}
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return storage.Value{}, false
	}
	if date, ok := e.flowCurrentDate(reference, frame); ok {
		return date, true
	}
	if strings.EqualFold(reference, "$User.Id") {
		return e.flowCurrentUserID()
	}
	if strings.Contains(reference, ":") {
		if value, ok := e.flowTypedUserID(reference, frame); ok {
			return value, true
		}
	}
	if frame.apiTemplateRendering && e.flowFaultInTest() {
		if value, ok := e.flowAPIReference(reference); ok {
			return value, true
		}
		if expression, ok := frame.templateAPIFormulas[flowFrameKey(reference)]; ok {
			return e.flowContextFormulaValue(expression, frame)
		}
	}
	if key, path, apex := frame.apexPath(reference); apex {
		return frame.scalarField(frame.records[key], path)
	}
	if value, ok := frame.scalars[flowFrameKey(reference)]; ok {
		return value.Clone(), true
	}
	namespace := ""
	if e != nil && e.Org != nil {
		namespace = e.Org.Namespace
	}
	if value, explicitNull, ok := flowLookupSourceValue(reference, frame.lookupOutputs, namespace); ok {
		if explicitNull {
			return storage.NullValue(), true
		}
		return value, true
	}
	if e.Org != nil && (e.InvocableFlow || !frame.beforeSaveDecisions) {
		if name, path, nested := strings.Cut(reference, "."); nested {
			if output, ok := frame.lookupOutputs[flowFrameKey(name)]; ok {
				if value, ok := e.flowRefsRelationshipValue(path, output.record, output.definition); ok {
					return value, true
				}
			}
			if record, present := frame.records[flowFrameKey(name)]; present && strings.Contains(path, ".") {
				if objectName, modeled := storage.ResolveObjectName(*e.Org, record.Object); modeled {
					definition := e.Org.Objects[objectName].Definition
					if value, ok := e.flowRefsRelationshipValue(path, record, definition); ok {
						return value, true
					}
					if value, ok := sourceRecordResolvedFieldValue(record, definition, namespace, path); ok {
						return value, true
					}
				}
			}
		}
	}
	if template, ok := frame.textTemplates[flowFrameKey(reference)]; ok {
		key := flowFrameKey(reference)
		if templateStack[key] {
			return storage.Value{}, false
		}
		templateStack[key] = true
		previousAPI := frame.apiTemplateRendering
		frame.apiTemplateRendering = frame.apiTemplateEnabled && e.flowFaultInTest() && (strings.Contains(strings.ToLower(template), "$api.") || len(frame.templateAPIFormulas) > 0)
		defer func() { frame.apiTemplateRendering = previousAPI }()
		value, ok := renderFlowTextTemplate(template, frame, func(name string) (storage.Value, bool) {
			return e.flowFrameReferenceValueAudit(name, frame, templateStack, audit)
		})
		delete(templateStack, key)
		return value, ok
	}
	dot := strings.LastIndex(reference, ".")
	if dot <= 0 || dot == len(reference)-1 {
		return storage.Value{}, false
	}
	record, ok := frame.records[flowFrameKey(reference[:dot])]
	if !ok {
		return storage.Value{}, false
	}
	field := strings.TrimSpace(reference[dot+1:])
	record = storage.WithReadStatusFlags(e.Org, record)
	value, ok := sourceRecordFieldValue(record, field)
	if !ok {
		switch {
		case audit && strings.EqualFold(strings.TrimSpace(reference[:dot]), "$Record") && strings.EqualFold(field, "LastModifiedDate") && !record.HasExplicitNull(field) && record.System.LastModifiedDate != "":
			return storage.DateTimeValue(record.System.LastModifiedDate), true
		}
	}
	if !ok {
		return storage.NullValue(), true
	}
	return value.Clone(), true
}

func renderFlowTextTemplate(template string, frame *flowFrame, resolve func(string) (storage.Value, bool)) (storage.Value, bool) {
	if resolve == nil {
		return storage.Value{}, false
	}
	var rendered strings.Builder
	for offset := 0; offset < len(template); {
		start := strings.Index(template[offset:], "{!")
		if start < 0 {
			rendered.WriteString(template[offset:])
			break
		}
		start += offset
		rendered.WriteString(template[offset:start])
		end := strings.IndexByte(template[start+2:], '}')
		if end < 0 {
			rendered.WriteString(template[start:])
			break
		}
		end += start + 2
		reference := strings.TrimSpace(template[start+2 : end])
		if reference != "" {
			value, ok := resolve(reference)
			if !ok {
				return storage.Value{}, false
			}
			rendered.WriteString(workflowValueString(value))
		}
		offset = end + 1
	}
	return storage.StringValue(rendered.String()), true
}

func (e *Engine) executeFlowRecordCreateCollection(create storage.FlowRecordCreate, frame *flowFrame) (int, error) {
	records, ok := frame.flowCollection(create.InputReference)
	if !ok {
		return 0, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record create %s references unknown collection %s", create.Name, create.InputReference)
	}
	targetName, ok := e.flowCreateTargetObjectName(create.ObjectName)
	if !ok {
		return 0, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record create %s targets unknown object %s", create.Name, create.ObjectName)
	}
	target := e.Org.Objects[targetName]
	rows := make([]storage.Record, 0, len(records))
	for _, source := range records {
		record := source.Clone()
		record.Object = targetName
		record.ID = ""
		stripFlowRecordCreateIgnoredFields(target.Definition, e.Org.Namespace, &record)
		if record.ExplicitNulls == nil {
			record.ExplicitNulls = make(map[string]bool)
		}
		rows = append(rows, record)
	}
	// The interviews of a save batch share one insert of their staged rows
	// (CollectFlowCreates), as for a field-assignment create.
	if len(rows) > 0 && e.stageFlowCreateRows(create, targetName, rows, true) {
		return len(records), nil
	}
	// The created rows' triggers can query the rows staged so far (NATIVE
	// r6c-probes org.tsv:2-5 p1_anon, p1n_anon 62.0 67.0).
	if err := e.beforeFlowCreate(); err != nil {
		return 0, err
	}
	// The collection saves with one insert through the host's Apex DML, so
	// the created object's triggers see every row in one Trigger.new and its
	// record-triggered Flows run (NATIVE
	// internal/apextest/testdata/conformance/s043-flowcreate-input/org.tsv:4-5 fc_anon anonymous
	// 62.0 67.0: Trigger.new.size() = 2).
	// A failed row faults the Flow as a field-assignment create does: a
	// fault connector handles it, and without one the triggering save fails
	// with FIELD_CUSTOM_VALIDATION_EXCEPTION (NATIVE
	// internal/apextest/testdata/conformance/s043-flowcreate-input/org.tsv:6-9
	// ff_anon, fn_anon anonymous 62.0 67.0).
	if _, err := e.insertFlowCreate(create, rows); err == errFlowStopped {
		return 0, err
	} else if err != nil {
		return 0, e.flowCreateError(invocableFlowActionRecordCreateError(targetName, create.Name, err), err)
	}
	// The records of the collection receive their Ids, for the elements
	// after this one (NATIVE flow_fault_side_effects/org.tsv MakeRows,
	// MakeThenDrop, MakeThenEdit istest 50.0 62.0 67.0 68.0).
	key := flowFrameKey(create.InputReference)
	if stored, ok := frame.collections[key]; ok && len(stored) == len(rows) {
		stored = slices.Clone(stored)
		for i := range stored {
			stored[i] = stored[i].Clone()
			stored[i].ID = rows[i].ID
		}
		frame.collections[key] = stored
	}
	return len(records), nil
}

func (e *Engine) executeFlowRecordCreateRecord(create storage.FlowRecordCreate, source storage.Record) (storage.ID, error) {
	targetName, ok := e.flowCreateTargetObjectName(create.ObjectName)
	if !ok {
		return "", dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record create %s targets unknown object %s", create.Name, create.ObjectName)
	}
	record := source.Clone()
	record.Object = targetName
	record.ID = ""
	stripFlowRecordCreateIgnoredFields(e.Org.Objects[targetName].Definition, e.Org.Namespace, &record)
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	if record.ExplicitNulls == nil {
		record.ExplicitNulls = make(map[string]bool)
	}
	// Nothing reads the created Id (flowInputCreateBatchable), so the row
	// joins the save batch's insert, as for a field-assignment create.
	if e.stageFlowCreateRows(create, targetName, []storage.Record{record}, false) {
		return "", nil
	}
	// The created row's triggers can query the rows staged so far (NATIVE
	// r6c-probes org.tsv:2-5 p1_anon, p1n_anon 62.0 67.0).
	if err := e.beforeFlowCreate(); err != nil {
		return "", err
	}
	// Saved through the host's Apex DML, so the created object's triggers and
	// record-triggered Flows run (NATIVE
	// internal/apextest/testdata/conformance/s043-flowcreate-input/org.tsv:2-3 fv_anon anonymous
	// 62.0 67.0).
	rows := []storage.Record{record}
	if _, err := e.insertFlowCreate(create, rows); err == errFlowStopped {
		return "", err
	} else if err != nil {
		return "", e.flowCreateError(invocableFlowActionRecordCreateError(targetName, create.Name, err), err)
	}
	return rows[0].ID, nil
}

// Flow record variables can contain fields that are readable on the source
// record but cannot be written by a new-record operation (for example
// CreatedDate or a compound address). Salesforce ignores those values for a
// record-variable Create Records element. Keep ordinary Apex DML writeability
// checks strict and remove them only from this Flow-specific path.
func stripFlowRecordCreateIgnoredFields(definition storage.ObjectDefinition, namespace string, record *storage.Record) {
	if record == nil {
		return
	}
	for field := range record.Fields {
		canonical, ok := storage.ResolveFieldName(definition, namespace, field)
		if isSystemManagedReadonlyField(field) || (ok && !storage.FieldFlagValue(definition.Fields[canonical].Createable, true)) {
			delete(record.Fields, field)
		}
	}
	for field := range record.ExplicitNulls {
		canonical, ok := storage.ResolveFieldName(definition, namespace, field)
		if isSystemManagedReadonlyField(field) || (ok && !storage.FieldFlagValue(definition.Fields[canonical].Createable, true)) {
			delete(record.ExplicitNulls, field)
		}
	}
	record.System = storage.SystemFields{}
}

func (e *Engine) executeFlowRecordUpdate(update storage.FlowRecordUpdate, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) (updated int, err error) {
	objectName := update.ObjectName
	if parent, ok := e.flowParentRelationshipObject(update.InputReference, sourceDefinition); ok {
		objectName = parent
	}
	targetName, ok := storage.ResolveObjectName(*e.Org, objectName)
	if !ok {
		return 0, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s targets unknown object %s", update.Name, update.ObjectName)
	}
	// A failed multi-row Update Records must unwind before its fault connector.
	beginBatch := func(records []storage.Record) func() {
		markSavedFields := func() {
			if strings.TrimSpace(update.InputReference) == "" {
				for _, record := range records[:updated] {
					frame.recordBatchUpdateFields(source, record)
				}
			}
		}
		if len(records) < 2 || e.recordTriggeredFlow == 0 || e.InvocableFlowRecordUpdater != nil || e.hostFlowUpdate(records) {
			return markSavedFields
		}
		var publish func(bool)
		if e.ChangeObserver != nil && e.ChangeCheckpoint == nil {
			publish = e.bufferChanges()
		}
		finish := e.beginDMLTransaction(e.IsolationJournal == nil, true)
		var restoreEffects func()
		if e.BeginFlowRecordUpdate != nil {
			_, restoreEffects = e.BeginFlowRecordUpdate(targetName)
		}
		collected := e.flowSourceUpdateMark()
		return func() {
			err = finish(err)
			if err != nil {
				updated = 0
				e.dropFlowSourceUpdates(collected)
				if restoreEffects != nil {
					restoreEffects()
				}
			}
			if publish != nil {
				publish(err == nil)
			}
			markSavedFields()
		}
	}
	save := func(rows []storage.Record) (int, error) {
		checkAccess, accessErr := e.flowInputAccess(frame, update.InputReference, rows, e.hostFlowUpdate(rows))
		if accessErr != nil {
			return 0, accessErr
		}
		if frame != nil && frame.targetSaves != nil && (len(rows) == 0 || e.hostFlowUpdate(rows)) {
			e.stageFlowUpdates(frame, update, source, sourceDefinition, targetName, rows, checkAccess)
			for _, row := range rows {
				frame.recordBatchUpdateFields(source, row)
			}
			return len(rows), nil
		}
		finish := beginBatch(rows)
		updated, err = e.saveFlowUpdates(rows, checkAccess)
		finish()
		if err != nil {
			if _, rowFailure := err.(dmlError); !rowFailure && e.hostFlowUpdate(rows) {
				return updated, err
			}
			return updated, e.flowUpdateError(dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s failed: %v", update.Name, err), err, flowRecordIDs(rows))
		}
		return updated, nil
	}
	if strings.TrimSpace(update.InputReference) != "" {
		if frame.beforeDelete && updatesDeletedRecord(update) {
			return save([]storage.Record{e.deletedRecordEdit(source)})
		}
		if lookup, parent, children := e.flowRelatedChildren(update.InputReference, targetName, source, sourceDefinition); children {
			records, err := e.flowRelatedChildUpdates(update, targetName, lookup, parent, source, sourceDefinition, frame)
			if err != nil {
				return 0, err
			}
			return save(records)
		}
		if id, modeled := e.flowTriggeringRelationshipRecordID(update.InputReference, targetName, source, sourceDefinition); modeled {
			if id == "" {
				return save(nil)
			}
			if err := e.chargeFlowRelatedQuery(update, frame); err != nil {
				return 0, err
			}
			target, _, err := e.object(targetName)
			if err != nil {
				return 0, err
			}
			_, candidate, found := storage.LookupRecordByID(target.Records, id)
			if !found || candidate.System.IsDeleted {
				return save(nil)
			}
			matches, ok := e.evaluateFlowRecordUpdateCriteria(update, candidate, target.Definition, source, sourceDefinition, frame)
			if !ok {
				return 0, e.flowFilterFailure("Update Records", update.Name, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s has unsupported criteria", update.Name))
			}
			if !matches {
				return save(nil)
			}
			record, ok := e.flowRecordUpdateRecord(update, id, targetName, target.Definition, source, sourceDefinition, frame, true)
			if !ok {
				return 0, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s has unsupported assignment", update.Name)
			}
			if err := e.chargeFlowQueryRows(frame, "update", update.Name, []storage.ID{id}, false); err != nil {
				return 0, err
			}
			return save([]storage.Record{record})
		}
		if output, ok := frame.lookupOutputs[flowFrameKey(update.InputReference)]; ok {
			target, _, err := e.object(targetName)
			if err != nil {
				return 0, err
			}
			id, ok := frame.flowRecordID(output.record)
			if !ok {
				return 0, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s references lookup output %s without an id", update.Name, update.InputReference)
			}
			matches, ok := e.evaluateFlowRecordUpdateCriteria(update, output.record, target.Definition, source, sourceDefinition, frame)
			if !ok {
				return 0, e.flowFilterFailure("Update Records", update.Name, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s has unsupported criteria", update.Name))
			}
			if !matches {
				return 0, nil
			}
			record, ok := e.flowRecordUpdateRecord(update, id, targetName, target.Definition, source, sourceDefinition, frame, false)
			if !ok {
				return 0, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s has unsupported assignment", update.Name)
			}
			if len(update.InputAssignments) == 0 {
				record = output.record.Clone()
				delete(record.Fields, "Id")
			}
			return save([]storage.Record{record})
		}
		records, ok := frame.flowCollection(update.InputReference)
		singleRecordInput := false
		if !ok && len(update.Criteria) == 0 && len(update.InputAssignments) == 0 && frame.flowRecordUpdateInputIsNull(update.InputReference) {
			return 0, nil
		}
		if !ok && len(update.Criteria) == 0 && len(update.InputAssignments) == 0 {
			// In record-variable mode, Update Records uses the variable's ID
			// and stored field values, for a single record or a collection.
			if record, found := frame.records[flowFrameKey(update.InputReference)]; found {
				records, ok = []storage.Record{record}, true
				singleRecordInput = true
			}
		}
		if !ok {
			return 0, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s references unknown collection %s", update.Name, update.InputReference)
		}
		if err := e.flowSameRecordTwice(frame, "update", update.Name, records); err != nil {
			return 0, err
		}
		rows := make([]storage.Record, len(records))
		for i, record := range records {
			out := record.Clone()
			out.Object = targetName
			out.ID, _ = frame.flowRecordID(record)
			delete(out.Fields, "Id")
			if out.ID == "" {
				definition := e.Org.Objects[targetName].Definition
				if err := e.prepareUpdateRecord(targetName, &definition, &out); err != nil {
					failure := e.flowUpdateError(dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s failed: %v", update.Name, err), err, nil)
					if singleRecordInput && len(out.Fields) > 0 && errors.Is(err, errUpdateRequiresID) {
						return 0, &flowRecordUpdateMissingID{cause: failure}
					}
					return 0, failure
				}
			}
			rows[i] = out
		}
		return save(rows)
	}
	target, _, err := e.object(targetName)
	if err != nil {
		return 0, err
	}
	if err := e.chargeFlowQuery(frame, "update", update.Name); err != nil {
		return 0, err
	}
	// An Id narrows the candidates, not the save. All criteria use the
	// same visibility, trigger and statement accounting paths.
	ids, byID, err := e.flowRecordUpdateTargetIDs(update, source, sourceDefinition, frame)
	if err != nil {
		return 0, err
	}
	// Scan only once. As in the ordered scan, the lowest failing key
	// determines the error, and the access pass ends before the save.
	var updates []storage.Record
	var failed storage.ID
	visit := func(id storage.ID, candidate storage.Record) {
		if err != nil && id > failed || candidate.System.IsDeleted || !e.flowCriteriaVisible(frame, targetName, candidate) {
			return
		}
		matches, ok := e.evaluateFlowRecordUpdateCriteria(update, candidate, target.Definition, source, sourceDefinition, frame)
		if !ok {
			failed = id
			err = e.flowFilterFailure("Update Records", update.Name, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s has unsupported criteria", update.Name))
			return
		}
		if !matches {
			return
		}
		// No match means no write, hence no checkbox refusal.
		for _, assignment := range update.InputAssignments {
			if emptyFlowBoolean(assignment, frame) {
				field, ok := storage.ResolveFieldName(target.Definition, e.Org.Namespace, assignment.Field)
				if ok && e.flowRefusesEmptyCheckbox(target.Definition.Fields[field]) {
					failed, err = id, e.flowOwnEmptyCheckboxError(field, target.Definition.Fields[field], frame)
					return
				}
			}
		}
		record, ok := e.flowRecordUpdateRecord(update, candidate.ID, targetName, target.Definition, source, sourceDefinition, frame, false)
		if !ok {
			failed = id
			err = dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s has unsupported assignment", update.Name)
			return
		}
		updates = append(updates, record)
	}
	func() {
		defer e.beginFlowRecordAccess(frame)()
		if !byID {
			for id, candidate := range target.Records {
				visit(id, candidate)
			}
			return
		}
		for _, id := range ids {
			candidate, found := target.Records[id]
			if !found {
				candidate, found = target.Records[flowAlternateRecordID(id)]
			}
			if found {
				visit(id, candidate)
			}
		}
	}()
	if err != nil {
		return 0, err
	}
	if err := e.chargeFlowQueryRows(frame, "update", update.Name, flowRecordIDs(updates), false); err != nil {
		return 0, err
	}
	sortFlowRecords(updates)
	return save(updates)
}

func (e *Engine) flowTriggeringRelationshipRecordID(reference, targetName string, source storage.Record, sourceDefinition storage.ObjectDefinition) (storage.ID, bool) {
	reference = strings.TrimSpace(reference)
	for _, prefix := range []string{"$Record.", "Record."} {
		if strings.HasPrefix(reference, prefix) {
			reference = strings.TrimPrefix(reference, prefix)
			break
		}
	}
	if reference == "" || strings.Contains(reference, ".") {
		return "", false
	}
	namespace := ""
	if e.Org != nil {
		namespace = e.Org.Namespace
	}
	lookupField, ok := relationshipLookupField(sourceDefinition, namespace, reference)
	if !ok {
		return "", false
	}
	if len(lookupField.ReferenceTo) > 0 {
		matchesTarget := false
		for _, candidate := range lookupField.ReferenceTo {
			if resolved, ok := storage.ResolveObjectName(*e.Org, candidate); ok {
				candidate = resolved
			}
			if strings.EqualFold(candidate, targetName) {
				matchesTarget = true
				break
			}
		}
		if !matchesTarget {
			return "", false
		}
	}
	value, ok := declaredSourceFieldValue(source, sourceDefinition, lookupField.APIName)
	if !ok || value.Kind == storage.ValueNull {
		return "", true
	}
	switch value.Kind {
	case storage.ValueID:
		return value.ID, true
	case storage.ValueString:
		return storage.ID(strings.TrimSpace(value.String)), true
	default:
		return "", false
	}
}

func (e *Engine) flowRecordUpdateTargetIDs(update storage.FlowRecordUpdate, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) ([]storage.ID, bool, error) {
	for _, item := range update.Criteria {
		if !flowFilterLogicIsAnd(update.CriteriaLogic) || item.Related || !strings.EqualFold(strings.TrimSpace(item.Field), "Id") {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(item.Operation)) {
		case "", "equals", "equal", "eq":
		default:
			continue
		}
		var value storage.Value
		var ok bool
		if item.Guard().Unread != "" {
			return nil, true, nil // Equal To finds nothing by a value that Glade cannot read.
		}
		if strings.TrimSpace(item.SourceField) != "" || item.UnreadReference != "" {
			value, ok = e.flowFilterValue(item, source, sourceDefinition, frame)
		} else {
			value = storage.IDValue(storage.ID(strings.TrimSpace(item.Value)))
			ok = strings.TrimSpace(item.Value) != ""
		}
		if !ok {
			return nil, false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s has unsupported id criteria", update.Name)
		}
		id := storage.ID("")
		switch value.Kind {
		case storage.ValueNull:
			return nil, true, nil
		case storage.ValueID:
			id = value.ID
		case storage.ValueString:
			id = storage.ID(strings.TrimSpace(value.String))
		default:
			return nil, false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s id criteria is not an id value", update.Name)
		}
		if id == "" {
			return nil, true, nil
		}
		return []storage.ID{id}, true, nil
	}
	if assignment, ok := flowRecordUpdateIDAssignment(update); ok {
		value, explicitNull, ok := e.flowRecordUpdateAssignmentValue(storage.Field{APIName: "Id", Type: storage.FieldID}, source, assignment, sourceDefinition, frame, false)
		if !ok {
			return nil, false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s has unsupported id assignment", update.Name)
		}
		if explicitNull {
			return nil, true, nil
		}
		switch value.Kind {
		case storage.ValueID:
			return []storage.ID{value.ID}, true, nil
		case storage.ValueString:
			if id := storage.ID(strings.TrimSpace(value.String)); id != "" {
				return []storage.ID{id}, true, nil
			}
			return nil, true, nil
		}
		return nil, false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s id assignment is not an id value", update.Name)
	}
	return nil, false, nil
}

// flowRecordUpdateIDAssignment returns the Id input assignment of an Update
// Records element that has no input reference and no filter conditions. The
// API 68 capture (apextest api68_native flow FLOW-DEFAULT-67/68) updates the
// record with that Id; whether other records change was not observed, so
// only the assigned record is updated.
func flowRecordUpdateIDAssignment(update storage.FlowRecordUpdate) (storage.WorkflowFieldUpdate, bool) {
	if len(update.Criteria) != 0 || strings.TrimSpace(update.InputReference) != "" {
		return storage.WorkflowFieldUpdate{}, false
	}
	for _, assignment := range update.InputAssignments {
		if strings.EqualFold(strings.TrimSpace(assignment.Field), "Id") {
			return assignment, true
		}
	}
	return storage.WorkflowFieldUpdate{}, false
}

func (frame *flowFrame) flowRecordID(record storage.Record) (storage.ID, bool) {
	if record.ID != "" {
		return record.ID, true
	}
	value, ok := frame.scalarField(record, "Id")
	if !ok {
		return "", false
	}
	switch value.Kind {
	case storage.ValueID:
		return value.ID, value.ID != ""
	case storage.ValueString:
		return storage.ID(strings.TrimSpace(value.String)), strings.TrimSpace(value.String) != ""
	default:
		return "", false
	}
}

func (e *Engine) evaluateFlowRecordUpdateCriteria(update storage.FlowRecordUpdate, candidate storage.Record, targetDefinition storage.ObjectDefinition, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) (bool, bool) {
	matches, ok := e.flowFiltersHold(update.CriteriaLogic, update.Criteria, true, candidate, targetDefinition, source, sourceDefinition, frame)
	if ok && len(update.Criteria) != 0 && strings.TrimSpace(update.InputReference) != "" {
		// No row says whether the filter of an update of a parent or of a record variable
		// asks a query or compares in memory. Only an answer that both give counts.
		held, known := e.flowFiltersHold(update.CriteriaLogic, update.Criteria, false, candidate, targetDefinition, source, sourceDefinition, frame)
		ok = known && held == matches
	}
	return matches && ok, ok
}

func (e *Engine) flowRecordUpdateSourceValue(sourceField string, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) (storage.Value, bool) {
	return e.flowRecordSourceValue(sourceField, source, sourceDefinition, frame, false)
}

// flowRecordUpdateAuditSourceValue serves only the parent-relationship Update
// Records assignment value, the one reader the native rows observe for a
// system-only $Record.LastModifiedDate (flow_decision_shapes/org.tsv PARENT,
// API 62.0 and 67.0). Other Update Records targets, Update and Get Records
// criteria, Id targets and subflow input binding use
// flowRecordUpdateSourceValue and keep resolving it as null.
func (e *Engine) flowRecordUpdateAuditSourceValue(sourceField string, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) (storage.Value, bool) {
	return e.flowRecordSourceValue(sourceField, source, sourceDefinition, frame, true)
}

func (e *Engine) flowRecordSourceValue(sourceField string, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame, audit bool) (storage.Value, bool) {
	if value, ok := e.flowFrameReferenceValueAudit(sourceField, frame, make(map[string]bool), audit); ok {
		return value, true
	}
	// The loader lowers $Record.LastModifiedDate to a bare source field.
	// Keep its system timestamp available after that lowering, while retaining
	// the precedence of an explicitly supplied field value.
	if audit && strings.EqualFold(strings.TrimSpace(sourceField), "LastModifiedDate") {
		if value, ok := sourceRecordFieldValue(source, "LastModifiedDate"); ok {
			return value, true
		}
		if source.HasExplicitNull("LastModifiedDate") {
			return storage.NullValue(), true
		}
		if source.System.LastModifiedDate != "" {
			return storage.DateTimeValue(source.System.LastModifiedDate), true
		}
	}
	if frame != nil && frame.saveDecisions {
		if value, ok := e.flowRefsRelationshipValue(sourceField, source, sourceDefinition); ok {
			return value, true
		}
	}
	value, ok := sourceRecordResolvedFieldValue(source, sourceDefinition, e.Org.Namespace, sourceField)
	return value, ok
}

// flowRecordUpdateRecord builds one Update Records target. parent is set only
// for an element that targets the triggering record's parent through
// inputReference $Record.<Relationship>; that is the one path whose assignment
// values the native rows observe reading a system-only LastModifiedDate.
func (e *Engine) flowRecordUpdateRecord(update storage.FlowRecordUpdate, id storage.ID, objectName string, targetDefinition storage.ObjectDefinition, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame, parent bool) (storage.Record, bool) {
	out := storage.Record{
		Object:        objectName,
		ID:            id,
		Fields:        make(map[string]storage.Value, len(update.InputAssignments)),
		ExplicitNulls: make(map[string]bool),
	}
	_, idSelectsTarget := flowRecordUpdateIDAssignment(update)
	for _, assignment := range update.InputAssignments {
		fieldName, ok := storage.ResolveFieldName(targetDefinition, e.Org.Namespace, assignment.Field)
		if ok && fieldName == "Id" && idSelectsTarget {
			continue // The Id assignment selected this record.
		}
		if !ok || fieldName == "Id" {
			return storage.Record{}, false
		}
		field := targetDefinition.Fields[fieldName]
		if isCalculatedOrSummaryField(field) {
			return storage.Record{}, false
		}
		value, explicitNull, ok := e.flowRecordUpdateAssignmentValue(field, source, assignment, sourceDefinition, frame, parent)
		if !ok {
			return storage.Record{}, false
		}
		if explicitNull {
			out.ExplicitNulls[fieldName] = true
			continue
		}
		out.Fields[fieldName] = e.spellFlowLiteral(field, assignment, frame, value)
	}
	return out, true
}

// spellFlowLiteral writes a whole number that Update Records has as a literal the
// way triggers read it: 50 is 50.0. A query still reads 50.
//
// NATIVE captures of delete_flow_order/org.tsv (amt 1>amt 50.0), for a Number
// without decimal places, @IsTest and anonymous at 50.0, 62.0, 67.0 and 68.0. No row
// has another field, Create Records, a variable, a constant or a formula.
func (e *Engine) spellFlowLiteral(field storage.Field, assignment storage.WorkflowFieldUpdate, frame *flowFrame, value storage.Value) storage.Value {
	if value.Kind != storage.ValueDecimal || field.Type != storage.FieldDecimal || !field.ScaleSpecified || field.Scale != 0 || !strings.EqualFold(field.DisplayType, "DOUBLE") ||
		!assignment.FlowUpdateNumber || strings.TrimSpace(assignment.SourceField) != "" ||
		frame != nil && frame.processInterview || e.EarlierRefusalsOnly || strings.ContainsAny(value.Decimal, ".eE") {
		return value
	}
	return storage.DecimalValue(value.Decimal + ".0")
}

func (e *Engine) flowRecordUpdateAssignmentValue(field storage.Field, source storage.Record, assignment storage.WorkflowFieldUpdate, sourceDefinition storage.ObjectDefinition, frame *flowFrame, parent bool) (storage.Value, bool, bool) {
	if strings.TrimSpace(assignment.SourceField) != "" {
		resolve := e.flowRecordUpdateSourceValue
		if parent {
			resolve = e.flowRecordUpdateAuditSourceValue
		}
		if value, ok := resolve(assignment.SourceField, source, sourceDefinition, frame); ok {
			if value.Kind == storage.ValueNull {
				return value, true, true
			}
			if field.Type == storage.FieldDate && value.Kind == storage.ValueDateTime {
				if date, err := time.Parse(time.RFC3339Nano, value.String); err == nil {
					value = storage.DateValue(date.UTC().Format("2006-01-02"))
				}
			}
			if field.Type == storage.FieldString && frame != nil && !frame.processInterview {
				value = flowWrittenText(e, value, assignment.SourceField, "", sourceDefinition, frame)
			}
			return e.flowTextID(field, value), false, true
		}
		return storage.Value{}, false, false
	}
	// The userclock process row writes $User.Id as its 15-character Flow
	// string representation; other formula and non-process routes keep theirs.
	if frame != nil && frame.processInterview && field.Type == storage.FieldString && strings.EqualFold(strings.TrimSpace(assignment.Formula), "$User.Id") {
		value, ok := e.flowCurrentUserID()
		return value, false, ok
	}
	if strings.TrimSpace(assignment.Formula) != "" && (e.InvocableFlow || flowFormulaUsesRecordVariables(assignment.Formula, frame)) {
		value, ok := e.flowContextFormulaValue(assignment.Formula, frame)
		return e.flowFormulaText(field, value, assignment, sourceDefinition, frame), value.Kind == storage.ValueNull, ok
	}
	value, null, ok := workflowUpdateValue(field, source, assignment, sourceDefinition, e.Org, e.flowFormulaEvaluationOptions())
	value = e.flowFormulaText(field, value, assignment, sourceDefinition, frame)
	return value, null || ok && value.Kind == storage.ValueNull, ok
}

func (e *Engine) selectFlowStepBranch(branches []storage.FlowBranch, source storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (storage.FlowBranch, bool, error) {
	var defaultBranch storage.FlowBranch
	hasDefault := false
	for _, branch := range branches {
		// An outcome whose path only goes back to where the flow was still ends there.
		// A process keeps the paths of its captured shapes.
		if frame.processInterview && !flowPathBranchViable(branch.Steps, frame.stepTargets, frame.pathVisited) {
			continue
		}
		if branch.Default {
			defaultBranch = branch
			hasDefault = true
			continue
		}
		matches, ok := e.evaluateFlowFrameBranch(branch, source, definition, frame)
		if !ok {
			if frame.processInterview {
				// A process with a criterion the graph cannot read stops, as a
				// process outside the captured shapes stays unrun.
				frame.processUnmodeled = true
				return storage.FlowBranch{}, false, nil
			}
			return storage.FlowBranch{}, false, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow decision branch %s has unsupported criteria", branch.Name)
		}
		if matches {
			return branch, true, nil
		}
	}
	if hasDefault {
		return defaultBranch, true, nil
	}
	return storage.FlowBranch{}, false, nil
}

func (e *Engine) evaluateFlowFrameBranch(branch storage.FlowBranch, source storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (bool, bool) {
	if strings.TrimSpace(branch.Formula) != "" {
		matches, ok := e.evaluateFlowDecisionFormula(branch.Formula, source, definition, frame)
		if !ok || !matches {
			return matches, ok
		}
	}
	if len(branch.Criteria) == 0 {
		return true, true
	}
	if branch.CriteriaLogic != "" {
		return storage.FlowLogicHolds(branch.CriteriaLogic, len(branch.Criteria), func(i int) (bool, bool) {
			return e.evaluateFlowFrameBranch(storage.FlowBranch{Name: branch.Name, Criteria: branch.Criteria[i : i+1]}, source, definition, frame)
		})
	}
	source = e.flowRecordWithCriteriaFormulas(source, definition, branch.Criteria)
	if flowNamesStatusFlag(branch.Criteria, branch.Formula) {
		source = e.flowStatusFlagsAt(source, frame != nil && frame.beforeSave)
	}
	for _, item := range branch.Criteria {
		if matches, supported, handled := e.processCriterion(item, source, definition, frame); handled {
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if flowGlobalDecisionReference(item.Field) && (frame == nil || !frame.beforeSaveDecisions || frame.autolaunched) {
			if frame != nil && (frame.capturedAfterCreate || frame.afterSaveTrigger != "") {
				if matches, supported, handled := e.flowAfterCreateProfileRecordCriterion(item, source, definition, frame.capturedAfterCreate, frame.apiVersion); handled {
					if !supported || !matches {
						return matches, supported
					}
					continue
				}
			}
			return false, false
		}
		if matches, supported, handled := e.flowGlobalDecisionCriterion(item); handled {
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if matches, supported, handled := e.flowDecisionCriterion(item, source, definition, frame); handled {
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if field, ok := frame.apexField(item.Field); ok && field.Scalar.Kind != "" {
			if ref := flowCriteriaResourceReference(item); ref != "" {
				right, found := e.flowFrameReferenceValue(ref, frame)
				if !found {
					return false, false
				}
				item.Value = workflowValueString(right)
			}
			matches, supported := evaluateFlowValueCriteria(field.Scalar, item)
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if matches, supported, handled := e.flowVariableOperandCriterion(item, frame); handled {
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if matches, supported, handled := e.flowRecordPriorReferenceCriterion(item, source, definition, frame); handled {
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if e.InvocableFlow {
			if matches, supported, handled := e.invocableFlowRecordCriterion(item, frame); handled {
				if !supported || !matches {
					return matches, supported
				}
				continue
			}
		}
		if strings.HasPrefix(strings.TrimSpace(item.Field), "$Record__Prior.") {
			value, ok := flowPriorDecisionValue(item, definition, e.Org.Namespace, frame)
			if !ok {
				return false, false
			}
			matches, supported := evaluateFlowValueCriteria(value, item)
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if matches, supported, handled := flowCreateIsChangedCriterion(item, source, definition, e.Org.Namespace, frame); handled {
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		// Existing records need a real prior snapshot; absent provenance is not a creation.
		if frame.saveDecisions && frame.recordCreations != nil && frame.records[flowFrameKey("$Record__Prior")].ID != "" && strings.EqualFold(strings.TrimSpace(item.Operation), "ischanged") {
			matches, supported := evaluateFlowDecisionChange(item, source, definition, e.Org.Namespace, frame)
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if matches, supported, handled := flowRecordCollectionIsEmptyCriterion(item, frame); handled {
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if frame.saveDecisions {
			if value, ok := flowLookupNotNullDecisionValue(item, source, definition, e.Org.Namespace); ok {
				matches, supported := evaluateFlowValueCriteria(value, item)
				if !supported || !matches {
					return matches, supported
				}
				continue
			}
		}
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(item.Field)), "$setup.") {
			value, ok := flowSetupFieldValue(e.Org, item.Field, e.setupFormulaEvaluationOptions())
			if !ok {
				return false, false
			}
			matches, supported := evaluateFlowValueCriteria(value, item)
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if value, ok := flowFirstRecordNullDecisionValue(item, frame); ok {
			matches, supported := evaluateFlowValueCriteria(value, item)
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if strings.EqualFold(strings.TrimSpace(item.Operation), "isnull") {
			if value, explicitNull, ok := flowLookupSourceValue(item.Field, frame.lookupOutputs, e.Org.Namespace); ok {
				if explicitNull {
					value = storage.NullValue()
				}
				matches, supported := evaluateFlowValueCriteria(value, item)
				if !supported || !matches {
					return matches, supported
				}
				continue
			}
		}
		if frame.outputAssignmentLookups[flowFrameKey(item.Field)] && strings.EqualFold(strings.TrimSpace(item.Operation), "isnull") {
			matches, supported := evaluateFlowValueCriteria(storage.StringValue(item.Field), item)
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if value, ok := frame.scalars[flowFrameKey(item.Field)]; ok {
			matches, supported := evaluateFlowValueCriteria(value, item)
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		// A Loop's current item is a record variable: a decision reads its fields
		// as <item>.<Field> (API 62.0, 67.0, record-triggered flows).
		if name, path, nested := strings.Cut(strings.TrimSpace(item.Field), "."); nested && !strings.HasPrefix(name, "$") && !strings.Contains(path, ".") {
			if _, isLookup := frame.lookupOutputs[flowFrameKey(name)]; !isLookup {
				if record, present := frame.records[flowFrameKey(name)]; present {
					value, ok := e.flowFrameReferenceValue(item.Field, frame)
					if !ok && e.Org != nil {
						// An unset field of a modeled record is null.
						if objectName, modeled := storage.ResolveObjectName(*e.Org, record.Object); modeled {
							if field, exists := storage.ResolveFieldName(e.Org.Objects[objectName].Definition, e.Org.Namespace, path); exists {
								if value, ok = frame.scalarField(record, field); !ok {
									value, ok = storage.NullValue(), true
								}
							}
						}
					}
					if ok {
						matches, supported := evaluateFlowValueCriteria(value, item)
						if !supported || !matches {
							return matches, supported
						}
						continue
					}
				}
			}
		}
		if record, present := frame.records[flowFrameKey(item.Field)]; present && record.ID != "" && strings.EqualFold(item.Operation, "isnull") {
			if variable, declared := frame.variables[flowFrameKey(item.Field)]; declared && !variable.IsCollection && strings.EqualFold(variable.DataType, "SObject") {
				matches, supported := evaluateFlowValueCriteria(storage.IDValue(record.ID), item)
				if !supported || !matches {
					return matches, supported
				}
				continue
			}
		}
		// A relationship-path left value reads the same through every comparison
		// operator (native API 62.0 and 67.0: EqualTo, NotEqualTo and IsNull).
		if flowDecisionRelationshipOperator(item.Operation) {
			if value, ok := e.flowRefsDecisionRelationshipValue(item.Field, source, definition, frame); ok {
				matches, supported := evaluateFlowValueCriteria(value, item)
				if !supported || !matches {
					return matches, supported
				}
				continue
			}
			if value, explicitNull, ok := flowLookupSourceValue(item.Field, frame.lookupOutputs, e.Org.Namespace); ok {
				if explicitNull {
					value = storage.NullValue()
				}
				matches, supported := evaluateFlowValueCriteria(value, item)
				if !supported || !matches {
					return matches, supported
				}
				continue
			}
		}
		if collection, ok := frame.lookupCollections[flowFrameKey(item.Field)]; ok {
			switch strings.ToLower(strings.TrimSpace(item.Operation)) {
			case "isempty", "isnull":
				value := storage.StringValue("nonempty")
				if len(collection.records) == 0 {
					value = storage.NullValue()
				}
				return evaluateFlowValueCriteria(value, item)
			case "isblank":
				return len(collection.records) == 0, true
			default:
				return false, false
			}
		}
		op := strings.ToLower(strings.TrimSpace(item.Operation))
		if op == "wasset" {
			if frame.assigned[flowFrameKey(item.Field)] {
				return true, true
			}
			return false, true
		}
		if op == "haserror" {
			return false, true
		}
		matches, ok := evaluateWorkflowCriteria(item, source, definition, e.Org.Namespace)
		if !ok || !matches {
			return matches, ok
		}
	}
	return true, true
}

// flowDecisionRelationshipOperator reports the operators captured natively for
// a relationship-path left value (flow_relpath_decisions: EqualTo, NotEqualTo
// and IsNull at API 62.0 and 67.0). Other operators keep their existing
// boundary until a native row exists.
func flowDecisionRelationshipOperator(operation string) bool {
	switch strings.ToLower(strings.TrimSpace(operation)) {
	case "equals", "notequals", "notequalto", "notequal", "isnull":
		return true
	default:
		return false
	}
}

func flowSetupFieldValue(org *storage.OrgState, reference string, options ...FormulaEvaluationOptions) (storage.Value, bool) {
	if org == nil {
		return storage.Value{}, false
	}
	opts := firstFormulaOptions(options)
	parser := formulaParser{tokens: tokenizeFormula(html.UnescapeString(reference)), org: org, userID: opts.UserID, permissionUserFields: opts.PermissionUserFields, permissionSources: opts.PermissionSources, setupUserID: opts.SetupUserID}
	value, _, ok := evaluateFlowFormulaParser(parser)
	return value, ok
}

func evaluateFlowValueCriteria(value storage.Value, item storage.WorkflowCriteriaItem) (bool, bool) {
	want := trimFormulaLiteral(item.Value)
	operation := strings.ToLower(strings.TrimSpace(item.Operation))
	switch operation {
	case "", "equals", "equal", "eq":
		if value.Kind == storage.ValueString {
			return strings.EqualFold(value.String, want), true
		}
		return workflowValueString(value) == want, true
	case "notequal", "notequalto", "not equal", "notequals", "not equals", "ne":
		if value.Kind == storage.ValueString {
			return !strings.EqualFold(value.String, want), true
		}
		return workflowValueString(value) != want, true
	case "greaterthan", "greater than", "gt":
		return compareFormulaValues(flowFormulaValue(value), formulaValue{kind: formulaString, text: want}, ">"), true
	case "greaterthanorequalto", "greater than or equal", "greater than or equal to", "gte", "ge":
		return compareFormulaValues(flowFormulaValue(value), formulaValue{kind: formulaString, text: want}, ">="), true
	case "lessthan", "less than", "lt":
		return compareFormulaValues(flowFormulaValue(value), formulaValue{kind: formulaString, text: want}, "<"), true
	case "lessthanorequalto", "less than or equal", "less than or equal to", "lte", "le":
		return compareFormulaValues(flowFormulaValue(value), formulaValue{kind: formulaString, text: want}, "<="), true
	case "contains":
		// Native rows (invocable_flow_action Contains rows): false when the
		// value is null, true for an empty needle. Text comparison is
		// case-insensitive per the Flow condition operators reference.
		if value.Kind == storage.ValueNull {
			return false, true
		}
		return strings.Contains(strings.ToLower(workflowValueString(value)), strings.ToLower(want)), true
	case "startswith", "endswith":
		if value.Kind == storage.ValueNull {
			return false, true
		}
		text, comparison := strings.ToLower(workflowValueString(value)), strings.ToLower(want)
		if operation == "startswith" {
			return strings.HasPrefix(text, comparison), true
		}
		return strings.HasSuffix(text, comparison), true
	case "isnull", "isblank", "isempty":
		blank := value.Kind == storage.ValueNull || (value.Kind != storage.ValueDecimal && workflowValueString(value) == "")
		if operation == "isblank" && value.Kind == storage.ValueString {
			blank = strings.TrimSpace(value.String) == ""
		}
		if want == "" || strings.EqualFold(want, "true") {
			return blank, true
		}
		if strings.EqualFold(want, "false") {
			return !blank, true
		}
		return false, false
	case "in":
		for _, part := range strings.Split(want, ";") {
			if strings.EqualFold(workflowValueString(value), strings.TrimSpace(part)) {
				return true, true
			}
		}
		return false, true
	case "notin":
		for _, part := range strings.Split(want, ";") {
			if strings.EqualFold(workflowValueString(value), strings.TrimSpace(part)) {
				return false, true
			}
		}
		return true, true
	case "wasset":
		return want != "" && strings.EqualFold(want, "true"), true
	case "haserror":
		return false, true
	default:
		return false, false
	}
}

func flowFormulaValue(value storage.Value) formulaValue {
	switch value.Kind {
	case storage.ValueInteger:
		return formulaValue{kind: formulaNumber, number: float64(value.Integer)}
	case storage.ValueDecimal:
		number, _ := strconv.ParseFloat(value.Decimal, 64)
		return formulaValue{kind: formulaNumber, number: number}
	case storage.ValueBoolean:
		if value.Boolean {
			return formulaValue{kind: formulaBool, bool: true, text: "true"}
		}
		return formulaValue{kind: formulaBool, text: "false"}
	default:
		return formulaValue{kind: formulaString, text: workflowValueString(value)}
	}
}

func (e *Engine) applyFlowFieldUpdate(flowName, objectName string, record *storage.Record, definition storage.ObjectDefinition, update storage.WorkflowFieldUpdate, frame *flowFrame) (bool, error) {
	fieldName, ok := storage.ResolveFieldName(definition, e.Org.Namespace, update.Field)
	if !ok || fieldName == "Id" {
		if !ok && flowNullRecordAssignmentToLookupOutput(objectName, update, frame) {
			return false, nil
		}
		return false, dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{update.Field}, "dml: flow field update %s targets unknown or read-only field %s.%s", update.Name, objectName, update.Field)
	}
	if isCalculatedOrSummaryField(definition.Fields[fieldName]) {
		return false, dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{fieldName}, "dml: flow field update %s targets calculated field %s.%s", update.Name, objectName, fieldName)
	}
	// The record keeps an empty field, but no value is lost.
	if _, err := e.flowBindRecordWrites(flowName, []storage.WorkflowFieldUpdate{update}, *record, definition, frame); err != nil {
		return false, err
	}
	var value storage.Value
	resolved := false
	field := definition.Fields[fieldName]
	if frame != nil && frame.afterSaveTrigger == "Create" && field.Type == storage.FieldReference && !field.MasterDetail && hasSuffixFold(fieldName, "__c") && len(field.ReferenceTo) == 1 && strings.EqualFold(field.ReferenceTo[0], objectName) {
		if id, ok := frame.createdLookupOutputs[flowFrameKey(update.SourceField)]; ok {
			value, resolved = storage.IDValue(id), true
		}
	}
	if !resolved && frame != nil && frame.apiTemplateEnabled && e.flowFaultInTest() {
		if template, ok := frame.textTemplates[flowFrameKey(update.SourceField)]; ok && (strings.Contains(strings.ToLower(template), "$api.") || len(frame.templateAPIFormulas) > 0) {
			value, resolved = e.flowFrameReferenceValue(update.SourceField, frame)
		}
	}
	if !resolved {
		value, resolved = e.flowTextScalarFieldUpdateValue(update, definition.Fields[fieldName], definition, frame)
	}
	if !resolved {
		value, resolved = e.flowIntegerScalarFieldUpdateValue(update, definition.Fields[fieldName], definition, frame)
	}
	if !resolved {
		value, resolved = e.flowNumberScalarFieldUpdateValue(update, definition.Fields[fieldName], definition, frame)
	}
	if !resolved {
		value, resolved = e.flowOwnFormulaValue(update, record, definition, field, frame)
	}
	explicitNull := resolved && value.Kind == storage.ValueNull
	if !resolved && frame != nil && strings.Contains(update.SourceField, ".") {
		// A Get Records output with no match yields null for its fields,
		// including Id, which native assigned as null (API 62.0, 67.0, 68.0).
		if lookupValue, lookupNull, ok := flowLookupSourceValue(update.SourceField, frame.lookupOutputs, e.Org.Namespace); ok {
			if lookupNull {
				lookupValue = storage.NullValue()
			}
			value, resolved = lookupValue, true
			explicitNull = lookupValue.Kind == storage.ValueNull
		}
	}
	if !resolved && frame != nil && strings.Count(update.SourceField, ".") >= 2 {
		// A relationship path through a Get Records output (Output.Lookup.Field).
		if name, _, _ := strings.Cut(update.SourceField, "."); frame.lookupOutputs[flowFrameKey(name)].definition.APIName != "" {
			if relValue, ok := e.flowFrameReferenceValue(update.SourceField, frame); ok {
				value, resolved = relValue, true
				explicitNull = relValue.Kind == storage.ValueNull
			}
		}
	}
	save, _, _ := flowSaveDecisionMode(flowName, definition)
	if !resolved && save && update.SourceField != "" {
		value, resolved = e.flowRefsRelationshipIDValue(update.SourceField, *record, definition, definition.Fields[fieldName])
		if !resolved {
			value, resolved = e.flowRefsRelationshipValue(update.SourceField, *record, definition)
		}
		explicitNull = resolved && value.Kind == storage.ValueNull
	}
	if !resolved && update.ActionOutput != "" && frame != nil {
		if output, ok := frame.actionOutputs[flowFrameKey(update.ActionOutput)]; ok {
			value, resolved = flowActionOutputFieldValue(output, field)
			explicitNull = resolved && value.Kind == storage.ValueNull
			if explicitNull {
				// Flow APIs before 57 preserve existing Date and Datetime fields
				// when an automatic Apex action output is null.
				if version, known := apexversion.Major(frame.apiVersion); known && version < 57 {
					return false, nil
				}
			}
		}
	}
	if !resolved {
		options := e.flowFormulaEvaluationOptions()
		if e.capturedMixedAfterSave {
			options.capturedAfterSavePrior = e.flowPriorRecord(record.ID)
			update.Formula = capturedAfterSavePriorReference.ReplaceAllString(update.Formula, "PRIORVALUE($1)")
		}
		value, explicitNull, resolved = workflowUpdateValue(definition.Fields[fieldName], *record, update, definition, e.Org, options)
	}
	if !resolved && frame != nil && strings.Contains(update.SourceField, ".") {
		// A value that only the interview holds, such as $Flow.FaultMessage.
		value, resolved = e.flowFrameReferenceValue(update.SourceField, frame)
		explicitNull = resolved && value.Kind == storage.ValueNull
	}
	if !resolved && frame != nil {
		// A variable that nothing has set is empty. One that holds a value gives it.
		if flowVariableEmpty(update.SourceField, frame) {
			value, resolved, explicitNull = storage.NullValue(), true, true
		} else if held, ok := flowVariableValue(update.SourceField, frame); ok && flowValueFitsField(held, field) {
			value, resolved, explicitNull = held, true, held.Kind == storage.ValueNull
		} else if ok && field.Type == storage.FieldString && !frame.processInterview {
			// A number, a date or a checkbox becomes the text that the user reads.
			if text := flowWrittenText(e, held, update.SourceField, "", definition, frame); text.Kind == storage.ValueString {
				value, resolved = text, true
			}
		}
	}
	if !resolved {
		return false, dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{fieldName}, "dml: flow field update %s has unsupported value expression", update.Name)
	}
	if explicitNull && (update.SourceField != "" || update.Formula != "" && !strings.EqualFold(update.Formula, "NULL")) {
		if flowReadsCheckbox(update.SourceField, definition, e.Org.Namespace) {
			value, explicitNull = storage.BooleanValue(false), false
		} else if frame != nil && !frame.processInterview && e.flowRefusesEmptyCheckbox(definition.Fields[fieldName]) {
			return false, e.flowOwnEmptyCheckboxError(fieldName, definition.Fields[fieldName], frame)
		}
	}
	if frame != nil && !frame.processInterview && (update.SourceField != "" || update.FormulaType != "") && definition.Fields[fieldName].Type == storage.FieldString {
		value = flowWrittenText(e, value, update.SourceField, update.FormulaType, definition, frame)
		explicitNull = explicitNull || value.Kind == storage.ValueNull
	}
	spelled := recordFieldCount(*record)
	deleteCaseInsensitiveFieldAlias(definition, e.Org.Namespace, record.Fields, fieldName)
	deleteCaseInsensitiveNullAlias(definition, e.Org.Namespace, record.ExplicitNulls, fieldName)
	if frame != nil && recordFieldCount(*record) != spelled {
		frame.respelled = true // The record held the field under another spelling.
	}
	if explicitNull {
		delete(record.Fields, fieldName)
		record.ExplicitNulls[fieldName] = true
	} else {
		// A flow assignment stores a line break in a single-line Text field as
		// a space (flow_br_surfaces: before-save and after-save flows), unlike a
		// workflow field update, which keeps it.
		if value.Kind == storage.ValueString && isSingleLineTextField(definition.Fields[fieldName]) && strings.ContainsAny(value.String, "\r\n") {
			value.String = singleLineTextReplacer.Replace(value.String)
		}
		value = e.spellFlowLiteral(definition.Fields[fieldName], update, frame, value)
		record.Fields[fieldName] = value
		delete(record.ExplicitNulls, fieldName)
	}
	if e.capturedCaseAfterSave && strings.EqualFold(fieldName, "OwnerId") {
		// The captured Case assignment is saved by the following record update.
		// Keep its system-field representation in sync before the VM converts
		// that record back into an sObject for DML.
		record.System.OwnerID = idFromStorageValue(value)
	}
	e.traceAutomation("apex.flow.field_update", map[string]any{
		"flow":         flowName,
		"update":       update.Name,
		"object":       objectName,
		"record":       string(record.ID),
		"field":        fieldName,
		"value":        workflowValueString(value),
		"explicitNull": explicitNull,
	})
	return true, nil
}

func (frame *flowFrame) actionOutputReceiver(name string) func(storage.Value) {
	if frame == nil {
		return nil
	}
	key := flowFrameKey(name)
	if frame.actionOutputs == nil {
		frame.actionOutputs = make(map[string]storage.Value)
	}
	// A repeated action cannot retain its previous result. The host reports
	// null for absent positions; unconvertible output types remain unresolved.
	delete(frame.actionOutputs, key)
	return func(value storage.Value) { frame.actionOutputs[key] = value.Clone() }
}

// actionOutputFieldReceiver assigns the returned element's fields named by the
// action's outputParameters to Flow variables. Native: an Apex action's
// isSuccess/status style fields reach the interview's output variables
// (flow_action_namespace rows).
func (frame *flowFrame) actionOutputFieldReceiver(action storage.FlowAction) func(map[string]storage.Value) {
	if frame == nil {
		return nil
	}
	if frame.returned == nil {
		frame.returned = make(map[string]map[string]storage.Value)
	}
	key := flowFrameKey(action.Name)
	frame.returned[key] = nil
	delete(frame.failed, key)
	return func(fields map[string]storage.Value) {
		if frame.returned[key] = fields; fields == nil {
			delete(frame.returned, key)
			frame.fail(key, "its action returned no result")
		}
		for _, output := range action.Outputs {
			value, ok := fields[strings.ToLower(strings.TrimSpace(output.Name))]
			if !ok {
				if fields != nil {
					frame.passOver(action.Name + " output " + output.Name)
				}
				continue
			}
			key := flowFrameKey(output.AssignTo)
			// Nulls and empty lists also have a scalar representation. Clear
			// the old record binding before exposing that result.
			if variable := frame.variables[key]; strings.EqualFold(variable.DataType, "Apex") {
				if variable.IsCollection && (value.Kind == storage.ValueList && len(value.List) == 0 || value.Kind == storage.ValueNull) {
					frame.setCollection(output.AssignTo, nil)
					frame.assigned[key] = true
					continue
				}
				if value.Kind == storage.ValueNull {
					delete(frame.records, key)
				}
			}
			if variable, declared := frame.variables[key]; declared && !variable.IsCollection && strings.EqualFold(variable.DataType, "String") && value.Kind == storage.ValueDecimal {
				// Native Flow action output mapping converts Decimal to text.
				value = storage.StringValue(value.Decimal)
			}
			frame.setScalar(output.AssignTo, value.Clone())
			frame.assigned[key] = true
		}
	}
}

// The captured single-output actions return Datetime values. Date destinations
// keep the GMT date; missing positions and null elements remain null.
func flowActionOutputFieldValue(output storage.Value, field storage.Field) (storage.Value, bool) {
	if field.Type != storage.FieldDateTime && field.Type != storage.FieldDate {
		return storage.Value{}, false
	}
	if output.Kind == storage.ValueNull {
		return storage.NullValue(), true
	}
	if output.Kind != storage.ValueDateTime {
		return storage.Value{}, false
	}
	if field.Type == storage.FieldDateTime {
		return output.Clone(), true
	}
	instant, ok := parseFormulaDateTime(output.String)
	if !ok {
		return storage.Value{}, false
	}
	return storage.DateValue(instant.UTC().Format("2006-01-02")), true
}

func flowActionsNeedLookupOutputs(actions []storage.FlowAction) bool {
	for _, action := range actions {
		for _, input := range action.Inputs {
			if strings.Contains(input.SourceField, ".") || strings.Contains(input.LiteralValue, "{!") {
				return true
			}
		}
	}
	return false
}

func (e *Engine) applyBuiltinFlowAction(flowName string, action storage.FlowAction, source storage.Record, sourceDefinition storage.ObjectDefinition, lookupOutputs map[string]flowLookupOutput, frame *flowFrame) (bool, error) {
	if action.IsCustomNotification() {
		if err := e.checkFlowNotification(action, source, sourceDefinition, lookupOutputs, frame); err != nil {
			return true, err
		}
		e.traceAutomation("apex.flow.side_effect_action", map[string]any{
			"flow":       flowName,
			"action":     action.Name,
			"actionType": action.ActionType,
			"record":     string(source.ID),
		})
		return true, nil
	}
	if action.DoesNothing() {
		frame.passOver(action.Name)
		e.traceAutomation("apex.flow.side_effect_action", map[string]any{
			"flow":       flowName,
			"action":     action.Name,
			"actionType": action.ActionType,
			"record":     string(source.ID),
		})
		return true, nil
	}
	if !strings.EqualFold(action.ActionType, "chatterPost") && !strings.EqualFold(action.ActionName, "chatterPost") {
		if strings.EqualFold(action.ActionType, "emailSimple") || strings.EqualFold(action.ActionName, "emailSimple") {
			return true, e.executeFlowEmailSimple(flowName, action, source, sourceDefinition, lookupOutputs, frame)
		}
		if strings.EqualFold(action.ActionType, "emailAlert") || strings.EqualFold(action.ActionName, "emailAlert") {
			return true, e.executeFlowEmailSimple(flowName, action, source, sourceDefinition, lookupOutputs, frame)
		}
		return false, nil
	}
	inputs, ok := e.flowTemplatedActionInputs(action, source, sourceDefinition, lookupOutputs, frame)
	if !ok {
		return true, e.flowActionInputsError(flowName, action, source, sourceDefinition, frame, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow action %s has unsupported chatterPost input", action.Name))
	}
	parent := e.flowChatterSubject(inputs["subjectnameorid"], inputs["type"])
	body := inputs["text"]
	if parent.Kind == storage.ValueNull || strings.TrimSpace(workflowValueString(parent)) == "" {
		return true, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow action %s chatterPost requires subjectNameOrId", action.Name)
	}
	if body.Kind == storage.ValueNull || strings.TrimSpace(workflowValueString(body)) == "" {
		return true, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow action %s chatterPost requires text", action.Name)
	}
	storage.EnsureStandardObject(e.Org, "FeedItem")
	if e.IDs.Prefixes["FeedItem"] == "" {
		e.IDs.Prefixes["FeedItem"] = e.Org.Objects["FeedItem"].Definition.KeyPrefix
	}
	fields := map[string]storage.Value{
		"ParentId": parent,
		"Body":     storage.StringValue(workflowValueString(body)),
		"Type":     storage.StringValue("TextPost"),
	}
	if visibility, ok := inputs["visibility"]; ok && visibility.Kind != storage.ValueNull {
		fields["Visibility"] = storage.StringValue(normalizeChatterVisibility(workflowValueString(visibility)))
	}
	feedID, err := e.insertOne(storage.Record{Object: "FeedItem", Fields: fields}, nil)
	if err != nil {
		return true, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow action %s chatterPost failed: %v", action.Name, err)
	}
	e.traceAutomation("apex.flow.chatter_post", map[string]any{
		"flow":     flowName,
		"action":   action.Name,
		"record":   string(source.ID),
		"feedItem": string(feedID),
		"parent":   workflowValueString(parent),
	})
	return true, nil
}

func (e *Engine) executeFlowEmailSimple(flowName string, action storage.FlowAction, source storage.Record, sourceDefinition storage.ObjectDefinition, lookupOutputs map[string]flowLookupOutput, frame *flowFrame) error {
	inputs, ok := e.flowTemplatedActionInputs(action, source, sourceDefinition, lookupOutputs, frame)
	if !ok {
		return e.flowActionInputsError(flowName, action, source, sourceDefinition, frame, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow action %s has unsupported email input", action.Name))
	}
	if err := e.flowEmailOrgWideSenderFault(action, inputs); err != nil {
		return err
	}
	if err := e.flowEmailCapacityFault(action, inputs, frame); err != nil {
		return err
	}
	isAlert := strings.EqualFold(action.ActionType, "emailAlert") || strings.EqualFold(action.ActionName, "emailAlert")
	recipientID := strings.TrimSpace(workflowValueString(inputs["recipientid"]))
	interviewRecipient := frame != nil && frame.autolaunched && recipientID != ""
	if (!isAlert || frame != nil && frame.autolaunched) && !flowEmailLogOnSend(inputs["logemailonsend"]) {
		if interviewRecipient {
			return &FlowActionInputError{Cause: errors.New("0 recipients\n")}
		}
		// Send Email records an EmailMessage only when logEmailOnSend is true.
		e.traceAutomation("apex.flow.email", map[string]any{
			"flow":   flowName,
			"action": action.Name,
			"record": string(source.ID),
			"logged": false,
		})
		return nil
	}
	relatedID := strings.TrimSpace(workflowValueString(inputs["relatedrecordid"]))
	addresses := workflowValueString(inputs["emailaddresses"])
	addressedRecord := !isAlert && recipientID == "" && relatedID != "" && strings.TrimSpace(addresses) != ""
	if interviewRecipient || addressedRecord {
		publish := e.bufferChanges()
		snapshot := e.FlowEmailBeforeInsert != nil || e.FlowEmailAfterInsert != nil || e.flowEmailActivityNeedsSnapshot(addressedRecord)
		finish := e.beginDMLTransaction(snapshot, snapshot || e.duplicates.insertMatched)
		err := finish(e.insertFlowEmailActivity(flowName, action, inputs, recipientID, relatedID, source.ID))
		if err == nil {
			e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences)
		}
		publish(err == nil)
		if err != nil {
			var fatal *flowEmailTriggerFatal
			var refusal *ProcessFailure
			// NATIVE flow_interview_email/org.tsv:2-5. A failed trigger on
			// the logged message faults the interview's Send Email element.
			if interviewRecipient && (errors.As(err, &fatal) || errors.As(err, &refusal)) {
				return e.flowEmailSaveFault()
			}
			if errors.As(err, &fatal) {
				return fatal.cause
			}
			switch err.(type) {
			case *flowElementFault, *ProcessFailure:
				return err
			}
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow action %s emailSimple failed: %v", action.Name, err)
		}
		return nil
	}
	storage.EnsureStandardObject(e.Org, "EmailMessage")
	if e.IDs.Prefixes["EmailMessage"] == "" && e.Org.Objects["EmailMessage"].Definition.KeyPrefix != "" {
		e.IDs.Prefixes["EmailMessage"] = e.Org.Objects["EmailMessage"].Definition.KeyPrefix
	}
	fields := map[string]storage.Value{
		"Status": storage.StringValue("0"),
	}
	if toAddresses, ok := inputs["emailaddresses"]; ok && toAddresses.Kind != storage.ValueNull {
		fields["ToAddress"] = storage.StringValue(workflowValueString(toAddresses))
	}
	if subject, ok := inputs["emailsubject"]; ok && subject.Kind != storage.ValueNull {
		fields["Subject"] = storage.StringValue(workflowValueString(subject))
	}
	if body, ok := inputs["emailbody"]; ok && body.Kind != storage.ValueNull {
		fields["TextBody"] = storage.StringValue(workflowValueString(body))
	}
	fields["RelatedToId"] = storage.IDValue(source.ID)
	emailID, err := e.insertFlowRecordEmail(storage.Record{Object: "EmailMessage", Fields: fields})
	if err != nil {
		var fault *flowElementFault
		if errors.As(err, &fault) {
			return fault
		}
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow action %s emailSimple failed: %v", action.Name, err)
	}
	e.traceAutomation("apex.flow.email", map[string]any{
		"flow":    flowName,
		"action":  action.Name,
		"record":  string(source.ID),
		"emailId": string(emailID),
	})
	return nil
}

func (e *Engine) flowActionInputValues(action storage.FlowAction, source storage.Record, sourceDefinition storage.ObjectDefinition, lookupOutputs map[string]flowLookupOutput, frame *flowFrame) (map[string]storage.Value, bool) {
	out := make(map[string]storage.Value, len(action.Inputs))
	for _, input := range action.Inputs {
		name := strings.ToLower(strings.TrimSpace(input.Name))
		if name == "" {
			return nil, false
		}
		value, ok := e.flowActionInputValue(input, source, sourceDefinition, lookupOutputs, frame)
		if !ok {
			return nil, false
		}
		out[name] = value
	}
	return out, true
}

func (e *Engine) flowActionInputValue(input storage.WorkflowFieldUpdate, source storage.Record, sourceDefinition storage.ObjectDefinition, lookupOutputs map[string]flowLookupOutput, frame *flowFrame) (storage.Value, bool) {
	namespace := ""
	if e.Org != nil {
		namespace = e.Org.Namespace
	}
	if strings.TrimSpace(input.SourceField) != "" {
		if value, explicitNull, ok := flowLookupSourceValue(input.SourceField, lookupOutputs, namespace); ok {
			if explicitNull {
				return storage.NullValue(), true
			}
			return value, true
		}
		// Autolaunched interviews hold their variables in the frame, not on a
		// triggering record.
		if frame != nil {
			if key, path, apex := frame.apexPath(input.SourceField); apex {
				return frame.scalarField(frame.records[key], path)
			}
			if value, ok := frame.scalars[flowFrameKey(input.SourceField)]; ok {
				return value.Clone(), true
			}
		}
		if name, path, nested := strings.Cut(strings.TrimSpace(input.SourceField), "."); nested && strings.Contains(path, ".") {
			if output, found := lookupOutputs[flowFrameKey(name)]; found {
				return e.flowRefsRelationshipValue(path, output.record, output.definition)
			}
		}
		value, ok := sourceRecordResolvedFieldValue(source, sourceDefinition, namespace, input.SourceField)
		if !ok {
			// A text relationship path on the triggering record
			// ($Record.Lookup.Field) reads the stored parent (native: EM2).
			return e.flowRefsRelationshipValue(input.SourceField, source, sourceDefinition)
		}
		return value, true
	}
	if frame != nil && strings.TrimSpace(input.Formula) != "" {
		return e.flowContextFormulaValue(input.Formula, frame)
	}
	if strings.TrimSpace(input.LiteralValue) != "" {
		return storage.StringValue(e.interpolateFlowString(input.LiteralValue, source, sourceDefinition, lookupOutputs)), true
	}
	if strings.TrimSpace(input.UnreadReference) != "" {
		read := e.flowReadReference(input.UnreadReference, "", source, sourceDefinition, frame, false)
		if read.state == flowUnread {
			return e.flowActionGlobal(read.resource, frame)
		}
		if read.state == flowKnown && !e.EarlierRefusalsOnly {
			return read.value, true
		}
	}
	return storage.NullValue(), true
}

func (e *Engine) interpolateFlowString(template string, source storage.Record, sourceDefinition storage.ObjectDefinition, lookupOutputs map[string]flowLookupOutput) string {
	var b strings.Builder
	for len(template) > 0 {
		start := strings.Index(template, "{!")
		if start < 0 {
			b.WriteString(template)
			break
		}
		b.WriteString(template[:start])
		rest := template[start+2:]
		end := strings.Index(rest, "}")
		if end < 0 {
			b.WriteString(template[start:])
			break
		}
		ref := rest[:end]
		if value, ok := e.resolveFlowReferenceValue(ref, source, sourceDefinition, lookupOutputs); ok {
			b.WriteString(workflowValueString(value))
		} else {
			b.WriteString("{!")
			b.WriteString(ref)
			b.WriteString("}")
		}
		template = rest[end+1:]
	}
	return b.String()
}

func (e *Engine) resolveFlowReferenceValue(reference string, source storage.Record, sourceDefinition storage.ObjectDefinition, lookupOutputs map[string]flowLookupOutput) (storage.Value, bool) {
	namespace := ""
	if e.Org != nil {
		namespace = e.Org.Namespace
	}
	if value, explicitNull, ok := flowLookupSourceValue(reference, lookupOutputs, namespace); ok {
		if explicitNull {
			return storage.NullValue(), true
		}
		return value, true
	}
	return sourceRecordResolvedFieldValue(source, sourceDefinition, namespace, reference)
}

func sourceRecordResolvedFieldValue(source storage.Record, definition storage.ObjectDefinition, namespace, sourceField string) (storage.Value, bool) {
	sourceField = strings.TrimSpace(sourceField)
	if field, ok := storage.ResolveFieldName(definition, namespace, sourceField); ok {
		value, ok := declaredSourceFieldValue(source, definition, field)
		if !ok {
			return storage.NullValue(), true
		}
		return value.Clone(), true
	}
	if value, ok := sourceRecordRelationshipValue(source, definition, namespace, sourceField); ok {
		return value, true
	}
	return storage.Value{}, false
}

func sourceRecordRelationshipValue(source storage.Record, definition storage.ObjectDefinition, namespace, sourceField string) (storage.Value, bool) {
	dot := strings.LastIndex(sourceField, ".")
	if dot <= 0 || dot == len(sourceField)-1 {
		return storage.Value{}, false
	}
	relationship := strings.TrimSpace(sourceField[:dot])
	field := strings.TrimSpace(sourceField[dot+1:])
	if strings.EqualFold(field, "Id") {
		relationshipNames := []string{relationship}
		if colon := strings.Index(relationship, ":"); colon > 0 {
			relationshipNames = append(relationshipNames, strings.TrimSpace(relationship[:colon]))
		}
		for apiName, fieldDef := range definition.Fields {
			if fieldDef.Type != storage.FieldReference {
				continue
			}
			matched := false
			for _, relationshipName := range relationshipNames {
				if dmlRelationshipNameMatches(namespace, storage.ParentRelationshipName(fieldDef), relationshipName) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			value, ok := declaredSourceFieldValue(source, definition, apiName)
			if !ok {
				return storage.NullValue(), true
			}
			return value.Clone(), true
		}
	}
	return storage.Value{}, false
}

func normalizeChatterVisibility(visibility string) string {
	switch strings.ToLower(strings.ReplaceAll(strings.TrimSpace(visibility), "_", "")) {
	case "allusers":
		return "AllUsers"
	case "internalusers":
		return "InternalUsers"
	default:
		return strings.TrimSpace(visibility)
	}
}

type flowLookupOutput struct {
	record        storage.Record
	definition    storage.ObjectDefinition
	queriedFields []string
}

func (e *Engine) flowRecordLookupOutputs(lookups []storage.FlowRecordLookup, source storage.Record, sourceDefinition storage.ObjectDefinition) (map[string]flowLookupOutput, map[string]bool, error) {
	if len(lookups) == 0 {
		return nil, nil, nil
	}
	out := make(map[string]flowLookupOutput, len(lookups))
	matchedObjects := make(map[string]bool, len(lookups))
	for _, lookup := range lookups {
		record, definition, matched, err := e.flowRecordLookupMatch(lookup, source, sourceDefinition)
		if err != nil {
			return nil, nil, err
		}
		e.traceAutomation("apex.flow.record_lookup", map[string]any{
			"lookup":  lookup.Name,
			"object":  lookup.ObjectName,
			"source":  string(source.ID),
			"matched": matched,
		})
		if matched {
			if objectName, ok := storage.ResolveObjectName(*e.Org, lookup.ObjectName); ok {
				matchedObjects[strings.ToLower(objectName)] = true
			}
		}
		if lookup.StoreOutputAutomatically && lookup.GetFirstRecordOnly {
			// Missing rows retain their schema so a valid output field is null.
			out[strings.ToLower(strings.TrimSpace(lookup.Name))] = flowLookupOutput{record: record, definition: definition}
		}
	}
	return out, matchedObjects, nil
}

func (e *Engine) applyFlowRecordLookupStep(lookup storage.FlowRecordLookup, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) error {
	if err := e.chargeFlowQuery(frame, "get", lookup.Name); err != nil {
		return err
	}
	// Attempting the lookup ends the skipped-lookup case, even if it faults.
	if frame.pendingLoopLookups != nil {
		delete(frame.pendingLoopLookups, flowFrameKey(lookup.Name))
	}
	if fault := e.flowLookupFault(lookup); fault != nil {
		return fault
	}
	var found []storage.ID
	charges := e.chargesFlowRows(frame)
	var fixed *flowQuery
	var content storage.RecordsToken
	if charges && lookup.GetFirstRecordOnly && e.FlowSources != 1 {
		fixed, content = e.fixedFlowQuery(frame, lookup)
		charges = fixed == nil || !fixed.asked || fixed.records != content
	}
	if charges && (e.FlowSources != 1 || !lookup.GetFirstRecordOnly) {
		frame.foundRows = &found
	}
	records, definition, err := e.flowRecordLookupRecords(lookup, source, sourceDefinition, frame)
	frame.foundRows = nil
	if err != nil {
		return err
	}
	if e.FlowSources == 1 && lookup.GetFirstRecordOnly {
		found = flowRecordIDs(records)
	}
	if charges {
		if err := e.chargeFlowQueryRows(frame, "get", lookup.Name, found, lookup.GetFirstRecordOnly); err != nil {
			return err
		}
		if fixed != nil {
			fixed.records = content
		}
	}
	// Get Records exposes calculated read values without persisting them.
	for index := range records {
		for name, field := range definition.Fields {
			if strings.TrimSpace(field.Formula) == "" {
				continue
			}
			value, isNull, ok := EvaluateRecordFormulaValueInOrgWithOptions(field.Formula, field, e.Org, definition, records[index], e.setupFormulaEvaluationOptions())
			if !ok {
				continue
			}
			if records[index].Fields == nil {
				records[index].Fields = make(map[string]storage.Value)
			}
			if isNull {
				value = storage.NullValue()
			}
			records[index].Fields[name] = value
		}
	}
	for index := range records {
		records[index] = storage.WithReadStatusFlags(e.Org, records[index])
	}
	matched := len(records) > 0
	e.applyFlowExplicitLookupOutputs(lookup, records, definition, frame)
	if len(lookup.OutputAssignments) > 0 && !lookup.StoreOutputAutomatically && strings.TrimSpace(lookup.OutputReference) == "" {
		if frame.outputAssignmentLookups == nil {
			frame.outputAssignmentLookups = make(map[string]bool)
		}
		frame.outputAssignmentLookups[flowFrameKey(lookup.Name)] = true
	}
	e.traceAutomation("apex.flow.record_lookup", map[string]any{
		"lookup":  lookup.Name,
		"object":  lookup.ObjectName,
		"source":  string(source.ID),
		"matched": matched,
	})
	if lookup.StoreOutputAutomatically && lookup.GetFirstRecordOnly {
		// Retain the schema even when Get Records has no match. A valid output
		// field then evaluates to null rather than an unsupported reference.
		record := storage.Record{}
		if matched {
			record = records[0]
		}
		frame.lookupOutputs[flowFrameKey(lookup.Name)] = flowLookupOutput{record: record, definition: definition, queriedFields: lookup.QueriedFields}
		flowLookupOutputRefetched(lookup.Name, frame)
	}
	if lookup.StoreOutputAutomatically && !lookup.GetFirstRecordOnly {
		// Preserve an empty collection as a resolvable frame value. Salesforce
		// decisions can test a collection lookup with IsNull after zero matches;
		// dropping the frame entry makes that valid branch look unsupported.
		frame.lookupCollections[flowFrameKey(lookup.Name)] = flowRecordCollection{records: records, definition: definition}
	}
	if matched {
		if objectName, ok := storage.ResolveObjectName(*e.Org, lookup.ObjectName); ok {
			frame.matchedObjects[strings.ToLower(objectName)] = true
		}
	}
	return nil
}

func (e *Engine) executeFlowRecordCreate(create storage.FlowRecordCreate, source storage.Record, sourceDefinition storage.ObjectDefinition, lookupOutputs map[string]flowLookupOutput, nullFields ...map[string]bool) (storage.ID, error) {
	targetName, ok := e.flowCreateTargetObjectName(create.ObjectName)
	if !ok {
		return "", dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record create %s targets unknown object %s", create.Name, create.ObjectName)
	}
	target := e.Org.Objects[targetName]
	if target.Records == nil {
		target.SetRecords(make(map[storage.ID]storage.Record))
	}
	record := storage.Record{
		Object:        targetName,
		Fields:        make(map[string]storage.Value),
		ExplicitNulls: make(map[string]bool),
	}
	refusesCheckbox := func(name string, field storage.Field) error {
		cause := flowEmptyCheckboxError(name, field)
		return e.flowCreateError(invocableFlowActionRecordCreateError(targetName, create.Name, cause), cause)
	}
	for _, assignment := range create.InputAssignments {
		fieldName, ok := storage.ResolveFieldName(target.Definition, e.Org.Namespace, assignment.Field)
		if !ok || fieldName == "Id" {
			failure := dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{assignment.Field}, "dml: flow record create %s targets unknown or read-only field %s.%s", create.Name, targetName, assignment.Field)
			// An active Flow can outlive the org setting exposing this person name component.
			_, personAccounts := target.Definition.Fields["IsPersonAccount"]
			if !ok && personAccounts && targetName == "Account" && strings.EqualFold(assignment.Field, "MiddleName") {
				return "", &flowElementFault{err: failure, verb: "create", code: "INVALID_FIELD", inTest: e.flowFaultInTest()}
			}
			return "", failure
		}
		field := target.Definition.Fields[fieldName]
		if isCalculatedOrSummaryField(field) {
			return "", dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{fieldName}, "dml: flow record create %s targets calculated field %s.%s", create.Name, targetName, fieldName)
		}
		if len(nullFields) > 0 && nullFields[0][strings.ToLower(assignment.Field)] {
			if e.flowRefusesEmptyCheckbox(field) {
				return "", refusesCheckbox(fieldName, field)
			}
			record.ExplicitNulls[fieldName] = true
			delete(record.Fields, fieldName)
			continue
		}
		value, explicitNull, ok := flowRecordCreateAssignmentValue(field, source, assignment, sourceDefinition, e.Org, lookupOutputs, e.flowFormulaEvaluationOptions())
		if !ok {
			// $Record.<relationship>.<field> reads the triggering record's
			// parent (record_save_residuals flow rows: Task Account.Name and
			// RecordType.DeveloperName into Text fields at API 62.0 and 67.0).
			reference := strings.TrimSpace(assignment.SourceField)
			if reference == "" {
				reference = strings.TrimSpace(assignment.Formula)
			}
			if len(reference) > len("$Record.") && strings.EqualFold(reference[:len("$Record.")], "$Record.") {
				reference = reference[len("$Record."):]
			}
			if strings.Contains(reference, ".") && !strings.ContainsAny(reference, "{}()$ ") {
				if parent, found := e.flowRefsRelationshipValue(reference, source, sourceDefinition); found {
					value, explicitNull, ok = parent, parent.Kind == storage.ValueNull, true
				}
			}
		}
		if !ok {
			return "", dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{fieldName}, "dml: flow record create %s has unsupported value expression for %s.%s", create.Name, targetName, fieldName)
		}
		if explicitNull {
			if flowReadsCheckbox(assignment.SourceField, sourceDefinition, e.Org.Namespace) {
				value, explicitNull = storage.BooleanValue(false), false
			} else if (assignment.SourceField != "" || assignment.Formula != "" && !strings.EqualFold(assignment.Formula, "NULL")) && e.flowRefusesEmptyCheckbox(field) {
				return "", refusesCheckbox(fieldName, field)
			}
		}
		if field.Type == storage.FieldString && (assignment.SourceField != "" || assignment.FormulaType != "") {
			value = flowWrittenText(e, value, assignment.SourceField, assignment.FormulaType, sourceDefinition, nil)
		}
		if explicitNull {
			record.ExplicitNulls[fieldName] = true
			delete(record.Fields, fieldName)
		} else {
			record.Fields[fieldName] = e.flowTextID(field, value)
			delete(record.ExplicitNulls, fieldName)
		}
	}
	if err := e.flowCreateReferenceTypeCheck(target.Definition, record); err != nil {
		return "", e.flowCreateTypedFault(err)
	}
	if published, err := e.publishFlowEvent(targetName, record); published || err != nil {
		return "", err
	}
	if !create.QuickAction && e.stageFlowCreate(create, targetName, record) {
		return "", nil
	}
	// A create saved at once runs its object's triggers, which can query
	// the rows staged so far, so those save first, as when every Create
	// Records saved at once (NATIVE r6c-probes org.tsv:2-5 p1_anon,
	// p1n_anon 62.0 67.0: the trigger sees seen=1).
	if err := e.beforeFlowCreate(); err != nil {
		return "", err
	}
	rows := []storage.Record{record}
	insert := e.insertFlowCreate
	if create.QuickAction {
		insert = e.insertQuickAction
	}
	if _, err := insert(create, rows); err == errFlowStopped {
		return "", err
	} else if err != nil {
		return "", e.flowCreateError(invocableFlowActionRecordCreateError(targetName, create.Name, err), err)
	}
	return rows[0].ID, nil
}

func (e *Engine) executeFlowRecordDelete(del storage.FlowRecordDelete, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) (int, error) {
	if del.InputReference == "" {
		if err := e.chargeFlowQuery(frame, "delete", del.Name); err != nil {
			return 0, err
		}
	}
	targetName, ok := storage.ResolveObjectName(*e.Org, del.ObjectName)
	if !ok {
		return 0, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record delete %s targets unknown object %s", del.Name, del.ObjectName)
	}
	target := e.Org.Objects[targetName]
	var ids []storage.ID
	if ref := strings.TrimSpace(del.InputReference); ref != "" {
		rows, found := frame.flowCollection(ref)
		if output, lookup := frame.lookupOutputs[flowFrameKey(ref)]; lookup {
			if _, ok := frame.flowRecordID(output.record); !ok {
				if frame.faultRound {
					frame.targetSaves.missDelete(frame, del.Name, targetName, source.ID, false)
					return 0, nil
				}
				return 0, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record delete %s references lookup output %s without an id", del.Name, ref)
			}
			rows, found = []storage.Record{output.record}, true
		} else if row, ok := frame.records[flowFrameKey(ref)]; ok {
			rows, found = []storage.Record{row}, true
		}
		if !found {
			return 0, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record delete %s references unknown collection %s", del.Name, ref)
		}
		if len(rows) == 0 && frame.filtered[flowFrameKey(ref)] {
			return 0, &flowCoreDeleteCriteriaError{} // NATIVE flow_collection_filter/org.tsv cf_none.
		}
		if err := e.flowSameRecordTwice(frame, "delete", del.Name, rows); err != nil {
			return 0, err
		}
		_, single := frame.lookupOutputs[flowFrameKey(ref)]
		taken := make(map[storage.ID]bool, len(rows))
		for _, row := range rows {
			id, ok := frame.flowRecordID(row)
			if !ok {
				continue
			}
			_, existing, found := storage.LookupRecordByID(target.Records, id)
			if !found || existing.System.IsDeleted {
				if !single {
					continue
				}
				// The delete of the one record that Get Records found reports that
				// it is gone. A collection leaves such records out, as in v0.5.4.
				existing = row
			}
			if key := storage.IDIdentityKey(id); taken[key] {
				continue
			} else {
				taken[key] = true
			}
			matches, ok := e.evaluateFlowRecordDeleteCriteria(del, existing, target.Definition, sourceDefinition, source, frame)
			if !ok {
				return 0, e.flowFilterFailure("Delete Records", del.Name, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record delete %s has unsupported criteria", del.Name))
			}
			if matches {
				ids = append(ids, id)
			}
		}
	} else {
		// Sharing answers are valid only during the read, never through DML.
		err := func() error {
			defer e.beginFlowRecordAccess(frame)()
			for _, candidate := range target.Records {
				if candidate.System.IsDeleted || !e.flowCriteriaVisible(frame, targetName, candidate) {
					continue
				}
				matches, ok := e.evaluateFlowRecordDeleteCriteria(del, candidate, target.Definition, sourceDefinition, source, frame)
				if !ok {
					return e.flowFilterFailure("Delete Records", del.Name, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record delete %s has unsupported criteria", del.Name))
				}
				if matches {
					ids = append(ids, candidate.ID)
				}
			}
			return nil
		}()
		if err != nil {
			return 0, err
		}
		if err := e.chargeFlowQueryRows(frame, "delete", del.Name, ids, false); err != nil {
			return 0, err
		}
		slices.Sort(ids)
		if len(ids) == 0 && flowVersionOf(frame) >= 50 {
			for _, item := range del.Criteria {
				if guard := item.Guard(); guard.Unread != "" {
					// Salesforce may find a record by the value.
					return 0, unreadError("Delete Records", del.Name, guard.Flow, "filters by", guard.Unread)
				}
			}
		}
		if len(ids) == 0 && flowCoreDeleteCriteriaShape(del, target.Definition, e.Org.Namespace) {
			return 0, &flowCoreDeleteCriteriaError{}
		}
		if len(ids) == 0 && len(del.Criteria) > 0 && (e.recordTriggeredFlow > 0 || e.startedByApex) && !e.EarlierRefusalsOnly {
			return 0, &flowCoreDeleteCriteriaError{row: e.recordTriggeredFlow > 0} // flow_in_not_in/org.tsv
		}
	}
	if len(ids) == 0 {
		return 0, nil
	}
	rows := make([]storage.Record, len(ids))
	for i, id := range ids {
		rows[i] = storage.Record{Object: targetName, ID: id}
	}
	checkAccess, err := e.flowInputAccess(frame, del.InputReference, rows, e.FlowDML != nil)
	if err != nil {
		return 0, err
	}
	if frame != nil && frame.targetSaves != nil && e.FlowDML != nil {
		frame.targetSaves.addDelete(frame, del.Name, targetName, source.ID, rows, checkAccess, strings.TrimSpace(del.InputReference) == "")
		return len(rows), nil
	}
	failed := 0
	if e.FlowDML != nil {
		_, failed, err = e.saveFlowRows("delete", rows, checkAccess)
		if err != nil {
			if _, rowFailure := err.(dmlError); !rowFailure {
				return 0, err
			}
		}
	} else {
		failed, err = e.deleteFlowRows(rows)
	}
	if err != nil {
		return 0, e.flowDeleteErrorOf(dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record delete %s failed: %v", del.Name, err), err, targetName, ids[failed], len(ids))
	}
	return len(ids), nil
}

func (e *Engine) evaluateFlowRecordDeleteCriteria(del storage.FlowRecordDelete, candidate storage.Record, targetDefinition, sourceDefinition storage.ObjectDefinition, source storage.Record, frame *flowFrame) (bool, bool) {
	return e.flowFiltersHold(del.CriteriaLogic, del.Criteria, true, candidate, targetDefinition, source, sourceDefinition, frame)
}

func (e *Engine) executeFlowSubflow(subflow storage.FlowSubflow, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) error {
	flowName := strings.TrimSpace(subflow.FlowName)
	if flowName == "" {
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow subflow %s has empty flow name", subflow.Name)
	}
	lookupKey := strings.ToLower(flowName)
	if cached, ok := e.subflowCache[lookupKey]; ok {
		return e.runSubflow(cached.rule, cached.def, subflow, source, sourceDefinition, frame)
	}
	for _, obj := range e.Org.Objects {
		for _, rule := range obj.Definition.FlowRules {
			if !rule.Active {
				continue
			}
			if strings.EqualFold(rule.Name, flowName) {
				if e.subflowCache == nil {
					e.subflowCache = make(map[string]cachedSubflow)
				}
				e.subflowCache[lookupKey] = cachedSubflow{rule: rule, def: obj.Definition}
				return e.runSubflow(rule, obj.Definition, subflow, source, sourceDefinition, frame)
			}
		}
	}
	// Autolaunched flows invoked as subflows have no triggering object and are
	// installed in the org-level metadata catalog. They still execute against
	// the invoking record's definition for frame references; record lookups and
	// updates resolve their own target objects during step execution.
	for _, rule := range e.Org.Metadata.Flows {
		if !rule.Active || rule.ProcessType == "Orchestrator" || !strings.EqualFold(rule.Name, flowName) {
			continue
		}
		if e.subflowCache == nil {
			e.subflowCache = make(map[string]cachedSubflow)
		}
		e.subflowCache[lookupKey] = cachedSubflow{rule: rule, def: sourceDefinition}
		return e.runSubflow(rule, sourceDefinition, subflow, source, sourceDefinition, frame)
	}
	return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow subflow %s references unknown flow %s", subflow.Name, flowName)
}

func (frame *flowFrame) fail(key, how string) {
	if frame.failed == nil {
		frame.failed = make(map[string]string)
	}
	frame.failed[key] = how
}

// noteOutput keeps apart what a later step can take for empty and what it cannot. A
// failed action has no output. Get Records, loops and actions hold theirs.
func (frame *flowFrame) noteOutput(step storage.FlowStep, err error) {
	switch step.Kind {
	case "action":
		key := flowFrameKey(step.Action.Name)
		if _, held := frame.returned[key]; err != nil && err != errFlowStopped && held {
			delete(frame.returned, key)
			frame.fail(key, flowActionFailed)
		}
	case "subflow", "transform", "collectionProcessor":
		if err == nil {
			if frame.unkept == nil {
				frame.unkept = make(map[string]bool)
			}
			frame.unkept[flowFrameKey(flowStepDisplayName(step))] = true
		}
	}
}

// subflowInputFrame seeds a subflow interview's frame with its input values.
func (e *Engine) subflowInputFrame(rule storage.FlowRule, subflow storage.FlowSubflow, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) *flowFrame {
	subflowFrame := newFlowFrame()
	subflowFrame.flow, subflowFrame.apiVersion = rule.Name, rule.APIVersion
	subflowFrame.passedOver = frame.passedOver
	subflowFrame.guardGets = frame.guardGets || rule.HasUpdateOrDelete
	if rule.OnlyWithoutOrder() {
		frame.passOver(subflow.Name)
	}
	subflowFrame.passOver(rule.PassedOver)
	subflowFrame.autolaunched = frame.autolaunched
	subflowFrame.targetSaves = frame.targetSaves
	subflowFrame.pause = frame.pause
	subflowFrame.savePath = frame.savePath + subflow.Name + "."
	subflowFrame.beforeDelete = frame.beforeDelete
	if frame.targetSaves != nil {
		subflowFrame.saveLabel = frame.saveLabel
	}
	subflowFrame.apex = frame.apex
	subflowFrame.flowStartContext = frame.flowStartContext.child(rule.RunInMode)
	subflowFrame.stepTargets = rule.StepTargets
	subflowFrame.textTemplates = cloneFlowTextTemplates(rule.TextTemplates)
	flowCoreSeedScalarDefaults(rule.Variables, subflowFrame)
	if frame.processInterview {
		for name, value := range rule.ProcessStringConstants {
			subflowFrame.scalars[flowFrameKey(name)] = storage.StringValue(value)
		}
	}
	seedFlowFrame(e, &source, subflowFrame)
	for _, input := range subflow.InputAssignments {
		if frame.processInterview {
			if lookup, ok := rule.CapturedProcessRelationshipIDBinding(input); ok {
				input.SourceField = lookup
			}
		}
		field := strings.TrimSpace(input.Field)
		if field == "" {
			field = strings.TrimSpace(input.Name)
		}
		if field == "" {
			frame.passOver(subflow.Name + " input")
			continue
		}
		value := storage.StringValue(input.LiteralValue)
		if input.SourceField != "" {
			key := flowFrameKey(field)
			sourceKey := flowFrameKey(input.SourceField)
			_, scalar := frame.scalars[sourceKey]
			_, record := frame.records[sourceKey]
			if variable, declared := subflowFrame.variables[key]; declared && !scalar && !record && !variable.IsCollection && strings.EqualFold(variable.DataType, "SObject") {
				if output, found := frame.lookupOutputs[sourceKey]; found {
					output.record = flowExplicitLookupRecord(output.record, output.queriedFields, output.definition, e.Org.Namespace)
					subflowFrame.records[key] = output.record.Clone()
					subflowFrame.subflowInputs[key] = output
					continue
				}
			}
			if flowSubflowCarryRecordInput(subflowFrame, field, input.SourceField, frame) {
				continue
			}
			switch read := e.flowReadReference("", input.SourceField, source, sourceDefinition, frame, false); read.state {
			case flowKnown:
				value = read.value
			case flowNull:
				value = storage.NullValue()
			case flowUnread:
				frame.passOver(subflow.Name + " input " + field)
				value = flowStandIn(read.resource, read.note) // flowBindStep has refused it, where it ran.
			}
		} else if input.Formula != "" && !frame.processInterview {
			// Without an answer of the formula reader the input is an empty text.
			if what, _ := e.flowFormulaUnread(input.Formula, frame, false); what != "" {
				frame.passOver(subflow.Name + " input " + field)
				value = flowStandIn(what, "the input "+field+" of "+rule.Name) // A filter of the subflow does not take it for empty.
			} else if resolved, ok := e.flowContextFormulaValue(input.Formula, frame); ok {
				value = resolved
			} else {
				frame.passOver(subflow.Name + " input " + field)
			}
		}
		subflowFrame.scalars[flowFrameKey(field)] = value
	}
	return subflowFrame
}

func (e *Engine) runSubflow(rule storage.FlowRule, def storage.ObjectDefinition, subflow storage.FlowSubflow, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) error {
	subflowFrame := e.subflowInputFrame(rule, subflow, source, sourceDefinition, frame)
	// The names of creates that can stay staged belong to the calling flow.
	names := e.flowCreateNames
	e.flowCreateNames = nil
	defer func() { e.flowCreateNames = names }()
	subflowRecord := source.Clone()
	_, err := e.applyFlowStepsWithFrame(rule.Name, def.APIName, &subflowRecord, def, rule.Steps, subflowFrame)
	if err != nil {
		return err
	}
	for _, output := range subflow.OutputAssignments {
		if output.Target == "" {
			frame.passOver(subflow.Name + " output " + output.SourceField)
			continue
		}
		sourceName := output.SourceField
		if records, ok := subflowFrame.flowCollection(sourceName); ok {
			frame.setCollection(output.Target, cloneFlowRecords(records))
			frame.assigned[flowFrameKey(output.Target)] = true
			continue
		}
		if record, ok := subflowFrame.assignmentSource(sourceName); ok {
			if frame.setApexField(output.Target, FlowApexField{Object: record}) {
				continue
			}
			key := flowFrameKey(output.Target)
			frame.records[key] = record.Clone()
			delete(frame.subflowInputs, key)
			if input, found := subflowFrame.subflowInputs[flowFrameKey(sourceName)]; found {
				frame.subflowInputs[key] = input
			}
			delete(frame.scalars, key)
			delete(frame.nullRecordDefaults, key)
			frame.assigned[key] = true
			continue
		}
		if sourceName == "" {
			// Preserve the legacy projection when no source binding is present.
			if value, ok := subflowFrame.scalars[flowFrameKey(output.Target)]; ok {
				frame.setScalar(output.Target, value.Clone())
				frame.assigned[flowFrameKey(output.Target)] = true
			} else {
				frame.passOver(subflow.Name + " output " + output.Target)
			}
			continue
		}
		value, ok := e.flowFrameReferenceValue(sourceName, subflowFrame)
		if !ok {
			return &flowCoreUnknownSubflowOutputError{subflow: subflow.Name, output: sourceName}
		}
		frame.setScalar(output.Target, value.Clone())
		frame.assigned[flowFrameKey(output.Target)] = true
	}
	return nil
}

func flowRecordCreateAssignmentValue(field storage.Field, source storage.Record, assignment storage.WorkflowFieldUpdate, sourceDefinition storage.ObjectDefinition, org *storage.OrgState, lookupOutputs map[string]flowLookupOutput, options ...FormulaEvaluationOptions) (storage.Value, bool, bool) {
	namespace := ""
	if org != nil {
		namespace = org.Namespace
	}
	if assignment.SourceField != "" {
		if value, explicitNull, ok := flowLookupSourceValue(assignment.SourceField, lookupOutputs, namespace); ok {
			return value, explicitNull, true
		}
		if value, ok := sourceRecordResolvedFieldValue(source, sourceDefinition, namespace, assignment.SourceField); ok {
			if value.Kind == storage.ValueNull {
				return value, true, true
			}
			return value, false, true
		}
		sourceField, ok := storage.ResolveFieldName(sourceDefinition, namespace, assignment.SourceField)
		if !ok {
			if value, ok := sourceRecordResolvedFieldValue(source, sourceDefinition, namespace, assignment.SourceField); ok {
				return value, false, true
			}
			return storage.Value{}, false, false
		}
		value, ok := declaredSourceFieldValue(source, sourceDefinition, sourceField)
		if !ok {
			// A formula field is not in the record; workflowUpdateValue finishes it.
			return workflowUpdateValue(field, source, assignment, sourceDefinition, org, options...)
		}
		return value.Clone(), false, true
	}
	// Flow metadata serializes record-trigger references as $Record.Foo__r.Id.
	// Resolve the relationship against the triggering record before treating the
	// expression as a formula or literal.
	expression := strings.TrimSpace(assignment.Formula)
	if len(expression) >= len("$Record.") && strings.EqualFold(expression[:len("$Record.")], "$Record.") {
		if value, ok := sourceRecordResolvedFieldValue(source, sourceDefinition, namespace, expression[len("$Record."):]); ok {
			return value, false, true
		}
	}
	if expression != "" && source.System.OwnerID != "" {
		source = source.Clone()
		if source.Fields == nil {
			source.Fields = make(map[string]storage.Value)
		}
		flowFrameFormulaRecordOwner(source.Fields, "", source)
	}
	return workflowUpdateValue(field, source, assignment, sourceDefinition, org, options...)
}

func flowLookupSourceValue(sourceField string, lookupOutputs map[string]flowLookupOutput, namespace string) (storage.Value, bool, bool) {
	if len(lookupOutputs) == 0 {
		return storage.Value{}, false, false
	}
	sourceField = strings.TrimSpace(sourceField)
	lowerSourceField := strings.ToLower(sourceField)
	var (
		bestKey    string
		bestOutput flowLookupOutput
	)
	for key, output := range lookupOutputs {
		key = strings.TrimSpace(key)
		if key == "" || !strings.HasPrefix(lowerSourceField, strings.ToLower(key)+".") {
			continue
		}
		if len(key) > len(bestKey) {
			bestKey = key
			bestOutput = output
		}
	}
	if bestKey != "" {
		remainder := strings.TrimSpace(sourceField[len(bestKey)+1:])
		value, ok := sourceRecordResolvedFieldValue(bestOutput.record, bestOutput.definition, namespace, remainder)
		if !ok {
			return storage.Value{}, false, false
		}
		if value.Kind == storage.ValueNull {
			return value, true, true
		}
		return value.Clone(), false, true
	}
	dot := strings.LastIndex(sourceField, ".")
	if dot <= 0 || dot == len(sourceField)-1 {
		return storage.Value{}, false, false
	}
	output, ok := lookupOutputs[strings.ToLower(strings.TrimSpace(sourceField[:dot]))]
	if !ok {
		return storage.Value{}, false, false
	}
	fieldName, ok := storage.ResolveFieldName(output.definition, namespace, strings.TrimSpace(sourceField[dot+1:]))
	if !ok || fieldName == "" {
		return storage.Value{}, false, false
	}
	value, ok := declaredSourceFieldValue(output.record, output.definition, fieldName)
	if !ok {
		return storage.NullValue(), true, true
	}
	return value.Clone(), false, true
}

func (e *Engine) flowRecordCreateSuppressedByLookup(create storage.FlowRecordCreate, matchedObjects map[string]bool) (bool, error) {
	createObject, ok := storage.ResolveObjectName(*e.Org, create.ObjectName)
	if !ok {
		return false, nil
	}
	if matchedObjects[strings.ToLower(createObject)] {
		return true, nil
	}
	return false, nil
}

func (e *Engine) traceAutomation(name string, args map[string]any) {
	if e.AutomationTracer != nil {
		e.AutomationTracer(name, args)
	}
}

func (e *Engine) flowRecordLookupMatches(lookup storage.FlowRecordLookup, source storage.Record, sourceDefinition storage.ObjectDefinition) (bool, error) {
	_, _, matches, err := e.flowRecordLookupMatch(lookup, source, sourceDefinition)
	return matches, err
}

func (e *Engine) applyFlowTransformStep(transform storage.FlowTransform, frame *flowFrame) error {
	transformType := strings.ToLower(strings.TrimSpace(transform.TransformType))
	switch transformType {
	case "recordmap":
		state, objectName, err := e.object(transform.ObjectType)
		if err != nil {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow transform %s targets unknown object %s", transform.Name, transform.ObjectType)
		}
		record := storage.Record{Object: objectName, Fields: make(map[string]storage.Value)}
		for _, mapping := range transform.FieldMappings {
			field, ok := storage.ResolveFieldName(state.Definition, e.Org.Namespace, mapping.Field)
			if !ok {
				return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", []string{mapping.Field}, "dml: flow transform %s maps unknown field %s.%s", transform.Name, objectName, mapping.Field)
			}
			var value storage.Value
			if mapping.FlowLiteralString {
				value = storage.StringValue(mapping.LiteralValue)
			} else {
				if _, _, apex := frame.apexPath(mapping.SourceField); !apex && !flowCapturedTransformVariable(frame, mapping.SourceField) {
					return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow transform %s references an unsupported source", transform.Name)
				}
				var ok bool
				value, ok = e.flowFrameReferenceValueAudit(mapping.SourceField, frame, make(map[string]bool), false)
				if !ok {
					return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow transform %s references unknown value %s", transform.Name, mapping.SourceField)
				}
			}
			value, ok = e.flowTransformTargetValue(state.Definition.Fields[field], value)
			if !ok {
				return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", []string{field}, "dml: flow transform %s has unsupported value for %s.%s", transform.Name, objectName, field)
			}
			record.Fields[field] = value
			if value.Kind == storage.ValueNull {
				if record.ExplicitNulls == nil {
					record.ExplicitNulls = make(map[string]bool)
				}
				record.ExplicitNulls[field] = true
			}
		}
		frame.records[flowFrameKey(transform.Name)] = record
	case "count":
		records, ok := frame.flowCollection(transform.SourceCollection)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow transform %s references unknown collection %s", transform.Name, transform.SourceCollection)
		}
		frame.setScalar(transform.TargetCollection, storage.IntegerValue(int64(len(records))))
	case "sum":
		records, ok := frame.flowCollection(transform.SourceCollection)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow transform %s references unknown collection %s", transform.Name, transform.SourceCollection)
		}
		sum := int64(0)
		for _, record := range records {
			if value, ok := frame.scalarField(record, transform.SumField); ok && value.Kind == storage.ValueInteger {
				sum += value.Integer
			}
		}
		frame.setScalar(transform.TargetCollection, storage.IntegerValue(sum))
	case "map":
		source, ok := frame.flowCollection(transform.SourceCollection)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow transform %s references unknown collection %s", transform.Name, transform.SourceCollection)
		}
		mapped := frame.mapRecords(source, transform.FieldMappings)
		frame.setCollection(transform.TargetCollection, mapped)
	case "innerjoin":
		source, ok := frame.flowCollection(transform.SourceCollection)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow transform %s references unknown collection %s", transform.Name, transform.SourceCollection)
		}
		target, ok := frame.flowCollection(transform.TargetCollection)
		if !ok {
			return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow transform %s references unknown target collection %s", transform.Name, transform.TargetCollection)
		}
		rightSet := make(map[string]storage.Record, len(target))
		for _, rec := range target {
			if id, ok := frame.flowRecordID(rec); ok {
				rightSet[string(id)] = rec
			}
		}
		var joined []storage.Record
		for _, left := range source {
			leftID, ok := frame.flowRecordID(left)
			if !ok {
				continue
			}
			if right, ok := rightSet[string(leftID)]; ok {
				merged := frame.mergeRecords(left, right)
				joined = append(joined, merged)
			}
		}
		frame.setCollection(transform.TargetCollection, joined)
	default:
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow transform %s type %q is not supported", transform.Name, transform.TransformType)
	}
	return nil
}

func (e *Engine) applyFlowCollectionProcessorStep(proc storage.FlowCollectionProcessor, source storage.Record, definition storage.ObjectDefinition, frame *flowFrame) error {
	records, ok := frame.flowCollection(proc.CollectionReference)
	if !ok {
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow collection processor %s references unknown collection %s", proc.Name, proc.CollectionReference)
	}
	processorType := strings.ToLower(strings.TrimSpace(proc.ProcessorType))
	if processorType == "filter" && proc.CurrentItem != "" {
		return e.applyFlowCollectionFilter(proc, records, source, definition, frame)
	}
	if processorType == "sort" && len(proc.SortOptions) != 0 {
		e.applyFlowCollectionSort(proc, records, frame)
		return nil
	}
	switch processorType {
	case "sort":
		field := proc.SortField
		ascending := !strings.EqualFold(strings.TrimSpace(proc.SortOrder), "desc")
		sort.SliceStable(records, func(i, j int) bool {
			vi, oki := frame.scalarField(records[i], field)
			vj, okj := frame.scalarField(records[j], field)
			if !oki && !okj {
				return i < j
			}
			if !oki {
				return ascending
			}
			if !okj {
				return !ascending
			}
			if vi.Kind == storage.ValueString && vj.Kind == storage.ValueString {
				if ascending {
					return vi.String < vj.String
				}
				return vi.String > vj.String
			}
			if vi.Kind == storage.ValueInteger && vj.Kind == storage.ValueInteger {
				if ascending {
					return vi.Integer < vj.Integer
				}
				return vi.Integer > vj.Integer
			}
			if ascending {
				return workflowValueString(vi) < workflowValueString(vj)
			}
			return workflowValueString(vi) > workflowValueString(vj)
		})
		frame.setCollection(proc.CollectionReference, records)
	case "filter":
		var filtered []storage.Record
		for _, record := range records {
			match := true
			for _, item := range proc.Criteria {
				fieldValue, ok := frame.scalarField(record, item.Field)
				if !ok {
					fieldValue = storage.NullValue()
				}
				if !strings.EqualFold(workflowValueString(fieldValue), item.Value) {
					match = false
					break
				}
			}
			if match {
				filtered = append(filtered, record)
			}
		}
		if proc.TargetCollection != "" {
			frame.setCollection(proc.TargetCollection, filtered)
		} else {
			frame.setCollection(proc.CollectionReference, filtered)
		}
	case "map":
		mapped := frame.mapRecords(records, proc.FieldMappings)
		if proc.TargetCollection != "" {
			frame.setCollection(proc.TargetCollection, mapped)
		} else {
			frame.setCollection(proc.CollectionReference, mapped)
		}
	default:
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow collection processor %s type %q is not supported", proc.Name, proc.ProcessorType)
	}
	return nil
}

func (e *Engine) flowRecordVisible(frame *flowFrame, objectName string, record storage.Record) bool {
	if frame == nil {
		return true
	}
	if frame.userMode && e.UserModeRecordVisible != nil {
		return e.UserModeRecordVisible(objectName, record)
	}
	return !frame.lookupSharing.enforced || frame.lookupSharing.visible(objectName, record)
}

// Direct criteria writes retain their existing user-mode check. A subflow
// uses the same effective access for matching writes as for Get Records.
func (e *Engine) flowCriteriaVisible(frame *flowFrame, objectName string, record storage.Record) bool {
	if frame != nil && !frame.apexInterview && frame.interviewStart {
		return e.flowRecordVisible(frame, objectName, record)
	}
	return frame == nil || !frame.userMode || e.UserModeRecordVisible == nil || e.UserModeRecordVisible(objectName, record)
}

// sortFlowRecords puts the records that a flow element found by its criteria in
// the order of their Ids. They come out of a Go map, and the flow takes the first
// of them, or goes through all, in this order. A sort keeps it for equal values.
//
// NATIVE flow_record_order/org.tsv, OrdT at 50.0, 62.0, 67.0 and 68.0.
func sortFlowRecords(records []storage.Record) {
	slices.SortFunc(records, func(a, b storage.Record) int { return strings.Compare(string(a.ID), string(b.ID)) })
}

func (e *Engine) flowRecordLookupRecords(lookup storage.FlowRecordLookup, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) ([]storage.Record, storage.ObjectDefinition, error) {
	target, targetName, err := e.object(lookup.ObjectName)
	if err != nil {
		return nil, storage.ObjectDefinition{}, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record lookup %s targets unknown object %s", lookup.Name, lookup.ObjectName)
	}
	for _, item := range lookup.Criteria {
		if err := flowSubflowInputFieldError(item.SourceField, frame, e.Org.Namespace); err != nil {
			return nil, storage.ObjectDefinition{}, err
		}
	}
	if len(lookup.Criteria) == 2 && frame != nil && frame.capturedAfterCreate && source.ID != "" && len(target.Records) != 0 &&
		strings.EqualFold(source.Object, targetName) && flowCapturedRelationshipFilterRuntime(lookup) &&
		flowCapturedRelationshipFilterFields(e.Org, sourceDefinition, lookup) {
		return nil, storage.ObjectDefinition{}, &flowRelationshipLookupFilterError{}
	}
	// The captured test-isolated standard price book filter depends only on
	// the lookup shape, so it is decided once per lookup.
	defer e.beginFlowRecordAccess(frame)()
	lookupVisible := e.FlowLookupRecordVisible()
	hideTestBaseline := lookupVisible != nil && frame != nil && (frame.capturedAfterCreate &&
		flowCapturedReferenceIDLookup(lookup, sourceDefinition, targetName, e.Org.Namespace) ||
		strings.EqualFold(frame.afterSaveTrigger, "Create") && flowCapturedPricebookNameLookup(lookup, targetName))
	var records []storage.Record
	firstOnly := lookup.GetFirstRecordOnly && lookup.SortField == ""
	var found *[]storage.ID
	var known map[storage.ID]bool
	if frame != nil {
		if found = frame.foundRows; found != nil && firstOnly {
			known = e.knownFlowRows(frame, lookup.Name)
		}
	}
	// A criterion that Glade does not support fails for the records that reach
	// it. The record with the lowest Id decides, not the walk over the map.
	var failure error
	var failed storage.ID
	// An exact Id filter needs only one candidate. The ordinary visibility
	// and field comparison checks below still decide the result.
	candidatesByID := target.Records
	if len(lookup.Criteria) == 1 {
		item := lookup.Criteria[0]
		if item.Formula == "" && item.SourceField != "" && strings.EqualFold(item.Field, "Id") && strings.EqualFold(item.Operation, "equals") {
			if value, ok := e.flowRecordUpdateSourceValue(item.SourceField, source, sourceDefinition, frame); ok {
				if id := idFromStorageValue(value); storage.ValidateID(id) == nil {
					if found, ok := target.Records[id]; ok && found.ID == id {
						candidatesByID = map[storage.ID]storage.Record{id: found}
					}
				}
			}
		}
	}
	for _, candidate := range candidatesByID {
		if firstOnly && len(records) != 0 && candidate.ID > records[0].ID && (found == nil || known[candidate.ID]) || failure != nil && candidate.ID > failed {
			continue
		}
		if candidate.System.IsDeleted || !e.flowRecordVisible(frame, targetName, candidate) {
			continue
		}
		// NATIVE cascade_meter_views/org.tsv:2-33,82-113. Filter, sort
		// and return the same view as the current parent turn.
		ShowHeldSummaries(e.Org, targetName, &candidate)
		matches, ok := e.flowFiltersHold(lookup.CriteriaLogic, lookup.Criteria, true, candidate, target.Definition, source, sourceDefinition, frame)
		if !ok {
			failure, failed = e.flowLookupFailure(lookup, targetName, target.Definition), candidate.ID
			continue
		}
		if !matches {
			continue
		}
		if hideTestBaseline && !lookupVisible(candidate.ID) {
			continue
		}
		if found != nil {
			*found = append(*found, candidate.ID)
		}
		if firstOnly {
			if len(records) == 0 || candidate.ID < records[0].ID {
				records = append(records[:0], candidate) // Copied below, once.
			}
			continue
		}
		records = append(records, candidate.Clone())
	}
	if failure != nil && (!firstOnly || len(records) == 0 || failed < records[0].ID) {
		return nil, storage.ObjectDefinition{}, failure
	}
	if firstOnly && len(records) != 0 {
		records[0] = records[0].Clone()
	}
	sortFlowRecords(records)
	if lookup.SortField != "" {
		field, ok := storage.ResolveFieldName(target.Definition, e.Org.Namespace, lookup.SortField)
		if !ok {
			return nil, storage.ObjectDefinition{}, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record lookup %s has unknown sort field %s", lookup.Name, lookup.SortField)
		}
		operator := "<"
		if strings.EqualFold(lookup.SortOrder, "Desc") {
			operator = ">"
		}
		sort.SliceStable(records, func(i, j int) bool {
			left, _ := declaredSourceFieldValue(records[i], target.Definition, field)
			right, _ := declaredSourceFieldValue(records[j], target.Definition, field)
			if left.Kind == "" || left.Kind == storage.ValueNull {
				return right.Kind != "" && right.Kind != storage.ValueNull && operator == "<"
			}
			if right.Kind == "" || right.Kind == storage.ValueNull {
				return operator == ">"
			}
			return compareFormulaValues(flowFormulaValue(left), flowFormulaValue(right), operator)
		})
		if lookup.GetFirstRecordOnly && len(records) > 1 {
			records = records[:1]
		}
	}
	for _, record := range records {
		e.queriedPlaces(target.Definition, record)
	}
	return records, target.Definition, nil
}

type flowRelationshipLookupFilterError struct{}

func (*flowRelationshipLookupFilterError) Error() string {
	return "dml: flow relationship filter fault"
}

func flowCapturedRelationshipFilterRuntime(lookup storage.FlowRecordLookup) bool {
	if !lookup.GetFirstRecordOnly || !lookup.StoreOutputAutomatically || lookup.AssignNullValuesIfNoRecordsFound || len(lookup.Criteria) != 2 ||
		!strings.EqualFold(strings.TrimSpace(lookup.CriteriaLogic), "and") || strings.TrimSpace(lookup.SortField) != "" || strings.TrimSpace(lookup.SortOrder) != "" ||
		len(lookup.OutputAssignments) != 0 || strings.TrimSpace(lookup.OutputReference) != "" || len(lookup.QueriedFields) != 0 {
		return false
	}
	left, right := lookup.Criteria[0], lookup.Criteria[1]
	path := strings.TrimSpace(lookup.CapturedRelationshipFilterPath)
	_, field, nested := strings.Cut(path, ".")
	return nested && !strings.Contains(field, ".") &&
		strings.EqualFold(field, strings.TrimSpace(left.Field)) && strings.EqualFold(path, strings.TrimSpace(left.SourceField)) &&
		strings.EqualFold(strings.TrimSpace(left.Operation), "equals") &&
		strings.EqualFold(strings.TrimSpace(right.Operation), "equals") &&
		!strings.Contains(strings.TrimSpace(right.Field), ".") && strings.TrimSpace(right.SourceField) == "" && strings.TrimSpace(right.Value) != ""
}

// The native fault covers a single non-polymorphic relationship to a text
// field and a second text-field filter. Other metadata retains its old route.
func flowCapturedRelationshipFilterFields(org *storage.OrgState, definition storage.ObjectDefinition, lookup storage.FlowRecordLookup) bool {
	if org == nil || len(lookup.Criteria) != 2 {
		return false
	}
	relationship, name, nested := strings.Cut(strings.TrimSpace(lookup.CapturedRelationshipFilterPath), ".")
	if !nested || relationship == "" || name == "" || strings.Contains(name, ".") {
		return false
	}
	other, ok := storage.ResolveFieldName(definition, org.Namespace, lookup.Criteria[1].Field)
	if !ok || definition.Fields[other].Type != storage.FieldString || !strings.EqualFold(definition.Fields[other].DisplayType, "STRING") {
		return false
	}
	for _, field := range definition.Fields {
		if field.Type != storage.FieldReference || len(field.ReferenceTo) != 1 ||
			!dmlRelationshipNameMatches(org.Namespace, storage.ParentRelationshipName(field), relationship) {
			continue
		}
		objectName, ok := storage.ResolveObjectName(*org, field.ReferenceTo[0])
		if !ok {
			return false
		}
		parent := org.Objects[objectName].Definition
		fieldName, ok := storage.ResolveFieldName(parent, org.Namespace, name)
		return ok && parent.Fields[fieldName].Type == storage.FieldString && strings.EqualFold(parent.Fields[fieldName].DisplayType, "STRING")
	}
	return false
}

// flowCapturedPricebookNameLookup is the captured Get Records of Pricebook2 by
// Name literals in an after-save create Flow: inside a test without
// SeeAllData the org's standard price book is not returned
// (flow_criteria_shapes/org.tsv pb rows, 62.0 and 67.0).
func flowCapturedPricebookNameLookup(lookup storage.FlowRecordLookup, targetName string) bool {
	if !strings.EqualFold(targetName, "Pricebook2") || len(lookup.Criteria) == 0 {
		return false
	}
	for _, item := range lookup.Criteria {
		if !strings.EqualFold(strings.TrimSpace(item.Field), "Name") || !strings.EqualFold(strings.TrimSpace(item.Operation), "equals") ||
			strings.TrimSpace(item.SourceField) != "" || strings.TrimSpace(item.Value) == "" {
			return false
		}
	}
	return true
}

// flowCapturedReferenceIDLookup limits test visibility to the captured
// first-record lookup by the triggering record's direct reference field.
func flowCapturedReferenceIDLookup(lookup storage.FlowRecordLookup, definition storage.ObjectDefinition, targetName, namespace string) bool {
	if !lookup.CapturedTestReferenceLookup || !lookup.GetFirstRecordOnly || len(lookup.Criteria) != 1 {
		return false
	}
	item := lookup.Criteria[0]
	if !strings.EqualFold(strings.TrimSpace(item.Field), "Id") || !strings.EqualFold(strings.TrimSpace(item.Operation), "equals") {
		return false
	}
	fieldName, ok := storage.ResolveFieldName(definition, namespace, item.SourceField)
	if !ok {
		return false
	}
	field := definition.Fields[fieldName]
	if field.Type != storage.FieldReference || len(field.ReferenceTo) != 1 {
		return false
	}
	for _, target := range field.ReferenceTo {
		if strings.EqualFold(target, targetName) {
			return true
		}
	}
	return false
}

func (e *Engine) flowRecordLookupMatch(lookup storage.FlowRecordLookup, source storage.Record, sourceDefinition storage.ObjectDefinition) (storage.Record, storage.ObjectDefinition, bool, error) {
	records, definition, err := e.flowRecordLookupRecords(lookup, source, sourceDefinition, nil)
	if err != nil {
		return storage.Record{}, storage.ObjectDefinition{}, false, err
	}
	if len(records) == 0 {
		return storage.Record{}, definition, false, nil
	}
	return records[0], definition, true, nil
}

func declaredSourceFieldValue(record storage.Record, definition storage.ObjectDefinition, field string) (storage.Value, bool) {
	if value, ok := sourceRecordFieldValue(record, field); ok {
		return value, true
	}
	return record.LegacyPackageField(definition, field)
}

func sourceRecordFieldValue(record storage.Record, field string) (storage.Value, bool) {
	if strings.EqualFold(field, "Id") {
		if record.ID == "" {
			return storage.Value{}, false
		}
		return storage.IDValue(record.ID), true
	}
	value, ok := record.Fields[field]
	if !ok && !record.HasExplicitNull(field) && strings.EqualFold(field, "OwnerId") && record.System.OwnerID != "" {
		return storage.IDValue(record.System.OwnerID), true
	}
	return value, ok
}

func evaluateWorkflowRule(rule storage.WorkflowRule, record storage.Record, definition storage.ObjectDefinition, org *storage.OrgState) (bool, bool) {
	return evaluateWorkflowRuleWithUser(rule, record, definition, org, "")
}

func evaluateWorkflowRuleWithUser(rule storage.WorkflowRule, record storage.Record, definition storage.ObjectDefinition, org *storage.OrgState, userID storage.ID, permissionFields ...map[string]storage.Value) (bool, bool) {
	if strings.TrimSpace(rule.Formula) != "" {
		record = storage.WithStatusFlags(org, record)
		if org != nil {
			return evaluateRecordFormulaInOrgWithNamespace(rule.Formula, "", org, definition, record, nil, false, userID, permissionFields...)
		}
		return evaluateValidationFormula(rule.Formula, record)
	}
	return ruleSubject{workflowRule, org, userID, record, definition}.match(rule.Criteria, rule.BooleanFilter)
}

func (e *Engine) evaluateFlowRule(rule storage.FlowRule, record storage.Record, definition storage.ObjectDefinition) (bool, bool) {
	matches, ok := e.evaluateFlowRuleMatch(rule, record, definition)
	if matches && ok && e.FlowMatchObserver != nil {
		e.FlowMatchObserver()
	}
	return matches, ok
}

// flowNamesStatusFlag reports that a condition names IsClosed or IsWon, as its field,
// in its value or in a formula. Only then is the record read with its status flags.
func flowNamesStatusFlag(criteria []storage.WorkflowCriteriaItem, formula string) bool {
	named := func(text string) bool {
		text = strings.ToLower(text)
		return strings.Contains(text, "isclosed") || strings.Contains(text, "iswon")
	}
	if named(formula) {
		return true
	}
	for i := range criteria {
		if item := &criteria[i]; named(item.Field) || named(item.SourceField) || named(item.UnreadReference) || named(item.Formula) {
			return true
		}
	}
	return false
}

// flowStatusFlagsAt returns the record of a flow as a start condition or a decision
// has to read it. Before the save IsClosed of a case and of a task is still that of
// the stored record, and false for a new one; an opportunity, and every record after
// the save, has the flags of its status.
//
// NATIVE captures/flow-is-closed run1 and run2, flow 62.0.
func (e *Engine) flowStatusFlagsAt(record storage.Record, beforeSave bool) storage.Record {
	if !beforeSave {
		return storage.WithStatusFlags(e.Org, record)
	}
	if record.ID == "" || e.Org == nil {
		return storage.WithStatusFlagsBeforeSave(e.Org, record, nil)
	}
	if _, prior, held := storage.LookupRecordByID(e.PriorRecords, record.ID); held {
		return storage.WithStatusFlagsBeforeSave(e.Org, record, &prior)
	}
	// Before the save the org still holds the record as it was.
	if name, known := storage.ResolveObjectName(*e.Org, record.Object); known {
		if _, stored, held := storage.LookupRecordByID(e.Org.Objects[name].Records, record.ID); held {
			return storage.WithStatusFlagsBeforeSave(e.Org, record, &stored)
		}
	}
	return storage.WithStatusFlagsBeforeSave(e.Org, record, nil)
}

func (e *Engine) evaluateFlowRuleMatch(rule storage.FlowRule, record storage.Record, definition storage.ObjectDefinition) (bool, bool) {
	if !e.flowRefsLifecycleMatches(rule, record) {
		return false, true
	}
	if flowNamesStatusFlag(rule.Criteria, rule.Formula) {
		record = e.flowStatusFlagsAt(record, strings.EqualFold(strings.TrimSpace(rule.TriggerType), "RecordBeforeSave"))
	}
	if rule.DoesRequireRecordChangedToMeetCriteria {
		if strings.EqualFold(rule.TriggerType, "RecordBeforeSave") && strings.EqualFold(rule.RecordTriggerType, "Update") {
			if !flowCoreBeforeSaveChangedEntrySupported(rule) {
				return false, true
			}
			return e.flowCoreChangedEntryMatches(rule, record, definition)
		}
		if strings.EqualFold(rule.TriggerType, "RecordAfterSave") {
			return e.flowCoreChangedEntryMatches(rule, record, definition)
		}
	}
	namespace := ""
	if e.Org != nil {
		namespace = e.Org.Namespace
	}
	if strings.TrimSpace(rule.Formula) != "" {
		if e.Org != nil {
			prior := e.flowPriorRecord(record.ID)
			if prior == nil && strings.EqualFold(rule.TriggerType, "RecordBeforeSave") {
				if objectName, ok := storage.ResolveObjectName(*e.Org, record.Object); ok {
					if _, stored, found := storage.LookupRecordByID(e.Org.Objects[objectName].Records, record.ID); found {
						stored = storage.WithPriorStatusFlags(e.Org, stored)
						prior = &stored
					}
				}
			}
			return evaluateRecordFormulaInOrgWithNamespace(rule.Formula, "", e.Org, definition, record, prior, false, e.systemUserID(), e.PermissionUserFields)
		}
		return evaluateValidationFormula(rule.Formula, record)
	}
	if len(rule.Criteria) == 0 {
		return true, true
	}
	prior := e.flowPriorRecord(record.ID)
	if prior == nil && e.Org != nil && strings.EqualFold(rule.TriggerType, "RecordBeforeSave") && record.ID != "" {
		if objectName, found := storage.ResolveObjectName(*e.Org, record.Object); found {
			if _, stored, exists := storage.LookupRecordByID(e.Org.Objects[objectName].Records, record.ID); exists {
				prior = &stored
			}
		}
	}
	// A missing snapshot alone cannot identify an insert. After-save
	// records already have an Id and require the explicit creation event.
	triggerType := strings.TrimSpace(rule.TriggerType)
	created := strings.EqualFold(triggerType, "RecordBeforeSave") && record.ID == "" ||
		strings.EqualFold(triggerType, "RecordAfterSave") && record.ID != "" && e.activeCreatedAutomationID == record.ID
	if len(rule.CriteriaGroups) > 0 {
		unsupported := false
		for _, group := range rule.CriteriaGroups {
			groupMatches := true
			for _, index := range group {
				if index < 0 || index >= len(rule.Criteria) {
					continue
				}
				matches, ok := evaluateFlowCoreEntryCriteria(rule.Criteria[index], record, definition, namespace, prior, rule, created)
				if e.capturedMixedAfterSave {
					matches, ok = evaluateCapturedAfterSaveChangedCriterion(rule.Criteria[index], record, definition, namespace, prior, rule, created)
				}
				if e.capturedCaseAfterSave {
					matches, ok = evaluateCapturedCaseAfterSaveCriterion(rule.Criteria[index], record, definition, namespace, prior, rule, created)
				}
				if !ok {
					unsupported = true
					groupMatches = false
					break
				}
				if !matches {
					groupMatches = false
					break
				}
			}
			if groupMatches {
				return true, true
			}
		}
		return false, !unsupported
	}
	for _, item := range rule.Criteria {
		matches, ok := evaluateFlowCoreEntryCriteria(item, record, definition, namespace, prior, rule, created)
		if e.capturedMixedAfterSave {
			matches, ok = evaluateCapturedAfterSaveChangedCriterion(item, record, definition, namespace, prior, rule, created)
		}
		if e.capturedCaseAfterSave {
			matches, ok = evaluateCapturedCaseAfterSaveCriterion(item, record, definition, namespace, prior, rule, created)
		}
		if !ok || !matches {
			return matches, ok
		}
	}
	return true, true
}

func (e *Engine) evaluateFlowBranch(branch storage.FlowBranch, record storage.Record, definition storage.ObjectDefinition, save bool) (bool, bool) {
	return e.evaluateFlowBranchWithProfileAfterCreate(branch, record, definition, save, false, false, "")
}

func (e *Engine) evaluateFlowBranchWithProfileAfterCreate(branch storage.FlowBranch, record storage.Record, definition storage.ObjectDefinition, save, profileAfterCreate, allowParent bool, flowVersion string) (bool, bool) {
	if strings.TrimSpace(branch.Formula) != "" {
		if e.Org != nil {
			matches, ok := evaluateRecordFormulaInOrgWithNamespace(branch.Formula, "", e.Org, definition, record, e.flowPriorRecord(record.ID), save && e.createsFlowRecord(record.ID), e.systemUserID(), e.PermissionUserFields)
			if !ok || !matches {
				return matches, ok
			}
		} else {
			matches, ok := evaluateValidationFormula(branch.Formula, record)
			if !ok || !matches {
				return matches, ok
			}
		}
	}
	if len(branch.Criteria) == 0 {
		return true, true
	}
	record = e.flowRecordWithCriteriaFormulas(record, definition, branch.Criteria)
	namespace := ""
	if e.Org != nil {
		namespace = e.Org.Namespace
	}
	prior := e.flowPriorRecord(record.ID)
	if flowNamesStatusFlag(branch.Criteria, branch.Formula) {
		record = e.flowStatusFlagsAt(record, e.flowBranchBeforeSave)
	}
	for _, item := range branch.Criteria {
		if profileAfterCreate {
			if matches, supported, handled := e.flowAfterCreateProfileRecordCriterion(item, record, definition, allowParent, flowVersion); handled {
				if !supported || !matches {
					return matches, supported
				}
				continue
			}
		}
		if matches, supported, handled := e.flowGlobalDecisionCriterion(item); handled {
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(item.Field)), "$setup.") {
			value, ok := flowSetupFieldValue(e.Org, item.Field, e.setupFormulaEvaluationOptions())
			if !ok {
				return false, false
			}
			matches, supported := evaluateFlowValueCriteria(value, item)
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if matches, supported, handled := e.flowDecisionCriterion(item, record, definition, nil); handled {
			if !supported || !matches {
				return matches, supported
			}
			continue
		}
		if save {
			if value, ok := flowLookupNotNullDecisionValue(item, record, definition, namespace); ok {
				matches, supported := evaluateFlowValueCriteria(value, item)
				if !supported || !matches {
					return matches, supported
				}
				continue
			}
		}
		if flowDecisionRelationshipOperator(item.Operation) && strings.Contains(item.Field, ".") {
			if value, ok := e.flowRefsDecisionRelationshipValue(item.Field, record, definition, nil); ok {
				matches, supported := evaluateFlowValueCriteria(value, item)
				if !supported || !matches {
					return matches, supported
				}
				continue
			}
		}
		matches, ok := evaluateWorkflowCriteriaWithPrior(item, record, definition, namespace, prior)
		if !ok || !matches {
			return matches, ok
		}
	}
	return true, true
}

func (e *Engine) flowPriorRecord(id storage.ID) *storage.Record {
	if id == "" {
		return nil
	}
	// Id identity: a 15-character Id finds its 18-character prior and the reverse.
	if _, prior, ok := storage.LookupRecordByID(e.PriorRecords, id); ok {
		prior = storage.WithPriorStatusFlags(e.Org, prior)
		return &prior
	}
	return nil
}

func evaluateWorkflowCriteria(item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition, namespace string) (bool, bool) {
	return evaluateWorkflowCriteriaWithPrior(item, record, definition, namespace, nil)
}

func evaluateWorkflowCriteriaWithPrior(item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition, namespace string, prior *storage.Record) (bool, bool) {
	field, ok := storage.ResolveFieldName(definition, namespace, strings.TrimSpace(item.Field))
	if !ok || field == "" {
		return false, false
	}
	want := trimFormulaLiteral(item.Value)
	if matches, compared := workflowCheckboxCriteria(item.Operation, definition.Fields[field], record, field, want); compared {
		return matches, true
	}
	switch strings.ToLower(strings.TrimSpace(item.Operation)) {
	case "", "equals", "equal", "eq":
		return validationFieldEquals(record, field, want), true
	case "notequal", "not equal", "notequals", "not equals", "ne":
		if want == "" && validationFieldBlank(record, field) {
			return false, true
		}
		return !validationFieldEquals(record, field, want), true
	case "greaterthan", "greater than", "gt":
		return compareFormulaValues(formulaFieldValue(record, field), formulaValue{kind: formulaString, text: want}, ">"), true
	case "greaterthanorequalto", "greater than or equal", "greater than or equal to", "gte", "ge":
		return compareFormulaValues(formulaFieldValue(record, field), formulaValue{kind: formulaString, text: want}, ">="), true
	case "lessthan", "less than", "lt":
		return compareFormulaValues(formulaFieldValue(record, field), formulaValue{kind: formulaString, text: want}, "<"), true
	case "lessthanorequalto", "less than or equal", "less than or equal to", "lte", "le":
		return compareFormulaValues(formulaFieldValue(record, field), formulaValue{kind: formulaString, text: want}, "<="), true
	case "contains":
		value, ok := record.Fields[field]
		return ok && strings.Contains(workflowValueString(value), want), true
	case "notcontain", "doesnotcontain":
		value, ok := record.Fields[field]
		return !ok || !strings.Contains(workflowValueString(value), want), true
	case "isnull", "isblank", "isempty":
		blank := validationFieldBlank(record, field)
		if strings.EqualFold(want, "false") {
			return !blank, true
		}
		return blank, true
	case "ischanged":
		if prior == nil {
			return true, false
		}
		currentVal, hasCurrent := record.Fields[field]
		priorVal, hasPrior := prior.Fields[field]
		if !hasCurrent && !hasPrior {
			return false, true
		}
		if !hasCurrent || !hasPrior {
			return true, true
		}
		return !storage.SameContent(currentVal, priorVal), true
	case "in":
		value, _ := record.Fields[field]
		for _, part := range strings.Split(want, ";") {
			if strings.EqualFold(workflowValueString(value), strings.TrimSpace(part)) {
				return true, true
			}
		}
		return false, true
	case "notin":
		value, _ := record.Fields[field]
		for _, part := range strings.Split(want, ";") {
			if strings.EqualFold(workflowValueString(value), strings.TrimSpace(part)) {
				return false, true
			}
		}
		return true, true
	default:
		return false, false
	}
}

// workflowCheckboxCriteria compares a checkbox with the fixed value true or false for
// Equal To and Not Equal To. A checkbox that was never set is not checked. The general
// comparison below takes every filled text for true, also "false", so that Equal To
// false found the checked records and Not Equal To false the others. compared is false
// for every other field, operator and value.
//
// A standard checkbox that Glade is not known to set (checkboxAnswersAsBefore) is
// not compared here either: its stored default says nothing, so it goes on to the
// general comparison, as in 0.5.4.
//
// NATIVE flow-filter-operators/more-types/run2 Box_Eq_lit1 and Box_Ne_lit1 for Get
// Records, decision-empty-boolean rec_Eq_false, rec_Eq_true, rec_Ne_false and
// rec_Ne_true for a decision, rule_criteria/fields.tsv box_eqFalse and box_neTrue for a
// workflow rule.
func workflowCheckboxCriteria(operation string, field storage.Field, record storage.Record, name, want string) (matches, compared bool) {
	definition := storage.ObjectDefinition{APIName: record.Object, Fields: map[string]storage.Field{name: field}}
	if field.Type != storage.FieldBoolean || checkboxAnswersAsBefore(definition, name) || storage.StatusFlagUnknown(record, name) {
		return false, false
	}
	checked := strings.EqualFold(want, "true")
	if !checked && !strings.EqualFold(want, "false") {
		return false, false
	}
	// The reader of 0.5.4: it also finds a value that is stored under the short name of
	// a field of a package, or in another letter case.
	value, _ := workflowStoredField(record, name)
	same := (value.Kind == storage.ValueBoolean && value.Boolean && !record.ExplicitNulls[name]) == checked
	switch strings.ToLower(strings.TrimSpace(operation)) {
	case "", "equals", "equal", "eq":
		return same, true
	case "notequal", "not equal", "notequals", "not equals", "ne":
		return !same, true
	}
	return false, false
}

// workflowStoredField reads a field of a record for the shared comparison as release
// 0.5.4 read it (formulaRecordField of the tag): by its name, by its name without the
// prefix of a package, and without regard to letter case.
func workflowStoredField(record storage.Record, field string) (storage.Value, bool) {
	if value, ok := record.GetField(field); ok {
		return value, true
	}
	stripped := storage.StripAnyNamespaceToken(field)
	if stripped != field {
		if value, ok := record.GetField(stripped); ok {
			return value, true
		}
	}
	for candidate, value := range record.Fields {
		if strings.EqualFold(storage.StripAnyNamespaceToken(candidate), stripped) {
			return value, true
		}
	}
	return storage.Value{}, false
}

func workflowUpdateValue(field storage.Field, record storage.Record, update storage.WorkflowFieldUpdate, definition storage.ObjectDefinition, org *storage.OrgState, options ...FormulaEvaluationOptions) (storage.Value, bool, bool) {
	namespace := ""
	if org != nil {
		namespace = org.Namespace
	}
	switch {
	case update.SourceField != "":
		sourceField, ok := storage.ResolveFieldName(definition, namespace, update.SourceField)
		if !ok {
			return storage.Value{}, false, false
		}
		if value, ok := flowRecordID(field, record, sourceField, options...); ok {
			return value, false, true
		}
		value, ok := record.Fields[sourceField]
		if !ok {
			// A stored formula field is not in the record; a flow reads its
			// finished value (flow_br_surfaces: BR() reads as a line feed).
			if formulaField := definition.Fields[sourceField]; org != nil && strings.TrimSpace(formulaField.Formula) != "" && firstFormulaOptions(options).FlowContext {
				options := firstFormulaOptions(options)
				options.FlowRecordID, options.flowNumberNulls = false, false // The formula is the field's, not the flow's.
				if value, isNull, ok := EvaluateRecordFormulaValueInOrgWithOptions(formulaField.Formula, formulaField, org, definition, record, options); ok {
					return value, isNull, true
				}
			}
			return storage.NullValue(), true, true
		}
		return value.Clone(), false, true
	case update.Formula != "":
		return workflowExpressionValue(field, record, update.Formula, definition, org, options...)
	default:
		literal := update.LiteralValue
		if strings.Contains(literal, "{!") {
			expanded, ok := expandFlowRecordMergeLiteral(literal, record, definition, namespace)
			if !ok {
				return storage.Value{}, false, false
			}
			literal = expanded
		}
		return workflowLiteralValue(field, literal)
	}
}

func expandFlowRecordMergeLiteral(literal string, record storage.Record, definition storage.ObjectDefinition, namespace string) (string, bool) {
	var out strings.Builder
	for pos := 0; pos < len(literal); {
		start := strings.Index(literal[pos:], "{!")
		if start < 0 {
			out.WriteString(literal[pos:])
			break
		}
		start += pos
		out.WriteString(literal[pos:start])
		end := strings.IndexByte(literal[start+2:], '}')
		if end < 0 {
			return "", false
		}
		end += start + 2
		reference := strings.TrimSpace(literal[start+2 : end])
		if !strings.HasPrefix(reference, "$Record.") {
			return "", false
		}
		fieldReference := strings.TrimPrefix(reference, "$Record.")
		fieldName, ok := storage.ResolveFieldName(definition, namespace, fieldReference)
		if !ok {
			return "", false
		}
		value, present := record.Fields[fieldName]
		if present && value.Kind != storage.ValueNull {
			out.WriteString(flowMergeValueString(value))
		}
		pos = end + 1
	}
	return out.String(), true
}

func flowMergeValueString(value storage.Value) string {
	if value.Kind == storage.ValueDateTime {
		if parsed, err := time.Parse(time.RFC3339Nano, value.String); err == nil {
			hour := parsed.Hour() % 12
			if hour == 0 {
				hour = 12
			}
			ampm := "AM"
			if parsed.Hour() >= 12 {
				ampm = "PM"
			}
			return fmt.Sprintf("%d/%d/%d, %d:%02d %s", parsed.Month(), parsed.Day(), parsed.Year(), hour, parsed.Minute(), ampm)
		}
	}
	if value.Kind == storage.ValueDate {
		if parsed, err := time.Parse("2006-01-02", value.String); err == nil {
			return fmt.Sprintf("%d/%d/%d", parsed.Month(), parsed.Day(), parsed.Year())
		}
	}
	return workflowValueString(value)
}

func workflowExpressionValue(field storage.Field, record storage.Record, expression string, definition storage.ObjectDefinition, org *storage.OrgState, options ...FormulaEvaluationOptions) (storage.Value, bool, bool) {
	expression = strings.TrimSpace(expression)
	if expression == "" || strings.EqualFold(expression, "NULL") {
		return storage.NullValue(), true, true
	}
	namespace := ""
	if org != nil {
		namespace = org.Namespace
	}
	if fieldName, ok := storage.ResolveFieldName(definition, namespace, expression); ok {
		if value, ok := flowRecordID(field, record, fieldName, options...); ok {
			return value, false, true
		}
		if value, ok := record.Fields[fieldName]; ok {
			return value.Clone(), false, true
		}
		return storage.NullValue(), true, true
	}
	if org != nil {
		formulaOptions := firstFormulaOptions(options)
		formulaOptions.LineFeedBR = true
		if value, explicitNull, ok := EvaluateRecordFormulaValueInOrgWithOptions(expression, field, org, definition, record, formulaOptions); ok {
			return value, explicitNull, true
		}
	}
	if value, explicitNull, ok := evaluateRecordFormulaValueLineFeed(expression, field, record); ok {
		return value, explicitNull, true
	}
	return workflowLiteralValue(field, trimFormulaLiteral(expression))
}

func workflowLiteralValue(field storage.Field, literal string) (storage.Value, bool, bool) {
	literal = strings.TrimSpace(literal)
	if strings.EqualFold(literal, "NULL") {
		return storage.NullValue(), true, true
	}
	switch field.Type {
	case storage.FieldCalculated:
		switch strings.ToUpper(field.DisplayType) {
		case "INTEGER":
			var value int64
			if _, err := fmt.Sscanf(literal, "%d", &value); err != nil {
				return storage.Value{}, false, false
			}
			return storage.IntegerValue(value), false, true
		case "DECIMAL", "DOUBLE", "CURRENCY", "PERCENT":
			return storage.DecimalValue(literal), false, true
		case "BOOLEAN":
			if strings.EqualFold(literal, "true") {
				return storage.BooleanValue(true), false, true
			}
			if strings.EqualFold(literal, "false") {
				return storage.BooleanValue(false), false, true
			}
			return storage.Value{}, false, false
		case "DATE":
			return storage.DateValue(literal), false, true
		case "DATETIME":
			return storage.DateTimeValue(literal), false, true
		case "ID":
			return storage.IDValue(storage.ID(literal)), false, true
		default:
			return storage.StringValue(literal), false, true
		}
	case storage.FieldBoolean:
		if strings.EqualFold(literal, "true") {
			return storage.BooleanValue(true), false, true
		}
		if strings.EqualFold(literal, "false") {
			return storage.BooleanValue(false), false, true
		}
		if literal == "1" {
			return storage.BooleanValue(true), false, true
		}
		if literal == "0" {
			return storage.BooleanValue(false), false, true
		}
		return storage.Value{}, false, false
	case storage.FieldInteger:
		var value int64
		if _, err := fmt.Sscanf(literal, "%d", &value); err != nil {
			return storage.Value{}, false, false
		}
		return storage.IntegerValue(value), false, true
	case storage.FieldDecimal:
		return storage.DecimalValue(literal), false, true
	case storage.FieldID, storage.FieldReference:
		return storage.IDValue(storage.ID(literal)), false, true
	case storage.FieldDate:
		return storage.DateValue(literal), false, true
	case storage.FieldDateTime:
		return storage.DateTimeValue(literal), false, true
	default:
		return storage.StringValue(literal), false, true
	}
}

func workflowValueString(value storage.Value) string {
	switch value.Kind {
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime, storage.ValueDecimal:
		return value.String
	case storage.ValueID:
		return string(value.ID)
	case storage.ValueInteger:
		return fmt.Sprintf("%d", value.Integer)
	case storage.ValueBoolean:
		return fmt.Sprintf("%t", value.Boolean)
	default:
		return ""
	}
}

func flowEmailLogOnSend(value storage.Value) bool {
	if value.Kind == storage.ValueBoolean {
		return value.Boolean
	}
	return strings.EqualFold(strings.TrimSpace(workflowValueString(value)), "true")
}

// Salesforce abbreviates the Task copy to 255 UTF-16 units, including the
// ellipsis. The EmailMessage keeps the full subject.
func flowEmailTaskSubject(subject string) string {
	const maxUnits = 255
	const suffix = "..."
	prefixed := "Email: " + subject
	if len(prefixed) <= maxUnits {
		return prefixed
	}
	units := utf16.Encode([]rune(prefixed))
	if len(units) <= maxUnits {
		return prefixed
	}
	return string(utf16.Decode(units[:maxUnits-len(suffix)])) + suffix
}

// A prepared activity only writes the Task, message, and generated recipients.
// Schema changes, automation, and roll-up updates can also modify state that
// the record journal does not track.
func (e *Engine) flowEmailActivityNeedsSnapshot(addressed bool) bool {
	for _, name := range []string{"Task", "EmailMessage"} {
		if !storage.StandardObjectPrepared(e.Org, name) ||
			!e.DeferAutomation && hasObjectAutomation(e.Org.Objects[name].Definition) ||
			len(e.summaryRelationsForChild(name)) != 0 {
			return true
		}
	}
	return addressed && !storage.StandardObjectPrepared(e.Org, "EmailMessageRelation")
}

// Logged Send Email actions store the completed Task and link the sent message to it.
func (e *Engine) insertFlowEmailActivity(flowName string, action storage.FlowAction, inputs map[string]storage.Value, recipientID, relatedID string, sourceID storage.ID) error {
	subject := workflowValueString(inputs["emailsubject"])
	storage.EnsureStandardObject(e.Org, "Task")
	storage.EnsureStandardObject(e.Org, "EmailMessage")
	taskFields := map[string]storage.Value{
		"Subject":     storage.StringValue(flowEmailTaskSubject(subject)),
		"Status":      storage.StringValue("Completed"),
		"TaskSubtype": storage.StringValue("Email"),
		"Priority":    storage.StringValue("Normal"),
	}
	if relatedID != "" {
		taskFields["WhatId"] = storage.IDValue(storage.ID(relatedID))
	}
	if prefix := recipientID; len(prefix) >= 3 && (prefix[:3] == "003" || prefix[:3] == "00Q") {
		taskFields["WhoId"] = storage.IDValue(storage.ID(recipientID))
	}
	taskID, err := e.insertOne(storage.Record{Object: "Task", Fields: taskFields}, nil)
	if err != nil {
		var rejected dmlError
		if recipientID == "" && errors.As(err, &rejected) && rejected.code == "FIELD_INTEGRITY_EXCEPTION" && slices.Equal(rejected.fields, []string{"WhatId"}) {
			id := storage.ID(relatedID)
			if storage.ValidateID(id) == nil && !e.validTaskWhatReferenceType(e.Org.Objects["Task"].Definition.Fields["WhatId"], id) {
				return e.flowEmailRelatedRecordFault()
			}
		}
		return err
	}
	if e.IDs.Prefixes["EmailMessage"] == "" && e.Org.Objects["EmailMessage"].Definition.KeyPrefix != "" {
		e.IDs.Prefixes["EmailMessage"] = e.Org.Objects["EmailMessage"].Definition.KeyPrefix
	}
	emailFields := map[string]storage.Value{
		"Status":     storage.StringValue("3"),
		"Subject":    storage.StringValue(subject),
		"ActivityId": storage.IDValue(taskID),
	}
	if recipientID == "" {
		emailFields["ToAddress"] = storage.StringValue(workflowValueString(inputs["emailaddresses"]))
	}
	if value, ok := inputs["emailbody"]; ok && value.Kind != storage.ValueNull {
		emailFields["TextBody"] = storage.StringValue(workflowValueString(value))
	}
	if relatedID != "" {
		emailFields["RelatedToId"] = storage.IDValue(storage.ID(relatedID))
	}
	input := insertInput{}
	if e.FlowEmailAfterInsert != nil {
		input.afterInsert = func(message storage.Record) error {
			failures, err := e.FlowEmailAfterInsert(message)
			if len(failures) != 0 {
				return &ProcessFailure{Result: failures[0], Failed: map[storage.ID]bool{sourceID: true}}
			}
			if err != nil {
				return &flowEmailTriggerFatal{cause: err}
			}
			return nil
		}
	}
	message := []storage.Record{{Object: "EmailMessage", Fields: emailFields}}
	if e.FlowEmailBeforeInsert != nil {
		failures, err := e.FlowEmailBeforeInsert(message)
		if len(failures) != 0 && !failures[0].Success {
			delete(e.pendingCreatedAutomation, taskID)
			return &ProcessFailure{Result: failures[0], Failed: map[storage.ID]bool{sourceID: true}}
		}
		if err != nil {
			delete(e.pendingCreatedAutomation, taskID)
			return &flowEmailTriggerFatal{cause: err}
		}
	}
	emailID, err := e.insertOneWithInput(message[0], nil, input)
	if err != nil {
		// The provisional Task can still be awaiting deferred automation.
		delete(e.pendingCreatedAutomation, taskID)
		return err
	}
	e.traceAutomation("apex.flow.email", map[string]any{
		"flow":    flowName,
		"action":  action.Name,
		"emailId": string(emailID),
		"taskId":  string(taskID),
		"record":  string(sourceID),
	})
	return nil
}

// pauseFlowInterview records the interview that a Wait element paused. Native
// (process_builder_wait waits rows, API 62.0 and 67.0): an autolaunched flow
// started from Apex creates the records before its WaitDuration element, not
// those after it, and one FlowInterview reads back with InterviewStatus
// Paused, a null PauseLabel and the flow's interview label.
func (e *Engine) pauseFlowInterview(flowName string, step storage.FlowStep, frame *flowFrame) error {
	if e == nil || e.Org == nil {
		return nil
	}
	if _, ok := e.Org.Objects["FlowInterview"]; !ok {
		storage.EnsureStandardObject(e.Org, "FlowInterview")
	}
	label := step.Target
	if label == "" {
		label = flowName
	}
	if rendered, ok := renderFlowTextTemplate(label, frame, func(name string) (storage.Value, bool) {
		if strings.EqualFold(strings.TrimSpace(name), "$Flow.CurrentDateTime") {
			now := time.Now()
			if e.Now != nil {
				now = e.Now()
			}
			return storage.DateTimeValue(now.UTC().Format("2006-01-02T15:04:05.000Z")), true
		}
		return e.flowFrameReferenceValue(name, frame)
	}); ok && rendered.Kind == storage.ValueString {
		label = rendered.String
	}
	storage.EnsureMutableObjectRecords(e.Org, "FlowInterview")
	object := e.Org.Objects["FlowInterview"]
	if object.Records == nil {
		object.SetRecords(make(map[storage.ID]storage.Record))
	}
	id, err := e.IDs.Next("FlowInterview")
	if err != nil {
		return err
	}
	record := storage.Record{ID: id, Object: "FlowInterview", Fields: map[string]storage.Value{
		"InterviewLabel":  storage.StringValue(label),
		"InterviewStatus": storage.StringValue("Paused"),
		"CurrentElement":  storage.StringValue(step.VisitKey),
		"PauseLabel":      storage.NullValue(),
	}}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordInsert("FlowInterview", id)
	}
	object.PutRecord(id, record)
	e.Org.Objects["FlowInterview"] = object
	return nil
}

// flowBeforeSaveFault reports a merge-field fault as a row error the way an
// explicit Custom Error does.
func flowBeforeSaveFault(rule storage.FlowRule, err error) error {
	if fault, ok := flowMergeFaultError(rule, err); ok {
		return &flowCustomErrorFailure{cause: fault}
	}
	return err
}

// flowCreateTargetObjectName resolves a Create Records target. A known standard
// object the Apex text never named (PricebookEntry in a flow run from an
// anonymous script) is materialized on first use; native creates the record
// (flow_create_unset_variable_reference/org.tsv anonymous row, API 62.0 and 67.0).
func (e *Engine) flowCreateTargetObjectName(name string) (string, bool) {
	if resolved, ok := storage.ResolveObjectName(*e.Org, name); ok {
		return resolved, true
	}
	// Only the objects the rows cover; every other object keeps its error.
	if !strings.EqualFold(name, "PricebookEntry") && !strings.EqualFold(name, "Pricebook2") || !storage.IsKnownStandardObject(name) {
		return "", false
	}
	storage.EnsureStandardObject(e.Org, name)
	return storage.ResolveObjectName(*e.Org, name)
}
