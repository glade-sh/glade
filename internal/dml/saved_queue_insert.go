package dml

import "github.com/glade-sh/glade/internal/storage"

// Every ApexTestQueueItem row is rejected, whether ApexClassId is blank,
// null or an existing class.
func (e *Engine) validateSavedQueueInsert(record storage.Record) error {
	const queue materializedDMLObject = "ApexTestQueueItem"
	if materializedDMLObject(record.Object) == queue {
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "Apex tests cannot be enqueued during a test.")
	}
	return nil
}
