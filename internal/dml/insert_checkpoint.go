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

func (e *Engine) beginDMLTransaction(needsSnapshot, captureEffects bool) func(error) error {
	ambient := e.IsolationJournal
	// Schema preparation can change more than records. Once prepared, a
	// journal is sufficient for the ordinary message and relation writes.
	if ambient == nil && !needsSnapshot {
		e.IsolationJournal = storage.NewIsolationJournal(e.Org)
	}
	point := e.beginRollbackPoint(true)
	if ambient != nil && needsSnapshot {
		point.restoreOrg = e.snapshotOrgForRollback()
	}
	// Successful siblings of a partial insert need not have flushed their
	// counters to Org.IDSequences yet.
	if point.journal {
		point.sequences = copySequences(e.IDs.Sequences)
	}

	// Ordinary inserts publish these effects only after recipient creation.
	// Sharing or automation can still fail after publication.
	var restoreEffects func()
	if captureEffects {
		restoreEffects = e.checkpointInsertEffects()
	}
	return func(cause error) error {
		defer func() { e.IsolationJournal = ambient }()
		if cause == nil {
			return nil
		}
		if err := e.restoreRollbackPoint(point); err != nil {
			return err
		}
		e.IDs.Sequences = point.sequences
		if restoreEffects != nil {
			restoreEffects()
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
	duplicates := e.duplicates
	duplicates.batch = maps.Clone(duplicates.batch)
	duplicates.peerView = nil // rebuilt from stored peers after a rollback
	pending := maps.Clone(e.pendingCreatedAutomation)
	return func() {
		e.summaryUpdates, e.summaryOrder = summaries, order
		e.duplicates = duplicates
		e.pendingCreatedAutomation = pending
	}
}
