package server

import (
	"net/http"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// A record flow needs the trigger batch boundary even on a server request
// without an Apex caller. It gets it once savesRunApex allows it.
func (s *Server) saveCollection(r *http.Request, org *storage.OrgState, op string, records []storage.Record, all bool, field string, mixed bool) []dml.Result {
	engine := s.newDMLEngine(r, org)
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
		// The flow phases run without the caller's row checks. A restricted
		// caller saves through the checking engine below, and so does an upsert,
		// which needs the engine's row order (see requestDML.triggered).
		if !savesRunApex || engine.Check != nil || op == "upsert" || !dml.HasRecordFlow(object.Definition, op) {
			continue
		}
		machine, end := s.saveMachine(r, org, engine.user)
		defer end()
		machine.SetIsolationJournal(engine.IsolationJournal)
		machine.SetCurrentNamespace(org.Namespace)
		if s.LimitMode != "" {
			machine.SetLimitMode(s.LimitMode)
		}
		return machine.SaveRecordCollection(op, records, all, field, engine.Options)
	}
	switch op {
	case "insert":
		return engine.Insert(records)
	case "update":
		return engine.Update(records)
	case "delete":
		return engine.Delete(records)
	default:
		return engine.UpsertWithExternalID(records, field)
	}
}
