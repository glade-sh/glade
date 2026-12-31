package dml

import (
	"errors"
	"iter"
	"slices"

	"github.com/glade-sh/glade/internal/storage"
)

// A terminal write can stay staged until all interviews finish. An earlier
// write must complete before the next element reads the store.
// NATIVE flow_batch_visits/org.tsv:2-5 istest 50.0 62.0 67.0 68.0.
func flowNeedsRounds(rule storage.FlowRule) bool {
	wrote := false
	check := func(step storage.FlowStep, root bool) bool {
		if wrote || step.Kind == "subflow" || step.Kind == "action" && groupFlowAction(step.Action) {
			return false
		}
		wrote = step.Kind == "recordUpdate" || step.Kind == "recordDelete"
		return !wrote || root
	}
	if !flowStepsSatisfyWithLoopBodies(rule.Steps, rule.StepTargets, check, true) {
		return true
	}
	for _, branch := range rule.Branches {
		wrote = false
		if !flowStepsSatisfyWithLoopBodies(branch.Steps, rule.StepTargets, check, true) {
			return true
		}
	}
	return false
}

var errFlowStopped = errors.New("flow interview stopped")

// Pull one element at a time from the ordinary interpreter. Only one
// interview runs at a time. Stop unwinds suspended frames on a failed save. The
// interviews that first reports go on before the others.
func runFlowRounds(count int, run func(int, func(struct{}) bool) error, flush func() error, first ...func(int) bool) error {
	order := make([]int, count)
	for i := range order {
		order[i] = i
	}
	next := make([]func() (struct{}, bool), count)
	var failure error
	for i := range next {
		pull, stop := iter.Pull(func(yield func(struct{}) bool) {
			failure = run(i, yield)
		})
		defer stop()
		next[i] = pull
	}
	for remaining := count; remaining > 0; {
		for _, i := range order {
			pull := next[i]
			if pull == nil {
				continue
			}
			if _, more := pull(); !more {
				if failure != nil {
					return failure
				}
				next[i] = nil
				remaining--
			}
		}
		if err := flush(); err != nil {
			return err
		}
		if len(first) > 0 {
			slices.SortFunc(order, func(a, b int) int {
				if x, y := first[0](a), first[0](b); x != y {
					if x {
						return -1
					}
					return 1
				}
				return a - b
			})
		}
	}
	return nil
}

// Release the current record's scope while another interview runs. The
// pending saves and governor counts belong to the whole batch.
func (e *Engine) flowPause(yield func(struct{}) bool) func() bool {
	return func() bool {
		version, created := e.activeFlowAPIVersion, e.activeCreatedAutomationID
		rule, names := e.flowCreateRule, e.flowCreateNames
		batch := e.flowBatch
		frame, flow := batch.frame, batch.flow
		batch.frame, batch.flow = nil, ""
		idx := len(e.flowSourceRecords) - 1
		id := e.flowSourceRecords[idx]
		e.flowSourceRecords = e.flowSourceRecords[:idx]
		e.flowDepth--
		e.recordTriggeredFlow--
		e.activeFlowAPIVersion, e.activeCreatedAutomationID = "", ""
		e.flowCreateRule, e.flowCreateNames = nil, nil
		resume := yield(struct{}{})
		e.flowDepth++
		e.recordTriggeredFlow++
		e.flowSourceRecords = append(e.flowSourceRecords, id)
		e.activeFlowAPIVersion, e.activeCreatedAutomationID = version, created
		e.flowCreateRule, e.flowCreateNames = rule, names
		batch.frame, batch.flow = frame, flow
		return resume
	}
}
