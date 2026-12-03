package gladecli

import (
	"bytes"
	"context"
	"crypto/x509"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestOrgManagementUsesPinnedOwnerEnrollment(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GLADE_SERVER_CAPABILITY", "unrelated-fixture-capability")
	owner, err := newListenerOwner("127.0.0.1:1789", false)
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
	const origin = "http://127.0.0.1:1789"
	closeManagement, err := startOrgManagement(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || r.Header.Get("X-Glade-Capability") != "" {
			t.Error("management handlers must see TLS but not the owner credential")
		}
		switch r.URL.Path {
		case "/services/oauth2/token":
			_, _ = io.WriteString(w, `{"access_token":"fixture-issued-token"}`)
		case "/services/oauth2/userinfo":
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected management route %s", r.URL.Path)
		}
	}), key, owner, origin)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeManagement)
	cfg := orgConfig{InstanceURL: "http://127.0.0.1:1790", ownerKey: &key}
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
	cfg.Alias = key.alias
	if err := writeOrgConfig(key.project, cfg); err != nil {
		t.Fatal(err)
	}
	sfConfig := filepath.Join(key.project, "sf config")
	var printed bytes.Buffer
	if err := runOrgAuth(context.Background(), []string{key.alias, "--project", key.project, "--sf-config-dir", sfConfig, "--print"}, &printed); err != nil {
		t.Fatal(err)
	}
	want := shellCommand("glade", "org", "auth", key.alias, "--project", key.project, "--sf-config-dir", sfConfig) + "\n"
	if printed.String() != want {
		t.Fatalf("managed auth command = %q, want %q", printed.String(), want)
	}
	untrusted := endpoint
	untrusted.transport = endpoint.transport.Clone()
	untrusted.transport.TLSClientConfig.RootCAs = x509.NewCertPool()
	if _, err := untrusted.requestToken(context.Background(), ""); err == nil {
		t.Fatal("management request must verify the live listener certificate")
	}

	closeManagement()
	owner.close()
	if _, err := orgEndpointForConfig(cfg); err == nil {
		t.Fatal("a stopped managed org must not consult the workspace destination")
	}
}
