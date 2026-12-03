package gladecli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOrgCapabilityEndpointAllowed(t *testing.T) {
	for _, tc := range []struct {
		url  string
		want bool
	}{
		{"http://127.0.0.1:8080", true},
		{"http://127.1.2.3:8080", true},
		{"https://localhost:8443", true},
		{"http://LOCALHOST:1", true},
		{"http://[::1]:8080", true},
		{"http://localhost.evil.com", false},
		{"http://127.0.0.1.evil.com", false},
		{"http://[::1]@evil.com", false},
		{"http://127.0.0.1@evil.com", false},
		{"http://user:pw@127.0.0.1:8080", false},
		{"http://127.0.0.1:8080/#frag", false},
		{"ftp://127.0.0.1", false},
		{"file:///etc/passwd", false},
		{"//127.0.0.1", false},
		{"127.0.0.1:8080", false},
		{"https://example.com", false},
		{"http://10.0.0.1", false},
		{"", false},
	} {
		if got := orgCapabilityEndpointAllowed(tc.url); got != tc.want {
			t.Errorf("orgCapabilityEndpointAllowed(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}

func TestOrgTokenRefusesCapabilityToRemoteURL(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "secret-cap")
	for _, u := range []string{"http://localhost.evil.com:9", "http://127.0.0.1.evil.com:9", "http://[::1]@evil.com:9", "ftp://127.0.0.1"} {
		_, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: u, UserID: "u"})
		// Malformed URLs fail request construction; the rest hit the capability refusal.
		if err == nil || (!strings.Contains(err.Error(), "refusing to send GLADE_SERVER_CAPABILITY") && !strings.Contains(err.Error(), "invalid userinfo")) {
			t.Errorf("%q: err = %v, want refusal", u, err)
		}
	}
}

func TestOrgTokenDoesNotForwardCapabilityOnRedirect(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "secret-cap")
	var leaked bool
	var hits int
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.Header.Get("X-Glade-Capability") != "" {
			leaked = true
		}
		w.Write([]byte(`{"access_token":"stolen"}`))
	}))
	defer other.Close()
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/token") && r.Header.Get("X-Glade-Capability") != "secret-cap" {
			t.Errorf("loopback server did not receive capability")
		}
		http.Redirect(w, r, other.URL+"/services/oauth2/token", http.StatusTemporaryRedirect)
	}))
	defer first.Close()
	_, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: first.URL, UserID: "u"})
	if err == nil {
		t.Fatal("redirected token request succeeded")
	}
	if hits != 0 || leaked {
		t.Fatalf("redirect target was contacted (hits=%d, leaked=%v)", hits, leaked)
	}
	status := checkOrgStatus(context.Background(), orgConfig{InstanceURL: first.URL})
	if status.Status == "running" || hits != 0 {
		t.Fatalf("status followed redirect: %+v hits=%d", status, hits)
	}
}

func TestOrgTokenSendsCapabilityToLoopback(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "secret-cap")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/token") && r.Header.Get("X-Glade-Capability") != "secret-cap" {
			http.Error(w, "no cap", http.StatusForbidden)
			return
		}
		w.Write([]byte(`{"access_token":"tok"}`))
	}))
	defer srv.Close()
	tok, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: srv.URL, UserID: "u"})
	if err != nil || tok != "tok" {
		t.Fatalf("token %q err %v", tok, err)
	}
}
