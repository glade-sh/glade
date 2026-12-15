package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func ownerBasicHandler(owner string) http.Handler {
	return GuardHTTPAuthorityWithOptions(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), "127.0.0.1:1789", AuthorityOptions{OwnerCapability: owner})
}

func TestOwnerBasicRequiresBrowserMetadata(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	t.Setenv("GLADE_SERVER_PROXY_ORIGINS", "")
	const owner = "fixture-owner-credential"
	handler := ownerBasicHandler(owner)
	do := func(headers map[string]string) int {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:1789/lwc/api/x", nil)
		req.SetBasicAuth("glade", owner)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := do(map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}); code != http.StatusForbidden {
		t.Fatalf("cross-site with Basic got %d", code)
	}
	if code := do(map[string]string{"Sec-Fetch-Site": "cross-site"}); code != http.StatusForbidden {
		t.Fatalf("cross-site without Origin with Basic got %d", code)
	}
	if code := do(nil); code != http.StatusForbidden {
		t.Fatalf("Basic without origin metadata got %d", code)
	}
	if code := do(map[string]string{"Sec-Fetch-Site": "same-origin"}); code != http.StatusNoContent {
		t.Fatalf("same-origin with Basic got %d", code)
	}
	if code := do(map[string]string{"Origin": "http://127.0.0.1:1789"}); code != http.StatusNoContent {
		t.Fatalf("allowed Origin with Basic got %d", code)
	}
	t.Run("challenge", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:1789/lwc/api/x", nil)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		const want = `Basic realm="Glade local owner", charset="UTF-8"`
		if challenge := rec.Header().Get("WWW-Authenticate"); rec.Code != http.StatusUnauthorized || challenge != want {
			t.Fatalf("unauthenticated browser request got HTTP %d and challenge %q, want HTTP 401 and %q", rec.Code, challenge, want)
		}
	})
}
