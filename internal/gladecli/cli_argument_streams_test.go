package gladecli

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Path-valued flags take the next argument literally, as they did before
// usage errors gained their own exit code. A path may start with a dash.
func TestPathFlagsAcceptDashPrefixedValues(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helpers use sh")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GLADE_HOME", filepath.Join(dir, "glade-home"))
	t.Setenv("HOME", filepath.Join(dir, "home"))

	t.Run("plugins link --exec", func(t *testing.T) {
		script := "#!/bin/sh\nif [ \"$1\" = manifest ]; then printf '%s' '{\"apiVersion\":\"glade.plugin.v1\",\"name\":\"dashed\",\"version\":\"0.1.0\",\"commands\":[{\"path\":[\"dashed\"],\"summary\":\"Dashed.\"}]}'; exit 0; fi\n"
		writeExecutable(t, filepath.Join(dir, "--fixture"), script)
		config := testPluginsCommandConfig(t)
		var stdout, stderr bytes.Buffer
		if err := runPluginsWithConfig(context.Background(), []string{"link", "--exec", "--fixture"}, &stdout, &stderr, config); err != nil {
			t.Fatalf("link a plugin named --fixture: %v (exit %d)", err, cliExitCode(err))
		}
	})

	t.Run("editor install --vsix", func(t *testing.T) {
		writeTestFile(t, filepath.Join(dir, "-ext.vsix"), "vsix")
		var installed []string
		deps, _ := testEditorCommandDeps(t, editorCommandDeps{
			lookPath: func(string) (string, error) { return "/usr/local/bin/code", nil },
			run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
				installed = args
				return nil, nil
			},
		})
		if err := runEditorWithCommandDeps(context.Background(), []string{"install", "vscode", "--vsix", "-ext.vsix"}, io.Discard, deps); err != nil {
			t.Fatalf("install a VSIX named -ext.vsix: %v (exit %d)", err, cliExitCode(err))
		}
		if len(installed) < 2 || filepath.Base(installed[1]) != "-ext.vsix" {
			t.Fatalf("editor received %q", installed)
		}
	})

	t.Run("toolchain install --from", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"toolchain", "install", "--from", "-missing"}, &stdout, &stderr)
		if code == 0 || code == 2 || strings.Contains(stderr.String(), "requires a path") {
			t.Fatalf("exit=%d, want the install failure for path -missing; stderr=%s", code, &stderr)
		}
	})
}

// A value that names a choice or an operand cannot be a flag.
func TestFlagTokensAreNotNameValues(t *testing.T) {
	t.Run("editor doctor --editor", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"editor", "doctor", "vscode", "--editor", "--json"}, &stdout, &stderr)
		if code != 2 || !strings.Contains(stderr.String(), "--editor requires a value") {
			t.Fatalf("exit=%d, want 2; stdout=%s stderr=%s", code, &stdout, &stderr)
		}
	})

	t.Run("org create alias", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  packageDirs: [force-app]\n")
		t.Chdir(root)
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"--json", "org", "create"}, &stdout, &stderr)
		if code != 2 {
			t.Fatalf("exit=%d, want 2; stdout=%s stderr=%s", code, &stdout, &stderr)
		}
		requireJSONDiagnostic(t, requireCommandJSON(t, stdout.Bytes(), "org", 2), "usage: glade org create <alias>")
		if cfg, err := readOrgConfig(root, "--json"); err == nil {
			t.Fatalf("created org state for alias --json: %+v", cfg)
		}
	})
}

// Child process diagnostics go to stderr, so JSON mode keeps them.
func TestJSONKeepsChildProcessDiagnosticsOnStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helpers use sh")
	}
	t.Run("editor install", func(t *testing.T) {
		dir := t.TempDir()
		bin := filepath.Join(dir, "bin")
		writeExecutable(t, filepath.Join(bin, "code"), "#!/bin/sh\necho 'editor shim refused the extension' >&2\nexit 3\n")
		vsix := filepath.Join(dir, "glade.vsix")
		writeTestFile(t, vsix, "vsix")
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"editor", "install", "vscode", "--vsix", vsix, "--json"}, &stdout, &stderr)
		if code == 0 || !strings.Contains(stderr.String(), "editor shim refused the extension") {
			t.Fatalf("exit=%d; stdout=%s stderr=%s", code, &stdout, &stderr)
		}
		requireJSONDiagnostic(t, requireCommandJSON(t, stdout.Bytes(), "editor", code), "editor shim refused the extension")
	})

	t.Run("org auth", func(t *testing.T) {
		root := t.TempDir()
		if err := writeOrgConfig(root, orgConfig{Alias: "demo", Project: root, InstanceURL: "http://127.0.0.1:1789", Addr: "127.0.0.1:1789", UserID: "005000000000123"}); err != nil {
			t.Fatal(err)
		}
		bin := t.TempDir()
		writeExecutable(t, filepath.Join(bin, "sf"), "#!/bin/sh\necho 'sf login was rejected' >&2\nexit 1\n")
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		previous := http.DefaultTransport
		t.Cleanup(func() { http.DefaultTransport = previous })
		http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			body := `{}`
			if r.URL.Path == "/services/oauth2/userinfo" {
				body = gladeUserinfoFixture
			}
			if r.URL.Path == "/services/oauth2/token" {
				body = `{"access_token":"issued-example"}`
			}
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
		})
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"org", "auth", "demo", "--project", root, "--json"}, &stdout, &stderr)
		if code == 0 || !strings.Contains(stderr.String(), "sf login was rejected") {
			t.Fatalf("exit=%d; stdout=%s stderr=%s", code, &stdout, &stderr)
		}
		requireCommandJSON(t, stdout.Bytes(), "org", code)
	})
}

func TestInvalidOptionCombinationsAreUsageErrors(t *testing.T) {
	t.Run("refactor rename --dry-run --write", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"refactor", "rename", "--project", t.TempDir(), "--symbol", "A", "--to", "B", "--dry-run", "--write"}, &stdout, &stderr)
		if code != 2 {
			t.Fatalf("exit=%d, want 2; stderr=%s", code, &stderr)
		}
	})

	t.Run("implicit shard count", func(t *testing.T) {
		root := t.TempDir()
		writeReadOnlyProbeProject(t, root)
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"test", "--project", root, "--no-progress", "--parallelism", "2000", "--write-class-shards", filepath.Join(root, "shards")}, &stdout, &stderr)
		if code != 2 || !strings.Contains(stderr.String(), "shard count cannot exceed") {
			t.Fatalf("exit=%d, want 2; stderr=%s", code, &stderr)
		}
	})

	t.Run("shared artifact destination", func(t *testing.T) {
		root := t.TempDir()
		writeReadOnlyProbeProject(t, root)
		path := filepath.Join(t.TempDir(), "report.json")
		exit, diagnostic := runArtifactProbe(t, root, "--cpu-risk-json", path, "--junit", path)
		if exit != 2 || !strings.Contains(diagnostic, "must use different paths") {
			t.Fatalf("exit=%d, want 2; %s", exit, diagnostic)
		}
	})
}

// Warnings are human diagnostics, so they go to stderr in every mode.
func TestWarningsGoToStderr(t *testing.T) {
	t.Run("config validate --json", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  packageDirs: [force-app]\n")
		writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"settings":`)
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"config", "validate", "--project", root, "--json"}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit=%d stderr=%s", code, &stderr)
		}
		requireCommandJSON(t, stdout.Bytes(), "config", 0)
		if strings.Contains(stdout.String(), "warning:") || !strings.Contains(stderr.String(), "cannot read scratch definition") {
			t.Fatalf("stdout=%s stderr=%s", &stdout, &stderr)
		}
	})

	t.Run("playground --once --public --json", func(t *testing.T) {
		t.Setenv("GLADE_SERVER_PUBLIC", "1")
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"playground", "--public", "--once", "--no-open", "--data-root", t.TempDir(), "--json"}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit=%d stderr=%s", code, &stderr)
		}
		requireCommandJSON(t, stdout.Bytes(), "playground", 0)
		if strings.Contains(stdout.String(), "WARNING") || !strings.Contains(stderr.String(), "network-reachable") {
			t.Fatalf("stdout=%s stderr=%s", &stdout, &stderr)
		}
	})
}

func writeExecutable(t *testing.T, path, script string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}
