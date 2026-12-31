package dml

import (
	"errors"
	"maps"
	"slices"

	"github.com/glade-sh/glade/internal/storage"
)

// A relation can hit imported data ahead of the generator's sequence. Report
// this collision once. Remember where to check on retry without consuming the
// message ID or any earlier recipient IDs that the failed row allocated.
type occupiedEmailSlot struct {
	object string
	error
	sequence uint64
}

func (s occupiedEmailSlot) Unwrap() error { return s.error }

// RestoreAllocatorRepair carries the discovered slot across cleanup of the
// failed operation. The enclosing transaction still owns the repair.
func (r Result) RestoreAllocatorRepair(org *storage.OrgState, journal *storage.IsolationJournal) {
	r.occupiedSlot.restore(org, journal)
}

func (s *occupiedEmailSlot) restore(org *storage.OrgState, journal *storage.IsolationJournal) {
	if s == nil {
		return
	}
	object := org.Objects[s.object]
	if object.OccupiedIDSequence < s.sequence {
		journal.RecordSequence(s.object)
		object.OccupiedIDSequence = s.sequence
		org.Objects[s.object] = object
	}
}

func (e *Engine) nextInsertID(name string) (storage.ID, error) {
	if name != "EmailMessage" && name != "EmailMessageRelation" {
		return e.IDs.Next(name)
	}
	start := e.IDs.Sequences[name]
	id, err := e.IDs.Next(name)
	object := e.Org.Objects[name]
	for err == nil {
		_, short := object.Records[id]
		_, full := object.Records[storage.ID(storage.ID18(string(id)))]
		if !short && !full {
			break
		}
		sequence := e.IDs.Sequences[name]
		if sequence > object.OccupiedIDSequence {
			e.IDs.Sequences[name] = start
			object.OccupiedIDSequence = sequence
			e.Org.Objects[name] = object
			return "", &occupiedEmailSlot{
				object:   name,
				error:    dmlErrorf("DUPLICATE_VALUE", []string{"Id"}, "dml: duplicate id %s", id),
				sequence: sequence,
			}
		}
		id, err = e.IDs.Next(name)
	}
	return id, err
}

// SetSaveAttempt joins writes by this engine to the host's active save.
func (e *Engine) SetSaveAttempt(parent *SaveAttempt) {
	e.saveAttempt = parent.Current(e.IsolationJournal)
}

func (e *Engine) touchSaveAttempt() {
	if a := e.saveAttempt.Current(e.IsolationJournal); a != nil && a.engines[e] == nil {
		a.remember(e, e.engineUndo(true, false))
	}
}

func (e *Engine) engineUndo(effects, exactSequences bool) func() {
	sequences, creations := copySequences(e.IDs.Sequences), e.RecordCreations.Mark()
	var restore func()
	if effects {
		restore = e.checkpointInsertEffects()
	}
	return func() {
		e.RecordCreations.Rollback(creations)
		e.IDs.Sequences = sequences
		if !exactSequences && e.IsolationJournal != nil && e.Org != nil {
			e.IDs.Sequences = maxSequences(e.Org.IDSequences, sequences)
		}
		e.clearUniqueIndexes()
		e.duplicateCandidates = nil
		if restore != nil {
			restore()
		}
		e.settleSummaryUpdates(true)
	}
}

func (e *Engine) beginEngineAttempt(snapshot, effects, exactSequences bool) *SaveAttempt {
	previous := e.saveAttempt
	scope := SaveScope{Journal: e.IsolationJournal, Release: func() { e.saveAttempt = previous }}
	if snapshot {
		scope.RestoreOrg = e.snapshotOrgForRollback()
	}
	if e.ChangeCheckpoint != nil {
		scope.RestoreEffects = e.ChangeCheckpoint()
	}
	a := BeginSaveAttempt(previous, scope)
	if e.ChangeObserver != nil && e.ChangeCheckpoint == nil {
		a.publish = e.bufferChanges()
	}
	a.remember(e, e.engineUndo(effects, exactSequences))
	e.saveAttempt = a
	return a
}

func (e *Engine) beginDMLTransaction(needsSnapshot, captureEffects bool) func(error) error {
	ambient := e.IsolationJournal
	if ambient == nil && !needsSnapshot {
		e.IsolationJournal = storage.NewIsolationJournal(e.Org)
	}
	// Successful siblings may not have flushed their sequences yet.
	point := e.beginEngineAttempt(needsSnapshot, captureEffects, true)
	return func(cause error) error {
		defer func() { e.IsolationJournal = ambient }()
		if cause == nil {
			point.Keep()
			return nil
		}
		if err := point.TakeBack(); err != nil {
			return err
		}
		var occupied *occupiedEmailSlot
		if errors.As(cause, &occupied) {
			occupied.restore(e.Org, ambient)
		}
		return cause
	}
}

// Summary updates coalesce by parent, so a length mark alone cannot restore
// an earlier queued value. Duplicate reports and peers append in order.
func (e *Engine) checkpointInsertEffects() func() {
	summaries, order := maps.Clone(e.summaryUpdates), slices.Clone(e.summaryOrder)
	for key, update := range summaries {
		update.causes = maps.Clone(update.causes)
		summaries[key] = update
	}
	duplicates := e.duplicates
	duplicates.batch = maps.Clone(duplicates.batch)
	duplicates.peerView = nil // rebuilt from stored peers after a rollback
	pending := maps.Clone(e.pendingCreatedAutomation)
	changed := maps.Clone(e.summaryChanged)
	automation := slices.Clip(e.automationTotals)
	relations := maps.Clone(e.PendingContactRelations)
	restoreTotals := e.checkpointSummaryBatch()
	return func() {
		e.summaryUpdates, e.summaryOrder = summaries, order
		e.duplicates = duplicates
		e.pendingCreatedAutomation = pending
		e.summaryChanged = changed
		// A recount of a write that is undone could clear a typed amount.
		e.automationTotals = automation
		if relations != nil {
			clear(e.PendingContactRelations)
			maps.Copy(e.PendingContactRelations, relations)
		}
		restoreTotals()
	}
}
