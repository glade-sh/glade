package gladecli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/testdaemon"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/watch"
)

func TestDaemonEquivalenceMatrix(t *testing.T) {
	if testing.Short() {
		t.Skip("infrastructure test; full suite runs in acceptance lanes")
	}

	scenarios := []daemonEquivalenceScenario{
		{
			name: "baseline_cache",
			classes: map[string]string{
				"AlphaTest": `@isTest private class AlphaTest {
  @isTest static void passes() { System.assertEquals(2, 1 + 1); }
  @isTest static void alsoPasses() { System.assertEquals('alpha', 'al' + 'pha'); }
}`,
				"BetaTest": `@isTest private class BetaTest {
  @isTest static void passes() { System.assertEquals(3, 1 + 2); }
}`,
			},
			wantExit:           0,
			wantTotal:          3,
			wantPass:           3,
			wantEnvelopeStatus: "passed",
		},
		{
			name: "selector_exact_method",
			classes: map[string]string{
				"AlphaTest": `@isTest private class AlphaTest {
  @isTest static void passes() { System.assert(true); }
  @isTest static void unselected() { System.assert(false); }
}`,
				"BetaTest": `@isTest private class BetaTest {
  @isTest static void unselected() { System.assert(false); }
}`,
			},
			args:               []string{"--class", "AlphaTest", "--method", "passes"},
			wantExit:           0,
			wantTotal:          1,
			wantPass:           1,
			wantCase:           "AlphaTest.passes",
			wantEnvelopeStatus: "passed",
		},
		{
			name: "class_file_missing_entry",
			classes: map[string]string{
				"AlphaTest": `@isTest private class AlphaTest { @isTest static void passes() { System.assert(true); } }`,
			},
			clientInputs:       true,
			classFileEntries:   []string{"AlphaTest", "MissingTest"},
			wantExit:           1,
			wantTotal:          1,
			wantEnvelopeStatus: "failed",
			wantCaseStatus:     testreport.StatusRuntimeError,
			wantProblemType:    "Selector",
			wantProblemMessage: `no test class matched --class-file entry "MissingTest"`,
		},
		{
			name: "class_file_filter_empty",
			classes: map[string]string{
				"AlphaTest": `@isTest private class AlphaTest { @isTest static void passes() { System.assert(true); } }`,
				"BetaTest":  `@isTest private class BetaTest { @isTest static void passes() { System.assert(true); } }`,
			},
			args:               []string{"--filter", "NoSuch"},
			clientInputs:       true,
			classFileEntries:   []string{"AlphaTest", "BetaTest"},
			wantExit:           0,
			wantTotal:          0,
			wantEnvelopeStatus: "empty",
		},
		{
			name: "class_filter_empty",
			classes: map[string]string{
				"AlphaTest": `@isTest private class AlphaTest { @isTest static void passes() { System.assert(true); } }`,
			},
			args:               []string{"--class", "AlphaTest", "--filter", "NoSuch"},
			wantExit:           0,
			wantTotal:          0,
			wantEnvelopeStatus: "empty",
		},
		{
			name: "timeout",
			classes: map[string]string{
				"TimeoutTest": `@isTest private class TimeoutTest {
  @isTest static void neverFinishes() {
    Integer work = 0;
    while (true) {
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
      work = work + 1;
    }
  }
}`,
			},
			args:               []string{"--test-timeout", "20ms"},
			wantExit:           1,
			wantTotal:          1,
			wantCaseStatus:     testreport.StatusUnsupported,
			wantProblemType:    "Canceled",
			wantProblemMessage: "context deadline exceeded: per-test wall-clock cap 20ms (--test-timeout flag) exceeded; raise --test-timeout above 20ms, or disable it with --test-timeout 0",
			wantEnvelopeStatus: "failed",
		},
		{
			name: "strict_limit",
			classes: map[string]string{
				"StrictLimitTest": `@isTest private class StrictLimitTest {
  @isTest static void exceedsQueryLimit() {
    List<Account> firstQuery = [SELECT Id FROM Account];
    List<Account> secondQuery = [SELECT Id FROM Account];
    System.assertEquals(0, firstQuery.size() + secondQuery.size());
  }
}`,
			},
			args:               []string{"--limit-mode", "strict", "--limit-queries", "1"},
			wantExit:           100,
			wantTotal:          1,
			wantCaseStatus:     testreport.StatusFail,
			wantProblemType:    "System.LimitException",
			wantProblemMessage: "Too many queries: 2 out of 1",
			wantEnvelopeStatus: "failed",
		},
		{
			name: "parallel",
			classes: map[string]string{
				"AlphaTest": `@isTest private class AlphaTest { @isTest static void passes() { System.assert(true); } }`,
				"BetaTest":  `@isTest private class BetaTest { @isTest static void passes() { System.assert(true); } }`,
				"GammaTest": `@isTest private class GammaTest { @isTest static void passes() { System.assert(true); } }`,
				"DeltaTest": `@isTest private class DeltaTest { @isTest static void passes() { System.assert(true); } }`,
			},
			clientInputs:       true,
			args:               []string{"--parallelism", "4", "--parallel-methods"},
			wantExit:           0,
			wantTotal:          4,
			wantPass:           4,
			wantEnvelopeStatus: "passed",
		},
	}
	modes := []daemonEquivalenceMode{
		{name: "local", args: []string{"--no-serve"}},
		{name: "in_process_daemon", args: []string{"--daemon"}},
		{name: "auto_connect", realServer: true},
		{name: "explicit_connect", args: []string{"--connect"}, realServer: true},
	}
	if len(scenarios) != 8 {
		t.Fatalf("scenario count = %d, want exactly 8", len(scenarios))
	}
	if len(modes) != 4 {
		t.Fatalf("mode count = %d, want exactly 4", len(modes))
	}

	for _, scenario := range scenarios {
		scenario := scenario
		t.Run(scenario.name, func(t *testing.T) {
			var oracle daemonEquivalenceSnapshot
			oracleReady := false
			for modeIndex, mode := range modes {
				mode := mode
				started := false
				completed := false
				t.Run(mode.name, func(t *testing.T) {
					started = true
					if modeIndex != 0 && !oracleReady {
						t.Fatalf("%s requires the local mode as its oracle; include /local in the -run selector", mode.name)
					}
					got := runDaemonEquivalenceInvocation(t, scenario, mode)
					assertDaemonEquivalenceScenario(t, scenario, mode, got)
					if modeIndex == 0 {
						oracle = got
						oracleReady = true
					} else if !reflect.DeepEqual(got, oracle) {
						t.Errorf("%s diverged from local oracle (-want +got):\nwant %s\n got %s", mode.name, formatDaemonEquivalenceSnapshot(oracle), formatDaemonEquivalenceSnapshot(got))
					}
					completed = true
				})
				if started && !completed {
					t.FailNow()
				}
			}
		})
	}
}

func TestDaemonClassShardFilesEquivalent(t *testing.T) {
	modes := []daemonEquivalenceMode{
		{name: "local", args: []string{"--no-serve"}},
		{name: "in_process_daemon", args: []string{"--daemon"}},
		{name: "auto_connect", realServer: true},
		{name: "explicit_connect", args: []string{"--connect"}, realServer: true},
	}
	for _, selection := range []struct {
		name string
		args []string
	}{
		{name: "all_tests"},
		{name: "filter", args: []string{"--filter", "AlphaTest"}},
	} {
		t.Run(selection.name, func(t *testing.T) {
			var oracle []daemonEquivalenceShardFile
			for index, mode := range modes {
				mode.args = append(append([]string(nil), mode.args...), selection.args...)
				got := runDaemonEquivalenceShardPlan(t, mode, "")
				if index == 0 {
					oracle = got
				} else if !reflect.DeepEqual(got, oracle) {
					t.Fatalf("%s class shards differ from local:\nwant %#v\n got %#v", mode.name, oracle, got)
				}
			}
		})
	}
}

func TestDaemonClassShardFilesSelectedRoutesRejectLocalFallback(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, route := range []daemonEquivalenceMode{
			{name: "auto_connect", realServer: true},
			{name: "explicit_connect", args: []string{"--connect"}, realServer: true},
		} {
			t.Run(api+"/filter/"+route.name, func(t *testing.T) {
				local := daemonEquivalenceMode{name: "local", args: []string{"--no-serve", "--filter", "AlphaTest"}}
				oracle := runDaemonEquivalenceShardPlan(t, local, api)
				route.args = append(append([]string(nil), route.args...), "--filter", "AlphaTest")
				got := runDaemonEquivalenceShardPlan(t, route, api)
				if !reflect.DeepEqual(got, oracle) {
					t.Fatalf("connected shard plan differs from local oracle:\nwant %#v\n got %#v", oracle, got)
				}
				// Mutate the connected matrix row to load the local project.
				route.args = append([]string(nil), local.args...)
				fallback := runDaemonEquivalenceShardPlan(t, route, api)
				if reflect.DeepEqual(fallback, oracle) {
					t.Fatal("filtered shard-plan matrix accepted local fallback despite routing poison")
				}
			})
		}
	}
}

func TestInProcessDaemonPreservesProgress(t *testing.T) {
	fixture := newDaemonEquivalenceFixture(t, daemonEquivalenceScenario{
		classes: map[string]string{
			"ProgressTest": `@isTest private class ProgressTest {
  @isTest static void firstPasses() { System.assert(true); }
  @isTest static void secondPasses() { System.assert(true); }
}`,
			"OtherProgressTest": `@isTest private class OtherProgressTest { @isTest static void passes() { System.assert(true); } }`,
		},
	})
	var stdout, stderr bytes.Buffer
	exit := Run(context.Background(), []string{
		"test", "--project", fixture.projectRoot, "--daemon", "--progress-json",
	}, &stdout, &stderr)
	if exit != 0 {
		t.Fatalf("progress run exit=%d stdout=%s stderr=%s", exit, stdout.String(), stderr.String())
	}
	for _, want := range []string{`"label":"compile test harness"`, `"label":"3 passed, 0 failed, 0 errors`} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("progress stderr missing %q:\n%s", want, stderr.String())
		}
	}
	type progressEvent struct {
		Kind     string `json:"kind"`
		Label    string `json:"label"`
		Current  int    `json:"current"`
		Total    int    `json:"total"`
		ExitCode *int   `json:"exitCode"`
	}
	var sawRunningTotal, sawCompletion, sawDone bool
	for _, line := range strings.Split(strings.TrimSpace(stderr.String()), "\n") {
		var event progressEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatalf("decode progress event %q: %v", line, err)
		}
		if event.Kind == "phase_tick" && event.Label == "Running tests" && event.Current == 0 && event.Total == 3 {
			sawRunningTotal = true
		}
		if event.Kind == "phase_tick" && event.Label == "tests complete" && event.Current == 3 && event.Total == 3 {
			sawCompletion = true
		}
		if event.Kind == "done" && strings.HasPrefix(event.Label, "3 passed, 0 failed, 0 errors") && event.ExitCode != nil && *event.ExitCode == 0 {
			sawDone = true
		}
	}
	if !sawRunningTotal || !sawCompletion || !sawDone {
		t.Fatalf("progress totals running=%t completion=%t done=%t:\n%s", sawRunningTotal, sawCompletion, sawDone, stderr.String())
	}
}

func TestNoCacheRoutingContract(t *testing.T) {
	t.Run("suppresses_auto_connect", func(t *testing.T) {
		fixture := newDaemonEquivalenceFixture(t, daemonEquivalenceScenario{
			classes: map[string]string{
				"CachedTest": `@isTest private class CachedTest { @isTest static void passes() { System.assert(true); } }`,
			},
		})
		stopServer := startDaemonEquivalenceServer(t, fixture.projectRoot)
		defer stopServer()
		writeDaemonEquivalenceFile(t, filepath.Join(fixture.projectRoot, "force-app/main/default/classes/FreshLocalTest.cls"),
			`@isTest private class FreshLocalTest { @isTest static void passes() { System.assert(true); } }`)

		local := runNoCacheRoutingInvocation(t, fixture.projectRoot, 2, "--no-cache")
		assertNoCacheRoutingResult(t, local, 2, "CachedTest.passes", "FreshLocalTest.passes")

		connected := runNoCacheRoutingInvocation(t, fixture.projectRoot, 1, "--connect", "--no-cache")
		assertNoCacheRoutingResult(t, connected, 1, "CachedTest.passes")
	})

	t.Run("compatible_mode_parity", func(t *testing.T) {
		scenario := daemonEquivalenceScenario{
			name: "no_cache_compatible_modes",
			classes: map[string]string{
				"AlphaTest": `@isTest private class AlphaTest { @isTest static void passes() { System.assert(true); } }`,
				"BetaTest":  `@isTest private class BetaTest { @isTest static void passes() { System.assert(true); } }`,
				"GammaTest": `@isTest private class GammaTest { @isTest static void passes() { System.assert(true); } }`,
				"DeltaTest": `@isTest private class DeltaTest { @isTest static void passes() { System.assert(true); } }`,
			},
			clientInputs: true,
			args:         []string{"--parallelism", "4", "--parallel-methods", "--no-cache"},
			wantExit:     0,
			wantTotal:    4,
			wantPass:     4,
		}
		modes := []daemonEquivalenceMode{
			{name: "local", args: []string{"--no-serve"}},
			{name: "in_process_daemon", args: []string{"--daemon"}},
			{name: "explicit_connect", args: []string{"--connect"}, realServer: true},
		}
		oracle := runDaemonEquivalenceInvocation(t, scenario, modes[0])
		assertDaemonEquivalenceScenario(t, scenario, modes[0], oracle)
		for _, mode := range modes[1:] {
			got := runDaemonEquivalenceInvocation(t, scenario, mode)
			assertDaemonEquivalenceScenario(t, scenario, mode, got)
			if !reflect.DeepEqual(got, oracle) {
				t.Errorf("%s diverged from no-cache local oracle (-want +got):\nwant %s\n got %s", mode.name, formatDaemonEquivalenceSnapshot(oracle), formatDaemonEquivalenceSnapshot(got))
			}
		}
	})
}

// A connected invocation selects the published index; loading the local project
// would also discover the additional failing test written after server startup.
func TestConnectedRunUsesPublishedTestSelection(t *testing.T) {
	fixture := newDaemonEquivalenceFixture(t, daemonEquivalenceScenario{
		classes: map[string]string{
			"PublishedTest": `@IsTest private class PublishedTest { @IsTest static void passes() { System.assert(true); } }`,
		},
	})
	stopServer := startDaemonEquivalenceServer(t, fixture.projectRoot)
	defer stopServer()
	addDaemonEquivalenceUnpublishedTest(t, fixture.projectRoot)
	connected := runNoCacheRoutingInvocation(t, fixture.projectRoot, 1, "--connect", "--no-cache")
	assertNoCacheRoutingResult(t, connected, 1, "PublishedTest.passes")
	var stdout, stderr bytes.Buffer
	exit := Run(context.Background(), []string{"test", "--project", fixture.projectRoot, "--json", "--no-progress", "--no-serve", "--no-cache"}, &stdout, &stderr)
	var envelope struct {
		Summary testreport.Summary `json:"summary"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("decode local control: %v; stdout=%s stderr=%s", err, stdout.String(), stderr.String())
	}
	if exit != 100 || envelope.Summary.Total != 2 || envelope.Summary.Passed != 1 || envelope.Summary.Failed != 1 {
		t.Fatalf("local control exit=%d summary=%+v; stdout=%s stderr=%s", exit, envelope.Summary, stdout.String(), stderr.String())
	}
}

func runNoCacheRoutingInvocation(t *testing.T, root string, wantNamedPasses int, extraArgs ...string) testreport.Run {
	t.Helper()
	args := []string{"test", "--project", root, "--json", "--no-progress"}
	args = append(args, extraArgs...)
	var stdout, stderr bytes.Buffer
	exit := Run(context.Background(), args, &stdout, &stderr)
	var envelope struct {
		Status   string             `json:"status"`
		ExitCode int                `json:"exitCode"`
		Summary  testreport.Summary `json:"summary"`
		Data     testreport.Run     `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("decode no-cache JSON envelope: %v\nstdout=%s\nstderr=%s", err, stdout.String(), stderr.String())
	}
	if exit != 0 || envelope.ExitCode != exit || envelope.Status != "passed" {
		t.Fatalf("no-cache exit/status = %d/%d/%q; stdout=%s stderr=%s", exit, envelope.ExitCode, envelope.Status, stdout.String(), stderr.String())
	}
	want := testreport.Summary{Total: wantNamedPasses, Passed: wantNamedPasses, DurationMS: envelope.Data.Summary().DurationMS}
	if envelope.Summary != want {
		t.Fatalf("no-cache envelope summary = %+v, want %+v", envelope.Summary, want)
	}
	return envelope.Data
}

func assertNoCacheRoutingResult(t *testing.T, run testreport.Run, wantTotal int, wantCases ...string) {
	t.Helper()
	summary := run.Summary()
	if summary.Total != wantTotal || summary.Passed != wantTotal || summary.Failed != 0 || summary.Errors != 0 {
		t.Fatalf("no-cache summary = %#v, want %d passes", summary, wantTotal)
	}
	gotCases := make(map[string]bool, summary.Total)
	for _, suite := range run.Suites {
		for _, testCase := range suite.Cases {
			gotCases[testCase.ClassName+"."+testCase.MethodName] = true
		}
	}
	wantCaseSet := make(map[string]bool, len(wantCases))
	for _, testCase := range wantCases {
		wantCaseSet[testCase] = true
	}
	if !reflect.DeepEqual(gotCases, wantCaseSet) {
		t.Fatalf("no-cache cases = %#v, want %#v", gotCases, wantCaseSet)
	}
}

type daemonEquivalenceScenario struct {
	sourceAPIVersion   string
	name               string
	classes            map[string]string
	args               []string
	clientInputs       bool
	classFileEntries   []string
	wantExit           int
	wantTotal          int
	wantPass           int
	wantEnvelopeStatus string
	wantCase           string
	wantCaseStatus     testreport.Status
	wantProblemType    string
	wantProblemMessage string
}

type daemonEquivalenceMode struct {
	name       string
	args       []string
	realServer bool
}

type daemonEquivalenceSnapshot struct {
	Exit      int
	Status    string
	Summary   testreport.Summary
	Run       testreport.Run
	Selection watch.TestSelection
	Stderr    string
	Artifacts daemonEquivalenceArtifacts
}

type daemonEquivalenceArtifacts struct {
	LastFailed      *lastFailedState
	DurationHistory *cliDurationHistory
	ClassFile       string
	HistoryInput    string
}

func runDaemonEquivalenceInvocation(t *testing.T, scenario daemonEquivalenceScenario, mode daemonEquivalenceMode) daemonEquivalenceSnapshot {
	t.Helper()
	fixture := newDaemonEquivalenceFixture(t, scenario)
	var stopServer func()
	if mode.realServer {
		stopServer = startDaemonEquivalenceServer(t, fixture.projectRoot)
		defer stopServer()
		poisonDaemonRoutingLocalLoad(t, fixture.projectRoot)
	}
	args := []string{"test", "--project", fixture.projectRoot, "--json", "--no-progress"}
	args = append(args, scenario.args...)
	if scenario.clientInputs {
		args = append(args, "--class-file", fixture.classFile, "--duration-history", fixture.durationHistory)
	}
	args = append(args, mode.args...)
	var stdout, stderr bytes.Buffer
	exit := Run(context.Background(), args, &stdout, &stderr)
	var envelope struct {
		Status   string             `json:"status"`
		ExitCode int                `json:"exitCode"`
		Summary  testreport.Summary `json:"summary"`
		Data     testreport.Run     `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("%s/%s decode JSON envelope: %v\nstdout=%s\nstderr=%s", scenario.name, mode.name, err, stdout.String(), stderr.String())
	}
	if envelope.ExitCode != exit {
		t.Fatalf("%s/%s envelope exit=%d process exit=%d", scenario.name, mode.name, envelope.ExitCode, exit)
	}
	run := normalizeDaemonEquivalenceRun(t, envelope.Data, fixture.baseRoot)
	derivedSummary := run.Summary()
	derivedSummary.DurationMS = 0
	envelope.Summary.DurationMS = 0
	if !reflect.DeepEqual(envelope.Summary, derivedSummary) {
		t.Fatalf("%s/%s envelope summary = %#v, data summary = %#v", scenario.name, mode.name, envelope.Summary, derivedSummary)
	}
	return daemonEquivalenceSnapshot{
		Exit:      exit,
		Status:    envelope.Status,
		Summary:   envelope.Summary,
		Run:       run,
		Selection: watch.TestSelection{},
		Stderr:    strings.ReplaceAll(stderr.String(), fixture.baseRoot, "$ROOT"),
		Artifacts: readDaemonEquivalenceArtifacts(t, fixture),
	}
}

func assertDaemonEquivalenceScenario(t *testing.T, scenario daemonEquivalenceScenario, mode daemonEquivalenceMode, got daemonEquivalenceSnapshot) {
	t.Helper()
	if got.Exit != scenario.wantExit || got.Summary.Total != scenario.wantTotal || got.Summary.Passed != scenario.wantPass {
		t.Errorf("%s/%s exit/summary = %d/%#v", scenario.name, mode.name, got.Exit, got.Summary)
	}
	if scenario.wantEnvelopeStatus != "" && got.Status != scenario.wantEnvelopeStatus {
		t.Errorf("%s/%s envelope status = %q, want %q", scenario.name, mode.name, got.Status, scenario.wantEnvelopeStatus)
	}
	if len(got.Run.Dependencies) == 0 && scenario.wantTotal > 0 && scenario.wantProblemType != "Selector" {
		t.Errorf("%s/%s omitted the fixture dependency", scenario.name, mode.name)
	}
	if scenario.wantCase != "" {
		if len(got.Run.Suites) != 1 || len(got.Run.Suites[0].Cases) != 1 {
			t.Errorf("%s/%s exact selector run = %#v", scenario.name, mode.name, got.Run)
		} else {
			gotCase := got.Run.Suites[0].Cases[0]
			if gotCase.ClassName+"."+gotCase.MethodName != scenario.wantCase {
				t.Errorf("%s/%s selected case = %s.%s", scenario.name, mode.name, gotCase.ClassName, gotCase.MethodName)
			}
		}
	}
	if scenario.wantCaseStatus != "" {
		testCase := firstDaemonEquivalenceCase(got.Run)
		if testCase == nil {
			t.Errorf("%s/%s omitted the expected result case", scenario.name, mode.name)
		} else {
			if testCase.Status != scenario.wantCaseStatus {
				t.Errorf("%s/%s case status = %q, want %q", scenario.name, mode.name, testCase.Status, scenario.wantCaseStatus)
			}
			if testCase.Problem == nil {
				t.Errorf("%s/%s case problem is nil", scenario.name, mode.name)
			} else if testCase.Problem.Type != scenario.wantProblemType || testCase.Problem.Message != scenario.wantProblemMessage {
				t.Errorf("%s/%s case problem = %#v, want type %q message %q", scenario.name, mode.name, testCase.Problem, scenario.wantProblemType, scenario.wantProblemMessage)
			}
		}
	}
}

type daemonEquivalenceFixture struct {
	baseRoot        string
	projectRoot     string
	classFile       string
	durationHistory string
}

func newDaemonEquivalenceFixture(t *testing.T, scenario daemonEquivalenceScenario) daemonEquivalenceFixture {
	t.Helper()
	// Each fixture has its own project path, so the runtimes cached for it are
	// dead weight once the test that owns the fixture ends.
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	baseRoot := t.TempDir()
	projectRoot := filepath.Join(baseRoot, "project")
	dependencyRoot := filepath.Join(baseRoot, "dependency")
	writeDaemonEquivalenceFile(t, filepath.Join(projectRoot, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeDaemonEquivalenceFile(t, filepath.Join(projectRoot, "glade.yml"), "project:\n  managedPackageDependencies: [\"dep:../dependency:1.0\"]\n")
	writeDaemonEquivalenceFile(t, filepath.Join(dependencyRoot, "sfdx-project.json"), `{"namespace":"dep","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeDaemonEquivalenceFile(t, filepath.Join(dependencyRoot, "force-app/main/default/classes/Dependency.cls"), "global class Dependency { global static Integer value() { return 7; } }\n")
	for className, source := range scenario.classes {
		writeDaemonEquivalenceFile(t, filepath.Join(projectRoot, "force-app/main/default/classes", className+".cls"), source+"\n")
	}
	if scenario.sourceAPIVersion != "" {
		writeDaemonEquivalenceFile(t, filepath.Join(projectRoot, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, scenario.sourceAPIVersion))
		for className := range scenario.classes {
			writeDaemonEquivalenceFile(t, filepath.Join(projectRoot, "force-app/main/default/classes", className+".cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, scenario.sourceAPIVersion))
		}
	}
	fixture := daemonEquivalenceFixture{baseRoot: baseRoot, projectRoot: projectRoot}
	if scenario.clientInputs {
		fixture.classFile = filepath.Join(baseRoot, "client", "classes.txt")
		fixture.durationHistory = filepath.Join(baseRoot, "client", "durations.json")
		classFileEntries := scenario.classFileEntries
		if len(classFileEntries) == 0 {
			classFileEntries = []string{"DeltaTest", "AlphaTest", "GammaTest", "BetaTest"}
		}
		writeDaemonEquivalenceFile(t, fixture.classFile, strings.Join(classFileEntries, "\n")+"\n")
		writeDaemonEquivalenceFile(t, fixture.durationHistory, `{
  "classDurations": {"AlphaTest": 40, "BetaTest": 30, "GammaTest": 20, "DeltaTest": 10},
  "methodDurations": {"AlphaTest.passes": 4, "BetaTest.passes": 3, "GammaTest.passes": 2, "DeltaTest.passes": 1}
}
`)
	}
	return fixture
}

func startDaemonEquivalenceServer(t *testing.T, root string) func() {
	t.Helper()
	return startDaemonEquivalenceServerWithProgress(t, root, nil)
}

func startDaemonEquivalenceServerWithProgress(t *testing.T, root string, progress func(apextest.TestProgress)) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	server, err := testdaemon.NewServer(testdaemon.ServerConfig{Root: root, Warm: false, Watch: false, RunProgress: progress})
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		if err := server.Close(); err != nil {
			t.Errorf("close daemon equivalence server: %v", err)
		}
	})
	errCh := make(chan error, 1)
	go func() { errCh <- server.ListenAndServe(ctx, io.Discard) }()
	waitForServer(t, ctx, testdaemon.ServeSocketPath(root))
	return func() {
		cancel()
		select {
		case err := <-errCh:
			if err != nil {
				t.Errorf("serve exit: %v", err)
			}
		case <-time.After(testutil.Deadline(5 * time.Second)):
			if err := server.Close(); err != nil {
				t.Errorf("force-close daemon equivalence server: %v", err)
			}
			t.Error("server did not stop")
		}
	}
}

func addDaemonEquivalenceLocalTest(t *testing.T, root string) {
	t.Helper()
	poisonDaemonRoutingLocalLoad(t, root)
}

func addDaemonEquivalenceUnpublishedTest(t *testing.T, root string) {
	t.Helper()
	// Selection tests need two runtime results locally, without a compile error.
	writeDaemonEquivalenceFile(t, filepath.Join(root, "force-app/main/default/classes/UnpublishedTest.cls"),
		`@IsTest private class UnpublishedTest { @IsTest static void fails() { System.assert(false); } }`)
}

func normalizeDaemonEquivalenceRun(t *testing.T, run testreport.Run, baseRoot string) testreport.Run {
	t.Helper()
	run.DurationMS = 0
	for suiteIndex := range run.Suites {
		run.Suites[suiteIndex].DurationMS = 0
		for caseIndex := range run.Suites[suiteIndex].Cases {
			run.Suites[suiteIndex].Cases[caseIndex].DurationMS = 0
		}
	}
	data, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	data = bytes.ReplaceAll(data, []byte(baseRoot), []byte("$ROOT"))
	if err := json.Unmarshal(data, &run); err != nil {
		t.Fatal(err)
	}
	return run
}

func readDaemonEquivalenceArtifacts(t *testing.T, fixture daemonEquivalenceFixture) daemonEquivalenceArtifacts {
	t.Helper()
	artifacts := daemonEquivalenceArtifacts{}
	failedStatePath, err := lastFailedPath(fixture.projectRoot)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(failedStatePath); err == nil {
		var state lastFailedState
		if err := json.Unmarshal(data, &state); err != nil {
			t.Fatal(err)
		}
		state.ProjectRoot = strings.ReplaceAll(state.ProjectRoot, fixture.baseRoot, "$ROOT")
		state.UpdatedAt = time.Time{}
		artifacts.LastFailed = &state
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	durationPath := defaultCLIDurationHistoryPath(fixture.projectRoot)
	if history, err := loadCLIDurationHistory(durationPath); err == nil {
		for key := range history.Classes {
			history.Classes[key] = 0
		}
		for key := range history.Methods {
			history.Methods[key] = 0
		}
		artifacts.DurationHistory = &history
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if fixture.classFile != "" {
		data, err := os.ReadFile(fixture.classFile)
		if err != nil {
			t.Fatal(err)
		}
		artifacts.ClassFile = string(data)
	}
	if fixture.durationHistory != "" {
		data, err := os.ReadFile(fixture.durationHistory)
		if err != nil {
			t.Fatal(err)
		}
		artifacts.HistoryInput = string(data)
	}
	return artifacts
}

func firstDaemonEquivalenceCase(run testreport.Run) *testreport.Case {
	for suiteIndex := range run.Suites {
		for caseIndex := range run.Suites[suiteIndex].Cases {
			return &run.Suites[suiteIndex].Cases[caseIndex]
		}
	}
	return nil
}

func formatDaemonEquivalenceSnapshot(snapshot daemonEquivalenceSnapshot) string {
	data, _ := json.MarshalIndent(snapshot, "", "  ")
	return string(data)
}

type daemonEquivalenceShardFile struct {
	Name   string
	Bytes  string
	SHA256 string
}

func runDaemonEquivalenceShardPlan(t *testing.T, mode daemonEquivalenceMode, sourceAPIVersion string) []daemonEquivalenceShardFile {
	t.Helper()
	scenario := daemonEquivalenceScenario{
		sourceAPIVersion: sourceAPIVersion,
		classes: map[string]string{
			"AlphaTest": `@isTest private class AlphaTest { @isTest static void passes() { System.assert(true); } }`,
			"BetaTest":  `@isTest private class BetaTest { @isTest static void passes() { System.assert(true); } }`,
			"GammaTest": `@isTest private class GammaTest { @isTest static void passes() { System.assert(true); } }`,
			"DeltaTest": `@isTest private class DeltaTest { @isTest static void passes() { System.assert(true); } }`,
		},
	}
	fixture := newDaemonEquivalenceFixture(t, scenario)
	historyPath := filepath.Join(fixture.baseRoot, "client", "shard-history.json")
	writeDaemonEquivalenceFile(t, historyPath, `{"classDurations":{"AlphaTest":40,"BetaTest":30,"GammaTest":20,"DeltaTest":10}}`)
	shardDir := filepath.Join(fixture.baseRoot, "client", "shards")
	args := []string{
		"test", "--project", fixture.projectRoot, "--json", "--no-progress",
		"--write-class-shards", shardDir, "--shard-count", "3", "--duration-history", historyPath,
	}
	var stopServer func()
	if mode.realServer {
		stopServer = startDaemonEquivalenceServer(t, fixture.projectRoot)
		defer stopServer()
		poisonDaemonRoutingLocalLoad(t, fixture.projectRoot)
		// Planning discovers classes without compiling the malformed trigger.
		// Remove the published classes locally so filtered discovery also differs.
		for className := range scenario.classes {
			if err := os.Remove(filepath.Join(fixture.projectRoot, "force-app/main/default/classes", className+".cls")); err != nil {
				t.Fatal(err)
			}
		}
	}
	args = append(args, mode.args...)
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), args, &stdout, &stderr); code != 0 {
		t.Fatalf("class shard exit=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	entries, err := os.ReadDir(shardDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("class shard files = %d, want 3", len(entries))
	}
	out := make([]daemonEquivalenceShardFile, 0, len(entries))
	for index, entry := range entries {
		wantName := fmt.Sprintf("shard-%03d.txt", index)
		if entry.Name() != wantName {
			t.Fatalf("class shard file %d = %q, want %q", index, entry.Name(), wantName)
		}
		data, err := os.ReadFile(filepath.Join(shardDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(data)
		out = append(out, daemonEquivalenceShardFile{Name: entry.Name(), Bytes: string(data), SHA256: hex.EncodeToString(digest[:])})
	}
	if err := filepath.WalkDir(fixture.projectRoot, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(entry.Name(), "shard-") {
			return fmt.Errorf("server-side shard artifact crossed client boundary: %s", path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func writeDaemonEquivalenceFile(t *testing.T, path, content string) {
	t.Helper()
	releaseStaleRuntimeCaches(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
