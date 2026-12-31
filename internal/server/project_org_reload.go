package server

import (
	"html"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// ProjectOrg is the org of a running server at a project reload. No request
// runs until the refresh returns.
type ProjectOrg struct {
	Org storage.OrgState
	// Store is nil for a server without a database.
	Store interface{ Save(storage.OrgState) error }
	// Unsaved says why the org holds more than its database, or is empty.
	Unsaved string
}

// ProjectOrgRefresh returns the org with the same records that a fresh start
// on the reloaded project would have. It returns false when the server has to
// go on with the org it has. An error refuses the reload, also of the code.
type ProjectOrgRefresh func(ProjectOrg) (storage.OrgState, bool, error)

// refreshProjectOrg runs with s.mu held, before anything else of the reload.
func (s *Server) refreshProjectOrg(index typesys.Index, refresh ProjectOrgRefresh) error {
	if refresh == nil || s.Org == nil {
		return nil
	}
	current := ProjectOrg{Org: *s.Org, Store: s.Store}
	if s.Store != nil {
		current.Unsaved = s.unsavedReason()
	}
	org, ok, err := refresh(current)
	if err != nil || !ok {
		return err
	}
	if s.Store == nil {
		// Trigger metadata that cannot be read refuses the whole reload.
		check := org.CloneObjectsShallow(1)
		if err := resource.ApplyProjectEventSubscribers(&check, index, nil); err != nil {
			return err
		}
	} else if _, stored := s.Store.(*storage.SQLiteStore); stored {
		org.SetLocalJobClock(time.Now)
		org.AdvanceStoredIDSequences()
	}
	if users := removeSeededProcessUser(&org); users != nil {
		s.processUsers = users
	}
	s.publishOrg(org)
	return nil
}

// reloadNotice is what the last finished reload of a dev command left undone.
func (s *Server) reloadNotice() string {
	for i := len(s.devRunEvents) - 1; i >= 0; i-- {
		switch event := s.devRunEvents[i]; event.Status {
		case "running":
		case "error":
			return "The last save was not loaded, and this page shows the version before it. " + event.Error
		default:
			return event.Message
		}
	}
	return ""
}

// withReloadNotice puts the notice at the top of a page of a dev command.
func (s *Server) withReloadNotice(page string) string {
	notice := s.reloadNotice()
	if notice == "" {
		return page
	}
	at := strings.Index(strings.ToLower(page), "<body")
	if at < 0 {
		return page
	}
	end := strings.IndexByte(page[at:], '>')
	if end < 0 {
		return page
	}
	at += end + 1
	return page[:at] + `<div role="status" data-glade-reload-notice style="padding:.5rem 1rem;background:#fff3cd;color:#3d2f00;font:14px/1.4 system-ui,sans-serif;white-space:pre-wrap">Glade: ` + html.EscapeString(notice) + `</div>` + page[at:]
}
