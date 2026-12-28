package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A peer commits just before or just after SQLite writes the last graph.
func TestCompositeGraphCompetingSave(t *testing.T) {
	body := `{"graphs":[
		{"graphId":"one","compositeRequest":[{"method":"POST","url":"` + serverTestDataPath + `/sobjects/Account","referenceId":"a","body":{"Name":"First"}}]},
		{"graphId":"bad","compositeRequest":[{"method":"POST","url":"` + serverTestDataPath + `/sobjects/Account","referenceId":"b","body":{"Name":"Rejected"}},
			{"method":"POST","url":"` + serverTestDataPath + `/sobjects/Account","referenceId":"c","body":{"Description":"No name"}}]},
		{"graphId":"two","compositeRequest":[{"method":"POST","url":"` + serverTestDataPath + `/sobjects/Account","referenceId":"d","body":{"Name":"Last"}}]}
	]}`
	for _, when := range []string{"before", "after"} {
		t.Run(when, func(t *testing.T) {
			h := newRestartTest(t)
			s := h.current
			store := s.Store
			saves := 0
			s.Store = asyncSaveFunc(func(org storage.OrgState) error {
				saves++
				last := len(org.Objects["Account"].Records) == 2
				if last && when == "before" {
					h.addByPeer("001000000000790", "Peer")
				}
				err := store.Save(org)
				if last && when == "after" {
					h.addByPeer("001000000000790", "Peer")
				}
				return err
			})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/graph", strings.NewReader(body)))
			s.Store = store
			if saves != 1 {
				t.Errorf("request made %d saves, want one", saves)
			}
			disk, err := h.peer.Load()
			if err != nil {
				t.Fatal(err)
			}
			if when == "before" {
				if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "another process changed") {
					t.Fatalf("expected stale save refusal, got HTTP %d: %s", rec.Code, rec.Body)
				}
				if len(disk.Objects["Account"].Records) != 1 || len(s.Org.Objects["Account"].Records) != 0 {
					t.Error("refused request left a partial graph save on disk or in memory")
				}
				h.wantSaved("Peer")
			} else {
				var result struct{ Graphs []struct{ IsSuccessful bool } }
				if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil || len(result.Graphs) != 3 ||
					!result.Graphs[0].IsSuccessful || result.Graphs[1].IsSuccessful || !result.Graphs[2].IsSuccessful {
					t.Fatalf("graph results = HTTP %d: %s", rec.Code, rec.Body)
				}
				h.wantSaved("Peer", "First", "Last")
			}
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/services/data/", nil))
			if h.current == s || len(h.current.Org.Objects["Account"].Records) != len(disk.Objects["Account"].Records) {
				t.Error("restart did not recover the saved records")
			}
		})
	}
}
