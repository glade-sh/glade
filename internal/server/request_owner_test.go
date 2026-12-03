package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPrivateListenerOwnerAuthentication(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "fixture-header-credential")
	t.Setenv("GLADE_SERVER_PROXY_ORIGINS", "")
	const owner = "fixture-owner-credential"
	handler := GuardHTTPAuthorityWithOptions(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-Glade-Capability") != "" {
			t.Error("listener credentials must not reach the request handler")
		}
		w.WriteHeader(http.StatusNoContent)
	}), "127.0.0.1:1789", AuthorityOptions{OwnerCapability: owner})
	for _, tc := range []struct {
		name   string
		header string
		basic  string
		want   int
	}{
		{name: "missing credential", want: http.StatusUnauthorized},
		{name: "owner challenge response", basic: owner, want: http.StatusNoContent},
		{name: "configured header", header: "fixture-header-credential", want: http.StatusNoContent},
		{name: "separate browser credential", basic: "fixture-header-credential", want: http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:1789/", nil)
			if tc.header != "" {
				req.Header.Set("X-Glade-Capability", tc.header)
			}
			if tc.basic != "" {
				req.SetBasicAuth("glade", tc.basic)
				req.Header.Set("Sec-Fetch-Site", "same-origin")
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
			if tc.want == http.StatusUnauthorized && rec.Header().Get("WWW-Authenticate") == "" {
				t.Fatal("missing owner authentication challenge")
			}
		})
	}
}
