package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/packageartifact"
)

// The output mode of each case below comes from the command's own flag
// parse: a token it reads as a flag value or an operand selects nothing.

func TestCommandJSONUsageErrorKeepsLiteralFlagValues(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("GLADE_HOME", filepath.Join(root, "home"))
	configPath := filepath.Join(root, "glade.yml")
	writeTestFile(t, configPath, "preserve this file")
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"debug log", []string{"debug", "profile", "--log", "--json", "--format", "invalid"}},
		{"toolchain from", []string{"toolchain", "install", "--from", "--json", root}},
		{"editor vsix", []string{"editor", "install", "vscode", "--vsix", "--json", configPath}},
		{"plugins exec", []string{"plugins", "link", "--exec", "--json", configPath}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(t.Context(), tc.args, &stdout, &stderr)
			if code != 2 || stdout.Len() != 0 || stderr.Len() == 0 {
				t.Fatalf("exit=%d, want a text usage error; stdout=%s stderr=%s", code, &stdout, &stderr)
			}
		})
	}
}

func TestDataWeaveToolchainEngineFlagPreservesJSONOnMissingValue(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(t.Context(), []string{"toolchain", "install", "dataweave", "--engine-from", "--json"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit=%d, want 2; stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	requireJSONDiagnostic(t, requireCommandJSON(t, stdout.Bytes(), "toolchain", code), "--engine-from requires a value")
}

func TestCommandJSONCanceledExecReportsJSON(t *testing.T) {
	t.Chdir(t.TempDir())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stdout, stderr bytes.Buffer
	code := Run(ctx, []string{"exec", "--json", "System.debug('x');"}, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("canceled exec exit=0 stdout=%s stderr=%s", &stdout, &stderr)
	}
	requireCommandJSON(t, stdout.Bytes(), "exec", code)
}

func TestCommandJSONLeadingOptionAppliesCommandChecks(t *testing.T) {
	t.Run("dap", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if code := Run(t.Context(), []string{"--json", "dap"}, &stdout, &stderr); code != 2 {
			t.Fatalf("exit=%d, want 2; stdout=%s stderr=%s", code, &stdout, &stderr)
		}
		requireJSONDiagnostic(t, requireCommandJSON(t, stdout.Bytes(), "dap", 2), "cannot be combined with --json")
	})
	t.Run("check output aliases stdout", func(t *testing.T) {
		root := t.TempDir()
		writeServeTestProject(t, root)
		path := filepath.Join(t.TempDir(), "stdout.json")
		stdout, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		var stderr bytes.Buffer
		code := Run(t.Context(), []string{"--json", "check", "--project", root, "--output", path}, stdout, &stderr)
		if err := stdout.Close(); err != nil {
			t.Fatal(err)
		}
		output, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if code != 0 {
			t.Fatalf("exit=%d stdout=%s stderr=%s", code, output, &stderr)
		}
		requireCommandJSON(t, output, "check", 0)
	})
}

func TestCommandJSONAfterSeparatorKeepsDAPStdout(t *testing.T) {
	t.Chdir(t.TempDir())
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestCommandJSONStdoutPipeHelper$", "--",
		"exec", "--debug", "--", "System.debug('x'); //", "--json")
	cmd.Env = append(os.Environ(), "GLADE_TEST_JSON_STDOUT_PIPE=1")
	cmd.Stdin = strings.NewReader("")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("exit=%v stdout=%s stderr=%s", err, output, &stderr)
	}
	// The adapter serves stdin, which is empty, so it answers nothing.
	if len(output) != 0 {
		t.Fatalf("debug adapter wrote without a request: %s", output)
	}
}

func TestPluginsSearchOperandAfterSeparator(t *testing.T) {
	var fetches atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetches.Add(1)
		_, _ = w.Write([]byte(`{"version":1,"plugins":[]}`))
	}))
	defer server.Close()
	config := testPluginsCommandConfig(t)
	config.registryURL = server.URL
	var stdout, stderr bytes.Buffer
	err := runPluginsWithConfig(t.Context(), []string{"search", "--", "--json"}, &stdout, &stderr, config)
	if err == nil || cliExitCode(err) != 2 || fetches.Load() != 0 {
		t.Fatalf("err=%v fetches=%d stdout=%s stderr=%s", err, fetches.Load(), &stdout, &stderr)
	}
}

func TestCommandJSONPackageArtifactAliasingStdout(t *testing.T) {
	root := t.TempDir()
	writeServeTestProject(t, root)
	artifact := filepath.Join(t.TempDir(), "artifact.json")
	stdout, err := os.Create(artifact)
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	code := Run(t.Context(), []string{"package", "build", "--project", root, "--namespace", "pkg", "--version", "1.0", "--json", "--output", artifact}, stdout, &stderr)
	if err := stdout.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := os.ReadFile(artifact)
	if err != nil {
		t.Fatal(err)
	}
	if code != 2 {
		t.Fatalf("exit=%d, want 2; stdout=%s stderr=%s", code, output, &stderr)
	}
	requireJSONDiagnostic(t, requireCommandJSON(t, output, "package", 2), "--output cannot write to stdout with --json")

	// Distinct destinations still build an artifact that package info reads.
	other := filepath.Join(t.TempDir(), "artifact.json")
	var buf bytes.Buffer
	if code := Run(t.Context(), []string{"package", "build", "--project", root, "--namespace", "pkg", "--version", "1.0", "--json", "--output", other}, &buf, &stderr); code != 0 {
		t.Fatalf("exit=%d stdout=%s stderr=%s", code, &buf, &stderr)
	}
	if _, err := packageartifact.ReadJSON(other); err != nil {
		t.Fatal(err)
	}
}

func TestCommandJSONHelpRejectsValue(t *testing.T) {
	for _, args := range [][]string{{"help", "--json=true"}, {"--json=true", "help"}} {
		var stdout, stderr bytes.Buffer
		if code := Run(t.Context(), args, &stdout, &stderr); code != 2 {
			t.Fatalf("args=%v exit=%d, want 2; stdout=%s stderr=%s", args, code, &stdout, &stderr)
		}
		requireJSONDiagnostic(t, requireCommandJSON(t, stdout.Bytes(), "help", 2), "--json does not take a value")
	}
}

// runCommandWithFileStdout runs args with stdout redirected to path, as a
// shell redirection does, and returns what the file holds afterwards.
func runCommandWithFileStdout(t *testing.T, args []string, path string) (int, []byte, string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	stdout, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	code := Run(t.Context(), args, stdout, &stderr)
	if err := stdout.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return code, output, stderr.String()
}

func TestCommandJSONRejectedLineKeepsOrgAlias(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Run("alias spelled as the option", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := Run(t.Context(), []string{"org", "status", "--json", "--bogus"}, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), `unknown flag "--bogus"`) {
			t.Fatalf("exit=%d, want a text usage error; stdout=%s stderr=%s", code, &stdout, &stderr)
		}
	})
	t.Run("alias spelled as the separator", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := Run(t.Context(), []string{"org", "start", "--", "--json"}, &stdout, &stderr)
		if code != 2 {
			t.Fatalf("exit=%d, want 2; stdout=%s stderr=%s", code, &stdout, &stderr)
		}
		requireJSONDiagnostic(t, requireCommandJSON(t, stdout.Bytes(), "org", 2), "org start cannot be combined with --json")
	})
}

func TestCommandJSONCanceledLineKeepsLiteralFlagValue(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	vsix := filepath.Join(root, "glade.vsix")
	writeTestFile(t, vsix, "vsix")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stdout, stderr bytes.Buffer
	code := Run(ctx, []string{"editor", "install", "vscode", "--vsix", "--json", vsix}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("exit=%d, want a text error; stdout=%s stderr=%s", code, &stdout, &stderr)
	}
}

func TestCommandJSONHelpKeepsLiteralFlagValue(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(t.Context(), []string{"editor", "install", "vscode", "--vsix", "--json", "--help"}, &stdout, &stderr)
	if code != 0 || !strings.HasPrefix(stdout.String(), "glade editor") {
		t.Fatalf("exit=%d, want text help; stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	stdout.Reset()
	if code := Run(t.Context(), []string{"editor", "install", "vscode", "--json", "--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	requireCommandJSON(t, stdout.Bytes(), "editor", 0)
}

// Commands that fail at runtime still honor the JSON option. After "--" the
// token is a literal argument and cannot select JSON output.
func TestCommandJSONRuntimeErrorsReadTrailingOption(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GLADE_HOME", t.TempDir())
	for _, tc := range []struct {
		args            []string
		command         string
		literalExitCode int
		statusJSON      bool
	}{
		{[]string{"toolchain", "install", "dataweave", "--json"}, "toolchain", 2, false},
		{[]string{"toolchain", "status", "dataweave", "-j"}, "toolchain", 2, true},
		{[]string{"inspect", "performance", "--json"}, "inspect", 1, false},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(t.Context(), tc.args, &stdout, &stderr); code != 1 {
			t.Fatalf("args=%v exit=%d, want 1; stdout=%s stderr=%s", tc.args, code, &stdout, &stderr)
		}
		if tc.statusJSON {
			var status gladehome.DataWeaveToolchainStatus
			if err := json.Unmarshal(stdout.Bytes(), &status); err != nil {
				t.Fatalf("args=%v status JSON: %v; stdout=%s", tc.args, err, &stdout)
			}
			if status.OK || !strings.Contains(status.Detail, gladehome.ErrDataWeaveToolchainMissing.Error()) {
				t.Fatalf("args=%v expected missing toolchain status; got %+v", tc.args, status)
			}
		} else {
			requireCommandJSON(t, stdout.Bytes(), tc.command, 1)
		}

		literal := append(slices.Clone(tc.args[:len(tc.args)-1]), "--", "--json")
		stdout.Reset()
		stderr.Reset()
		if code := Run(t.Context(), literal, &stdout, &stderr); code != tc.literalExitCode || stdout.Len() != 0 {
			t.Fatalf("args=%v exit=%d stdout=%q, want exit %d and text mode", literal, code, &stdout, tc.literalExitCode)
		}
	}
}

func TestCommandJSONLeadingOptionSelectsJSONBeforeCommandParse(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GLADE_HOME", t.TempDir())
	for _, tc := range []struct {
		args    []string
		command string
		exit    int
	}{
		{[]string{"--json", "plugins"}, "plugins", 0},
		{[]string{"--json", "toolchain"}, "toolchain", 0},
		{[]string{"--json", "toolchain", "install", "dataweave"}, "toolchain", 1},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(t.Context(), tc.args, &stdout, &stderr); code != tc.exit {
			t.Fatalf("args=%v exit=%d, want %d; stdout=%s stderr=%s", tc.args, code, tc.exit, &stdout, &stderr)
		}
		requireCommandJSON(t, stdout.Bytes(), tc.command, tc.exit)
	}
}

func TestCommandJSONSideArtifactAliasingStdout(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("GLADE_HOME", filepath.Join(root, "home"))
	writeServeTestProject(t, root)
	describe := filepath.Join(root, "describe.json")
	writeTestFile(t, describe, "{}")
	for _, tc := range []struct {
		name, stdout, diagnostic string
		args                     []string
	}{
		{"plugins lock", "glade.plugins.lock.json", "glade.plugins.lock.json cannot write to stdout",
			[]string{"plugins", "lock", "--json"}},
		{"schema project cache", filepath.Join(".glade", "symbols", "index.json"), "--project-cache cannot write to stdout",
			[]string{"schema", "import", "describe", "--input", describe, "--project-cache", ".", "--json"}},
		{"org database", filepath.Join(".glade", "orgs", "demo.sqlite"), "--db cannot write to stdout",
			[]string{"org", "create", "demo", "-j"}},
		{"org configuration", filepath.Join(".glade", "orgs", "conf", "org.json"), "org configuration cannot write to stdout",
			[]string{"org", "create", "conf", "-j"}},
		{"org database DSN", "shared-org.sqlite", "--db cannot write to stdout",
			[]string{"org", "create", "shared", "--db", "shared-org.sqlite?cache=shared", "-j"}},
		{"db inspect database", "db.sqlite", "--db cannot write to stdout",
			[]string{"db", "inspect", "--db", "db.sqlite", "--json"}},
		{"db inspect database DSN", "cache.sqlite", "--db cannot write to stdout",
			[]string{"db", "inspect", "--db", "cache.sqlite?cache=shared", "--json"}},
		{"db inspect database URI", "uri.sqlite", "--db cannot write to stdout",
			[]string{"db", "inspect", "--db", "file:uri.sqlite?cache=shared", "--json"}},
		{"exec database", "exec.sqlite", "--db cannot write to stdout",
			[]string{"exec", "--db", "exec.sqlite", "--json", "System.debug(1);"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, output, stderr := runCommandWithFileStdout(t, tc.args, filepath.Join(root, tc.stdout))
			if code != 2 {
				t.Fatalf("exit=%d, want 2; stdout=%s stderr=%s", code, output, stderr)
			}
			requireJSONDiagnostic(t, requireCommandJSON(t, output, tc.args[0], 2), tc.diagnostic)
		})
	}
}

// A database opened read-write as stdout keeps its contents: the refusal
// stays on stderr rather than overwriting the file.
func TestCommandJSONDatabaseStdoutKeepsExistingDatabase(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("GLADE_HOME", filepath.Join(root, "home"))
	writeServeTestProject(t, root)
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"db inspect", []string{"db", "inspect", "--db", "rw.sqlite?cache=shared", "--json"}},
		{"exec", []string{"exec", "--db", "rw.sqlite?cache=shared", "--json", "System.debug(1);"}},
		{"leading json", []string{"--json", "db", "inspect", "--db", "file:rw.sqlite?cache=shared"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(root, "rw.sqlite")
			_ = os.Remove(path)
			store, _, err := openDBStore(nil, path, root)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			stdout, err := os.OpenFile(path, os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			var stderr bytes.Buffer
			code := Run(t.Context(), tc.args, stdout, &stderr)
			if err := stdout.Close(); err != nil {
				t.Fatal(err)
			}
			if code != 2 || !strings.Contains(stderr.String(), "--db cannot write to stdout") {
				t.Fatalf("exit=%d, want 2 with the stdout refusal; stderr=%s", code, &stderr)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("refused command changed the database file")
			}
			store, _, err = openDBStore(nil, path, root)
			if err != nil {
				t.Fatalf("database unreadable after refusal: %v", err)
			}
			_ = store.Close()
		})
	}
}
