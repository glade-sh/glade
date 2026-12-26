package scripts

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// installChannelRun runs site/install.sh against a fixture download host and
// reports which release manifest it asked for first. The fixture serves only
// index.json; every manifest is a 404, so the run ends in a download failure
// after the installer has chosen its version. The GitHub API is redirected to
// the same fixture so nothing leaves the machine.
func installChannelRun(t *testing.T, versions []map[string]string, env []string, args ...string) (out string, requests []string, err error) {
	t.Helper()
	index, merr := json.Marshal(map[string]any{"schemaVersion": 1, "channel": "stable", "latest": installChannelLatest, "versions": versions})
	if merr != nil {
		t.Fatal(merr)
	}
	var mu sync.Mutex
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.URL.Path)
		mu.Unlock()
		if r.URL.Path == "/index.json" {
			_, _ = w.Write(index)
			return
		}
		http.NotFound(w, r)
	}))
	defer fixture.Close()

	curl, lerr := exec.LookPath("curl")
	if lerr != nil {
		t.Fatal(lerr)
	}
	shim := t.TempDir()
	writeExecutable(t, filepath.Join(shim, "curl"), fmt.Sprintf(`#!/usr/bin/env python3
import os, sys
args = [a.replace("https://api.github.com", %q, 1) if a.startswith("https://api.github.com/") else a for a in sys.argv[1:]]
os.execv(%q, [%q, *args])
`, fixture.URL, curl, curl))

	home := t.TempDir()
	installer, _ := filepath.Abs(filepath.Join("..", "site", "install.sh"))
	cmd := exec.Command("sh", append([]string{installer}, args...)...)
	cmd.Env = append(os.Environ(),
		"PATH="+shim+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+home, "GLADE_INSTALL_DIR="+filepath.Join(home, "bin"), "GLADE_HOME="+filepath.Join(home, "share"),
		"GLADE_DOWNLOAD_BASE="+fixture.URL, "GLADE_VERSION=latest", "GLADE_CHANNEL=")
	cmd.Env = append(cmd.Env, env...)
	raw, err := cmd.CombinedOutput()
	mu.Lock()
	defer mu.Unlock()
	return string(raw), append([]string(nil), requests...), err
}

// installChannelLatest is the stable the fixture index reports as latest.
var installChannelLatest = "v1.2.3"

var installChannelVersions = []map[string]string{
	{"version": "v1.2.3", "channel": "stable"},
	{"version": "v1.2.2-preview.30", "channel": "preview"},
	{"version": "v1.2.4-preview.9", "channel": "preview"},
	{"version": "v1.2.4-preview.10", "channel": "preview"},
}

func firstManifest(requests []string) string {
	for _, path := range requests {
		if strings.HasSuffix(path, "/release-manifest.json") {
			return path
		}
	}
	return ""
}

func TestInstallerChannelSelection(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  []string
		args []string
		want string
	}{
		{"default install resolves latest", nil, nil, "/latest/release-manifest.json"},
		{"stable channel resolves latest", nil, []string{"--channel", "stable"}, "/latest/release-manifest.json"},
		{"preview channel picks the newest preview numerically", nil, []string{"--channel", "preview"}, "/v1.2.4-preview.10/release-manifest.json"},
		{"preview channel with equals form", nil, []string{"--channel=preview"}, "/v1.2.4-preview.10/release-manifest.json"},
		{"preview channel from the environment", []string{"GLADE_CHANNEL=preview"}, nil, "/v1.2.4-preview.10/release-manifest.json"},
		{"explicit preview version", nil, []string{"--version", "v1.2.4-preview.9"}, "/v1.2.4-preview.9/release-manifest.json"},
		{"explicit preview version from the environment", []string{"GLADE_VERSION=v1.2.2-preview.30"}, nil, "/v1.2.2-preview.30/release-manifest.json"},
		{"explicit stable version", nil, []string{"--version=v1.2.3"}, "/v1.2.3/release-manifest.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, requests, err := installChannelRun(t, installChannelVersions, tc.env, tc.args...)
			if err == nil {
				t.Fatalf("fixture has no archives; the installer cannot have succeeded\n%s", out)
			}
			if got := firstManifest(requests); got != tc.want {
				t.Fatalf("first manifest = %q, want %q\nrequests=%v\n%s", got, tc.want, requests, out)
			}
		})
	}
}

func TestInstallerPreviewChannelFollowsNewerStable(t *testing.T) {
	for _, tc := range []struct{ name, latest, want string }{
		{"stable at the preview's version wins", "v1.2.4", "/v1.2.4/release-manifest.json"},
		{"stable above the preview wins", "v1.3.0", "/v1.3.0/release-manifest.json"},
		{"older stable keeps the preview", "v1.2.3", "/v1.2.4-preview.10/release-manifest.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			installChannelLatest = tc.latest
			t.Cleanup(func() { installChannelLatest = "v1.2.3" })
			versions := append([]map[string]string{{"version": tc.latest, "channel": "stable"}}, installChannelVersions...)
			out, requests, _ := installChannelRun(t, versions, nil, "--channel", "preview")
			if got := firstManifest(requests); got != tc.want {
				t.Fatalf("first manifest = %q, want %q\n%s", got, tc.want, out)
			}
		})
	}
}

func TestInstallerChannelErrors(t *testing.T) {
	for _, tc := range []struct {
		name     string
		versions []map[string]string
		args     []string
		want     string
	}{
		{"preview with no previews", []map[string]string{{"version": "v1.2.3", "channel": "stable"}}, []string{"--channel", "preview"}, "no preview release"},
		{"channel and version together", installChannelVersions, []string{"--channel", "preview", "--version", "v1.2.4-preview.9"}, "cannot be combined"},
		{"unknown channel", installChannelVersions, []string{"--channel", "beta"}, "unknown channel"},
		{"unknown option", installChannelVersions, []string{"--nightly"}, "unknown option"},
		{"missing value", installChannelVersions, []string{"--channel"}, "needs a value"},
		{"a stable row mislabeled with a preview name is ignored", []map[string]string{{"version": "v1.2.4-preview.1", "channel": "stable"}}, []string{"--channel", "preview"}, "no preview release"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, requests, err := installChannelRun(t, tc.versions, nil, tc.args...)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Fatalf("want failure containing %q: %v\n%s", tc.want, err, out)
			}
			if firstManifest(requests) != "" {
				t.Fatalf("a refused install still requested a manifest: %v", requests)
			}
		})
	}
}

func TestInstallerHelpNamesChannels(t *testing.T) {
	out, _, err := installChannelRun(t, nil, nil, "--help")
	if err != nil || !strings.Contains(out, "--channel preview") || !strings.Contains(out, "latest stable release") {
		t.Fatalf("help: %v\n%s", err, out)
	}
}

func TestUpdateInstallerStaysInSyncWithSite(t *testing.T) {
	site := string(mustReadFile(t, filepath.Join("..", "site", "install.sh")))
	embedded := string(mustReadFile(t, filepath.Join("..", "internal", "gladecli", "update_installer.sh")))
	if !strings.HasSuffix(embedded, strings.TrimPrefix(site, "#!/usr/bin/env sh\n")) || !strings.Contains(embedded, "--channel preview") {
		t.Fatal("internal/gladecli/update_installer.sh is not generated from site/install.sh; run scripts/sync-update-installer.sh")
	}
}
