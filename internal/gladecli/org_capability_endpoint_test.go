package gladecli

import (
	"context"
	"net"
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
		_, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: u, UserID: "u"}, "")
		// Malformed URLs fail request construction; the rest hit the capability refusal.
		if err == nil || (!strings.Contains(err.Error(), "refusing to send GLADE_SERVER_CAPABILITY") && !strings.Contains(err.Error(), "invalid userinfo")) {
			t.Errorf("%q: err = %v, want refusal", u, err)
		}
	}
}

func TestOrgTokenDoesNotForwardCapabilityOnRedirect(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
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
	cfg, _ := startTestOrgManagement(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil {
			t.Error("expected an authenticated TLS request")
		}
		http.Redirect(w, r, other.URL+"/services/oauth2/token", http.StatusTemporaryRedirect)
	}))
	_, err := requestOrgAccessToken(context.Background(), cfg, "")
	if err == nil || !strings.Contains(err.Error(), "HTTP 307") {
		t.Fatalf("token request to selected listener: got %v, want HTTP 307", err)
	}
	if hits != 0 || leaked {
		t.Fatalf("redirect target was contacted (hits=%d, leaked=%v)", hits, leaked)
	}
	status := checkOrgStatus(context.Background(), cfg)
	if status.Status == "running" || status.Error != "307 Temporary Redirect" || hits != 0 {
		t.Fatalf("status followed redirect: %+v hits=%d", status, hits)
	}
}

func TestOrgCapabilityRefusesReplacementListener(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GLADE_SERVER_CAPABILITY", "secret-cap")
	selected := httptest.NewServer(http.NotFoundHandler())
	addr := selected.Listener.Addr().String()
	t.Setenv("GLADE_SERVER_CAPABILITY_ADDR", addr)
	cfg := orgConfig{InstanceURL: selected.URL, ownerKey: &orgListenerKey{project: t.TempDir(), alias: "demo"}}
	selected.Close()

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	handler := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Glade-Capability") != "" {
			t.Error("replacement listener received a capability")
		}
		t.Error("org command contacted the replacement listener")
	})
	replacement := &httptest.Server{Listener: listener, Config: &http.Server{Handler: handler}}
	replacement.Start()
	defer replacement.Close()

	if token, err := requestOrgAccessToken(t.Context(), cfg, selected.URL); err == nil || !strings.Contains(err.Error(), "glade org start") || token != "" {
		t.Fatalf("expected token refusal requiring owner enrollment, got %v", err)
	}
	if status := checkOrgStatus(t.Context(), cfg); status.Status != "stopped" || !strings.Contains(status.Error, "glade org start") {
		t.Fatalf("expected stopped status requiring owner enrollment, got %+v", status)
	}
}

func TestOrgTokenDoesNotSendEnvCapabilityToUnenrolledLoopback(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "secret-cap")
	t.Setenv("GLADE_SERVER_CAPABILITY_ADDR", "")
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write([]byte(`{"access_token":"tok"}`))
	}))
	defer srv.Close()
	tok, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: srv.URL, UserID: "u"}, "")
	if err == nil || !strings.Contains(err.Error(), "glade org start") || !strings.Contains(err.Error(), "GLADE_SERVER_CAPABILITY_ADDR") || tok != "" || hits != 0 {
		t.Fatalf("token %q err %v hits %d, want owner-enrollment refusal without contact", tok, err, hits)
	}
}

func TestOrgTokenDoesNotSendEnvCapabilityToUnselectedLoopback(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "secret-cap")
	t.Setenv("GLADE_SERVER_CAPABILITY_ADDR", "[::1]:1789")
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write([]byte(`{"access_token":"tok"}`))
	}))
	defer srv.Close()
	tok, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: srv.URL, UserID: "u"}, "")
	if err == nil || !strings.Contains(err.Error(), "GLADE_SERVER_CAPABILITY_ADDR") || tok != "" || hits != 0 {
		t.Fatalf("token %q err %v hits %d, want refusal without contact", tok, err, hits)
	}
}

func TestOrgStatusDoesNotFollowRedirectWithoutCapability(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	var hits int
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++ }))
	defer other.Close()
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer first.Close()
	status := checkOrgStatus(context.Background(), orgConfig{InstanceURL: first.URL})
	if status.Status == "running" || hits != 0 {
		t.Fatalf("status followed redirect: %+v hits=%d", status, hits)
	}
	if _, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: first.URL, UserID: "u"}, ""); err == nil || hits != 0 {
		t.Fatalf("token request followed redirect: err=%v hits=%d", err, hits)
	}
}

func TestOrgEndpointCapabilityGateAppliesToManagedEndpoint(t *testing.T) {
	for _, tc := range []struct {
		e    orgEndpoint
		want bool
	}{
		{orgEndpoint{capability: "c", managementOrigin: "https://127.0.0.1:4443"}, true},
		{orgEndpoint{capability: "c", managementOrigin: "https://[::1]:4443"}, true},
		{orgEndpoint{capability: "c", managementOrigin: "https://example.com:4443"}, false},
		{orgEndpoint{capability: "c", origin: "http://10.0.0.1:8080"}, false},
	} {
		if got := tc.e.requireCapabilityEndpoint() == nil; got != tc.want {
			t.Errorf("requireCapabilityEndpoint(%+v) allowed=%v, want %v", tc.e, got, tc.want)
		}
	}
}
