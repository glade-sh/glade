package vm

import (
	"slices"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

type flowAsyncPathJob struct {
	objectName string
	rule       storage.FlowRule
	path       storage.FlowPath
	recordID   storage.ID
	sequence   uint64
}

func (vm *VM) enqueueFlowAsyncPath(objectName string, rule storage.FlowRule, path storage.FlowPath, id storage.ID) {
	// Async record paths do not execute in Apex tests, including stopTest and
	// paths submitted by an asynchronous test callback.
	if vm.testContext != nil {
		return
	}
	vm.flowAsyncSeq++
	vm.enqueueAsyncJob(AsyncJob{
		Kind: "FlowAsyncPath",
		Name: rule.Name + "/" + path.Name,
		FlowPath: &flowAsyncPathJob{
			objectName: objectName,
			rule:       rule,
			path:       path,
			recordID:   id,
			sequence:   vm.flowAsyncSeq,
		},
	})
}

func (vm *VM) runFlowAsyncPath(job AsyncJob, result *Result) error {
	payload := job.FlowPath
	_, err := vm.withAsyncLimitWindow(func() (Value, error) {
		return vm.withAsyncKind("FlowAsyncPath", func() (Value, error) {
			rollback := vm.beginDMLRollbackPoint(true, false)
			defer vm.finishDMLRollbackPoint(rollback)
			engine := vm.newDeferredAutomationDMLEngine(result)
			if err := engine.RunFlowPath(payload.objectName, payload.rule, payload.path, payload.recordID); err != nil {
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

func (vm *VM) configureFlowAsyncPathEngine(engine *dml.Engine, result *Result) {
	engine.InvocableFlowRecordCreator = func(record storage.Record) (dml.Result, error) {
		return vm.insertInvocableFlowRecord(record, result)
	}
	engine.InvocableFlowRecordUpdater = func(record storage.Record) (dml.Result, error) {
		return vm.mutateInvocableFlowRecord("update", record, result)
	}
}

func (vm *VM) recordFlowPathSavepoint(id string) {
	if vm.flowPathSavepoints == nil {
		vm.flowPathSavepoints = make(map[string]uint64)
	}
	vm.flowPathSavepoints[id] = vm.flowAsyncSeq
}

func (vm *VM) rollbackFlowPathSavepoint(id string) {
	if mark, ok := vm.flowPathSavepoints[id]; ok {
		vm.rollbackFlowPathsAfter(mark)
	}
}

// Rollback restores the org as well as its pending work. Replay a saved
// Queueable whose body wrote records that the rollback has just erased.
func (checkpoint localAsyncSavepoint) afterDrain(live []AsyncJob) []AsyncJob {
	type jobKey struct {
		id       string
		sequence uint64
	}
	key := func(job AsyncJob) jobKey {
		if job.FlowPath != nil {
			return jobKey{sequence: job.FlowPath.sequence}
		}
		return jobKey{id: job.ID, sequence: job.EventSeq}
	}
	pending := make(map[jobKey]AsyncJob, len(live))
	for _, job := range live {
		pending[key(job)] = job
	}
	var restored []AsyncJob
	for _, saved := range checkpoint.pending {
		if job, ok := pending[key(saved)]; ok {
			restored = append(restored, job)
		} else if saved.replayWritesOnRollback != nil && *saved.replayWritesOnRollback {
			restored = append(restored, saved)
		}
	}
	return restored
}

// Work accepted for an immediately published event belongs to its subscribers
// even when its publisher rolls back. Keep only new such interviews alongside
// the work that was already pending at this transaction boundary.
func restoreAsyncJobs(jobs *[]AsyncJob, pending []AsyncJob, mark uint64) {
	restored := slices.Clone(pending)
	for _, job := range *jobs {
		if job.EventPublishImmediately && job.EventSeq > mark {
			restored = append(restored, job)
		}
	}
	*jobs = restored
}

// flowJobSequence orders a job that a rollback can discard: an async path or a
// publish-after-commit event interview. Other jobs are never discarded.
func flowJobSequence(job AsyncJob) uint64 {
	if job.FlowPath != nil {
		return job.FlowPath.sequence
	}
	if job.EventPublishImmediately {
		return 0
	}
	return job.EventSeq
}

func (vm *VM) rollbackFlowPathsAfter(mark uint64) {
	kept := vm.localAsyncJobs[:0]
	for _, job := range vm.localAsyncJobs {
		if flowJobSequence(job) <= mark {
			kept = append(kept, job)
		}
	}
	clear(vm.localAsyncJobs[len(kept):])
	vm.localAsyncJobs = kept
}
