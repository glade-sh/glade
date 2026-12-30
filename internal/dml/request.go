package dml

import (
	"slices"

	"github.com/glade-sh/glade/internal/storage"
)

// WriteAccess checks a submitted row after upsert resolves its operation.
// Saves made by automation keep their own execution context.
type WriteAccess func(operation string, record storage.Record) *Error

func (check WriteAccess) denial(operation string, record storage.Record) error {
	if check != nil {
		if failure := check(operation, record); failure != nil {
			return dmlError{code: failure.StatusCode, fields: failure.Fields, message: failure.Message}
		}
	}
	return nil
}

// KeyAccess checks a match before upsert can return an Id or duplicate count.
type KeyAccess func(object, field string, matches []storage.ID) *Error

// RequestEngine scopes access checks to the caller's statements.
type RequestEngine struct {
	Engine
	Check    WriteAccess
	CheckKey KeyAccess
}

func (e *RequestEngine) Insert(records []storage.Record) []Result {
	return e.insert(records, false, nil, nil, e.Check)
}

func (e *RequestEngine) Update(records []storage.Record) []Result {
	return e.update(records, nil, e.Check)
}

func (e *RequestEngine) Delete(records []storage.Record) []Result {
	return e.delete(records, nil, e.Check)
}

func (e *RequestEngine) Undelete(records []storage.Record) []Result {
	return e.undelete(records, e.Check)
}

func (e *RequestEngine) UpsertWithExternalID(records []storage.Record, field string) []Result {
	return e.upsert(records, field, nil, e.Check, e.CheckKey)
}

// UpsertRun is the front of an upsert whose rows do not depend on each other.
type UpsertRun struct {
	// Rows can be saved together. A row without an Id is new.
	Rows []storage.Record
	// Denied gives the results of the other rows, by position in the run.
	Denied map[int]Result
}

func (run UpsertRun) Len() int { return len(run.Rows) + len(run.Denied) }

// maxUpsertRun is the number of rows that the triggers of one save get.
const maxUpsertRun = 200

// NextUpserts matches and checks rows against the saved records as this
// engine's own upsert does, for a caller that saves them in another way. The
// run ends before a row that needs what an earlier row of it saves: the same
// record, or a key that the earlier row writes.
func (e *RequestEngine) NextUpserts(records []storage.Record, field string) UpsertRun {
	run := UpsertRun{Denied: make(map[int]Result)}
	var earlier []upsertTarget
	for i, record := range records[:min(len(records), maxUpsertRun)] {
		target, err := e.resolveRow(record, field)
		if e.needsEarlier(target, earlier) {
			break
		}
		if err != nil {
			result := resultFromError(record.ID, err)
			result.UpsertCreated = target.create
			run.Denied[i] = result
			continue
		}
		if target.field != "" && target.ID != "" {
			stored := e.Org.Objects[target.Object].Records[target.ID]
			target.key.SetOn(&record, &stored)
		} else if target.field != "" {
			target.key.SetOn(&record, nil)
		}
		record.ID = target.ID
		run.Rows = append(run.Rows, record)
		earlier = append(earlier, target)
	}
	return run
}

// resolveRow is resolveUpsert for a row that can have an Id.
func (e *RequestEngine) resolveRow(record storage.Record, field string) (upsertTarget, error) {
	if record.ID == "" {
		return e.resolveUpsert(record, field, e.Check, e.CheckKey)
	}
	target := upsertTarget{Record: record}
	object, name, err := e.object(record.Object)
	if err != nil {
		return target, err
	}
	target.Object = name
	if err := e.Check.denial("update", record); err != nil {
		return target, err
	}
	if err := e.validateUpsertIDReference(record); err != nil {
		return target, err
	}
	target.Record, err = canonicalizeRecord(e.Org.Namespace, object.Definition, name, record)
	return target, err
}

func (e *RequestEngine) needsEarlier(target upsertTarget, earlier []upsertTarget) bool {
	if target.Object == "" || len(earlier) == 0 {
		return false
	}
	return slices.ContainsFunc(earlier, func(row upsertTarget) bool {
		if row.Object != target.Object {
			return false
		}
		if row.ID != "" && (storage.IDsEqual(row.ID, target.ID) ||
			slices.ContainsFunc(target.matches, func(id storage.ID) bool { return storage.IDsEqual(id, row.ID) })) {
			return true
		}
		written, ok := row.Fields[target.field]
		return ok && target.field != "" && target.key.Names(written)
	})
}
