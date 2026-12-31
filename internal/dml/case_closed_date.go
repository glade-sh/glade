package dml

import (
	"maps"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// applyCaseClosedDate keeps ClosedDate of a case beside IsClosed, on every way a case is
// saved: the time of the save that closes it, nothing once it is open again, and a new time
// when it is closed again. A value that this save writes itself, as a project with audit
// fields does, stays. A status that nothing describes changes nothing.
//
// NATIVE case_closed_date/org.tsv, istest 62.0: DML, workflow field update, flow before and
// after the save, in all pairs.
func (e *Engine) applyCaseClosedDate(record *storage.Record, prior *storage.Record) {
	const field = "ClosedDate"
	if !strings.EqualFold(record.Object, "Case") || e.Org == nil {
		return
	}
	if _, declared := e.Org.Objects["Case"].Definition.Fields[field]; !declared {
		return
	}
	closed, known := caseClosed(e.Org, *record)
	if !known {
		return
	}
	value, _ := record.GetField(field)
	held := value.Kind != "" && value.Kind != storage.ValueNull && !record.HasExplicitNull(field)
	wasClosed := false
	var before storage.Value
	if prior != nil {
		wasClosed, _ = caseClosed(e.Org, *prior)
		before, _ = prior.GetField(field)
	}
	if held && (before.Kind != value.Kind || before.String != value.String) {
		return // Written by this save.
	}
	switch {
	case closed && wasClosed, !closed && !held:
		return
	case closed:
		value = storage.DateTimeValue(e.systemTimestamp())
	}
	record.Fields, record.ExplicitNulls = maps.Clone(record.Fields), maps.Clone(record.ExplicitNulls)
	if closed {
		record.Fields[field] = value
		delete(record.ExplicitNulls, field)
		return
	}
	delete(record.Fields, field)
	if record.ExplicitNulls == nil {
		record.ExplicitNulls = make(map[string]bool)
	}
	record.ExplicitNulls[field] = true // The triggers of a workflow save would else see the old value.
}

func caseClosed(org *storage.OrgState, record storage.Record) (closed, known bool) {
	status, ok := record.GetField("Status")
	if !ok || status.Kind != storage.ValueString || status.String == "" {
		return false, false
	}
	return storage.CaseStatusClosed(*org, status.String)
}
