package scripts

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstallSmokeDisallowsGitHubFallback(t *testing.T) {
	installer, err := os.ReadFile("../site/install.sh")
	if err != nil {
		t.Fatal(err)
	}
	script, dist := installSmokeFixture(t, string(installer), `{"version":"v0.0.0-smoke"}`)
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request to GitHub fixture: %s", r.URL.Path)
		http.NotFound(w, r)
	}))
	defer fixture.Close()

	curl, err := exec.LookPath("curl")
	if err != nil {
		t.Fatal(err)
	}
	shim := t.TempDir()
	writeExecutable(t, filepath.Join(shim, "curl"), fmt.Sprintf(`#!/usr/bin/env python3
import os, subprocess, sys
curl = %q
args = [arg.replace("https://api.github.com", %q, 1)
        if arg.startswith("https://api.github.com/") else arg for arg in sys.argv[1:]]
# Preserve the transfer and its exit code even on curl builds with different
# wording for protocol errors. The offline diagnostic belongs to the smoke.
if any(arg.startswith(%q) for arg in args):
    sys.exit(subprocess.run([curl, *args], stderr=subprocess.DEVNULL).returncode)
os.execv(curl, [curl, *args])
`, curl, fixture.URL, fixture.URL))

	cmd := exec.Command(script, dist)
	cmd.Env = append(os.Environ(), "PATH="+shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "disabled") || strings.Contains(string(out), "glade installed to") {
		t.Fatalf("expected missing local archive to fail with network disabled: %v\n%s", err, out)
	}
}

func TestInstallSmokeChecksVersionForBothManifestShapes(t *testing.T) {
	for _, tt := range []struct {
		name         string
		verification string
		want         string
	}{
		{"single platform", `{"versionOutput":"glade v0.0.0-smoke"}`, "fixture reached playground"},
		{"assembled release", `[{"versionOutput":"glade v0.0.0-smoke"},{"versionOutput":"glade v0.0.0-smoke"}]`, "fixture reached playground"},
		{"mismatched version", `[{"versionOutput":"glade v0.0.0-smoke"},{"versionOutput":"glade v0.0.0-other"}]`, "installed version does not match"},
		{"empty verification", `[]`, "installed version does not match"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			script, dist := installSmokeFixture(t, `#!/bin/sh
set -eu
mkdir -p "$HOME/.local/bin" "$HOME/.local/share/glade/editor"
cat > "$HOME/.local/bin/glade" <<'BIN'
#!/bin/sh
case "$1" in
  version) echo "glade v0.0.0-smoke" ;;
  toolchain) exit 0 ;;
  playground) echo "fixture reached playground"; exit 9 ;;
  *) exit 2 ;;
esac
BIN
printf fixture > "$HOME/.local/share/glade/editor/vscode-glade.vsix"
install -m 755 "$HOME/.local/bin/glade" "$HOME/.local/bin/glade-fixture"
mv "$HOME/.local/bin/glade-fixture" "$HOME/.local/bin/glade"
`, `{"version":"v0.0.0-smoke","verification":`+tt.verification+`}`)
			out, err := exec.Command(script, dist).CombinedOutput()
			if err == nil || !strings.Contains(string(out), tt.want) {
				t.Fatalf("expected %q: %v\n%s", tt.want, err, out)
			}
		})
	}
}

func installSmokeFixture(t *testing.T, installer, manifest string) (script, dist string) {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("install smoke supports Linux and macOS")
	}
	root := t.TempDir()
	dist = filepath.Join(root, "dist")
	for _, dir := range []string{"scripts", "site", "dist/latest"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script = filepath.Join(root, "scripts", "smoke-install.sh")
	contents, err := os.ReadFile("smoke-install.sh")
	if err != nil {
		t.Fatal(err)
	}
	writeExecutable(t, script, string(contents))
	writeExecutable(t, filepath.Join(root, "site", "install.sh"), installer)
	for _, path := range []string{"release-manifest.json", "latest/release-manifest.json"} {
		if err := os.WriteFile(filepath.Join(dist, path), []byte(manifest), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return script, dist
}
