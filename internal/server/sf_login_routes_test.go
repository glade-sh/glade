package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Salesforce CLI requires "<org id>!<token>" for sf org login access-token,
// then calls userinfo and GET /services/data/v51.0/sobjects/User/<id>.
func TestSfLoginAcceptsOrgPrefixedTokenAndCallsItsRoutes(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	s := New(&org)
	h := GuardHTTPAuthority(s, "127.0.0.1:1789")
	token := case340OwnedToken(t, s)
	prefixed := org.OrgID + "!" + token
	if org.OrgID == "" {
		prefixed = storage.DefaultOrgID + "!" + token
	}
	get := func(path, bearer string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "http://127.0.0.1:1789"+path, nil)
		req.Header.Set("Authorization", "Bearer "+bearer)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	rec := get("/services/oauth2/userinfo", prefixed)
	if rec.Code != http.StatusOK {
		t.Fatalf("userinfo status %d: %s", rec.Code, rec.Body.String())
	}
	var info struct {
		UserID string `json:"user_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil || info.UserID == "" {
		t.Fatalf("userinfo body %q: %v", rec.Body.String(), err)
	}
	rec = get("/services/data/v51.0/sobjects/User/"+info.UserID, prefixed)
	if rec.Code != http.StatusOK {
		t.Fatalf("v51.0 user lookup status %d: %s", rec.Code, rec.Body.String())
	}
	var user struct {
		Username string `json:"Username"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &user); err != nil || user.Username == "" {
		t.Fatalf("user body %q: %v", rec.Body.String(), err)
	}
	if rec = get("/services/data/v51.0/sobjects/Account/describe", prefixed); rec.Code == http.StatusOK {
		t.Fatalf("other v51.0 routes must stay unsupported, got %d", rec.Code)
	}
	// The bare token still works for curl.
	if rec = get("/services/oauth2/userinfo", token); rec.Code != http.StatusOK {
		t.Fatalf("bare token status %d", rec.Code)
	}
	// A prefix on an unknown token is still rejected.
	if rec = get("/services/oauth2/userinfo", storage.DefaultOrgID+"!glade_unknown"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unknown prefixed token status %d", rec.Code)
	}
}

func TestSFLoginVersionMetadata(t *testing.T) {
	org := testOrg()
	storage.EnsureStandardObject(&org, "User")
	h := New(&org)
	for _, route := range []string{"describe", "recent"} {
		rec := neighborHTTPRequest(h, http.MethodGet, "/services/data/v51.0/sobjects/User/"+route, "", "")
		assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "unsupported API version v51.0")
	}
}
