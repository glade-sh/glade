package dml

import "github.com/glade-sh/glade/internal/storage"

// insertQuickAction saves the record of a quick action by itself. Neither the statement nor
// the row counts; what its triggers do counts as always.
func (e *Engine) insertQuickAction(_ storage.FlowRecordCreate, rows []storage.Record) (int, error) {
	previous := e.quickAction
	e.quickAction = true
	defer func() { e.quickAction = previous }()
	return e.insertInvocableFlowRecords(rows)
}
