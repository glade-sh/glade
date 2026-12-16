package scripts

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
)

type localReleaseLaneFixture struct {
	plan      string
	discovery string
	events    string
	nativeRC  int
	env       []string
}

func runLocalReleaseLaneFixture(t *testing.T, args []string, fixture localReleaseLaneFixture) (string, error, string, string) {
	t.Helper()
	dir := t.TempDir()
	data, err := os.ReadFile("ci-package-lanes.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Lanes map[string][]string `json:"lanes"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	var metadata, rows strings.Builder
	for lane, packages := range manifest.Lanes {
		for _, pkg := range packages {
			status := "has-tests"
			if strings.HasSuffix(pkg, "/lwcruntime/embed") {
				status = "no-tests"
			}
			fmt.Fprintf(&metadata, "%s\t%s\n", pkg, status)
			fmt.Fprintf(&rows, "%s\t./%s\n", lane, strings.TrimPrefix(pkg, "github.com/glade-sh/glade/"))
		}
	}
	plan := fixture.plan
	if plan == "" {
		plan = validFixturePlan()
	}
	discovery := fixture.discovery
	if discovery == "" {
		discovery = "TestAlpha\nTestBeta\nok  " + fixturePackage + "\n"
	}
	for name, contents := range map[string]string{
		"metadata": metadata.String(), "rows": rows.String(), "events": fixture.events, "discovery": discovery,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	goScript := `#!/usr/bin/env bash
if [[ "$1" == "list" ]]; then cat "$FIXTURE_DIR/metadata"; exit 0; fi
if [[ "$1" == "run" ]]; then cat "$FIXTURE_DIR/rows"; exit 0; fi
if [[ "$*" == "env GOOS" ]]; then printf "%s\n" "${GOOS:-linux}"; exit 0; fi
if [[ "$*" == "test -vet=off -trimpath -list ^(Test|Fuzz) ./internal/apextest" ]]; then
  cat "$FIXTURE_DIR/discovery"
  exit 0
fi
printf '%s\n' "$*" >> "$FIXTURE_DIR/calls"
printf 'GOMAXPROCS=%s GOFLAGS=%s\n' "${GOMAXPROCS-unset}" "${GOFLAGS-unset}" >> "$FIXTURE_DIR/environment"
printf '%s\n' "${GLADE_LWC_BROWSER-unset}" >> "$FIXTURE_DIR/browser-environment"
printf '%s %s\n' "${GLADE_VM_HEAP_VERIFY_ALL-unset}" "$*" >> "$FIXTURE_DIR/heap-environment"
if [[ "$1" == "vet" ]]; then exit "$FIXTURE_NATIVE_RC"; fi
if [[ "$1" != "test" || "$2" != "-json" ]]; then exit 91; fi
if [[ -s "$FIXTURE_DIR/events" ]]; then cat "$FIXTURE_DIR/events"; exit "$FIXTURE_NATIVE_RC"; fi
for argument in "$@"; do
  if [[ "$argument" == ./* ]]; then
    package="github.com/glade-sh/glade/${argument#./}"
    if [[ "$argument" == "./internal/apextest" ]]; then
      if [[ "$*" == *"TestAlpha"* ]]; then test=TestAlpha; else test=TestBeta; fi
      printf '{"Action":"pass","Package":"%s","Test":"%s"}\n' "$package" "$test"
    fi
    action=pass
    if [[ "$argument" == "./internal/lwcruntime/embed" ]]; then action=skip; fi
    printf '{"Action":"%s","Package":"%s"}\n' "$action" "$package"
  fi
done
exit "$FIXTURE_NATIVE_RC"
`
	writeApexFixtureExecutable(t, filepath.Join(dir, "go"), goScript)
	writeApexFixtureExecutable(t, filepath.Join(dir, "planner"), "#!/usr/bin/env bash\ncat <<'EOF'\n"+plan+"\nEOF\n")
	writeApexFixtureExecutable(t, filepath.Join(dir, "testlog"), "#!/usr/bin/env bash\ncat >/dev/null\n")
	cmd := exec.Command("bash", append([]string{"ci-go-test.sh"}, args...)...)
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GOMAXPROCS=") && !strings.HasPrefix(entry, "GOFLAGS=") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	artifacts := filepath.Join(dir, "artifacts")
	cmd.Env = append(cmd.Env,
		"PATH="+dir+":"+os.Getenv("PATH"), "FIXTURE_DIR="+dir,
		fmt.Sprintf("FIXTURE_NATIVE_RC=%d", fixture.nativeRC),
		"CI_GO_COMMAND="+filepath.Join(dir, "go"), "CI_SHARD_PLANNER="+filepath.Join(dir, "planner"),
		"CI_TESTLOG_RENDERER="+filepath.Join(dir, "testlog"), "CI_LOCAL_RELEASE_ARTIFACT_DIR="+artifacts,
		"CI_LOCAL_RELEASE_METRICS=0", "LOCAL_GO_TEST_JOBS=1", "CI_GO_TEST_HEARTBEAT_SECONDS=1",
		// The single-shard lane fixtures plan two shards; the full lane defaults to six.
		"CI_LOCAL_RELEASE_APEX_SHARDS=2",
	)
	cmd.Env = append(cmd.Env, fixture.env...)
	out, cmdErr := cmd.CombinedOutput()
	calls, readErr := os.ReadFile(filepath.Join(dir, "calls"))
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}
	return string(out), cmdErr, string(calls), artifacts
}

func TestCILocalReleaseCLIUIPlatformSkips(t *testing.T) {
	const pkg = "github.com/glade-sh/glade/internal/gladecli"
	const stdoutTest = "TestCommandJSONGeneratedArtifactAliasedToStdout/init_glade.yml/symlink"
	const stdoutReason = "command_output_test.go:629: requires Linux /dev/stdout semantics"
	const caseTest = "TestCPURiskReadOnlyRejectsProjectCaseAlias"
	const caseReason = "test_cpu_risk_test.go:133: fixture filesystem is case-sensitive"
	const windowsTest = "TestOpenDBStoreCreatesPrivateFiles"
	const windowsReason = "db_permissions_test.go:13: Unix permission bits are not available on Windows"
	for _, tc := range []struct {
		name, goos, test, reason string
		allowed                  bool
	}{
		{"darwin allows Linux-only leaf", "darwin", stdoutTest, stdoutReason, true},
		{"linux reports Darwin skip", "linux", stdoutTest, stdoutReason, false},
		{"linux allows case-sensitive filesystem skip", "linux", caseTest, caseReason, true},
		{"darwin reports Linux skip", "darwin", caseTest, caseReason, false},
		{"windows allows Unix-only test", "windows", windowsTest, windowsReason, true},
		{"darwin reports Windows skip", "darwin", windowsTest, windowsReason, false},
		{"darwin reports wrong reason", "darwin", stdoutTest, "command_output_test.go:629: unexpected skip", false},
		{"darwin reports unlisted leaf", "darwin", strings.Replace(stdoutTest, "/symlink", "/redirect", 1), stdoutReason, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			events := fmt.Sprintf("{\"Action\":\"output\",\"Package\":%q,\"Test\":%q,\"Output\":%q}\n", pkg, tc.test, "    "+tc.reason+"\n") +
				fmt.Sprintf("{\"Action\":\"skip\",\"Package\":%q,\"Test\":%q}\n", pkg, tc.test) +
				fmt.Sprintf("{\"Action\":\"pass\",\"Package\":%q}\n", pkg)
			out, err, _, _ := runLocalReleaseLaneFixture(t, []string{"local-release-lane", "cli-ui"}, localReleaseLaneFixture{
				env: []string{"GOOS=" + tc.goos}, events: events,
			})
			want := "skipped test results: " + pkg + "/" + tc.test
			if tc.allowed {
				want = "deferred " + pkg + "/" + tc.test
			}
			if (err == nil) != tc.allowed || !strings.Contains(out, want) {
				t.Fatalf("cli-ui skip acceptance = %v, want %v with %q; output:\n%s", err == nil, tc.allowed, want, out)
			}
		})
	}
}

func TestCILocalReleaseLaneRunsOnlyItsOwnedPackages(t *testing.T) {
	data, err := os.ReadFile("ci-package-lanes.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Lanes map[string][]string `json:"lanes"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		lane, packageLane, timeout string
	}{
		{"guard", "repoguard", "30m"}, {"cli-ui", "gladecli", "90m"}, {"sema", "sema", "30m"},
		{"apex-0", "apextest", "90m"}, {"apex-1", "apextest", "90m"},
		{"server-playground", "server-and-playground", "30m"}, {"remaining", "remaining-go", "70m"},
	} {
		t.Run(tc.lane, func(t *testing.T) {
			out, err, calls, artifacts := runLocalReleaseLaneFixture(t, []string{"local-release-lane", tc.lane}, localReleaseLaneFixture{})
			if err != nil {
				t.Fatalf("lane failed: %v\n%s", err, out)
			}
			if tc.lane == "remaining" && !strings.Contains(" "+calls+" ", " ./internal/testutil/browserapi ") {
				t.Fatal("local-release remaining route omitted browser API helper")
			}
			if strings.Count(strings.TrimSpace(calls), "\n") != 0 || !strings.HasPrefix(calls, "test -json -vet=off -trimpath -count=1 -timeout="+tc.timeout) {
				t.Fatalf("lane must execute one uncached JSON command: %s", calls)
			}
			var got, want []string
			for _, argument := range strings.Fields(calls) {
				if strings.HasPrefix(argument, "./") {
					got = append(got, argument)
				}
				if strings.HasPrefix(argument, "-p=") || strings.HasPrefix(argument, "-parallel=") || argument == "-skip" {
					t.Errorf("lane overrides environment limits or skips tests: %s", calls)
				}
			}
			for _, pkg := range manifest.Lanes[tc.packageLane] {
				want = append(want, "./"+strings.TrimPrefix(pkg, "github.com/glade-sh/glade/"))
			}
			sort.Strings(got)
			sort.Strings(want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("lane packages = %v, want %v", got, want)
			}
			for _, name := range []string{"events.json", "package-summary.json"} {
				data, err := os.ReadFile(filepath.Join(artifacts, tc.lane, name))
				if err != nil || (name == "package-summary.json" && !strings.Contains(string(data), `"valid": true`)) {
					t.Fatalf("lane artifact %s: %v\n%s", name, err, data)
				}
			}
			if strings.HasPrefix(tc.lane, "apex-") {
				wantTest := "TestAlpha"
				if tc.lane == "apex-1" {
					wantTest = "TestBeta"
				}
				if !strings.Contains(calls, "-run ^(?:"+wantTest+")$") {
					t.Fatalf("lane must run its existing shard selection: %s", calls)
				}
				data, err := os.ReadFile(filepath.Join(artifacts, tc.lane, "validation-summary.json"))
				if err != nil || !strings.Contains(string(data), `"valid": true`) {
					t.Fatalf("shard summary: %v\n%s", err, data)
				}
			}
		})
	}
}

func TestCILocalReleaseLaneInheritsConcurrencyEnvironment(t *testing.T) {
	for _, env := range [][]string{nil, {"GOMAXPROCS=3", "GOFLAGS=-p=2"}} {
		out, err, _, artifacts := runLocalReleaseLaneFixture(t, []string{"local-release-lane", "guard"}, localReleaseLaneFixture{env: env})
		if err != nil {
			t.Fatalf("lane failed: %v\n%s", err, out)
		}
		data, err := os.ReadFile(filepath.Join(filepath.Dir(artifacts), "environment"))
		want := "GOMAXPROCS=unset GOFLAGS=unset\n"
		if env != nil {
			want = "GOMAXPROCS=3 GOFLAGS=-p=2\n"
		}
		if err != nil || string(data) != want {
			t.Fatalf("inherited environment = %q / %v, want %q", data, err, want)
		}
	}
}

func TestCILocalReleaseForcesFullVMHeapVerification(t *testing.T) {
	for _, args := range [][]string{{"local-release"}, {"local-release-lane", "remaining"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			out, err, _, artifacts := runLocalReleaseLaneFixture(t, args, localReleaseLaneFixture{
				env: []string{"GLADE_VM_HEAP_VERIFY_ALL=0"},
			})
			if err != nil {
				t.Fatalf("release lane: %v\n%s", err, out)
			}
			data, err := os.ReadFile(filepath.Join(filepath.Dir(artifacts), "heap-environment"))
			if err != nil {
				t.Fatal(err)
			}
			vmCalls := 0
			for _, call := range strings.Split(strings.TrimSpace(string(data)), "\n") {
				value, args, _ := strings.Cut(call, " ")
				want := "0"
				if strings.Contains(" "+args+" ", " ./internal/vm ") {
					want = "1"
					vmCalls++
				}
				if value != want {
					t.Fatalf("verify-all=%q, want %q for %s", value, want, args)
				}
			}
			if vmCalls != 1 {
				t.Fatalf("got %d VM calls, want 1", vmCalls)
			}
		})
	}
}

func TestCILocalReleaseLaneVetAndUsage(t *testing.T) {
	out, err, calls, _ := runLocalReleaseLaneFixture(t, []string{"local-release-lane", "vet"}, localReleaseLaneFixture{})
	if err != nil || calls != "vet -trimpath ./...\n" {
		t.Fatalf("vet lane = %q / %v\n%s", calls, err, out)
	}
	for _, args := range [][]string{{"local-release-lane"}, {"local-release-lane", "unknown"}, {"local-release-lane", "apex-16"}, {"local-release-lane", "guard", "extra"}} {
		out, err, calls, _ := runLocalReleaseLaneFixture(t, args, localReleaseLaneFixture{})
		exitErr, ok := err.(*exec.ExitError)
		if !ok || exitErr.ExitCode() != 2 || calls != "" || !strings.Contains(out, "usage: scripts/ci-go-test.sh local-release-lane") {
			t.Fatalf("invalid args %v: %v, calls %q\n%s", args, err, calls, out)
		}
	}
}

func TestCILocalReleaseLaneRejectsApexShardBeyondConfiguredCount(t *testing.T) {
	out, err, calls, _ := runLocalReleaseLaneFixture(t, []string{"local-release-lane", "apex-2"}, localReleaseLaneFixture{})
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 2 || calls != "" || !strings.Contains(out, "shard index must be 0 or 1") {
		t.Fatalf("apex-2 of two shards: %v, calls %q\n%s", err, calls, out)
	}
}

func TestCILocalReleaseLanePreservesNativeFailureAndRejectsIncompleteResults(t *testing.T) {
	for _, lane := range []string{"guard", "apex-0"} {
		for _, tc := range []struct {
			name     string
			fixture  localReleaseLaneFixture
			wantCode int
		}{
			{"native failure", localReleaseLaneFixture{nativeRC: 23}, 23},
			{"missing results", localReleaseLaneFixture{events: "\n"}, 1},
			{"skipped subtest", localReleaseLaneFixture{events: passEvent("TestAlpha") + `{"Action":"skip","Package":"` + fixturePackage + `","Test":"TestAlpha/hidden"}` + "\n"}, 1},
		} {
			t.Run(lane+"/"+tc.name, func(t *testing.T) {
				out, err, _, _ := runLocalReleaseLaneFixture(t, []string{"local-release-lane", lane}, tc.fixture)
				exitErr, ok := err.(*exec.ExitError)
				if !ok || exitErr.ExitCode() != tc.wantCode {
					t.Fatalf("lane exit = %v, want %d\n%s", err, tc.wantCode, out)
				}
			})
		}
	}
}

func TestCILocalReleaseLaneRecordsMacOSTimeOutput(t *testing.T) {
	const metrics = "        0.12 real         0.08 user         0.02 sys\n" +
		"             5439488  maximum resident set size\n"
	// The lane stores time's report verbatim. Supply the macOS command in
	// the fixture shell so the same artifact contract runs on every host.
	shellEnv := filepath.Join(t.TempDir(), "time.bash")
	const timer = `function /usr/bin/time {
  [[ "$1" == -l ]] || return 91
  shift
  if [[ "$FIXTURE_LANE" == apex-0 ]]; then
    [[ "$1" == -a ]] || return 92
    shift
  fi
  [[ "$1" == -o && "$3" == go ]] || return 93
  printf '%s' "$FIXTURE_METRICS" >> "$2"
  shift 2
  "$@"
}
`
	if err := os.WriteFile(shellEnv, []byte(timer), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, lane := range []string{"guard", "apex-0"} {
		t.Run(lane, func(t *testing.T) {
			out, err, _, artifacts := runLocalReleaseLaneFixture(t, []string{"local-release-lane", lane}, localReleaseLaneFixture{
				env: []string{"CI_LOCAL_RELEASE_METRICS=1", "BASH_ENV=" + shellEnv, "FIXTURE_LANE=" + lane, "FIXTURE_METRICS=" + metrics},
			})
			if err != nil {
				t.Fatalf("metrics lane failed: %v\n%s", err, out)
			}
			data, err := os.ReadFile(filepath.Join(artifacts, lane, "events.time.txt"))
			if err != nil || string(data) != metrics {
				t.Fatalf("metrics artifact = %q, %v; want %q", data, err, metrics)
			}
		})
	}
}

func TestCILocalReleaseLaneMetricsIncludeApexShards(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("local-release resource metrics use macOS /usr/bin/time -l")
	}
	for _, lane := range []string{"guard", "apex-0"} {
		out, err, _, artifacts := runLocalReleaseLaneFixture(t, []string{"local-release-lane", lane}, localReleaseLaneFixture{env: []string{"CI_LOCAL_RELEASE_METRICS=1"}})
		if err != nil {
			t.Fatalf("metrics lane failed: %v\n%s", err, out)
		}
		data, err := os.ReadFile(filepath.Join(artifacts, lane, "events.time.txt"))
		if err != nil || !strings.Contains(string(data), "maximum resident set size") {
			t.Fatalf("metrics missing: %v\n%s", err, data)
		}
	}
}

func TestCILocalReleaseApexLaneKeepsExplicitDataWeaveDeferrals(t *testing.T) {
	const name = "TestRunDataWeaveSourceSourceNames"
	events := `{"Action":"output","Package":"` + fixturePackage + `","Test":"` + name + `","Output":"    dataweave_test.go:1: requires explicitly installed DataWeave toolchain\n"}` + "\n" +
		`{"Action":"skip","Package":"` + fixturePackage + `","Test":"` + name + `"}` + "\n" +
		`{"Action":"pass","Package":"` + fixturePackage + `"}` + "\n"
	for _, configured := range []bool{false, true} {
		home := ""
		if configured {
			home = "/configured"
		}
		out, err, _, artifacts := runLocalReleaseLaneFixture(t, []string{"local-release-lane", "apex-0"}, localReleaseLaneFixture{
			plan:      strings.ReplaceAll(validFixturePlan(), "TestAlpha", name),
			discovery: name + "\nTestBeta\nok  " + fixturePackage + "\n",
			events:    events, env: []string{"GLADE_DATAWEAVE_APEX_TEST_HOME=" + home},
		})
		if configured {
			if err == nil || !strings.Contains(out, "skipped test results") {
				t.Fatalf("configured DataWeave skip accepted: %v\n%s", err, out)
			}
			continue
		}
		if err != nil {
			t.Fatalf("explicit DataWeave deferral failed: %v\n%s", err, out)
		}
		data, err := os.ReadFile(filepath.Join(artifacts, "apex-0", "validation-summary.json"))
		if err != nil || !strings.Contains(string(data), `"valid": true`) || !strings.Contains(string(data), name) || !strings.Contains(string(data), `"deferred"`) {
			t.Fatalf("deferral missing from shard summary: %v\n%s", err, data)
		}
	}
}

// Full server validation must execute L08; the ordinary CI lane routes it to
// Browser instead. Exercise the commands with no inherited browser opt-in.
func TestCIL08FullServerRoutesRequireBrowser(t *testing.T) {
	for _, route := range []string{"core", "test", "local-release", "local-release-lane"} {
		t.Run(route, func(t *testing.T) {
			args := []string{route}
			if route == "local-release-lane" {
				args = append(args, "server-playground")
			}
			out, err, calls, artifacts := runLocalReleaseLaneFixture(t, args, localReleaseLaneFixture{env: []string{"GLADE_LWC_BROWSER="}})
			if err != nil {
				t.Fatalf("route: %v\n%s", err, out)
			}
			data, err := os.ReadFile(filepath.Join(filepath.Dir(artifacts), "browser-environment"))
			if err != nil {
				t.Fatal(err)
			}
			commands, environments := strings.Split(strings.TrimSpace(calls), "\n"), strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
			if len(commands) != len(environments) {
				t.Fatalf("commands/environments: %q / %q", calls, data)
			}
			found := false
			for i, command := range commands {
				if strings.Contains(command, "./internal/server") {
					found = true
					if strings.Contains(command, " -skip") || strings.Contains(command, " -run") {
						t.Errorf("full server route filters conformance: %s", command)
					}
					if environments[i] != "1" {
						t.Errorf("server route did not enable browser: %s", command)
					}
				} else if environments[i] != "" {
					t.Errorf("browser opt-in leaked to unrelated route: %s", command)
				}
			}
			if !found {
				t.Fatal("server route missing")
			}
		})
	}
}
