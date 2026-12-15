package server

import (
	"net/http"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/slacklocal"
	"github.com/glade-sh/glade/internal/storage"
)

func TestPreviewStateFollowsFixtureLifecycle(t *testing.T) {
	const fixture = `{"version":"glade.storage.v1"}`
	for _, tc := range []struct {
		name, path, body       string
		storeFailure, retained bool
	}{
		{"replace", "/glade/fixture?mode=replace", fixture, false, false},
		{"data", "/glade/reset/data", "", false, false},
		{"platform", "/glade/reset/platform", "", false, false},
		{"all", "/glade/reset", "", false, false},
		{"async", "/glade/reset/async", "", false, true},
		{"merge", "/glade/fixture?mode=merge", fixture, false, true},
		{"org change", "/glade/fixture?mode=merge", `{"version":"glade.storage.v1","org":{"orgId":"replacement-fixture-org"}}`, false, false},
		{"failed replace", "/glade/fixture?mode=replace", fixture, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			s := New(&org)
			event := storage.Record{Object: "Example__e", Fields: map[string]storage.Value{"Message__c": storage.StringValue("old message")}}
			s.recordLocalPlatformEvent(event)
			oldReplayID := s.localPlatformEvents.latest
			key := slackSessionKey{browser: "browser", app: "Example"}
			s.saveSlackPreviewSession(key, slacklocal.Session{Messages: []slacklocal.PreviewMessage{{Text: "old message"}}}, time.Now())
			status := http.StatusOK
			if tc.storeFailure {
				s.Store = &failingStore{}
				status = http.StatusInternalServerError
			}
			resp := neighborHTTPRequest(s, http.MethodPost, serverTestDataPath+tc.path, "application/json", tc.body)
			if resp.Code != status {
				t.Fatalf("HTTP %d, want %d", resp.Code, status)
			}
			if got := len(s.localPlatformEvents.entries) != 0; got != tc.retained {
				t.Errorf("prior events retained = %v, want %v", got, tc.retained)
			}
			if _, got := s.slackSessions[key]; got != tc.retained {
				t.Errorf("prior Slack session retained = %v, want %v", got, tc.retained)
			}
			s.recordLocalPlatformEvent(event)
			if s.localPlatformEvents.latest <= oldReplayID {
				t.Errorf("reused replay ID after %s", tc.name)
			}
		})
	}
}
