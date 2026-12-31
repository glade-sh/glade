package server

import (
	"net/http"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// A record flow needs the trigger batch boundary even on a server request
// without an Apex caller. places are those of the records in the request, if some
// rows are missing.
func (s *Server) saveCollection(r *http.Request, org *storage.OrgState, op string, records []storage.Record, all bool, field string, mixed bool, places ...int) []dml.Result {
	if kept, refused := s.refusedRows(r, op, records, field, places...); refused != nil {
		var saved []dml.Result
		if len(kept) != 0 {
			saved = s.saveCheckedCollection(r, org, op, kept, all, field, mixed)
		}
		return (&compositeSObjectBody{failed: refused}).results(saved)
	}
	return s.saveCheckedCollection(r, org, op, records, all, field, mixed)
}

// saveCheckedCollection saves the rows that refusedRows has kept.
func (s *Server) saveCheckedCollection(r *http.Request, org *storage.OrgState, op string, records []storage.Record, all bool, field string, mixed bool) []dml.Result {
	engine := s.newDMLEngine(r, org)
	engine.checked = true
	// The decoder already saw each object type. A single-object request
	// needs only the first row's definition.
	types := records
	if !mixed && len(types) > 1 {
		types = types[:1]
	}
	previous := ""
	for _, row := range types {
		if row.Object == previous {
			continue
		}
		previous = row.Object
		object, ok := org.Objects[row.Object]
		if !ok {
			if name, found := storage.ResolveObjectName(*org, row.Object); found {
				object = org.Objects[name]
			}
		}
		// The flow phases run without the caller's row checks. The rows of a
		// restricted caller, and those of an upsert, which are matched one after the
		// other, go in the checked runs of requestDML.triggered.
		if engine.Check != nil || op == "upsert" || !dml.HasRecordFlow(object.Definition, op) {
			continue
		}
		// A record that comes twice in an update is saved twice.
		saved := make([]dml.Result, 0, len(records))
		for len(records) != 0 {
			run := engine.nextRun(op, records, field)
			machine, end := s.saveMachine(r, org, engine.user)
			machine.SetIsolationJournal(engine.IsolationJournal)
			machine.SetCurrentNamespace(org.Namespace)
			if s.LimitMode != "" {
				machine.SetLimitMode(s.LimitMode)
			}
			saved = append(saved, machine.SaveRecordCollection(op, run.Rows, all, field, engine.Options)...)
			end()
			records = records[run.Len():]
		}
		return saved
	}
	switch op {
	case "insert":
		return engine.Insert(records)
	case "update":
		return engine.Update(records)
	case "delete":
		return engine.Delete(records)
	default:
		return s.nameRefusedUpserts(r, records, field, engine.UpsertWithExternalID(records, field))
	}
}
