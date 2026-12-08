package gladecli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/cliui"
	"github.com/glade-sh/glade/internal/testdaemon"
	"github.com/glade-sh/glade/internal/testreport"
)

type commandJSONResult struct {
	SchemaVersion string `json:"schemaVersion"`
	Command       string `json:"command"`
	Status        string `json:"status"`
	ExitCode      *int   `json:"exitCode"`
	Diagnostics   []struct {
		Message string `json:"message"`
	} `json:"diagnostics"`
	Summary map[string]json.RawMessage `json:"summary"`
	Data    json.RawMessage            `json:"data"`
}

func requireCommandJSON(t *testing.T, output []byte, command string, exit int) commandJSONResult {
	t.Helper()
	var result commandJSONResult
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatalf("stdout must contain one JSON document: %v\n%s", err, output)
	}
	if result.SchemaVersion != "1.0" || result.Command != command || result.ExitCode == nil || *result.ExitCode != exit {
		t.Fatalf("wanted %s envelope with exit code %d, got %s", command, exit, output)
	}
	return result
}

func requireJSONDiagnostic(t *testing.T, result commandJSONResult, message string) {
	t.Helper()
	for _, diag := range result.Diagnostics {
		if strings.Contains(diag.Message, message) {
			return
		}
	}
	t.Fatalf("missing diagnostic %q in %+v", message, result.Diagnostics)
}

func requireCommandJSONFailure(t *testing.T, output []byte, command, stderr string) {
	t.Helper()
	result := requireCommandJSON(t, output, command, 1)
	want := strings.TrimPrefix(strings.TrimSuffix(stderr, "\n"), "glade: ")
	if result.Status != "failed" || len(result.Diagnostics) != 1 || result.Diagnostics[0].Message != want {
		t.Fatalf("wanted failed result with diagnostic %q, got %s", want, output)
	}
}

func TestCommandExitAndJSONContract(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GLADE_HOME", filepath.Join(root, "glade-home"))
	brokenHome := filepath.Join(root, "broken-home")
	writeTestFile(t, filepath.Join(brokenHome, "plugins", "installed.json"), "{ broken")
	descriptor := `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), descriptor)
	compileRoot := t.TempDir()
	writeTestFile(t, filepath.Join(compileRoot, "sfdx-project.json"), descriptor)
	writeTestFile(t, filepath.Join(compileRoot, "force-app/main/default/classes/CompileErrorTest.cls"),
		"@IsTest private class CompileErrorTest { @IsTest static void probe() { UnknownSyntheticType value; } }")
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	for name, body := range map[string]string{
		"PassingTest":      "System.assertEquals(1, 1);",
		"FailingTest":      "System.assertEquals(1, 2);",
		"RuntimeErrorTest": "throw new IllegalArgumentException('synthetic test exception');",
	} {
		writeTestFile(t, filepath.Join(classes, name+".cls"), "@IsTest private class "+name+" { @IsTest static void probe() { "+body+" } }")
	}
	projectArgs := func(command string, args ...string) []string {
		return append([]string{command, "--project", root}, args...)
	}
	cases := []struct {
		name, command, status string
		args                  []string
		wantCode              int
		diagnostic            string
		stderr                string
		summaryKey            string
	}{
		{name: "version", command: "version", status: "passed", args: []string{"--version"}},
		{name: "completion", command: "completion", status: "passed", args: []string{"completion", "bash"}},
		{name: "unknown command", command: "exitcodes-unknown-command", status: "failed", args: []string{"exitcodes-unknown-command"}, wantCode: 2, diagnostic: "unknown command", stderr: "GLADECLI001"},
		{name: "unknown flag", command: "version", status: "failed", args: []string{"version", "--nosuchflag"}, wantCode: 2, diagnostic: "unknown flag", stderr: "unknown flag"},
		{name: "invalid JSON flag", command: "version", status: "failed", args: []string{"version", "--json=true"}, wantCode: 2, diagnostic: "--json does not take a value", stderr: "--json does not take a value"},
		{name: "invalid flag value", command: "exec", status: "failed", args: []string{"exec", "--limit-mode", "invalid", "System.debug('synthetic');"}, wantCode: 2, diagnostic: "unsupported limit mode", stderr: "unsupported limit mode"},
		{name: "invalid coverage gate", command: "test", status: "failed", args: projectArgs("test", "--coverage-gate", "RunAllTests"), wantCode: 2, diagnostic: "--coverage-gate", stderr: "--coverage-gate"},
		{name: "invalid playground run timeout", command: "playground", status: "failed", args: []string{"playground", "--once", "--run-timeout", "invalid"}, wantCode: 2, diagnostic: "--run-timeout", stderr: "--run-timeout"},
		{name: "invalid playground rate", command: "playground", status: "failed", args: []string{"playground", "--once", "--rate-per-minute", "invalid"}, wantCode: 2, diagnostic: "--rate-per-minute", stderr: "--rate-per-minute"},
		{name: "missing operand", command: "exec", status: "failed", args: []string{"exec"}, wantCode: 2, diagnostic: "usage: glade exec", stderr: "usage: glade exec"},
		{name: "unknown explanation", command: "explain", status: "failed", args: []string{"explain", "UNKNOWN_SYNTHETIC_CODE"}, wantCode: 2, diagnostic: "unknown error code", stderr: "unknown error code"},
		{name: "compile diagnostics", command: "check", status: "failed", args: []string{"check", "--project", compileRoot}, wantCode: 1, diagnostic: "UnknownSyntheticType"},
		{name: "anonymous compile error", command: "exec", status: "failed", args: []string{"exec", "UnknownSyntheticType value;"}, wantCode: 1, diagnostic: "UnknownSyntheticType", stderr: "UnknownSyntheticType"},
		{name: "anonymous runtime error", command: "exec", status: "failed", args: []string{"exec", "throw new IllegalArgumentException('synthetic execution error');"}, wantCode: 1, diagnostic: "synthetic execution error", stderr: "synthetic execution error"},
		{name: "passing test", command: "test", status: "passed", args: projectArgs("test", "--class", "PassingTest"), summaryKey: "passed"},
		{name: "failed assertion", command: "test", status: "failed", args: projectArgs("test", "--class", "FailingTest"), wantCode: 100, summaryKey: "failed"},
		{name: "test exception", command: "test", status: "failed", args: projectArgs("test", "--class", "RuntimeErrorTest"), wantCode: 100, summaryKey: "failed"},
		{name: "dev test failure", command: "dev test", status: "failed", args: []string{"dev", "test", "--project", root, "--class", "FailingTest", "--out", filepath.Join(root, "runs")}, wantCode: 100, summaryKey: "failed"},
		{name: "test compile error", command: "test", status: "failed", args: []string{"test", "--project", compileRoot, "--class", "CompileErrorTest"}, wantCode: 1, summaryKey: "compileErrors"},
		{name: "internal state error", command: "plugins", status: "failed", args: []string{"plugins", "list"}, wantCode: 1, diagnostic: "invalid character", stderr: "invalid character"},
		{name: "internal dispatch error", command: "exitcodes-unknown-command", status: "failed", args: []string{"exitcodes-unknown-command"}, wantCode: 1, diagnostic: "read plugin state", stderr: "read plugin state"},
		{name: "config absent", command: "config", status: "failed", args: []string{"config", "validate", "--project", root}, wantCode: 3, diagnostic: "glade.yml not found", stderr: "glade.yml not found"},
		{name: "incompatible protocol", command: "dap", status: "failed", args: []string{"dap"}, wantCode: 2, diagnostic: "cannot be combined with --json", stderr: "cannot be combined with --json"},
		{name: "incompatible test debug", command: "test", status: "failed", args: []string{"test", "--debug"}, wantCode: 2, diagnostic: "--debug cannot be combined with --json", stderr: "--debug cannot be combined with --json"},
		{name: "incompatible exec debug", command: "exec", status: "failed", args: []string{"exec", "--debug"}, wantCode: 2, diagnostic: "--debug cannot be combined with --json", stderr: "--debug cannot be combined with --json"},
		{name: "incompatible watch", command: "test", status: "failed", args: projectArgs("test", "--watch-once"), wantCode: 2, diagnostic: "cannot be combined with --json", stderr: "cannot be combined with --json"},
		{name: "conflicting formats", command: "check", status: "failed", args: projectArgs("check", "--format", "sarif"), wantCode: 2, diagnostic: "--json requires --format json", stderr: "--json requires --format json"},
		{name: "empty rerun", command: "test", status: "empty", args: []string{"test", "failed", "--project", t.TempDir()}, summaryKey: "total"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "internal state error" || tc.name == "internal dispatch error" {
				t.Setenv("GLADE_HOME", brokenHome)
			}
			for _, jsonMode := range []bool{false, true} {
				if !jsonMode && (strings.HasPrefix(tc.name, "incompatible ") || tc.name == "conflicting formats" || tc.name == "invalid JSON flag") {
					continue // These argument conflicts apply only when JSON is requested.
				}
				args := append([]string(nil), tc.args...)
				if jsonMode {
					args = append(args, "--json")
				}
				var stdout, stderr bytes.Buffer
				code := Run(t.Context(), args, &stdout, &stderr)
				if code != tc.wantCode {
					t.Errorf("exit code with JSON=%v = %d, want %d", jsonMode, code, tc.wantCode)
				}
				if tc.stderr != "" && !strings.Contains(stderr.String(), tc.stderr) {
					t.Errorf("stderr missing %q: %s", tc.stderr, stderr.String())
				}
				if !jsonMode {
					continue
				}
				result := requireCommandJSON(t, stdout.Bytes(), tc.command, tc.wantCode)
				if result.Status != tc.status {
					t.Errorf("status = %q, want %q", result.Status, tc.status)
				}
				if tc.diagnostic != "" {
					requireJSONDiagnostic(t, result, tc.diagnostic)
				}
				if tc.summaryKey != "" {
					want := 1
					if tc.status == "empty" {
						want = 0
					}
					var count int
					if err := json.Unmarshal(result.Summary[tc.summaryKey], &count); err != nil || count != want {
						t.Errorf("summary %s = %d, want %d: %v", tc.summaryKey, count, want, err)
					}
				}
			}
		})
	}
}

func TestCommandJSONHelp(t *testing.T) {
	for _, command := range cliui.CommandNames() {
		t.Run(command, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(t.Context(), []string{command, "--help", "--json"}, &stdout, &stderr)
			if code != 0 || stderr.Len() != 0 {
				t.Fatalf("exit=%d stderr=%s", code, &stderr)
			}
			result := requireCommandJSON(t, stdout.Bytes(), command, 0)
			if result.Status != "passed" || !bytes.Contains(result.Data, []byte("Usage:")) {
				t.Fatalf("missing command help in %s", &stdout)
			}
		})
	}
}

func TestCommandJSONOutputDestinations(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app", "Good.cls"), "public class Good {}")
	var stdout, stderr bytes.Buffer
	artifact := filepath.Join(root, "check.json")
	code := Run(t.Context(), []string{"check", "--project", root, "--json", "--output", artifact}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("check exit=%d stderr=%s", code, &stderr)
	}
	requireCommandJSON(t, stdout.Bytes(), "check", 0)
	saved, err := os.ReadFile(artifact)
	if err != nil || !bytes.Equal(saved, stdout.Bytes()) {
		t.Fatalf("check stdout and artifact differ: %v", err)
	}

	stdout.Reset()
	stderr.Reset()
	code = Run(t.Context(), []string{"check", "--project", root, "--json", "--perf-json", root}, &stdout, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "directory") {
		t.Fatalf("late error exit=%d stderr=%s", code, &stderr)
	}
	result := requireCommandJSON(t, stdout.Bytes(), "check", 1)
	requireJSONDiagnostic(t, result, "directory")

	stdout.Reset()
	stderr.Reset()
	args := []string{"exec", "--json", "--debug-log", "raw", "System.debug('split log');"}
	if code = Run(t.Context(), args, &stdout, &stderr); code != 0 || !strings.Contains(stderr.String(), "USER_DEBUG") {
		t.Fatalf("exec exit=%d stderr=%s", code, &stderr)
	}
	requireCommandJSON(t, stdout.Bytes(), "exec", 0)

	stdout.Reset()
	stderr.Reset()
	code = Run(t.Context(), []string{"exec", "--debug-log", "raw", "--", "System.debug('literal separator'); //", "--json"}, &stdout, &stderr)
	if code != 0 || !strings.Contains(stdout.String(), "USER_DEBUG") || json.Valid(stdout.Bytes()) {
		t.Fatalf("exec literal operands exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
	}
}

func TestCommandJSONUsageAcrossBuiltins(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	cases := [][]string{
		{"version", "--bad-flag"}, {"update", "--bad-flag"}, {"completion"},
		{"examples", "--bad-flag"}, {"explain"}, {"support", "extra"}, {"help", "unknown"},
		{"doctor", "--bad-flag"}, {"config"}, {"init", "--bad-flag"},
		{"toolchain", "unknown"}, {"parse"}, {"inspect"}, {"schema"}, {"refactor"},
		{"check", "--bad-flag"}, {"exec"}, {"test", "--bad-flag"}, {"dev", "--bad-flag"},
		{"tui"}, {"report", "unknown"}, {"lsp"}, {"profile"}, {"debug"}, {"editor"},
		{"dap"}, {"package"}, {"server"}, {"org"}, {"playground"}, {"db"}, {"plugins", "unknown"},
	}
	for _, args := range cases {
		t.Run(args[0], func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(t.Context(), append(args, "-j"), &stdout, &stderr)
			if code != 2 || stderr.Len() == 0 {
				t.Fatalf("usage error exit=%d stderr=%s", code, &stderr)
			}
			result := requireCommandJSON(t, stdout.Bytes(), args[0], 2)
			if result.Status != "failed" || len(result.Diagnostics) != 1 || result.Diagnostics[0].Message == "" {
				t.Fatalf("usage error missing from stdout: %s", &stdout)
			}
		})
	}
}

func TestCommandJSONDoesNotSupplyMissingDBResetPath(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "glade.db")
	fixturePath := filepath.Join(root, "fixture.json")
	writeTestFile(t, fixturePath, `{
  "version":"glade.storage.v1",
  "objects":[{"name":"Account","records":[{"alias":"acme","fields":{"Name":{"kind":"string","string":"Acme"}}}]}]
}`)
	var stdout, stderr bytes.Buffer
	if code := Run(t.Context(), []string{"db", "seed", "--db", dbPath, "--project", root, fixturePath}, &stdout, &stderr); code != 0 {
		t.Fatalf("seed exit=%d stderr=%s", code, &stderr)
	}
	for _, jsonFlag := range []string{"--json", "-j"} {
		t.Run(jsonFlag, func(t *testing.T) {
			stdout.Reset()
			stderr.Reset()
			code := Run(t.Context(), []string{"db", "reset", "--db", jsonFlag, dbPath}, &stdout, &stderr)
			if code != 2 {
				t.Fatalf("reset exit=%d, want 2; stdout=%s stderr=%s", code, &stdout, &stderr)
			}
			result := requireCommandJSON(t, stdout.Bytes(), "db", 2)
			requireJSONDiagnostic(t, result, "--db requires a path")
		})
	}
	stdout.Reset()
	stderr.Reset()
	code := Run(t.Context(), []string{"db", "query", "--db", dbPath, "--project", root, "--json", "SELECT Name FROM Account"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("query exit=%d stderr=%s", code, &stderr)
	}
	var query struct {
		Records []struct {
			Name string
		}
	}
	decodeCLIEnvelopeData(t, stdout.Bytes(), "db query", &query)
	if len(query.Records) != 1 || query.Records[0].Name != "Acme" {
		t.Fatalf("malformed reset altered the seeded account: %+v", query.Records)
	}
}

func TestCommandJSONOptionsPassThroughToInstalledPlugin(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helper uses sh")
	}
	root := t.TempDir()
	t.Setenv("GLADE_HOME", root)
	executable := filepath.Join(root, "glade-plugin-exit-fixture")
	script := `#!/bin/sh
if [ "$1" = "manifest" ] && [ "$2" = "--json" ]; then
  printf '%s' '{"apiVersion":"glade.plugin.v1","name":"exit-fixture","version":"0.1.0","commands":[{"path":["exit-fixture"],"summary":"Exit fixture"}]}'
  exit 0
fi
printf '<%s>\n' "$@"
printf 'plugin stderr\n' >&2
exit 7
`
	if err := os.WriteFile(executable, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run(t.Context(), []string{"plugins", "link", "--exec", executable}, &stdout, &stderr); code != 0 {
		t.Fatalf("link exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{args: []string{"-j", "operand"}, want: "<exit-fixture>\n<-j>\n<operand>\n"},
		{args: []string{"--json=plugin-value"}, want: "<exit-fixture>\n<--json=plugin-value>\n"},
	} {
		t.Run(tc.args[0], func(t *testing.T) {
			stdout.Reset()
			stderr.Reset()
			code := Run(t.Context(), append([]string{"exit-fixture"}, tc.args...), &stdout, &stderr)
			if code != 7 || stdout.String() != tc.want || stderr.String() != "plugin stderr\n" {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, &stdout, &stderr)
			}
		})
	}
}

func TestCommandJSONDoesNotSupplyMissingTextRouteValues(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("GLADE_HOME", filepath.Join(root, "home"))
	configPath := filepath.Join(root, "glade.yml")
	dbPath := filepath.Join(root, "glade.db")
	const sentinel = "preserve this file"
	writeTestFile(t, configPath, sentinel)
	writeTestFile(t, dbPath, sentinel)

	cases := []struct {
		command, diagnostic string
		args                []string
	}{
		{"init", "--project requires a value", []string{"init", "--project", "-j", root, "--force", "--yes"}},
		{"config", "--project requires a value", []string{"config", "init", "--project", "--json", root, "--force", "--yes"}},
		{"playground", "--db requires a path", []string{"playground", "--once", "--no-open", "--reset-on-start", "--data-root", root, "--db", "--json", dbPath}},
		{"report", "--runs-dir requires a path", []string{"report", "clean", "--runs-dir", "--json", root, "--keep", "0"}},
		{"schema", "--output requires a value", []string{"schema", "import", "describe", "--input", dbPath, "--output", "--json", configPath}},
		{"test", "--project requires a value", []string{"test", "clear-cache", "--project", "--json", root}},
		{"test", "--project requires a value", []string{"test", "daemon", "stop", "--project", "--json", root}},
		{"examples", "--tag requires a value", []string{"examples", "--tag", "--json", "apex"}},
		{"plugins", "--sha256 requires a value", []string{"plugins", "install", dbPath, "--sha256", "--json", "invalid"}},
		{"org", "--sf-config-dir requires a path", []string{"org", "auth", "fixture", "--sf-config-dir", "--json", root}},
	}
	for _, tc := range cases {
		t.Run(tc.command+" "+tc.diagnostic, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Run(t.Context(), tc.args, &stdout, &stderr); code != 2 {
				t.Fatalf("exit=%d, want 2; stdout=%s stderr=%s", code, &stdout, &stderr)
			}
			result := requireCommandJSON(t, stdout.Bytes(), tc.command, 2)
			requireJSONDiagnostic(t, result, tc.diagnostic)
		})
	}

	for _, path := range []string{configPath, dbPath} {
		data, err := os.ReadFile(path)
		if err != nil || string(data) != sentinel {
			t.Fatalf("malformed command changed %s: %q, %v", path, data, err)
		}
	}
}

func TestCommandJSONExamplesFiltersByTag(t *testing.T) {
	for _, args := range [][]string{
		{"examples", "--json", "--tag", "contacts"},
		{"examples", "--tag", "contacts", "-j"},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(t.Context(), args, &stdout, &stderr); code != 0 {
			t.Fatalf("args=%v exit=%d stdout=%s stderr=%s", args, code, &stdout, &stderr)
		}
		result := requireCommandJSON(t, stdout.Bytes(), "examples", 0)
		if !bytes.Contains(result.Data, []byte("contact-relationship-drill")) || bytes.Contains(result.Data, []byte("trigger-contact-task")) {
			t.Fatalf("args=%v did not filter examples by tag: %s", args, &stdout)
		}
	}
}

func TestCommandExitWithIsolationRollbackFailure(t *testing.T) {
	root := t.TempDir()
	writeServeTestProject(t, root)
	run := testreport.Run{Suites: []testreport.Suite{{Name: "RollbackTest", Cases: []testreport.Case{
		{ClassName: "RollbackTest", MethodName: "probe", Status: testreport.StatusFail,
			Problem: &testreport.Problem{Type: "InternalError", Message: "isolation journal rollback failed"}},
	}}}}
	stub := startProtocolV1Stub(t, root, func(request testdaemon.RequestV1) testdaemon.ResponseV1 {
		response := testdaemon.ResponseV1{Version: testdaemon.ProtocolVersionV1, Op: testdaemon.OpPong, OK: true, Ready: true, Project: root}
		if request.Op == testdaemon.OpRun {
			response.Op, response.Run = testdaemon.OpRunResult, &run
		}
		return response
	})
	defer stub.Close()

	var stdout, stderr bytes.Buffer
	if code := Run(t.Context(), []string{"test", "--project", root, "--connect", "--json"}, &stdout, &stderr); code != 1 {
		t.Errorf("exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	result := requireCommandJSON(t, stdout.Bytes(), "test", 1)
	if result.Status != "failed" || string(result.Summary["failed"]) != "1" || !bytes.Contains(result.Data, []byte("isolation journal rollback failed")) {
		t.Errorf("missing rollback failure row: %s", &stdout)
	}
}

func TestCommandJSONTUIAliasPreservesFlagBoundaries(t *testing.T) {
	root := t.TempDir()
	writeServeTestProject(t, root)
	for _, command := range []string{"test", "db"} {
		t.Run(command, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := []string{command, "--ui", "--no-ui", "--project", "--json", root}
			if code := Run(t.Context(), args, &stdout, &stderr); code != 2 {
				t.Fatalf("exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
			}
			requireJSONDiagnostic(t, requireCommandJSON(t, stdout.Bytes(), command, 2), "--project requires a value")

			stdout.Reset()
			stderr.Reset()
			args = []string{command, "--ui", "--no-ui", "--project", root, "-j"}
			if code := Run(t.Context(), args, &stdout, &stderr); code != 0 {
				t.Fatalf("exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
			}
			requireCommandJSON(t, stdout.Bytes(), command, 0)
		})
	}
}

func TestCommandJSONPreservesLiteralDebugLogPath(t *testing.T) {
	log, err := os.ReadFile(filepath.Join("..", "apexlog", "testdata", "core.log"))
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	for _, name := range []string{"-j", "--json", "-j=literal", "--"} {
		t.Run(name, func(t *testing.T) {
			writeTestFile(t, name, string(log))
			var stdout, stderr bytes.Buffer
			if code := Run(t.Context(), []string{"debug", "parse", "--log", name}, &stdout, &stderr); code != 0 ||
				!json.Valid(stdout.Bytes()) || !bytes.Contains(stdout.Bytes(), []byte(`"entries"`)) {
				t.Fatalf("exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
			}

			stdout.Reset()
			stderr.Reset()
			if code := Run(t.Context(), []string{"debug", "profile", "--log", name, "-j"}, &stdout, &stderr); code != 0 {
				t.Fatalf("exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
			}
			requireCommandJSON(t, stdout.Bytes(), "debug profile", 0)
		})
	}
}

func TestCommandJSONDebugEditorUsesLiteralLogPath(t *testing.T) {
	log, err := os.ReadFile(filepath.Join("..", "apexlog", "testdata", "core.log"))
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	writeTestFile(t, "-j", string(log))
	writeTestFile(t, "--json", string(log))
	// A token that spells a flag can itself be a literal project path.
	writeServeTestProject(t, "--log")
	var stdout, stderr bytes.Buffer
	args := []string{"debug", "editor", "--project", "--log", "--log", "-j", "--json"}
	if code := Run(t.Context(), args, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	var analysis struct {
		LogFile     string `json:"logFile"`
		ProjectRoot string `json:"projectRoot"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &analysis); err != nil {
		t.Fatalf("decode editor analysis: %v\n%s", err, &stdout)
	}
	if analysis.LogFile != "-j" || analysis.ProjectRoot != "--log" {
		t.Fatalf("editor used log %q and project %q, want %q and %q", analysis.LogFile, analysis.ProjectRoot, "-j", "--log")
	}
}

func TestCommandJSONDebugMissingLogPath(t *testing.T) {
	log, err := os.ReadFile(filepath.Join("..", "apexlog", "testdata", "core.log"))
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	writeTestFile(t, "--json", string(log))
	for _, tc := range []struct {
		name, diagnostic string
		args             []string
		exit             int
	}{
		{"absent literal separator", "open --:", []string{"debug", "parse", "--log", "--", "--json"}, 1},
		{"leading JSON with missing value", "--log requires a path", []string{"debug", "--json", "parse", "--log"}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Run(t.Context(), tc.args, &stdout, &stderr); code != tc.exit {
				t.Fatalf("exit=%d, want %d; stdout=%s stderr=%s", code, tc.exit, &stdout, &stderr)
			}
			requireJSONDiagnostic(t, requireCommandJSON(t, stdout.Bytes(), "debug", tc.exit), tc.diagnostic)
		})
	}
}

func TestCommandJSONArtifactAliasedToStdoutPipe(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux /dev/stdout semantics")
	}
	root := t.TempDir()
	writeServeTestProject(t, root)
	historyRoot := t.TempDir()
	writeServeTestProject(t, historyRoot)
	history := filepath.Join(historyRoot, ".glade", "test", "last-failed.json")
	if err := os.MkdirAll(filepath.Dir(history), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/dev/stdout", history); err != nil {
		t.Fatal(err)
	}
	schemaInput := filepath.Join(root, "describe.json")
	writeTestFile(t, schemaInput, "{}")
	runsDir := t.TempDir()
	if _, err := writeDevTestArtifacts(runsDir, root, testreport.Run{}, nil); err != nil {
		t.Fatal(err)
	}
	perfAlias := filepath.Join(root, "perf alias ")
	if err := os.Symlink("/dev/stdout", perfAlias); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		command string
		args    []string
		exit    int
		detail  string
	}{
		{"check", []string{"check", "--output", "/dev/stdout"}, 0, ""},
		{"check", []string{"check", "--perf-json", "/dev/stdout"}, 2, "--perf-json cannot write to stdout"},
		{"check", []string{"check", "--perf-json", perfAlias}, 2, "--perf-json cannot write to stdout"},
		{"check", []string{"check", "--cpu-profile", "/dev/stdout"}, 2, "--cpu-profile cannot write to stdout"},
		{"check", []string{"check", "--mem-profile", "/dev/stdout"}, 2, "--mem-profile cannot write to stdout"},
		{"schema", []string{"schema", "import", "describe", "--input", schemaInput, "--output", "/dev/stdout"}, 2, "--output cannot write to stdout"},
		{"report", []string{"report", "export", "latest", "--format", "html", "--runs-dir", runsDir, "--output", "/dev/stdout"}, 2, "--output cannot write to stdout"},
		{"report assess", []string{"report", "assess", "--out", "/dev/stdout"}, 0, ""},
		{"test", []string{"test", "--perf-json", "/dev/stdout"}, 2, "--perf-json cannot write to stdout"},
		{"test", []string{"test", "--perf-json", perfAlias}, 2, "--perf-json cannot write to stdout"},
		{"test", []string{"test", "--junit", "/dev/stdout"}, 2, "--junit cannot write to stdout"},
		{"test", []string{"test", "--no-serve", "--project", historyRoot}, 2, "automatic failed-test history cannot write to stdout"},
		{"test", []string{"test", "--no-serve", "--read-only", "--project", historyRoot}, 0, ""},
		{"package", []string{"package", "build", "--namespace", "review", "--version", "1.0", "--output", "/dev/stdout"}, 2, "--output cannot write to stdout"},
		{"exec", []string{"exec", "--debug-log", "/dev/stdout", "System.debug('review log');"}, 0, "review log"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			args := append([]string{"-test.run=^TestCommandJSONStdoutPipeHelper$", "--"}, tc.args...)
			if tc.command != "schema" && tc.command != "report" && !slices.Contains(tc.args, "--project") {
				args = append(args, "--project", root)
			}
			args = append(args, "--json")
			cmd := exec.CommandContext(t.Context(), os.Args[0], args...)
			cmd.Env = append(os.Environ(), "GLADE_TEST_JSON_STDOUT_PIPE=1")
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			output, err := cmd.Output()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.exit {
				t.Fatalf("exit=%v stdout=%s stderr=%s", err, output, &stderr)
			}
			result := requireCommandJSON(t, output, tc.command, tc.exit)
			if tc.exit != 0 {
				requireJSONDiagnostic(t, result, tc.detail)
			}
			if tc.command == "exec" && !strings.Contains(stderr.String(), "USER_DEBUG|") {
				t.Fatalf("raw log missing from stderr: %s", &stderr)
			}
			if tc.detail != "" && !strings.Contains(stderr.String(), tc.detail) {
				t.Fatalf("stderr missing %q: %s", tc.detail, &stderr)
			}
		})
	}
}

func TestCommandJSONGeneratedArtifactAliasedToStdout(t *testing.T) {
	for _, tc := range []struct {
		command    string
		artifact   string
		diagnostic string
		args       []string
	}{
		{
			command:    "test",
			artifact:   "shards/shard-000.txt",
			diagnostic: "--write-class-shards cannot write to stdout",
			args:       []string{"test", "--write-class-shards", "shards", "--shard-count", "2", "--no-cache", "--no-progress"},
		},
		{
			command:    "dev",
			artifact:   "runs/latest.json",
			diagnostic: "latest.json cannot write to stdout",
			args:       []string{"dev", "test", "--out", "runs", "--no-progress"},
		},
		{
			command:    "dev",
			artifact:   ".glade/test/last-failed.json",
			diagnostic: "automatic failed-test history cannot write to stdout",
			args:       []string{"dev", "test", "--out", "runs", "--no-progress"},
		},
		{
			command:    "init",
			artifact:   "glade.yml",
			diagnostic: "glade.yml cannot write to stdout",
			args:       []string{"init", "--force", "--yes"},
		},
	} {
		t.Run(tc.command+" "+filepath.Base(tc.artifact), func(t *testing.T) {
			for _, mode := range []string{"symlink", "redirect"} {
				t.Run(mode, func(t *testing.T) {
					if mode == "symlink" && runtime.GOOS != "linux" {
						t.Skip("requires Linux /dev/stdout semantics")
					}
					root := t.TempDir()
					writeServeTestProject(t, root)
					artifact := filepath.Join(root, tc.artifact)
					if err := os.MkdirAll(filepath.Dir(artifact), 0o755); err != nil {
						t.Fatal(err)
					}
					args := append([]string{"-test.run=^TestCommandJSONStdoutPipeHelper$", "--"}, tc.args...)
					args = append(args, "--project", root, "--json")
					cmd := exec.CommandContext(t.Context(), os.Args[0], args...)
					cmd.Dir = root
					cmd.Env = append(os.Environ(), "GLADE_TEST_JSON_STDOUT_PIPE=1", "GLADE_HOME="+filepath.Join(root, "glade-home"))
					var stderr bytes.Buffer
					cmd.Stderr = &stderr
					var output []byte
					var runErr error
					if mode == "symlink" {
						if err := os.Symlink("/dev/stdout", artifact); err != nil {
							t.Fatal(err)
						}
						output, runErr = cmd.Output()
					} else {
						file, err := os.Create(artifact)
						if err != nil {
							t.Fatal(err)
						}
						cmd.Stdout = file
						runErr = cmd.Run()
						if err := file.Close(); err != nil {
							t.Fatal(err)
						}
						output, err = os.ReadFile(artifact)
						if err != nil {
							t.Fatal(err)
						}
					}
					if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 2 {
						t.Fatalf("exit=%v, want 2; stdout=%s stderr=%s", runErr, output, &stderr)
					}
					requireJSONDiagnostic(t, requireCommandJSON(t, output, tc.command, 2), tc.diagnostic)
					if !strings.Contains(stderr.String(), tc.diagnostic) {
						t.Fatalf("stderr missing %q: %s", tc.diagnostic, &stderr)
					}
				})
			}
		})
	}
}

func TestCommandJSONStdoutPipeHelper(t *testing.T) {
	if os.Getenv("GLADE_TEST_JSON_STDOUT_PIPE") != "1" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			os.Exit(Run(t.Context(), os.Args[i+1:], os.Stdout, os.Stderr))
		}
	}
	t.Fatal("missing helper command")
}

func TestCommandJSONPlaygroundListsExamples(t *testing.T) {
	dataRoot := filepath.Join(t.TempDir(), "unused")
	var stdout, stderr bytes.Buffer
	args := []string{"playground", "--list-examples", "--json", "--data-root", dataRoot}
	if code := Run(t.Context(), args, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	result := requireCommandJSON(t, stdout.Bytes(), "playground", 0)
	if !bytes.Contains(result.Data, []byte("refinement-service")) {
		t.Fatalf("missing playground examples: %s", &stdout)
	}
	if _, err := os.Stat(dataRoot); !os.IsNotExist(err) {
		t.Fatalf("listing touched the server's data root: %v", err)
	}
}

// A path operand spelled like the JSON option is still a path: only a
// command's own flag parser decides that --json selects JSON output.
func TestJSONSpelledPathOperandsStayOperands(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helpers use sh")
	}
	for _, name := range []string{"--json", "-j"} {
		t.Run("editor install "+name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			writeExecutable(t, filepath.Join(dir, "bin", "code"), "#!/bin/sh\nprintf '%s\\n' \"$@\" > installed.txt\n")
			writeTestFile(t, name, "vsix")
			t.Setenv("PATH", filepath.Join(dir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
			var stdout, stderr bytes.Buffer
			code := Run(t.Context(), []string{"editor", "install", "vscode", "--vsix", name}, &stdout, &stderr)
			if code != 0 || stdout.String() != "installed vscode extension: "+name+"\n" || stderr.Len() != 0 {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, &stdout, &stderr)
			}
			installed, err := os.ReadFile("installed.txt")
			if err != nil || string(installed) != "--install-extension\n"+name+"\n" {
				t.Fatalf("editor received %q, %v", installed, err)
			}

			// The same file with JSON output requested by a real flag.
			stdout.Reset()
			code = Run(t.Context(), []string{"editor", "install", "vscode", "--vsix", name, "--json"}, &stdout, &stderr)
			if code != 0 || stderr.Len() != 0 {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, &stdout, &stderr)
			}
			if result := requireCommandJSON(t, stdout.Bytes(), "editor", 0); !bytes.Contains(result.Data, []byte("installed vscode extension: "+name)) {
				t.Fatalf("missing install result: %s", &stdout)
			}
		})

		t.Run("plugins link "+name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			t.Setenv("GLADE_HOME", filepath.Join(dir, "home"))
			writeExecutable(t, name, `#!/bin/sh
if [ "$1" = "manifest" ] && [ "$2" = "--json" ]; then
  printf '%s' '{"apiVersion":"glade.plugin.v1","name":"dash-fixture","version":"0.1.0","commands":[{"path":["dash-fixture"],"summary":"Dash fixture"}]}'
fi
`)
			var stdout, stderr bytes.Buffer
			code := Run(t.Context(), []string{"plugins", "link", "--exec", name}, &stdout, &stderr)
			if code != 0 || !strings.HasPrefix(stdout.String(), "Linked plugin dash-fixture 0.1.0") || stderr.Len() != 0 {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, &stdout, &stderr)
			}
		})

		t.Run("toolchain install "+name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			t.Setenv("GLADE_HOME", filepath.Join(dir, "home"))
			if err := os.Mkdir(name, 0o755); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := Run(t.Context(), []string{"toolchain", "install", "--from", name}, &stdout, &stderr)
			// The directory is read as the source and rejected for its
			// contents; nothing is written to stdout.
			if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "is not a glade checkout") {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, &stdout, &stderr)
			}
		})
	}
}

// Org aliases are operands and may start with a dash.
func TestOrgAliasMayStartWithDash(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  packageDirs: [force-app]\n")
	t.Chdir(root)
	var stdout, stderr bytes.Buffer
	if code := Run(t.Context(), []string{"org", "create", "-demo"}, &stdout, &stderr); code != 0 {
		t.Fatalf("create exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	stdout.Reset()
	if code := Run(t.Context(), []string{"org", "status", "-demo"}, &stdout, &stderr); code != 0 || !strings.HasPrefix(stdout.String(), "-demo  ") {
		t.Fatalf("status exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	stdout.Reset()
	if code := Run(t.Context(), []string{"org", "status", "-demo", "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("status exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	if result := requireCommandJSON(t, stdout.Bytes(), "org status", 0); !bytes.Contains(result.Data, []byte(`"alias": "-demo"`)) {
		t.Fatalf("missing alias: %s", &stdout)
	}
	// Token and auth reach the saved org: they fail on the stopped server,
	// not on the alias.
	for _, command := range []string{"token", "auth"} {
		stdout.Reset()
		stderr.Reset()
		if code := Run(t.Context(), []string{"org", command, "-demo"}, &stdout, &stderr); code != 1 || strings.Contains(stderr.String(), "alias") {
			t.Fatalf("%s exit=%d stdout=%s stderr=%s", command, code, &stdout, &stderr)
		}
	}
}

// A JSON option after "--" or in a flag's value position is not a request
// for JSON output, even when the command then fails.
func TestJSONOperandDoesNotSelectJSONOutput(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{
		{"exec", "--", "UnknownSyntheticType value;", "--json"},
		{"editor", "install", "vscode", "--vsix", "--json"},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(t.Context(), args, &stdout, &stderr); code != 1 || stdout.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("args=%v exit=%d stdout=%q stderr=%q", args, code, &stdout, &stderr)
		}
	}
}
