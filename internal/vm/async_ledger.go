package vm

import (
	"slices"

	"github.com/glade-sh/glade/internal/storage"
)

// asyncLedger is the single rollback boundary for async runtime state: the
// pending callback queues, duplicate-signature reservations, and the
// AsyncApexJob, CronTrigger and CronJobDetail rows that project them.
//
// Every write to that state appends one entry. A rollback point is a mark;
// rolling back undoes the entries after the mark in reverse order. Work that
// commits independently of its caller survives a rollback to the extent that
// its transaction does. A journal leaves independent subscriber writes intact,
// whereas replacing the entire org from a snapshot erases those writes.
type asyncLedger struct {
	// base is the absolute position of entries[0]; marks stay valid across trims.
	base    uint64
	entries []asyncLedgerEntry
	nextJob uint64
	// depth counts host entry points on the stack; the ledger trims at depth 0.
	depth int
	// Jobs of a saved subscriber can outlive a rejected publisher save.
	subscriberJobs []AsyncJob
}

type asyncMark uint64

type asyncCommitScope uint8

const (
	asyncUncommitted      asyncCommitScope = iota
	asyncSubscriberCommit                  // survives a journal rollback
	asyncDurableCommit                     // survives either kind of rollback
)

type asyncLedgerEntry struct {
	undo   func(vm *VM)
	replay func(vm *VM)
	row    *asyncLedgerRow
	scope  asyncCommitScope
}

type asyncLedgerRow struct {
	object string
	id     storage.ID
	after  storage.Record
}

func (vm *VM) asyncMark() asyncMark {
	return asyncMark(vm.asyncLedger.base + uint64(len(vm.asyncLedger.entries)))
}

func (ledger *asyncLedger) index(mark asyncMark) int {
	if uint64(mark) <= ledger.base {
		return 0
	}
	return min(int(uint64(mark)-ledger.base), len(ledger.entries))
}

func (vm *VM) commitAsyncSince(mark asyncMark, scope asyncCommitScope) {
	ledger := &vm.asyncLedger
	for i := ledger.index(mark); i < len(ledger.entries); i++ {
		// Nested commits retain their own rollback boundary.
		if ledger.entries[i].scope == asyncUncommitted {
			ledger.entries[i].scope = scope
		}
	}
}

// rollbackAsyncTo undoes the uncommitted async writes since mark. Call it
// after the org restore so durable rows are written over the restored org.
func (vm *VM) rollbackAsyncTo(mark asyncMark, journalRollback bool) {
	ledger := &vm.asyncLedger
	start := ledger.index(mark)
	if start == len(ledger.entries) {
		return
	}
	keep := asyncDurableCommit
	if journalRollback {
		keep = asyncSubscriberCommit
	}
	span := slices.Clone(ledger.entries[start:])
	clear(ledger.entries[start:])
	ledger.entries = ledger.entries[:start]
	for i := len(span) - 1; i >= 0; i-- {
		if entry := span[i]; entry.scope < keep && entry.undo != nil {
			entry.undo(vm)
		}
	}
	for _, entry := range span {
		if entry.scope < keep {
			continue
		}
		ledger.entries = append(ledger.entries, entry)
		if entry.replay != nil {
			entry.replay(vm)
		}
		if entry.row != nil {
			vm.putAsyncRow(entry.row.object, entry.row.id, entry.row.after.Clone())
		}
	}
}

// enterAsyncLedgerHost brackets a host entry point. With no entry point on
// the stack, only savepoints can still roll back, so older entries go.
func (vm *VM) enterAsyncLedgerHost() func() {
	ledger := &vm.asyncLedger
	if ledger.depth == 0 {
		keep := vm.asyncMark()
		for id := range vm.savepointOrder {
			if checkpoint, ok := vm.creationSavepoints[id]; ok && checkpoint.async < keep {
				keep = checkpoint.async
			}
		}
		drop := ledger.index(keep)
		ledger.entries = slices.Delete(ledger.entries, 0, drop)
		ledger.base += uint64(drop)
	}
	ledger.depth++
	return func() { ledger.depth-- }
}

func (vm *VM) appendAsyncLedger(entry asyncLedgerEntry) {
	vm.asyncLedger.entries = append(vm.asyncLedger.entries, entry)
}

// Remember the jobs that belong to this subscriber, including a Flow
// delivery without an AsyncApexJob row. Nested subscribers register first.
func (vm *VM) rememberSubscriberJobs(after uint64) {
	if vm.saveSubscriber == nil || vm.asyncLedger.nextJob == after {
		return
	}
	for _, job := range vm.localAsyncJobs {
		if job.ledgerSeq <= after || vm.isSubscriberJob(job) {
			continue
		}
		vm.asyncLedger.subscriberJobs = append(vm.asyncLedger.subscriberJobs, job)
		seq := job.ledgerSeq
		vm.appendAsyncLedger(asyncLedgerEntry{undo: func(vm *VM) {
			vm.asyncLedger.subscriberJobs = slices.DeleteFunc(vm.asyncLedger.subscriberJobs, func(saved AsyncJob) bool { return saved.ledgerSeq == seq })
		}})
	}
}

func (vm *VM) isSubscriberJob(job AsyncJob) bool {
	return slices.ContainsFunc(vm.asyncLedger.subscriberJobs, func(saved AsyncJob) bool { return saved.ledgerSeq == job.ledgerSeq })
}

// RestoreSubscriberJobs selects only callbacks that already have their
// own commit. The host restores that commit before running them.
func (vm *VM) RestoreSubscriberJobs() bool {
	if len(vm.asyncLedger.subscriberJobs) == 0 {
		return false
	}
	vm.localAsyncJobs = vm.asyncLedger.subscriberJobs
	vm.asyncLedger.subscriberJobs = nil
	return true
}

// asyncQueues lists the live pending queues, the current context's first.
func (vm *VM) asyncQueues() []*[]AsyncJob {
	if vm.testContext != nil {
		return []*[]AsyncJob{&vm.testContext.AsyncJobs, &vm.localAsyncJobs}
	}
	return []*[]AsyncJob{&vm.localAsyncJobs}
}

func (vm *VM) findQueuedAsyncJob(sequence uint64) (*[]AsyncJob, int) {
	if sequence == 0 {
		return nil, -1
	}
	for _, queue := range vm.asyncQueues() {
		for i := range *queue {
			if (*queue)[i].ledgerSeq == sequence {
				return queue, i
			}
		}
	}
	return nil, -1
}

// submitAsyncJob appends a new callback to queue.
func (vm *VM) submitAsyncJob(queue *[]AsyncJob, job AsyncJob) {
	vm.insertAsyncJob(queue, len(*queue), job)
}

// insertAsyncJob adds a new callback to queue at index.
func (vm *VM) insertAsyncJob(queue *[]AsyncJob, index int, job AsyncJob) {
	vm.asyncLedger.nextJob++
	job.ledgerSeq = vm.asyncLedger.nextJob
	sequence := job.ledgerSeq
	*queue = slices.Insert(*queue, index, job)
	vm.appendAsyncLedger(asyncLedgerEntry{undo: func(vm *VM) {
		if queue, i := vm.findQueuedAsyncJob(sequence); i >= 0 {
			*queue = slices.Delete(*queue, i, i+1)
		}
	}})
}

// takeAsyncJob removes the callback at index: a drain consumes it or an abort
// cancels it. Undoing the removal returns it ahead of its former successor.
func (vm *VM) takeAsyncJob(queue *[]AsyncJob, index int) AsyncJob {
	job := (*queue)[index]
	var successor uint64
	if index+1 < len(*queue) {
		successor = (*queue)[index+1].ledgerSeq
	}
	*queue = slices.Delete(*queue, index, index+1)
	test := vm.testContext != nil && queue == &vm.testContext.AsyncJobs
	vm.appendAsyncLedger(asyncLedgerEntry{undo: func(vm *VM) {
		if _, i := vm.findQueuedAsyncJob(job.ledgerSeq); i >= 0 {
			return
		}
		target := &vm.localAsyncJobs
		if test && vm.testContext != nil {
			target = &vm.testContext.AsyncJobs
		}
		at := len(*target)
		if successor != 0 {
			if i := slices.IndexFunc(*target, func(queued AsyncJob) bool { return queued.ledgerSeq == successor }); i >= 0 {
				at = i
			}
		}
		*target = slices.Insert(*target, at, job)
	}})
	return job
}

// updateQueuedAsyncJob changes a pending callback in place.
func (vm *VM) updateQueuedAsyncJob(job *AsyncJob, update func(job *AsyncJob)) {
	before := *job
	update(job)
	if before.ledgerSeq == 0 {
		return
	}
	vm.appendAsyncLedger(asyncLedgerEntry{undo: func(vm *VM) {
		if queue, i := vm.findQueuedAsyncJob(before.ledgerSeq); i >= 0 {
			(*queue)[i] = before
		}
	}})
}

// reserveQueueableSignature holds a duplicate signature for jobID until the
// submission rolls back.
func (vm *VM) reserveQueueableSignature(signature, jobID string) {
	signatures := vm.queueableDuplicateSignatures
	signatures[signature] = jobID
	vm.appendAsyncLedger(asyncLedgerEntry{undo: func(*VM) {
		if signatures[signature] == jobID {
			delete(signatures, signature)
		}
	}})
}

// writeAsyncRow is the only writer of async projection rows. It copies the
// shared record map and the record before the write, so snapshot savepoints
// keep their view, and journals the before-image for journal rollbacks.
// mutate reports whether it changed the row.
func (vm *VM) writeAsyncRow(objectName string, id storage.ID, mutate func(record *storage.Record, exists bool) bool) {
	if vm == nil || vm.Org == nil || id == "" {
		return
	}
	object := vm.Org.Objects[objectName]
	stored, exists := object.Records[id]
	record := stored.Clone()
	if !exists {
		record = storage.Record{ID: id, Object: objectName}
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	if !mutate(&record, exists) {
		return
	}
	vm.putAsyncRow(objectName, id, record)
	vm.appendAsyncLedger(asyncLedgerEntry{row: &asyncLedgerRow{object: objectName, id: id, after: record.Clone()}})
}

func (vm *VM) putAsyncRow(objectName string, id storage.ID, record storage.Record) {
	if vm.Org == nil {
		return
	}
	if _, ok := vm.Org.Objects[objectName]; !ok {
		vm.ensureAsyncObjects()
	}
	storage.EnsureMutableObjectRecords(vm.Org, objectName)
	object := vm.Org.Objects[objectName]
	before, exists := object.Records[id]
	vm.recordIsolationJournalMutation(objectName, id, before, exists)
	object.PutRecord(id, record)
	vm.Org.Objects[objectName] = object
}
