package gladecli

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func startTestOrgManagement(t *testing.T, handler http.Handler) (orgConfig, func()) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	const addr = "127.0.0.1:1789"
	owner, err := newListenerOwner(addr, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.close)
	key := orgListenerKey{project: t.TempDir(), alias: "preview"}
	name, err := key.recordName()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(filepath.Join(filepath.Dir(owner.file), name)) })
	cfg := orgConfig{Project: key.project, Alias: key.alias, Addr: addr, InstanceURL: "http://" + addr, ownerKey: &key}
	closeManagement, err := startOrgManagement(handler, key, owner, cfg.InstanceURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeManagement)
	return cfg, func() {
		closeManagement()
		owner.close()
	}
}

func TestOrgManagementUsesPinnedOwnerEnrollment(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "unrelated-fixture-capability")
	cfg, stop := startTestOrgManagement(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || r.Header.Get("X-Glade-Capability") != "" {
			t.Error("management handlers must see TLS but not the owner credential")
		}
		switch r.URL.Path {
		case "/services/oauth2/token":
			_, _ = io.WriteString(w, `{"access_token":"fixture-issued-token"}`)
		case "/services/oauth2/userinfo":
			_, _ = io.WriteString(w, gladeUserinfoFixture)
		default:
			t.Errorf("unexpected management route %s", r.URL.Path)
		}
	}))
	origin := cfg.InstanceURL
	cfg.InstanceURL = "http://127.0.0.1:1790"
	endpoint, err := orgEndpointForConfig(cfg)
	if err != nil || endpoint.origin != origin {
		t.Fatalf("managed endpoint did not retain its enrolled origin: %v", err)
	}
	if token, err := endpoint.requestToken(context.Background(), ""); err != nil || token != "fixture-issued-token" {
		t.Fatalf("managed token request failed: %v", err)
	}
	if status := checkOrgStatus(context.Background(), cfg); status.Status != "running" || status.InstanceURL != origin {
		t.Fatalf("managed status = %s (%s)", status.Status, status.Error)
	}
	if err := writeOrgConfig(cfg.Project, cfg); err != nil {
		t.Fatal(err)
	}
	sfConfig := filepath.Join(cfg.Project, "sf config")
	var printed bytes.Buffer
	if err := runOrgAuth(context.Background(), []string{cfg.Alias, "--project", cfg.Project, "--sf-config-dir", sfConfig, "--print"}, &printed, io.Discard); err != nil {
		t.Fatal(err)
	}
	want := shellCommand("glade", "org", "auth", cfg.Alias, "--project", cfg.Project, "--expect-instance-url", origin, "--sf-config-dir", sfConfig) + "\n"
	if printed.String() != want {
		t.Fatalf("managed auth command = %q, want %q", printed.String(), want)
	}
	untrusted := endpoint
	untrusted.transport = endpoint.transport.Clone()
	untrusted.transport.TLSClientConfig.RootCAs = x509.NewCertPool()
	if _, err := untrusted.requestToken(context.Background(), ""); err == nil {
		t.Fatal("management request must verify the live listener certificate")
	}

	stop()
	if _, err := orgEndpointForConfig(cfg); err == nil {
		t.Fatal("a stopped managed org must not consult the workspace destination")
	}
}

func TestOrgAuthPrintRejectsReenrolledOrigin(t *testing.T) {
	cfg, stop := startTestOrgManagement(t, http.NotFoundHandler())
	if err := writeOrgConfig(cfg.Project, cfg); err != nil {
		t.Fatal(err)
	}
	t.Chdir(cfg.Project)
	var printed bytes.Buffer
	if err := runOrgAuth(t.Context(), []string{cfg.Alias, "--print"}, &printed, io.Discard); err != nil {
		t.Fatal(err)
	}
	stop()

	const newAddr = "127.0.0.1:1790"
	owner, err := newListenerOwner(newAddr, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.close)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("stale command contacted the new listener at %s", r.URL.Path)
		_, _ = io.WriteString(w, `{"access_token":"fixture-issued-token"}`)
	})
	closeManagement, err := startOrgManagement(handler, *cfg.ownerKey, owner, "http://"+newAddr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeManagement)

	bin := t.TempDir()
	name, script := "sf", "#!/bin/sh\necho sf-invoked\n"
	if runtime.GOOS == "windows" {
		name, script = "sf.cmd", "@echo sf-invoked\r\n"
	}
	if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	// The fixture alias, relative project path and loopback URL need no shell quoting.
	command, ok := strings.CutPrefix(printed.String(), "glade org ")
	if !ok {
		t.Fatalf("unexpected printed command %q", printed.String())
	}
	var output bytes.Buffer
	err = runOrg(t.Context(), strings.Fields(command), &output, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "instance URL has changed") {
		t.Errorf("stale command returned %v, want changed instance URL", err)
	}
	if output.Len() != 0 {
		t.Errorf("stale command ran sf: %q", output.String())
	}
}

func TestOrgManagementNegotiatesHTTP2(t *testing.T) {
	cfg, _ := startTestOrgManagement(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || r.ProtoMajor != 2 || r.TLS.NegotiatedProtocol != "h2" {
			t.Errorf("management request used %s, want HTTP/2 over TLS", r.Proto)
		}
		switch r.URL.Path {
		case "/services/oauth2/token":
			_, _ = w.Write([]byte(`{"access_token":"fixture"}`))
		case "/services/oauth2/userinfo":
			_, _ = io.WriteString(w, gladeUserinfoFixture)
		default:
			http.NotFound(w, r)
		}
	}))
	if token, err := requestOrgAccessToken(t.Context(), cfg, ""); err != nil || token != "fixture" {
		t.Error("management token request failed")
	}
	if status := checkOrgStatus(t.Context(), cfg); status.Status != "running" {
		t.Error("management status request failed")
	}
}

func TestOrgCapabilityClientNegotiatesHTTP2(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	const addr = "127.0.0.1:1789"
	const origin = "http://" + addr
	owner, err := newListenerOwner(addr, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.close)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /services/oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || r.TLS.NegotiatedProtocol != "h2" || r.ProtoMajor != 2 {
			t.Errorf("capability request used %s, want HTTP/2 over TLS", r.Proto)
		}
		if r.Header.Get("X-Glade-Capability") != owner.options.OwnerCapability {
			t.Error("capability request did not carry the enrolled credential")
		}
		_, _ = io.WriteString(w, `{"access_token":"fixture"}`)
	})
	srv := httptest.NewUnstartedServer(mux)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)

	credential, err := json.Marshal(listenerCredential{
		Origin:     origin,
		Capability: owner.options.OwnerCapability,
		Management: &orgManagementAddress{
			Address:     srv.Listener.Addr().String(),
			Certificate: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(owner.file, credential, 0o600); err != nil {
		t.Fatal(err)
	}
	key := orgListenerKey{project: t.TempDir(), alias: "preview"}
	name, err := key.recordName()
	if err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(filepath.Dir(owner.file), name)
	if err := os.WriteFile(record, []byte(filepath.Base(owner.file)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(record) })

	cfg := orgConfig{InstanceURL: origin, ownerKey: &key}
	if token, err := requestOrgAccessToken(t.Context(), cfg, origin); err != nil || token != "fixture" {
		t.Errorf("management token request did not return the fixture response: %v", err)
	}
}
