package server

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

const localEventHistorySize = 256

type localPlatformEventJournal struct {
	orgID   string
	latest  int64
	entries []localPlatformEvent
}

type localPlatformEvent struct {
	id     int64
	object string
	fields map[string]any
}

type localPlatformEventMessage struct {
	Channel string                 `json:"channel"`
	Data    localPlatformEventData `json:"data"`
}

type localPlatformEventData struct {
	Event   localPlatformEventReplayID `json:"event"`
	Payload map[string]any             `json:"payload"`
}

type localPlatformEventReplayID struct {
	ReplayID int64 `json:"replayId"`
}

type localPlatformEventPoll struct {
	Latest int64                       `json:"latestReplayId"`
	Events []localPlatformEventMessage `json:"events"`
}

func (s *Server) recordLocalPlatformEvent(record storage.Record) {
	journal := &s.localPlatformEvents
	if journal.orgID != s.Org.OrgID {
		journal.entries = nil
		journal.orgID = s.Org.OrgID
	}
	fields := make(map[string]any, len(record.Fields)+2)
	for name, value := range record.Fields {
		if !strings.EqualFold(name, "ReplayId") {
			fields[name] = storageValueJSON(value)
		}
	}
	if record.System.CreatedDate != "" {
		fields["CreatedDate"] = record.System.CreatedDate
	}
	if record.System.CreatedByID != "" {
		fields["CreatedById"] = string(record.System.CreatedByID)
	}
	journal.latest++
	if len(journal.entries) == localEventHistorySize {
		copy(journal.entries, journal.entries[1:])
		journal.entries = journal.entries[:localEventHistorySize-1]
	}
	journal.entries = append(journal.entries, localPlatformEvent{id: journal.latest, object: record.Object, fields: fields})
}

func (s *Server) handleLocalPlatformEvents(w http.ResponseWriter, r *http.Request) {
	if !directLoopbackRequest(r) {
		http.Error(w, "local platform events require a loopback connection", http.StatusForbidden)
		return
	}

	query := r.URL.Query()
	channel := query.Get("channel")
	name, channelOK := strings.CutPrefix(channel, "/event/")
	after, err := strconv.ParseInt(query.Get("after"), 10, 64)
	if !channelOK || !strings.HasSuffix(strings.ToLower(name), "__e") || strings.Contains(name, "/") || err != nil || after < -2 {
		http.Error(w, "expected a custom platform event channel and a valid replay ID", http.StatusBadRequest)
		return
	}

	org := s.ensureLocalOrg()
	canonical, ok := storage.ResolveObjectName(*org, name)
	if !ok || !strings.HasSuffix(strings.ToLower(canonical), "__e") {
		http.Error(w, "unknown local platform event channel", http.StatusNotFound)
		return
	}
	journal := &s.localPlatformEvents
	if journal.orgID != org.OrgID {
		journal.entries = nil
		journal.orgID = org.OrgID
	}
	fields, allowed := vm.LocalPlatformEventReadAccess(org, s.currentUser(r, ""), canonical)
	if !allowed {
		http.Error(w, "local platform event channel is not readable", http.StatusForbidden)
		return
	}

	poll := localPlatformEventPoll{Events: make([]localPlatformEventMessage, 0)}
	for _, entry := range journal.entries {
		if entry.object != canonical {
			continue
		}
		poll.Latest = entry.id
		if after == -1 || entry.id <= after {
			continue
		}
		payload := make(map[string]any)
		for name, value := range entry.fields {
			if fields[name] {
				payload[name] = value
			}
		}
		poll.Events = append(poll.Events, localPlatformEventMessage{
			Channel: channel,
			Data:    localPlatformEventData{Event: localPlatformEventReplayID{ReplayID: entry.id}, Payload: payload},
		})
	}
	writeJSON(w, http.StatusOK, poll)
}
