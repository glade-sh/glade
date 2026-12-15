package gladecli

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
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

func TestOrgRedirectDoesNotForwardOtherCredentials(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	var hits int
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++ }))
	defer other.Close()
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer first.Close()
	withUserinfo, err := url.Parse(first.URL)
	if err != nil {
		t.Fatal(err)
	}
	withUserinfo.User = url.UserPassword("fixture", "fixture")
	status := checkOrgStatus(context.Background(), orgConfig{InstanceURL: withUserinfo.String()})
	if status.Status == "running" || hits != 0 {
		t.Fatalf("status followed redirect: %+v hits=%d", status, hits)
	}
	if _, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: first.URL, UserID: "u"}, ""); err == nil || hits != 0 {
		t.Fatalf("token request followed redirect: err=%v hits=%d", err, hits)
	}
}

func TestOrgTokenAndStatusFollowCredentialFreeCrossHostRedirect(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, header := range []string{"Authorization", "X-Glade-Capability", "X-Glade-User-Id", "Referer"} {
			if len(r.Header.Values(header)) != 0 {
				t.Errorf("redirect carried %s", header)
			}
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/services/oauth2/token":
			_, _ = w.Write([]byte(`{"access_token":"fixture"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/services/oauth2/userinfo":
			_, _ = io.WriteString(w, gladeUserinfoFixture)
		default:
			http.NotFound(w, r)
		}
	}))
	defer other.Close()
	target := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer first.Close()
	cfg := orgConfig{InstanceURL: first.URL}
	if token, err := requestOrgAccessToken(t.Context(), cfg, ""); err != nil || token != "fixture" {
		t.Error("token request did not succeed through the cross-host redirect")
	}
	if status := checkOrgStatus(t.Context(), cfg); status.Status != "running" {
		t.Error("status request did not succeed through the cross-host redirect")
	}
}

// gladeUserinfoFixture has the shape of the userinfo body a Glade server
// writes: profile is the identity URL <base>/id/<org id>/<user id>.
const gladeUserinfoFixture = `{"sub":"fixture-user","user_id":"fixture-user","organization_id":"fixture-org","profile":"http://127.0.0.1:1789/id/fixture-org/fixture-user"}`

func TestOrgStatusRequiresGladeUserinfoAfterRedirect(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	atLimit := gladeUserinfoFixture + strings.Repeat(" ", 64*1024-len(gladeUserinfoFixture))
	const identityPath = "/id/fixture-org/fixture-user"
	withProfile := func(profile string) string {
		return strings.Replace(gladeUserinfoFixture, "http://127.0.0.1:1789"+identityPath, profile, 1)
	}
	for _, tc := range []struct {
		name    string
		code    int
		body    string
		running bool
	}{
		{"no content", http.StatusNoContent, "", false},
		{"empty ok", http.StatusOK, "", false},
		{"html", http.StatusOK, "<!doctype html><title>other</title>", false},
		{"other json", http.StatusOK, `{"status":"ok"}`, false},
		{"foreign profile", http.StatusOK, `{"user_id":"fixture-user","organization_id":"fixture-org","profile":"https://example.invalid/fixture-user"}`, false},
		{"glade userinfo", http.StatusOK, gladeUserinfoFixture, true},
		{"unavailable", http.StatusServiceUnavailable, gladeUserinfoFixture, false},
		{"trailing garbage", http.StatusOK, gladeUserinfoFixture + " garbage", false},
		{"second document", http.StatusOK, gladeUserinfoFixture + "\n{}", false},
		{"at size limit", http.StatusOK, atLimit, true},
		{"above size limit", http.StatusOK, atLimit + " ", false},
		{"https identity", http.StatusOK, withProfile("https://example.invalid" + identityPath), true},
		{"plain text profile", http.StatusOK, withProfile("plain text" + identityPath), false},
		{"scheme relative profile", http.StatusOK, withProfile("//example.invalid" + identityPath), false},
		{"hostless profile", http.StatusOK, withProfile("http://" + identityPath), false},
		{"ftp profile", http.StatusOK, withProfile("ftp://example.invalid" + identityPath), false},
		{"identity in query", http.StatusOK, withProfile("https://example.invalid/?url=" + identityPath), false},
		{"wrong identity path", http.StatusOK, withProfile("https://example.invalid/other" + identityPath), false},
		{"identity with fragment", http.StatusOK, withProfile("https://example.invalid" + identityPath + "#"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.code)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer other.Close()
			target := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)
			first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, target+r.URL.Path, http.StatusTemporaryRedirect)
			}))
			defer first.Close()
			status := checkOrgStatus(t.Context(), orgConfig{InstanceURL: first.URL})
			if (status.Status == "running") != tc.running {
				t.Fatalf("status = %q (%s), want running=%v", status.Status, status.Error, tc.running)
			}
		})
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

func TestOrgTokenAndStatusFollowSameOriginRedirect(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/services/oauth2/token":
			http.Redirect(w, r, "/token", http.StatusTemporaryRedirect)
		case "/services/oauth2/userinfo":
			http.Redirect(w, r, "/status", http.StatusTemporaryRedirect)
		case "/token":
			if r.Method != http.MethodPost {
				t.Error("token redirect did not preserve POST")
			}
			_, _ = w.Write([]byte(`{"access_token":"fixture"}`))
		case "/status":
			_, _ = io.WriteString(w, gladeUserinfoFixture)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	cfg := orgConfig{InstanceURL: srv.URL}
	if token, err := requestOrgAccessToken(t.Context(), cfg, ""); err != nil || token != "fixture" {
		t.Error("token request did not succeed through the redirect")
	}
	if status := checkOrgStatus(t.Context(), cfg); status.Status != "running" {
		t.Error("status request did not succeed through the redirect")
	}
}

func TestCredentialFreeOrgRedirects(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	for _, location := range []string{"https://alias.example:9443/ready", "http://localhost:9876/ready", "https://canonical.example/ready"} {
		for _, status := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
			t.Run(location+"/"+http.StatusText(status), func(t *testing.T) {
				origin := "http://alias.example:8081"
				if strings.Contains(location, "localhost") {
					origin = "http://localhost:8081"
				}
				previous := http.DefaultTransport
				t.Cleanup(func() { http.DefaultTransport = previous })
				var post, get int
				http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
					rec := httptest.NewRecorder()
					if r.URL.Path != "/ready" {
						http.Redirect(rec, r, location, status)
						return rec.Result(), nil
					}
					if r.URL.String() != location || r.Header.Get("X-Glade-Capability") != "" {
						t.Error("unexpected redirect destination or credential")
					}
					switch r.Method {
					case http.MethodPost:
						post++
						if r.PostFormValue("grant_type") != "password" {
							t.Error("redirect lost POST body")
						}
						io.WriteString(rec, `{"access_token":"fixture"}`)
					case http.MethodGet:
						get++
						io.WriteString(rec, gladeUserinfoFixture)
					}
					return rec.Result(), nil
				})
				cfg := orgConfig{InstanceURL: origin}
				if token, err := requestOrgAccessToken(t.Context(), cfg, ""); err != nil || token != "fixture" || post != 1 {
					t.Error("token request did not replay its POST")
				}
				if status := checkOrgStatus(t.Context(), cfg); status.Status != "running" || get != 1 {
					t.Error("health request did not follow the alias")
				}
			})
		}
	}
}

func TestOrgRequestsKeepURLCredentialsOnOriginalOrigin(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	var hits int
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++ }))
	defer other.Close()
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer first.Close()
	origin, err := url.Parse(first.URL)
	if err != nil {
		t.Fatal(err)
	}
	origin.User = url.UserPassword("test", "example")
	status := checkOrgStatus(context.Background(), orgConfig{InstanceURL: origin.String()})
	if status.Status == "running" || hits != 0 {
		t.Fatalf("status followed redirect: %+v hits=%d", status, hits)
	}
	if _, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: origin.String(), UserID: "u"}, ""); err == nil || hits != 0 {
		t.Fatalf("token request followed redirect: err=%v hits=%d", err, hits)
	}
}
