package server

import (
	"net/http"
	"slices"

	"github.com/glade-sh/glade/internal/storage"
)

func (s *Server) serveRESTUserRecord(w http.ResponseWriter, r *http.Request, version string, id storage.ID) {
	if storage.ValidateID(id) != nil {
		writeSalesforceError(w, errUnknownRecord, "Provided external ID field does not exist or is not accessible: "+id.String())
		return
	}
	developer := s.plainDeveloperRESTUsers()
	view := s.restUserOrg(developer)
	users := view.Objects["User"]
	stored, record, exists := storage.LookupRecordByID(users.Records, id)
	if !exists || record.System.IsDeleted {
		writeSalesforceError(w, errUnknownRecord, "The requested resource does not exist")
		return
	}
	definition := s.restRecordDefinition(users.Definition)
	if developer {
		definition = restUserDefinition(definition, version)
	}
	names, projected, ok := recordFieldProjectionFromRequest(w, r, definition, s.Org.Namespace)
	if !ok {
		return
	}
	a := s.dataAccess(r)
	if !allowRecord(w, a, "User", record, names) {
		return
	}
	if !projected && developer {
		names = make([]string, 0, len(definition.Fields))
		for name := range definition.Fields {
			names = append(names, name)
		}
		projected = true
	}
	payload := recordPayloadWithProjection(record, version, "User", stored, names, projected)
	for _, name := range names {
		if name != "Id" {
			payload[name] = standardRESTRecordField(record, "User", stored, name)
		}
	}
	s.noteRecentUser(s.currentUser(r, "").ID, stored)
	writeJSON(w, http.StatusOK, readablePayload(a, "User", payload))
}

// The collection resource lists User records retrieved by this caller, most
// recent first. A query returning record links does not itself mark them read.
func (s *Server) noteRecentUser(actor, id storage.ID) {
	s.userRecentMu.Lock()
	defer s.userRecentMu.Unlock()
	if s.recentUserIDs == nil {
		s.recentUserIDs = make(map[storage.ID][]storage.ID)
	}
	ids := s.recentUserIDs[actor]
	if at := slices.Index(ids, id); at >= 0 {
		ids = slices.Delete(ids, at, at+1)
	}
	ids = slices.Insert(ids, 0, id)
	if len(ids) > defaultRecentLimit {
		ids = ids[:defaultRecentLimit]
	}
	s.recentUserIDs[actor] = ids
}

func (s *Server) clearRecentUsers() {
	s.userRecentMu.Lock()
	defer s.userRecentMu.Unlock()
	s.recentUserIDs = nil
}

func (s *Server) recentUsers(r *http.Request, actor storage.ID, version string) []map[string]any {
	a := s.dataAccess(r)
	s.userRecentMu.Lock()
	ids := slices.Clone(s.recentUserIDs[actor])
	s.userRecentMu.Unlock()
	view := s.restUserOrg(s.plainDeveloperRESTUsers())
	records := view.Objects["User"].Records
	rows := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		if record, ok := records[id]; ok && !record.System.IsDeleted && (a == nil || a.Visible("User", record) && a.ReadField("User", "Name")) {
			rows = append(rows, recordPayloadWithProjection(record, version, "User", id, []string{"Name"}, true))
		}
	}
	return rows
}
