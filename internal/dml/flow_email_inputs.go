package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowEmailActionVerb marks a Send Email action that Salesforce rejects inside
// a record-triggered flow; it fails the triggering save like an Apex action.
const flowEmailActionVerb = "email action"

const flowEmailOrgWideInvalid = "Org-Wide Email provided is not valid. Please fix and try again."

// flowTemplatedActionInputs resolves the inputs of Send Email and Post to Chatter. An input that names a text
// template of the interview is rendered from the frame (plain and rich subject
// and body templates with $Record merge fields: flow_criteria_shapes/org.tsv
// ea, eb and ec rows, 62.0 and 67.0, both routes). Every other input keeps
// flowActionInputValues.
func (e *Engine) flowTemplatedActionInputs(action storage.FlowAction, source storage.Record, sourceDefinition storage.ObjectDefinition, lookupOutputs map[string]flowLookupOutput, frame *flowFrame) (map[string]storage.Value, bool) {
	if frame == nil || len(frame.textTemplates) == 0 {
		return e.flowActionInputValues(action, source, sourceDefinition, lookupOutputs, frame)
	}
	rest := action
	rest.Inputs = nil
	rendered := make(map[string]storage.Value)
	for _, input := range action.Inputs {
		reference := strings.TrimSpace(input.SourceField)
		if _, template := frame.textTemplates[flowFrameKey(reference)]; reference != "" && template {
			value, ok := e.flowFrameReferenceValue(reference, frame)
			if !ok {
				return nil, false
			}
			rendered[strings.ToLower(strings.TrimSpace(input.Name))] = value
			continue
		}
		rest.Inputs = append(rest.Inputs, input)
	}
	inputs, ok := e.flowActionInputValues(rest, source, sourceDefinition, lookupOutputs, frame)
	if !ok {
		return nil, false
	}
	for name, value := range rendered {
		inputs[name] = value
	}
	return inputs, true
}

// flowEmailOrgWideSenderFault rejects a Send Email whose senderType is
// OrgWideEmailAddress and whose senderAddress names no org-wide address of
// the org: INVALID_ARGUMENT_TYPE with the captured text (flow_criteria_shapes
// ea rows, 62.0 and 67.0, both routes).
func (e *Engine) flowEmailOrgWideSenderFault(action storage.FlowAction, inputs map[string]storage.Value) error {
	if !strings.EqualFold(strings.TrimSpace(workflowValueString(inputs["sendertype"])), "OrgWideEmailAddress") {
		return nil
	}
	address := strings.TrimSpace(workflowValueString(inputs["senderaddress"]))
	if address == "" || e.Org == nil {
		return nil
	}
	if name, ok := storage.ResolveObjectName(*e.Org, "OrgWideEmailAddress"); ok {
		for _, record := range e.Org.Objects[name].Records {
			if value, ok := record.GetField("Address"); ok && strings.EqualFold(strings.TrimSpace(workflowValueString(value)), address) {
				return nil
			}
		}
	}
	failure := dmlErrorf("INVALID_ARGUMENT_TYPE", nil, "dml: flow action %s: %s", action.Name, flowEmailOrgWideInvalid)
	return &flowElementFault{err: failure, verb: flowEmailActionVerb, code: "INVALID_ARGUMENT_TYPE", text: flowEmailOrgWideInvalid, inTest: e.flowFaultInTest()}
}

// The addressed send rejects a relatedRecordId outside the Task.WhatId targets.
// The record-triggered save reports CANNOT_EXECUTE_FLOW_TRIGGER.
func (e *Engine) flowEmailRelatedRecordFault() *flowElementFault {
	const detail = "SaveAsActivity is not allowed with whatId that is not supported as a task whatId."
	const code = "CANNOT_EXECUTE_FLOW_TRIGGER"
	return &flowElementFault{err: dmlErrorf(code, nil, "%s", detail), verb: flowEmailActionVerb, code: code, text: detail, inTest: e.flowFaultInTest()}
}

// insertFlowRecordEmail saves the message a record-triggered flow logs, with
// the Apex triggers of EmailMessage. A trigger that refuses it or throws is a
// fault of the send: a fault connector takes it, and without one the whole
// triggering save fails (NATIVE flow_fault_side_effects/org.tsv onemailbad,
// onemailboom, manymailbad, onepostbad, onepostboom istest 50.0 62.0 67.0 68.0).
func (e *Engine) insertFlowRecordEmail(message storage.Record) (id storage.ID, err error) {
	if e.FlowEmailBeforeInsert == nil && e.FlowEmailAfterInsert == nil {
		return e.insertOne(message, nil)
	}
	finish := e.beginDMLTransaction(true, true)
	defer func() { err = finish(err) }()
	rows := []storage.Record{message}
	if e.FlowEmailBeforeInsert != nil {
		failures, err := e.FlowEmailBeforeInsert(rows)
		if err != nil || len(failures) != 0 && !failures[0].Success {
			return "", e.flowEmailSaveFault()
		}
	}
	input := insertInput{}
	if e.FlowEmailAfterInsert != nil {
		input.afterInsert = func(saved storage.Record) error {
			failures, err := e.FlowEmailAfterInsert(saved)
			if err != nil || len(failures) != 0 && !failures[0].Success {
				return e.flowEmailSaveFault()
			}
			return nil
		}
	}
	return e.insertOneWithInput(rows[0], nil, input)
}

// Salesforce reports the failure with an error ID that differs in every org.
func (e *Engine) flowEmailSaveFault() *flowElementFault {
	const code = "CANNOT_EXECUTE_FLOW_TRIGGER"
	const detail = "An error occurred. Try again, or contact Salesforce Customer Support and provide this error ID: 0-0 (0)"
	return &flowElementFault{err: dmlErrorf(code, nil, "%s", detail), verb: flowEmailActionVerb, code: code, text: detail, inTest: true, shared: true}
}

// Preserve the original trigger error across the activity transaction.
type flowEmailTriggerFatal struct{ cause error }

func (e *flowEmailTriggerFatal) Error() string { return e.cause.Error() }
func (e *flowEmailTriggerFatal) Unwrap() error { return e.cause }

// The same external-address Send Email action succeeds with available daily
// capacity and rejects an after-create save with a depleted SingleEmail balance.
// The org-wide sender diagnostic is evaluated first.
func (e *Engine) flowEmailCapacityFault(action storage.FlowAction, inputs map[string]storage.Value, frame *flowFrame) error {
	if e.Org == nil || e.Org.SingleEmailRemaining == nil || *e.Org.SingleEmailRemaining > 0 || frame == nil || !strings.EqualFold(frame.afterSaveTrigger, "Create") {
		return nil
	}
	if !strings.EqualFold(action.ActionType, "emailSimple") || flowEmailLogOnSend(inputs["logemailonsend"]) {
		return nil
	}
	address := strings.TrimSpace(workflowValueString(inputs["emailaddresses"]))
	array := inputs["emailaddressesarray"]
	if address == "" && len(array.List) == 0 && strings.TrimSpace(workflowValueString(array)) == "" {
		return nil
	}
	const code = "EMAIL_NOT_PROCESSED_DUE_TO_PRIOR_ERROR"
	const message = "Probably Limit Exceeded or 0 recipients"
	err := dmlErrorf(code, nil, "dml: flow action %s: %s", action.Name, message)
	return &flowElementFault{err: err, verb: flowEmailActionVerb, code: code, text: message, inTest: e.flowFaultInTest()}
}
