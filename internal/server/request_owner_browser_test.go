package server

import (
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"
)

// Browsers send cached Basic credentials preemptively only for paths under the
// directory of the challenged URL, and otherwise reuse the realm credentials
// after a 401 challenge. This simulates those rules (no real browser).
func TestPrivateListenerOwnerChallengesAnyMethod(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	t.Setenv("GLADE_SERVER_PROXY_ORIGINS", "")
	const owner = "fixture-owner-credential"
	handler := GuardHTTPAuthorityWithOptions(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), "127.0.0.1:1789", AuthorityOptions{OwnerCapability: owner})

	var cachedDir string
	var realmCached bool
	do := func(method, target, site string) *httptest.ResponseRecorder {
		send := func(withAuth bool) *httptest.ResponseRecorder {
			req := httptest.NewRequest(method, "http://127.0.0.1:1789"+target, nil)
			req.Header.Set("Sec-Fetch-Site", site)
			if site == "same-origin" {
				req.Header.Set("Origin", "http://127.0.0.1:1789")
			}
			if withAuth {
				req.SetBasicAuth("glade", owner)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			return rec
		}
		preemptive := cachedDir != "" && strings.HasPrefix(target, cachedDir)
		rec := send(preemptive)
		if rec.Code == http.StatusUnauthorized && rec.Header().Get("WWW-Authenticate") != "" && realmCached {
			rec = send(true)
		}
		if rec.Code == http.StatusUnauthorized && rec.Header().Get("WWW-Authenticate") != "" && !realmCached {
			// The user supplied credentials at the prompt (credentialed URL).
			realmCached = true
			cachedDir = path.Dir(target) + "/"
			rec = send(true)
		}
		return rec
	}

	if rec := do(http.MethodGet, "/lwc/preview/app/index", "none"); rec.Code != http.StatusNoContent {
		t.Fatalf("navigation got %d", rec.Code)
	}
	// In-page POSTs and fetches outside the selected URL's directory.
	for _, target := range []string{"/lwc/api/save", "/services/data/v67.0/query", "/"} {
		if rec := do(http.MethodPost, target, "same-origin"); rec.Code != http.StatusNoContent {
			t.Fatalf("POST %s got %d, want 204", target, rec.Code)
		}
	}

	// A POST with no credentials is challenged, not forbidden.
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:1789/x", nil)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") == "" {
		t.Fatalf("unauthenticated POST got %d", rec.Code)
	}

	// Cross-site requests are never challenged and never succeed.
	for _, site := range []string{"cross-site", "same-site"} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			req := httptest.NewRequest(method, "http://127.0.0.1:1789/x", nil)
			req.Header.Set("Sec-Fetch-Site", site)
			req.Header.Set("Origin", "http://evil.example")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code == http.StatusNoContent || rec.Header().Get("WWW-Authenticate") != "" {
				t.Fatalf("%s %s got %d", site, method, rec.Code)
			}
		}
	}
}
