package vm

import (
	"errors"
	"slices"

	"github.com/glade-sh/glade/internal/storage"
)

// flowAttempt is a delete that Glade tries for the whole batch and, if a row is
// refused, repeats without it. The journal takes its records back, and the side
// effect checkpoint its jobs, after-commit receipts, changes and email. The rest
// that it queued is kept here. This is not a retry of Salesforce, whose
// publications survive a rollback: every flow counts as run once.
type flowAttempt struct {
	outer *flowAttempt
	// held has the publications of a local run, in order. Their subscribers
	// commit on their own, so they start only when the attempt stands.
	held []func() error
	// statics has the static variables from before the first Apex of the
	// attempt. If one cannot be copied, the attempt is spoiled: it ends before
	// that code runs, and each row is deleted on its own.
	statics *staticCheckpoint
	spoiled bool
}

var errAttemptSpoiled = errors.New("a static variable cannot be taken back")

// beforeAttemptApex runs before each trigger and Apex action.
func (vm *VM) beforeAttemptApex() error {
	a := vm.flowAttempt
	if a == nil || a.statics != nil {
		return nil
	}
	if a.spoiled {
		return errAttemptSpoiled
	}
	statics, ok := vm.checkpointStatics()
	for ; a != nil && a.statics == nil; a = a.outer {
		a.statics, a.spoiled = statics, !ok
	}
	if !ok {
		return errAttemptSpoiled
	}
	return nil
}

// holdPublication reports that an open attempt owns the publication.
func (vm *VM) holdPublication(publish func() error) bool {
	if vm.flowAttempt == nil {
		return false
	}
	vm.flowAttempt.held = append(vm.flowAttempt.held, publish)
	return true
}

// beginFlowAttempt returns the end of the attempt. Keep it, or take back its
// queued test events, its governor charges, its log and the static variables.
// It reports whether the attempt stands.
func (vm *VM) beginFlowAttempt(result *Result) (end func(keep bool), stands func() bool) {
	attempt := &flowAttempt{outer: vm.flowAttempt}
	vm.flowAttempt = attempt
	before := vm.limits
	var queued TestContext
	if vm.testContext != nil {
		queued = *vm.testContext
	}
	var log Result
	if result != nil {
		log = *result
	}
	stands = func() bool { return !attempt.spoiled }
	return func(keep bool) {
		vm.flowAttempt = attempt.outer
		if keep {
			if attempt.outer != nil {
				attempt.outer.held = append(attempt.outer.held, attempt.held...)
				return
			}
			for _, publish := range attempt.held {
				if err := publish(); err != nil {
					// The rows are gone. A subscriber does not change that.
					appendTrace(result, "apex.eventbus.subscriber_failed", "apex.eventbus", map[string]any{"error": err.Error()})
				}
			}
			return
		}
		if attempt.statics != nil {
			vm.restoreStatics(attempt.statics)
		}
		now := &vm.limits
		now.Queries, now.AggregateQueries, now.QueryRows, now.SOSLQueries = before.Queries, before.AggregateQueries, before.QueryRows, before.SOSLQueries
		now.DMLStatements, now.DMLRows, now.PublishImmediateDML = before.DMLStatements, before.DMLRows, before.PublishImmediateDML
		now.AsyncJobs, now.FutureCalls, now.QueueableJobs = before.AsyncJobs, before.FutureCalls, before.QueueableJobs
		now.BatchJobs, now.ScheduledJobs = before.BatchJobs, before.ScheduledJobs
		now.EmailInvokes, now.Callouts = before.EmailInvokes, before.Callouts
		if test := vm.testContext; test != nil {
			test.PlatformEvents = cutTo(test.PlatformEvents, len(queued.PlatformEvents))
			test.FlowPublishedEvents = cutTo(test.FlowPublishedEvents, len(queued.FlowPublishedEvents))
			test.EventPublishes = cutTo(test.EventPublishes, len(queued.EventPublishes))
			test.eventParentPublishedIDs = cutTo(test.eventParentPublishedIDs, len(queued.eventParentPublishedIDs))
			test.PlatformEventPublishes = queued.PlatformEventPublishes
		}
		if result != nil {
			result.Debug, result.DebugEvents = cutTo(result.Debug, len(log.Debug)), cutTo(result.DebugEvents, len(log.DebugEvents))
			result.Trace, result.LimitViolations = cutTo(result.Trace, len(log.Trace)), cutTo(result.LimitViolations, len(log.LimitViolations))
			result.debugOutputBytes, result.traceOutputBytes = log.debugOutputBytes, log.traceOutputBytes
		}
	}, stands
}

// cutTo drops what was appended after the first n. A shorter list was delivered.
func cutTo[T any](list []T, n int) []T {
	if len(list) <= n {
		return list
	}
	return slices.Clip(list[:n])
}

// holdEventBatches keeps a local publication back while its flow can still be
// taken back. An Apex publisher opens a limit window for its subscribers.
func (vm *VM) holdEventBatches(records []storage.Record, result *Result, publisher uint64, ownTransactions bool) bool {
	return vm.holdPublication(func() error {
		deliver := func() (Value, error) {
			return Null, vm.deliverPublisherEventBatches(records, result, publisher, ownTransactions)
		}
		if !ownTransactions {
			_, err := deliver()
			return err
		}
		_, err := vm.withAsyncLimitWindow(deliver)
		return err
	})
}
