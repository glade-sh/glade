package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// flowAttempt is a delete that is tried for all its rows and, if some are refused,
// made again without them. What a refused attempt leaves behind: its static
// variables, its log lines and its immediate events. In a test also its other
// events and its futures. Its records, queueable jobs and charges are taken back,
// and outside a test its events after commit and futures too. The journal and the
// side effect checkpoint do that, and the end of the attempt does the rest.
// NATIVE flow_refused_delete/org.tsv and flow_refused_delete_effects/org.tsv istest
// 50.0 62.0 67.0 68.0, flow_refused_delete_effects/real-org.tsv anonymous 62.0 68.0.
type flowAttempt struct {
	outer *flowAttempt
	// held has the publications of a local run, in order. Their subscribers
	// commit on their own, so they start only when the attempt has ended. Each
	// is told whether its attempt was refused.
	held []func(refused bool) error
	// futures are those that a test called in the attempt.
	futures []AsyncJob
}

// holdPublication reports that an open attempt owns the publication.
func (vm *VM) holdPublication(publish func(refused bool) error) bool {
	if vm.flowAttempt == nil {
		return false
	}
	vm.flowAttempt.held = append(vm.flowAttempt.held, publish)
	return true
}

// noteAttemptFuture remembers a future of a test for a refused attempt.
func (vm *VM) noteAttemptFuture(job AsyncJob) {
	if vm.flowAttempt != nil {
		vm.flowAttempt.futures = append(vm.flowAttempt.futures, job)
	}
}

// queueRefusedFutures puts the futures of refused attempts back that a rollback
// has removed. An atomic statement rolls back once more after its attempt.
func (vm *VM) queueRefusedFutures() {
	test := vm.testContext
	if test == nil || len(vm.refusedFutures) == 0 {
		return
	}
	for _, job := range vm.refusedFutures {
		if !slices.ContainsFunc(test.AsyncJobs, func(queued AsyncJob) bool { return queued.ID == job.ID }) {
			vm.submitAsyncJob(&test.AsyncJobs, job)
			vm.recordAsyncJob(job, "Queued", "")
		}
	}
	if vm.saveAttempt == nil && vm.flowAttempt == nil {
		vm.refusedFutures = nil // The statement has ended.
	}
}

// beginFlowAttempt returns the end of the attempt, which keeps it or takes its
// governor charges back.
func (vm *VM) beginFlowAttempt(result *Result) (end func(keep bool)) {
	attempt := &flowAttempt{outer: vm.flowAttempt}
	vm.flowAttempt = attempt
	before := vm.limits
	var log Result
	if result != nil {
		log = *result
	}
	return func(keep bool) {
		vm.flowAttempt = attempt.outer
		if !keep {
			now := &vm.limits
			now.Queries, now.AggregateQueries, now.QueryRows, now.SOSLQueries = before.Queries, before.AggregateQueries, before.QueryRows, before.SOSLQueries
			now.flowAggregates = before.flowAggregates
			now.DMLStatements, now.DMLRows, now.PublishImmediateDML = before.DMLStatements, before.DMLRows, before.PublishImmediateDML
			now.AsyncJobs, now.FutureCalls, now.QueueableJobs = before.AsyncJobs, before.FutureCalls, before.QueueableJobs
			now.BatchJobs, now.ScheduledJobs = before.BatchJobs, before.ScheduledJobs
			now.EmailInvokes, now.Callouts = before.EmailInvokes, before.Callouts
			if result != nil {
				result.LimitViolations = cutTo(result.LimitViolations, len(log.LimitViolations))
				result.jobs = cutTo(result.jobs, len(log.jobs))
			}
			vm.refusedFutures = append(vm.refusedFutures, attempt.futures...)
			vm.queueRefusedFutures()
			for i, publish := range attempt.held {
				attempt.held[i] = func(bool) error { return publish(true) }
			}
		}
		if attempt.outer != nil {
			attempt.outer.held = append(attempt.outer.held, attempt.held...)
			if keep {
				attempt.outer.futures = append(attempt.outer.futures, attempt.futures...)
			}
			return
		}
		for _, publish := range attempt.held {
			if err := publish(false); err != nil {
				// The event is out. A subscriber does not change that.
				appendTrace(result, "apex.eventbus.subscriber_failed", "apex.eventbus", map[string]any{"error": err.Error()})
			}
		}
	}
}

// cutTo drops what was appended after the first n. A shorter list was delivered.
func cutTo[T any](list []T, n int) []T {
	if len(list) <= n {
		return list
	}
	return slices.Clip(list[:n])
}

// deleteAttempt is an attempt of a delete whose flows run before the triggers of
// the host. It has the flows, both triggers and the delete itself.
type deleteAttempt struct{ end func(keep bool) }

func (a *deleteAttempt) finish(keep bool) {
	if a != nil && a.end != nil {
		end := a.end
		a.end = nil
		end(keep)
	}
}

// flowsBeforeDeleteTriggers is the one switch for the order of Salesforce: the
// flows before a delete run before its triggers, and a refused row never reaches
// these. It returns the engine for the flows. Without triggers, below API 50 and
// for a mixed list it returns nil, and the flows run with the delete.
// NATIVE flow_refused_delete/org.tsv and flow_delete_parent_and_children/org.tsv
// istest 50.0 62.0 67.0 68.0.
func (vm *VM) flowsBeforeDeleteTriggers(op string, records []storage.Record, result *Result) *dml.Engine {
	if op != "delete" || !vm.hasTriggersForDML(op, records) || !vm.newRefusals() {
		return nil
	}
	engine := vm.newDeferredAutomationDMLEngine(result)
	if !engine.BatchesDeleteFlows(records) {
		return nil
	}
	return &engine
}

// flowsBeforeMerge returns the engine for the flows before the delete of the records
// that a merge takes away, or nil without such flows. A merge of Cases is not
// captured. It and Apex saved before API 50 merge without these flows, as before.
// NATIVE merge_delete_flows_text/org.tsv istest 62.0.
func (vm *VM) flowsBeforeMerge(records []storage.Record, result *Result) *dml.Engine {
	if !vm.newRefusals() || len(records) == 0 || strings.EqualFold(records[0].Object, "Case") {
		return nil
	}
	engine := vm.newDeferredAutomationDMLEngine(result)
	if !engine.BatchesDeleteFlows(records) {
		return nil
	}
	engine.Options.ApexSourceAPIVersion = vm.currentSourceExecutionPolicy().APIVersion
	return &engine
}

// holdEventBatches keeps a local publication back while its flow can still be
// taken back. An Apex publisher opens a limit window for its subscribers. Events
// that wait for the commit go with a refused attempt.
func (vm *VM) holdEventBatches(records []storage.Record, result *Result, publisher uint64, ownTransactions bool) bool {
	return vm.holdPublication(func(refused bool) error {
		if refused {
			records = slices.DeleteFunc(slices.Clone(records), func(event storage.Record) bool { return vm.publishesAfterCommit(event.Object) })
		}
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

func (vm *VM) publishesAfterCommit(event string) bool {
	name, ok := storage.ResolveObjectName(*vm.Org, event)
	return ok && strings.EqualFold(vm.Org.Objects[name].Definition.Metadata["publishBehavior"], "PublishAfterCommit")
}
