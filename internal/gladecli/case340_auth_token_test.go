package gladecli

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/server"
)

func TestCase340OrgAuthRequestsIssuedToken(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	for _, tc := range []struct {
		status    int
		body      string
		wantError bool
	}{
		{http.StatusOK, `{"access_token":"issued-example"}`, false},
		{http.StatusForbidden, `{"error":"forbidden"}`, true},
		{http.StatusOK, `{}`, true},
	} {
		http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != "POST" || r.URL.Path != "/services/oauth2/token" || r.Header.Get("X-Glade-Client") != "1" || r.Header.Get("X-Glade-Capability") != "" || r.Header.Get("X-GLADE-User-Id") != "005000000000123" {
				t.Errorf("unexpected local token request: %s %s", r.Method, r.URL.Path)
			}
			return &http.Response{StatusCode: tc.status, Status: http.StatusText(tc.status), Header: make(http.Header), Body: io.NopCloser(strings.NewReader(tc.body)), Request: r}, nil
		})
		token, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: "http://127.0.0.1:1789", UserID: "005000000000123"}, "")
		if (err != nil) != tc.wantError {
			t.Fatalf("status %d: error %v", tc.status, err)
		}
		if !tc.wantError && token != "issued-example" {
			t.Fatalf("token = %q", token)
		}
	}
}

func TestManualOrgAuthRequestsIssuedToken(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "test-capability")
	for _, tc := range []struct {
		status    int
		body      string
		wantError bool
	}{
		{http.StatusOK, `{"access_token":"issued-example"}`, false},
		{http.StatusForbidden, `{"error":"forbidden"}`, true},
		{http.StatusOK, `{}`, true},
	} {
		listener := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" || r.URL.Path != "/services/oauth2/token" || r.Header.Get("X-Glade-Client") != "1" || r.Header.Get("X-Glade-Capability") != "test-capability" || r.Header.Get("X-GLADE-User-Id") != "005000000000123" {
				t.Errorf("unexpected local token request: %s %s", r.Method, r.URL.Path)
			}
			w.WriteHeader(tc.status)
			_, _ = io.WriteString(w, tc.body)
		}))
		t.Cleanup(listener.Close)
		t.Setenv("GLADE_SERVER_CAPABILITY_ADDR", listener.Listener.Addr().String())
		token, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: listener.URL, UserID: "005000000000123"}, "")
		if (err != nil) != tc.wantError {
			t.Fatalf("status %d: error %v", tc.status, err)
		}
		if !tc.wantError && token != "issued-example" {
			t.Fatalf("token = %q", token)
		}
	}
}

func TestOrgCapabilityRequiresTrustedOrigin(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "test-capability")
	t.Setenv("GLADE_SERVER_CAPABILITY_ADDR", "")
	if _, err := orgEndpointForConfig(orgConfig{InstanceURL: "http://127.0.0.1:1789"}); err == nil {
		t.Fatal("expected an independently configured capability address")
	}

	t.Setenv("GLADE_SERVER_CAPABILITY_ADDR", "[::1]:1789")
	endpoint, err := orgEndpointForConfig(orgConfig{InstanceURL: "http://[0:0:0:0:0:0:0:1]:1789/"})
	if err != nil || endpoint.origin != "http://[::1]:1789" || endpoint.managementOrigin != endpoint.origin || endpoint.capability != "test-capability" {
		t.Fatalf("could not resolve the authorized IPv6 origin: %v", err)
	}
	for _, origin := range []string{
		"http://[::1]:1790", "http://127.0.0.1:1789", "http://[::1]:1789/preview",
		"http://[::1]:1789?view=local", "http://[::1]:1789#preview", "https://[::1]:1789",
	} {
		if _, err := orgEndpointForConfig(orgConfig{InstanceURL: origin}); err == nil {
			t.Errorf("expected to reject origin %q", origin)
		}
	}
}

func TestOrgCapabilityUsesDirectNonRedirectingClient(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "test-capability")
	t.Setenv("GLADE_SERVER_CAPABILITY_ADDR", "127.0.0.1:1789")
	endpoint, err := orgEndpointForConfig(orgConfig{InstanceURL: "http://127.0.0.1:1789"})
	if err != nil {
		t.Fatal(err)
	}
	client := endpoint.client(time.Second)
	transport, ok := client.Transport.(*http.Transport)
	if !ok || transport.Proxy != nil {
		t.Fatal("capability client must connect directly")
	}
	if client.CheckRedirect == nil || client.CheckRedirect(nil, nil) != http.ErrUseLastResponse {
		t.Fatal("capability client must decline redirects")
	}
}

func TestManualOrgCapabilityAuthenticatesStatusAndLogin(t *testing.T) {
	const capability = "manual-fixture-capability"
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	t.Setenv("GLADE_SERVER_ALLOWED_HOSTS", "")
	listener := httptest.NewUnstartedServer(nil)
	addr := listener.Listener.Addr().String()
	t.Setenv("GLADE_SERVER_CAPABILITY_ADDR", addr)
	routes := http.NewServeMux()
	routes.HandleFunc("GET /services/oauth2/userinfo", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	routes.HandleFunc("POST /services/oauth2/token", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"access_token":"manual-issued-token"}`)
	})
	listener.Config.Handler = server.GuardHTTPAuthorityWithOptions(routes, addr, server.AuthorityOptions{OwnerCapability: capability})
	listener.Start()
	t.Cleanup(listener.Close)
	t.Setenv("GLADE_SERVER_CAPABILITY", capability)

	root := t.TempDir()
	const alias = "demo"
	cfg := orgConfig{Alias: alias, Project: root, Addr: addr, InstanceURL: listener.URL}
	if err := writeOrgConfig(root, cfg); err != nil {
		t.Fatal(err)
	}
	t.Run("print", func(t *testing.T) {
		var output bytes.Buffer
		if err := runOrgAuth(t.Context(), []string{alias, "--project", root, "--print"}, &output); err != nil {
			t.Fatal(err)
		}
		originArg := shellQuoteArg(listener.URL)
		if !strings.Contains(output.String(), "--expect-instance-url "+originArg+") && ") ||
			!strings.Contains(output.String(), "--instance-url "+originArg+" ") {
			t.Fatalf("printed login did not pin the token and sf to the selected origin: %s", output.String())
		}
	})
	t.Run("status", func(t *testing.T) {
		var output bytes.Buffer
		if err := runOrgStatus(t.Context(), []string{alias, "--project", root}, &output); err != nil {
			t.Fatal(err)
		}
		if output.String() != "demo  running\n" {
			t.Fatalf("manual org status = %q, want running", output.String())
		}
	})
	t.Run("auth", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("sf fixture uses a POSIX executable script")
		}
		bin := t.TempDir()
		if err := os.WriteFile(filepath.Join(bin, "sf"), []byte("#!/bin/sh\nprintf '%s\\n' \"$SF_ACCESS_TOKEN\" \"$4\" \"$5\"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		var output bytes.Buffer
		if err := runOrgAuth(t.Context(), []string{alias, "--project", root}, &output); err != nil {
			t.Fatal(err)
		}
		want := defaultOrgID + "!manual-issued-token\n--instance-url\n" + listener.URL + "\n"
		if output.String() != want {
			t.Fatal("sf did not receive the issued token for the trusted local URL")
		}
	})
}

func TestCase340OrgAuthPassesIssuedToken(t *testing.T) {
	root := t.TempDir()
	cfg := orgConfig{Alias: "demo", Project: root, InstanceURL: "http://127.0.0.1:1789", Addr: "127.0.0.1:1789", UserID: "005000000000123"}
	if err := writeOrgConfig(root, cfg); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "sf"), []byte("#!/bin/sh\nprintf '%s' \"$SF_ACCESS_TOKEN\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body := `{}`
		if r.URL.Path == "/services/oauth2/token" {
			body = `{"access_token":"issued-example"}`
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	out, err := os.CreateTemp(root, "sf-output-")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if err := runOrgAuth(context.Background(), []string{"demo", "--project", root}, out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != defaultOrgID+"!issued-example" {
		t.Fatal("sf did not receive the issued token")
	}
}

func TestCase340OrgAuthPrintUsesIssuedToken(t *testing.T) {
	root := t.TempDir()
	if err := writeOrgConfig(root, orgConfig{Alias: "demo", Project: root, InstanceURL: "http://127.0.0.1:1789"}); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runOrgAuth(context.Background(), []string{"demo", "--project", root, "--print"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `(token=$(glade org token `) || !strings.Contains(out.String(), `--expect-instance-url http://127.0.0.1:1789) && SF_ACCESS_TOKEN='`+defaultOrgID+`!'"$token" sf `) {
		t.Fatalf("printed command does not obtain an issued token: %s", out.String())
	}
}

func TestOrgTokenRejectsChangedInstanceURL(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	root := t.TempDir()
	if err := writeOrgConfig(root, orgConfig{Alias: "demo", Project: root, InstanceURL: "http://127.0.0.1:1790"}); err != nil {
		t.Fatal(err)
	}
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("a changed origin must be rejected before making a request")
		return nil, nil
	})
	var out bytes.Buffer
	err := runOrgToken(context.Background(), []string{"demo", "--project", root, "--expect-instance-url", "http://127.0.0.1:1789"}, &out)
	if err == nil || !strings.Contains(err.Error(), "instance URL has changed") || out.Len() != 0 {
		t.Fatalf("changed origin produced output or did not fail: %v", err)
	}
}

func TestCase340OrgTokenReturnsIssuedToken(t *testing.T) {
	root := t.TempDir()
	if err := writeOrgConfig(root, orgConfig{Alias: "demo", Project: root, InstanceURL: "http://127.0.0.1:1789", UserID: "005000000000123"}); err != nil {
		t.Fatal(err)
	}
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"access_token":"issued-example"}`)), Request: r}, nil
	})
	var out bytes.Buffer
	if err := runOrg(context.Background(), []string{"token", "demo", "--project", root}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if out.String() != "issued-example\n" {
		t.Fatal("token command did not return the issued credential")
	}
}
