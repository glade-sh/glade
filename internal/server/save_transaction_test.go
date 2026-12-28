package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func sendJSON(t *testing.T, s *Server, method, path, body string) string {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec.Body.String()
}

func saveRecord(t *testing.T, s *Server, object, body string) {
	t.Helper()
	if got := sendJSON(t, s, http.MethodPost, "/services/data/v62.0/sobjects/"+object+"/", body); !strings.Contains(got, `"success":true`) {
		t.Fatalf("insert of %s: %.300s", object, got)
	}
}

func saveCollectionOf(t *testing.T, s *Server, name string) {
	t.Helper()
	body := `{"allOrNone":false,"records":[{"attributes":{"type":"Account"},"Name":"` + name + `"}]}`
	if got := sendJSON(t, s, http.MethodPost, "/services/data/v62.0/composite/sobjects", body); !strings.Contains(got, `"success":true`) {
		t.Fatalf("collection insert: %.300s", got)
	}
}

func addAccountFlow(org *storage.OrgState) {
	a := org.Objects["Account"]
	a.Definition.FlowRules = []storage.FlowRule{{
		Name: "Harmless", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Found", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true}}},
	}}
	org.Objects["Account"] = a
}

// The time of a triggered save ends with it. Permissions that expire and the
// audit fields of the next save read the clock of the server again.
func TestTriggeredSaveLeavesClock(t *testing.T) {
	for _, route := range []string{"record", "collection", "anonymous"} {
		t.Run(route, func(t *testing.T) {
			host := newAsyncDrainHostWithFiles(t, "62.0", apexSource("Quiet", "trigger", `trigger Quiet on Account (before insert) { Trigger.new[0].Description = 'seen'; }`))
			storage.EnsureStandardObject(host.org, "Contact")
			old := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
			host.org.SetLocalJobClock(func() time.Time { return old })
			switch route {
			case "record":
				saveRecord(t, host.handler, "Account", `{"Name":"A"}`)
			case "collection":
				addAccountFlow(host.org)
				saveCollectionOf(t, host.handler, "A")
			case "anonymous":
				if got := sendJSON(t, host.handler, http.MethodGet, "/services/data/v62.0/tooling/executeAnonymous/?anonymousBody=insert%20new%20Account(Name='A')%3B", ""); !strings.Contains(got, `"success":true`) {
					t.Fatalf("anonymous: %.300s", got)
				}
			}
			if now := host.org.Now; now != nil && now().Year() == 2020 {
				t.Error("the org still has the time of the saved transaction")
			}
			saveRecord(t, host.handler, "Contact", `{"LastName":"later"}`)
			for _, row := range host.org.Objects["Contact"].Records {
				if strings.HasPrefix(row.System.CreatedDate, "2020") {
					t.Errorf("the next save was created at %s", row.System.CreatedDate)
				}
			}
		})
	}
}
