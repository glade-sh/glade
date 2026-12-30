package vm

import (
	"github.com/glade-sh/glade/internal/storage"
)

type flowAsyncPathJob struct {
	objectName string
	rule       storage.FlowRule
	path       storage.FlowPath
	recordIDs  []storage.ID
	sequence   uint64
}

// ChargeFlowQuery accounts for one visit to a query element.
func (vm *VM) ChargeFlowQuery() error { return vm.incrementLimit("queries", 1) }

// ChargeFlowAggregate counts the query of a flow with the aggregate queries, as
// Salesforce does (NATIVE flow_query_rows/org.tsv istest 50.0 62.0 67.0 68.0).
func (vm *VM) ChargeFlowAggregate() error {
	vm.limits.flowAggregates++
	return vm.incrementLimit("aggregateQueries", 1)
}

// restoreFlowAggregates takes back the queries that flows counted since before, as
// their other counts (NATIVE flow_query_rows/org.tsv delNothing_1). Those of Apex stay.
func (vm *VM) restoreFlowAggregates(before int) {
	vm.limits.AggregateQueries -= vm.limits.flowAggregates - before
	vm.limits.flowAggregates = before
}

// ChargeFlowQueryRows counts the rows that the query of a flow returned.
func (vm *VM) ChargeFlowQueryRows(rows int) error { return vm.incrementLimit("queryRows", rows) }

// Each DML engine owns one save phase. Jobs of another phase, including a
// retry, must not append to this phase's jobs.
func (vm *VM) NewFlowPathEnqueuer() func(string, storage.FlowRule, storage.FlowPath, storage.ID) {
	type key struct{ object, flow, path, kind string }
	var queued map[key]*flowAsyncPathJob
	return func(objectName string, rule storage.FlowRule, path storage.FlowPath, id storage.ID) {
		// Async record paths do not execute in Apex tests, including stopTest and
		// paths submitted by an asynchronous test callback.
		if vm.testContext != nil {
			return
		}
		k := key{objectName, rule.Name, path.Name, path.Kind}
		if job := queued[k]; job != nil {
			job.recordIDs = append(job.recordIDs, id)
			return
		}
		if queued == nil {
			queued = make(map[key]*flowAsyncPathJob)
		}
		vm.flowAsyncSeq++
		job := &flowAsyncPathJob{objectName: objectName, rule: rule, path: path, recordIDs: []storage.ID{id}, sequence: vm.flowAsyncSeq}
		queued[k] = job
		vm.enqueueAsyncJob(AsyncJob{
			Kind:     "FlowAsyncPath",
			Name:     rule.Name + "/" + path.Name,
			FlowPath: job,
		})
	}
}

func (vm *VM) runFlowAsyncPath(job AsyncJob, result *Result) error {
	payload := job.FlowPath
	_, err := vm.withAsyncLimitWindow(func() (Value, error) {
		return vm.withAsyncKind("FlowAsyncPath", func() (Value, error) {
			rollback := vm.beginDMLRollbackPoint(true, false)
			defer vm.finishDMLRollbackPoint(rollback)
			engine := vm.newDeferredAutomationDMLEngine(result)
			if err := engine.RunFlowPathBatch(payload.objectName, payload.rule, payload.path, payload.recordIDs); err != nil {
				if rollbackErr := vm.restoreDMLRollbackPoint(rollback); rollbackErr != nil {
					return Null, rollbackErr
				}
				return Null, err
			}
			return Null, nil
		})
	})
	return err
}

func (vm *VM) recordFlowPathSavepoint(id string) {
	if vm.flowPathSavepoints == nil {
		vm.flowPathSavepoints = make(map[string]uint64)
	}
	vm.flowPathSavepoints[id] = vm.flowAsyncSeq
}

func (vm *VM) pendingAsyncQueue() *[]AsyncJob {
	if vm.testContext != nil {
		return &vm.testContext.AsyncJobs
	}
	return &vm.localAsyncJobs
}
