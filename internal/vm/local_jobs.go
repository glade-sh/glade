package vm

import (
	"crypto/rand"
	"fmt"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

type anonymousJobSource struct{ declarations, api string }

// SetAnonymousJobDeclarations keeps transient types available for delayed work.
func (vm *VM) SetAnonymousJobDeclarations(declarations, api string) {
	vm.anonymousJobSource = &anonymousJobSource{declarations, api}
}

// RegisterLocalJobMethods installs block helpers on the worker's private VM.
func (vm *VM) RegisterLocalJobMethods(body, api string) error {
	program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api, PrefixStatementCandidates: true})
	if err != nil || len(program.LocalMethods) == 0 {
		return err
	}
	_, err = vm.registerAnonymousLocalMethods(program)
	return err
}

// The server resolves project classes against the current project.
type localJobPayload struct {
	ID, Key, Class, Receiver string
	Kind, Name, Cron         string
	State                    []jobValueState
	Depth, MaxDepth, Delay   int
	DelaySet                 bool
	Signature                string
	RequestAccess            bool
	Subscriber               platformEventSubscriberRoute
	Nodes                    []ValueNode
	Roots                    map[string]int
}

func (vm *VM) enqueueTimedJob(job AsyncJob) error {
	if _, local := vm.Org.LocalJobTime(); !local || vm.testContext != nil || job.NotBefore.IsZero() {
		vm.enqueueAsyncJob(job)
		vm.recordAsyncJob(job, "Queued", "")
		return nil
	}
	vm.setEventSubscriberJobContext(&job)
	key := rand.Text()
	class := vm.asyncClassName(job)
	id := storage.ID(job.ID)
	stored := storage.LocalJob{ID: id, Key: key, Class: class, Kind: job.Kind, Due: job.NotBefore.UTC(), BatchSize: job.BatchSize}
	stored.AssumeDeployedPermissionSets = vm.assumeDeployedPermissionSets
	payload, err := vm.encodeLocalJob(localJobPayload{
		ID: job.ID, Key: key, Class: class, Receiver: job.Object.Type,
		Kind: job.Kind, Name: job.Name, Cron: job.Cron,
		Depth: job.QueueableDepth, MaxDepth: job.QueueableMaxDepth, Delay: job.QueueableDelayMinutes,
		DelaySet: job.QueueableDelaySet, Signature: job.QueueableDuplicateSignature,
		RequestAccess: job.requestAccess, Subscriber: job.platformEventSubscriberRoute,
	}, job.Object, &stored)
	if err != nil {
		return newExceptionError("System.AsyncException", err.Error())
	}
	stored.Payload = payload
	if job.Kind == "ScheduledBatch" {
		// NATIVE pending_batch_catalog/org.tsv:2-5 anonymous 50.0, 62.0, 67.0, 68.0
		stored.TriggerOnly = true
		stored.Creator = storage.ID(vm.currentUserID())
		stored.Trigger = storage.ID(cronTriggerID(job.ID))
	} else {
		vm.recordAsyncJob(job, "Queued", "")
		row := vm.Org.Objects["AsyncApexJob"].Records[id]
		stored.ClassID = row.Fields["ApexClassId"].ID
		stored.Creator = row.System.CreatedByID
		stored.Trigger = row.Fields["CronTriggerId"].ID
	}
	vm.writeLocalJob(id, stored)
	return nil
}

func (vm *VM) writeLocalJob(id storage.ID, job storage.LocalJob) {
	before := vm.Org.LocalJob(id)
	vm.Org.SetLocalJob(id, job)
	vm.appendAsyncLedger(asyncLedgerEntry{
		undo:   func(vm *VM) { vm.Org.SetLocalJob(id, before) },
		replay: func(vm *VM) { vm.Org.SetLocalJob(id, job) },
	})
}

// StageLocalJob prepares the catalog change for the atomic SQLite claim.
func (vm *VM) StageLocalJob(stored storage.LocalJob, now time.Time) {
	vm.Org.SetLocalJob(stored.ID, storage.LocalJob{})
	vm.fakeNow = now.UTC()
	vm.writeAsyncRow("AsyncApexJob", stored.ID, func(row *storage.Record, exists bool) bool {
		if stored.TriggerOnly && !exists {
			job := AsyncJob{ID: string(stored.ID), Kind: stored.Kind, Object: Object(stored.Class), NotBefore: stored.Due}
			row.System.CreatedByID = stored.Creator
			vm.projectAsyncJob(row, job, "Processing", "")
		} else {
			row.Fields["Status"] = storage.StringValue("Processing")
		}
		return true
	})
}

// PrepareLocalJob checks the graph and the current project before the
// database claim. Resolving a callback does not call Apex.
func (vm *VM) PrepareLocalJob(stored storage.LocalJob) (AsyncJob, error) {
	id := stored.ID
	p, err := decodeLocalJob(stored.Payload)
	if err != nil {
		return AsyncJob{}, err
	}
	if p.Key == "" || p.Key != stored.Key || p.ID != string(id) || p.Class != stored.Class || p.Kind != stored.Kind {
		return AsyncJob{}, fmt.Errorf("Delayed job payload does not match its catalog entry.")
	}
	object, err := p.object()
	if err != nil {
		return AsyncJob{}, err
	}
	if object.Type == "" || object.Type != p.Receiver {
		return AsyncJob{}, fmt.Errorf("Delayed job receiver does not match its saved type.")
	}
	job := AsyncJob{ID: string(id), Kind: p.Kind, Name: p.Name, Cron: p.Cron, Object: object, NotBefore: stored.Due,
		QueueableDepth: p.Depth, QueueableMaxDepth: p.MaxDepth, QueueableDelayMinutes: p.Delay,
		QueueableDelaySet: p.DelaySet, QueueableDuplicateSignature: p.Signature,
		requestAccess: p.RequestAccess, platformEventSubscriberRoute: p.Subscriber}
	if vm.asyncClassName(job) != stored.Class {
		return AsyncJob{}, fmt.Errorf("Delayed job class does not match its receiver.")
	}
	_, user, found := storage.LookupRecordByID(vm.Org.Objects["User"].Records, stored.Creator)
	if !found || user.System.IsDeleted {
		return AsyncJob{}, fmt.Errorf("The submitting user is unavailable.")
	}
	vm.SetCurrentUser(user)
	vm.SetRequestAccess(p.RequestAccess)
	switch job.Kind {
	case "Queueable":
		if err := vm.queueableClassError(object); err != nil {
			return AsyncJob{}, fmt.Errorf("The saved receiver is no longer Queueable.")
		}
		_, _, _, err = vm.queueableExecute(job)
	case "ScheduledApex":
		_, _, err = vm.scheduledExecute(job)
	case "ScheduledBatch":
		if stored.BatchSize < 1 || stored.BatchSize > 2000 || !vm.isBatchableObject(object) {
			return AsyncJob{}, fmt.Errorf("Invalid saved batch receiver or scope size.")
		}
		job.BatchSize, job.SuppressWorkerRecords = stored.BatchSize, true
		if vm.requiresDatabaseBatchableContract(object) {
			err = vm.validateDatabaseBatchableContract(object.Type, vm.databaseBatchableItemType(object))
		}
	default:
		return AsyncJob{}, fmt.Errorf("Unknown delayed job type.")
	}
	if err != nil {
		return AsyncJob{}, fmt.Errorf("The delayed job has no unambiguous execute method in this project.")
	}
	return job, nil
}

func (vm *VM) RunLocalJob(job AsyncJob, now time.Time) error {
	vm.fakeNow = now.UTC()
	var next time.Time
	trigger := storage.ID(cronTriggerID(job.ID))
	original := job
	if job.Kind == "ScheduledApex" {
		// Use the zone saved at submission, even if the user has moved.
		clock := vm.cronClock()
		zone := vm.Org.Objects["CronTrigger"].Records[trigger].Fields["TimeZoneSidKey"].String
		if location, err := storage.LoadTimeZone(zone); err == nil {
			clock = now.In(location)
		}
		next, _ = cronNextFireDate(job.Cron, clock)
		if !next.IsZero() {
			// Each firing starts with the submitted receiver.
			job.Object = cloneValueDetachedPreserveRefs(job.Object)
		}
	}
	job.fromLocalStore = true
	vm.submitAsyncJob(&vm.localAsyncJobs, job)
	// Settle the firing before any children run. The server still saves the
	// entire drain and releases its lease in one transaction.
	return vm.drainAndPersistAsync(func() error { return nil }, func() error {
		return vm.finishLocalSchedule(original, now, next)
	})
}

func (vm *VM) finishLocalSchedule(job AsyncJob, now, next time.Time) error {
	if job.Kind != "ScheduledApex" && job.Kind != "ScheduledBatch" {
		return nil
	}
	status := vm.asyncJobRecordStatus(job.ID)
	if status == "Aborted" {
		return nil
	}
	repeat := status == "Queued" && !next.IsZero()
	trigger := storage.ID(cronTriggerID(job.ID))
	vm.writeAsyncRow("CronTrigger", trigger, func(row *storage.Record, _ bool) bool {
		row.Fields["TimesTriggered"] = storage.IntegerValue(row.Fields["TimesTriggered"].Integer + 1)
		row.Fields["PreviousFireTime"] = storage.DateTimeValue(formatPlatformDatetime(now.UTC().Truncate(time.Second)))
		if repeat {
			// A callback may have paused its own schedule.
			if row.Fields["State"].String != "PAUSED" {
				row.Fields["State"] = storage.StringValue("WAITING")
			}
			row.Fields["NextFireTime"] = storage.DateTimeValue(formatPlatformDatetime(next.UTC()))
		} else {
			row.Fields["State"] = storage.StringValue("COMPLETE")
			delete(row.Fields, "NextFireTime")
		}
		return true
	})
	if repeat {
		// A fresh key makes the old claim unusable for the next firing.
		job.NotBefore = next
		return vm.enqueueTimedJob(job)
	}
	if status == "Queued" {
		vm.recordAsyncJob(job, "Completed", "")
	}
	return nil
}
