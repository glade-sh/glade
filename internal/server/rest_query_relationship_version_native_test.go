package server

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestGate113RESTVersionedRelationship(t *testing.T) {
	rows := gate113Read(t, filepath.Join(gate113EvidenceRoot, "relationship", "org.tsv"), "relationship")
	if len(rows) != 38 {
		t.Fatalf("captured %d queries, want both routes at each version", len(rows))
	}
	h := gate113Server(t, "core")
	ids := &gate113Identities{local: map[string]string{}, labels: map[string]string{}}
	accounts := h.Org.Objects["Account"].Records
	if len(accounts) != 1 {
		t.Fatalf("fixture has %d Accounts, needs one to resolve the sample record link", len(accounts))
	}
	for _, r := range accounts {
		ids.bind("<ID_001_1>", string(r.ID))
		ids.bind("<ID_005_1>", string(r.System.CreatedByID))
	}
	replayGate113FieldValues(t, h, ids, rows)
}

// Native anonymization assigns identity slots in query order. The supplemental
// query orders seven users by Id and the sample Account references the second.
// Use the same ordering and reference on independent local identities.
func TestGate113RESTUserCheckboxValues(t *testing.T) {
	rows := gate113Read(t, filepath.Join(gate113EvidenceRoot, "user_boolean", "org.tsv"), "user_boolean")
	if len(rows) != 4 {
		t.Fatalf("captured %d checkbox queries, want four", len(rows))
	}
	h := gate113Server(t, "core")
	ids := &gate113Identities{local: map[string]string{}, labels: map[string]string{}}
	users := h.restUserOrg(h.plainDeveloperRESTUsers()).Objects["User"].Records
	userIDs := slices.Sorted(maps.Keys(users))
	if len(userIDs) != 7 {
		t.Fatalf("expected seven scratch user roles, got %d", len(userIDs))
	}
	for i, id := range userIDs {
		ids.bind(fmt.Sprintf("<ID_005_%d>", i+1), id.String())
	}
	accounts := h.Org.Objects["Account"]
	if len(accounts.Records) != 1 {
		t.Fatal("expected one sample Account")
	}
	creator := users[userIDs[1]]
	if _, ok := h.Org.Objects["User"].Records[creator.ID]; !ok {
		object := h.Org.Objects["User"]
		object.PutRecord(creator.ID, creator)
		h.Org.Objects["User"] = object
		storage.RebuildObjectIndexes(h.Org, "User")
	}
	for id, r := range accounts.Records {
		ids.bind("<ID_001_1>", id.String())
		r.System.CreatedByID = creator.ID
		accounts.PutRecord(id, r)
	}
	h.Org.Objects["Account"] = accounts
	replayGate113FieldValues(t, h, ids, rows)
}

func replayGate113FieldValues(t *testing.T, h *Server, ids *gate113Identities, rows []gate113Row) {
	t.Helper()
	for _, row := range rows {
		t.Run(fmt.Sprintf("%s/%d", row.api, row.line), func(t *testing.T) {
			cite := fmt.Sprintf("NATIVE %s %s:%d %s %s", row.behavior, row.path, row.line, row.route, row.api)
			t.Log(cite)
			req := httptest.NewRequest(row.method, "/services/data/v"+row.api+"/"+row.route, nil)
			for key, value := range row.request.Headers {
				req.Header.Set(key, value)
			}
			resp := httptest.NewRecorder()
			h.ServeHTTP(resp, req)
			var got any
			if err := json.Unmarshal(resp.Body.Bytes(), &got); err != nil {
				t.Fatalf("%s: invalid JSON", cite)
			}
			got = ids.normalize(got)
			if resp.Code != row.status || !reflect.DeepEqual(got, row.native) {
				t.Errorf("%s native %d, Glade %d: %s", cite, row.status, resp.Code, gate113Difference("$", row.native, got))
			}
		})
	}
}
