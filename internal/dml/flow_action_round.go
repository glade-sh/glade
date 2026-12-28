package dml

import (
	"errors"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE flow_fault_side_effects/org.tsv istest 50.0 62.0 67.0 68.0.
// A failed invocation sends every participant down its own fault connector.
type flowActionRound struct {
	path     string
	action   storage.FlowAction
	requests []FlowActionRequest
	emails   []func() error
	err      error
}

func groupFlowAction(action storage.FlowAction) bool {
	return strings.EqualFold(action.ActionType, "apex") || strings.EqualFold(action.ActionType, "emailSimple") || strings.EqualFold(action.ActionName, "emailSimple")
}

func (e *Engine) awaitFlowAction(flow string, action storage.FlowAction, source storage.Record, def storage.ObjectDefinition, frame *flowFrame) error {
	path := frame.savePath + action.Name
	var group *flowActionRound
	for _, g := range e.flowBatch.actions {
		if g.path == path {
			group = g
			break
		}
	}
	if group == nil {
		group = &flowActionRound{path: path, action: action}
		e.flowBatch.actions = append(e.flowBatch.actions, group)
	}
	ctx := e.flowActionContextFromFrame(frame)
	ctx.Output = frame.actionOutputReceiver(action.Name)
	ctx.OutputFields = frame.actionOutputFieldReceiver(action)
	group.requests = append(group.requests, FlowActionRequest{Record: source.Clone(), Context: ctx})
	if !strings.EqualFold(action.ActionType, "apex") {
		group.emails = append(group.emails, func() error {
			return e.executeFlowEmailSimple(flow, action, source, def, frame.lookupOutputs, frame)
		})
	}
	if !frame.pause() {
		return errFlowStopped
	}
	err := group.err
	if err != nil && len(group.emails) == 0 {
		err = e.flowActionError(action.Name, err)
	}
	var fault *flowElementFault
	if errors.As(err, &fault) {
		fault.participants = group.requests
	}
	return err
}

func (e *Engine) finishFlowRound() error {
	if err := e.SaveFlowTargets(); err != nil {
		return err
	}
	groups := e.flowBatch.actions
	e.flowBatch.actions = nil
	for _, group := range groups {
		if len(group.emails) == 0 {
			group.err = e.shareIDSequences(func() error { return e.FlowActionBatchInvoker(group.action, group.requests) })
			continue
		}
		finish := e.beginDMLTransaction(true, true)
		var restore func()
		if e.DeleteSideEffectCheckpoint != nil {
			restore = e.DeleteSideEffectCheckpoint()
		}
		for _, send := range group.emails {
			if group.err = send(); group.err != nil {
				break
			}
		}
		group.err = finish(group.err)
		if group.err != nil && restore != nil {
			restore()
		}
	}
	return nil
}
