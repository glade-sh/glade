package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSiteGuestRESTUserOrder(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	storage.ApplyOrgShape(&org, []string{"NetworksEnabled"})
	first := func() storage.ID {
		t.Helper()
		query := "SELECT Id, UserType FROM User WHERE Id != '" + storage.DefaultUserID + "' LIMIT 1"
		req := httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q="+url.QueryEscape(query), nil)
		rec := httptest.NewRecorder()
		New(&org).ServeHTTP(rec, req)
		var payload struct {
			Records []struct {
				ID       storage.ID
				UserType string
			}
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); rec.Code != http.StatusOK || err != nil || len(payload.Records) != 1 {
			t.Fatalf("REST user query: status %d, %d rows, err %v", rec.Code, len(payload.Records), err)
		}
		row := payload.Records[0]
		if row.ID == "" || row.UserType == "Guest" {
			t.Fatalf("expected another non-guest user, got type %q", row.UserType)
		}
		return row.ID
	}
	before := first()
	storage.SeedInitialProjectVisualforceSite(&org, "Shop", "Shop", "shop", true)
	if first() != before {
		t.Error("deploying a Site changed the other user")
	}
}
