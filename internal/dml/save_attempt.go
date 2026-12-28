package dml

import "github.com/glade-sh/glade/internal/storage"

// SaveScope supplies the rollback policy of one caller. Schema changes can
// require a snapshot even when record writes already have a journal.
type SaveScope struct {
	Journal        *storage.IsolationJournal
	RestoreOrg     func()
	RestoreEffects func()
	RestoreCharges func(queueable int)
	Release        func()
}

// SaveAttempt owns one reversible pass. A kept child leaves its writes in the
// parent's journal. Explicit Apex savepoints have their own lifetime.
type SaveAttempt struct {
	owner, parent, child *SaveAttempt
	scope                SaveScope
	mark                 storage.IsolationMark
	engines              map[*Engine]func()
	publish              func(bool)
	queueable            int
}

// BeginSaveAttempt opens a pass on the caller's journal. Independent
// subscribers use a different journal and start a separate root.
func BeginSaveAttempt(parent *SaveAttempt, scope SaveScope) *SaveAttempt {
	parent = parent.Current(scope.Journal)
	a := &SaveAttempt{parent: parent, scope: scope, mark: scope.Journal.Mark()}
	a.owner = a
	if parent != nil {
		parent.child = a
	}
	return a
}

// Current returns the innermost active pass on this journal.
func (a *SaveAttempt) Current(journal *storage.IsolationJournal) *SaveAttempt {
	if !a.Open() || a.scope.Journal != journal {
		return nil
	}
	for a.child != nil {
		a = a.child
	}
	return a
}

func (a *SaveAttempt) Open() bool {
	return a != nil && a.owner == a
}

func (a *SaveAttempt) HasRecordChanges() bool {
	return a.Open() && a.scope.Journal != nil && a.scope.Journal.HasRecordChangesSince(a.mark)
}

// Keep accepts this pass. A deferred TakeBack or a stale copy is harmless.
func (a *SaveAttempt) Keep() {
	if a.Open() {
		for e, undo := range a.engines {
			a.parent.remember(e, undo)
		}
		a.close(true)
	}
}

func (a *SaveAttempt) remember(e *Engine, undo func()) {
	if a == nil || a.engines[e] != nil {
		return
	}
	if a.engines == nil {
		a.engines = make(map[*Engine]func())
	}
	a.engines[e] = undo
}

func (a *SaveAttempt) close(keep bool) {
	if a.child != nil {
		panic("dml: save attempts closed out of order")
	}
	if a.parent != nil {
		a.parent.child = nil
		a.parent.queueable += a.queueable
	}
	release, publish := a.scope.Release, a.publish
	*a = SaveAttempt{}
	if release != nil {
		release()
	}
	if publish != nil {
		publish(keep)
	}
}

// TakeBack restores storage before effects that read the restored records.
func (a *SaveAttempt) TakeBack() error {
	if !a.Open() {
		return nil
	}
	defer a.close(false)
	if a.scope.RestoreOrg != nil {
		a.scope.RestoreOrg()
		if a.scope.Journal != nil {
			a.scope.Journal.DiscardSince(a.mark)
		}
	} else if err := a.scope.Journal.Rollback(a.mark); err != nil {
		return err
	}
	for _, undo := range a.engines {
		undo()
	}
	if a.scope.RestoreEffects != nil {
		a.scope.RestoreEffects()
	}
	return nil
}

// RecordQueueable accounts for a successful submission. A refused enqueue
// need not charge both counters and does not own a job.
func (a *SaveAttempt) RecordQueueable() {
	if a.Open() {
		a.queueable++
	}
}

// DiscardSave also removes charges of nested work. Explicit savepoints and
// worker transactions keep their separate counter policies.
func (a *SaveAttempt) DiscardSave() error {
	if !a.Open() {
		return nil
	}
	restore, jobs := a.scope.RestoreCharges, a.queueable
	if restore != nil {
		a.queueable = 0 // This pass refunds them, so its parent cannot.
	}
	if err := a.TakeBack(); err != nil {
		return err
	}
	if restore != nil {
		restore(jobs)
	}
	return nil
}
