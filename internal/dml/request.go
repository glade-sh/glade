package dml

import "github.com/glade-sh/glade/internal/storage"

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
