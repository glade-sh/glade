package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/cliui"
	"github.com/glade-sh/glade/internal/cpurisk"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/enterprise"
	"github.com/glade-sh/glade/internal/flagparse"
	"github.com/glade-sh/glade/internal/frontendcache"
	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testdaemon"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/trace"
	"github.com/glade-sh/glade/internal/tui"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
	"github.com/glade-sh/glade/internal/watch"
)

func runTest(ctx context.Context, args []string, w io.Writer, progressW io.Writer) (testreport.Run, error) {
	if output, ok := w.(*commandJSONBuffer); ok {
		return runTestWithProgress(ctx, args, w, progressW, func(reporter *cliTestProgressReporter) {
			// The CLI still has to write the staged result to stdout.
			output.testProgress = reporter
		}, nil)
	}
	return runTestWithProgress(ctx, args, w, progressW, nil, nil)
}

// restoredRuntimeClasses is how many selected classes still count as a small
// run.
const restoredRuntimeClasses = 8

// restoresRuntime decides whether a run with several workers starts from the
// compiled project of an earlier run. A few classes start much faster from it:
// compiling is most of their time. A run of the whole project compiles again,
// because its workers are slower on a restored runtime.
// GLADE_TEST_RESTORED_RUNTIME=1 and =0 decide for every run.
func restoresRuntime(setting string, classes []string, method string) bool {
	switch setting {
	case "1":
		return true
	case "0":
		return false
	}
	return method != "" || len(classes) != 0 && len(classes) <= restoredRuntimeClasses
}

func runTestWithProgress(ctx context.Context, args []string, w io.Writer, progressW io.Writer, handoffProgress func(*cliTestProgressReporter), afterTestStart func()) (finalRun testreport.Run, runErr error) {
	// Control commands do not start a run or produce terminal test reports.
	controlCommand := hasUIFlag(args)
	if len(args) > 0 {
		controlCommand = controlCommand || isHelpArg(args[0]) || args[0] == "clear-cache" || args[0] == "daemon" || args[0] == "serve"
	}
	if len(args) > 1 && (args[0] == "changed" || args[0] == "failed") {
		controlCommand = controlCommand || isHelpArg(args[1])
	}
	if controlCommand {
		if err := ctx.Err(); err != nil {
			return testreport.Run{}, err
		}
	}
	if len(args) > 0 && isHelpArg(args[0]) {
		_ = writeTestHelp(w)
		return testreport.Run{}, nil
	}
	if hasUIFlag(args) {
		for _, arg := range args {
			if arg == "--read-only" {
				return testreport.Run{}, flagparse.UsageError("--read-only cannot be combined with --ui")
			}
		}
		if err := runTUIView(ctx, args, tui.BoardTests, w, progressW); err != nil {
			return testreport.Run{}, err
		}
		return testreport.Run{}, nil
	}
	if len(args) > 0 && args[0] == "clear-cache" {
		rest := args[1:]
		if len(rest) > 0 && isHelpArg(rest[0]) {
			_ = writeTestHelp(w)
			return testreport.Run{}, nil
		}
		// Fence active frontend publications before the existing cache reset.
		frontendcache.Invalidate()
		if err := runTestClearCache(rest, w); err != nil {
			return testreport.Run{}, err
		}
		return testreport.Run{}, nil
	}
	if len(args) > 0 && args[0] == "daemon" {
		rest := args[1:]
		if len(rest) > 0 && isHelpArg(rest[0]) {
			_ = writeTestHelp(w)
			return testreport.Run{}, nil
		}
		if err := runTestDaemonCommand(ctx, rest, w); err != nil {
			return testreport.Run{}, err
		}
		return testreport.Run{}, nil
	}
	if len(args) > 0 && args[0] == "changed" {
		rest := args[1:]
		if len(rest) > 0 && isHelpArg(rest[0]) {
			_ = writeTestHelp(w)
			return testreport.Run{}, nil
		}
		rewritten, err := rewriteChangedTestArgs(rest)
		if err != nil {
			return testreport.Run{}, err
		}
		return runTestWithProgress(ctx, rewritten, w, progressW, handoffProgress, afterTestStart)
	}
	if len(args) > 0 && args[0] == "failed" {
		rest := args[1:]
		if len(rest) > 0 && isHelpArg(rest[0]) {
			_ = writeTestHelp(w)
			return testreport.Run{}, nil
		}
		rewritten := append([]string{}, rest...)
		rewritten = append(rewritten, "--last-failed")
		return runTestWithProgress(ctx, rewritten, w, progressW, handoffProgress, afterTestStart)
	}
	if len(args) > 0 && args[0] == "serve" {
		rest := args[1:]
		if len(rest) > 0 && isHelpArg(rest[0]) {
			_ = writeTestHelp(w)
			return testreport.Run{}, nil
		}
		if err := runTestServe(ctx, rest, progressW); err != nil {
			return testreport.Run{}, err
		}
		return testreport.Run{}, nil
	}

	root := "."
	filter := ""
	className := ""
	methodName := ""
	classFile := ""
	var selectedClasses []string
	emptyClassShard := false
	classFileProblem := ""
	shardCount := 0
	shardIndex := 0
	shardIndexSet := false
	durationHistoryPath := ""
	writeClassShardsDir := ""
	format := "console"
	junitPath := ""
	limitMode := vm.LimitMode("")
	limitProfile := ""
	var limitCaps vm.LimitCaps
	limitCapsSet := false
	watchMode := false
	watchOnce := false
	daemonMode := false
	connectMode := false
	noServe := false
	noCache := false
	debug := false
	progressMode := cliui.ProgressAuto
	traceBlocked := false
	slowTestThresholdMS := int64(0)
	changedSince := ""
	parallelMethods := true
	parallelismOverride := 0
	gcAggressive := false
	lastFailed := false
	wizard := false
	cpuProfilePath := ""
	memProfilePath := ""
	perfJSONPath := ""
	impactJSONPath := ""
	cpuRisk := false
	cpuRiskJSONPath := ""
	tracePath := ""
	servicesPath := ""
	debounce := watch.DefaultDebounce
	backend := watch.BackendAuto
	var compileDoneMS int64
	var perfRunStarted time.Time
	var perfSnapshot apextest.PerfCounters
	var historyWriteNS int64
	var perfExecution runPerfExecution
	parsed, err := flagparse.New("glade test").
		String("project", "p").
		String("filter", "f").
		String("class", "").
		String("method", "").
		String("class-file", "").
		String("shard-count", "").
		String("shard-index", "").
		String("duration-history", "").
		String("write-class-shards", "").
		Bool("json", "j").
		Bool("trace-blockers", "").
		String("slow-test-ms", "").
		String("changed-since", "c").
		Bool("parallel-methods", "").
		Bool("no-parallel-methods", "").
		String("parallelism", "").
		String("test-timeout", "").
		String("runtime-rest-api-version", "").
		String("tooling-api-version", "").
		Bool("gc-aggressive", "").
		String("cpu-profile", "").
		String("mem-profile", "").
		String("perf-json", "").
		String("impact-json", "").
		Bool("cpu-risk", "").
		String("cpu-risk-json", "").
		String("trace", "").
		String("services", "").
		String("junit", "").
		Bool("code-coverage", "").
		Bool("synchronous", "").
		String("coverage-gate", "").
		String("limit-mode", "").
		String("limit-profile", "").
		String("limit-queries", "").
		String("limit-query-rows", "").
		String("limit-dml-statements", "").
		String("limit-dml-rows", "").
		String("limit-heap-size", "").
		String("limit-cpu-ms", "").
		String("limit-callouts", "").
		String("limit-email-invocations", "").
		String("limit-async-jobs", "").
		String("limit-future-calls", "").
		String("limit-queueable-jobs", "").
		String("limit-batch-jobs", "").
		String("limit-scheduled-jobs", "").
		String("limit-sosl-queries", "").
		String("limit-query-locator-rows", "").
		String("limit-run-as", "").
		String("limit-savepoints", "").
		String("limit-savepoint-rollbacks", "").
		String("limit-publish-immediate-dml", "").
		Bool("watch", "").
		Bool("watch-once", "").
		Bool("daemon", "").
		Bool("connect", "").
		Bool("no-serve", "").
		Bool("read-only", "").
		Bool("no-cache", "").
		Bool("last-failed", "").
		Bool("wizard", "").
		Bool("debug", "").
		Bool("progress", "").
		Bool("progress-json", "").
		Bool("no-progress", "").
		Bool("quiet", "q").
		String("debounce", "").
		String("watch-backend", "").
		Parse(args)
	if err != nil {
		return testreport.Run{}, err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	if parsed.String("project") != "" {
		root = parsed.String("project")
	}
	runtimeRESTAPIVersion, err := storage.ResolveRESTAPIVersion(parsed.String("runtime-rest-api-version"))
	if err != nil {
		return testreport.Run{}, usageErrorf("--runtime-rest-api-version: %v", err)
	}
	if strings.TrimSpace(parsed.String("runtime-rest-api-version")) == "" {
		// Preserve the optional wire field for clients that retain the default.
		runtimeRESTAPIVersion = ""
	}
	toolingAPIVersion, err := storage.NormalizeTestToolingAPIVersion(parsed.String("tooling-api-version"))
	if err != nil {
		return testreport.Run{}, usageErrorf("--tooling-api-version: %v", err)
	}
	filter = parsed.String("filter")
	className = strings.TrimSpace(parsed.String("class"))
	methodName = strings.TrimSpace(parsed.String("method"))
	classFile = strings.TrimSpace(parsed.String("class-file"))
	durationHistoryPath = strings.TrimSpace(parsed.String("duration-history"))
	writeClassShardsDir = strings.TrimSpace(parsed.String("write-class-shards"))
	if className != "" && classFile != "" {
		return testreport.Run{}, flagparse.UsageError("--class and --class-file cannot be combined")
	}
	if methodName != "" && className == "" {
		return testreport.Run{}, flagparse.UsageError("--method requires --class")
	}
	if classFile != "" {
		selection, readErr := readTestClassFile(classFile)
		err = readErr
		if err != nil {
			return testreport.Run{}, err
		}
		selectedClasses = selection.Classes
		emptyClassShard = selection.EmptyShard
		classFileProblem = selection.Problem
	}
	if className != "" {
		selectedClasses = []string{className}
	}
	if parsed.String("shard-count") != "" {
		parsedShardCount, err := strconv.Atoi(parsed.String("shard-count"))
		if err != nil || parsedShardCount <= 0 {
			return testreport.Run{}, flagparse.UsageError("--shard-count must be a positive integer")
		}
		if parsedShardCount > testdaemon.MaxClassShardCountV1 {
			return testreport.Run{}, usageErrorf("--shard-count cannot exceed %d", testdaemon.MaxClassShardCountV1)
		}
		shardCount = parsedShardCount
	}
	if parsed.String("shard-index") != "" {
		parsedShardIndex, err := strconv.Atoi(parsed.String("shard-index"))
		if err != nil || parsedShardIndex < 0 {
			return testreport.Run{}, flagparse.UsageError("--shard-index must be a non-negative integer")
		}
		shardIndex = parsedShardIndex
		shardIndexSet = true
	}
	if shardIndexSet && shardCount == 0 {
		return testreport.Run{}, flagparse.UsageError("--shard-index requires --shard-count")
	}
	if shardCount > 0 && shardIndex >= shardCount {
		return testreport.Run{}, usageErrorf("--shard-index must be between 0 and %d", shardCount-1)
	}
	if parsed.Bool("json") {
		format = "json"
		progressMode = cliui.ProgressOff
	}
	traceBlocked = parsed.Bool("trace-blockers")
	if parsed.String("slow-test-ms") != "" {
		parsedMS, err := strconv.ParseInt(parsed.String("slow-test-ms"), 10, 64)
		if err != nil || parsedMS < 0 {
			return testreport.Run{}, usageErrorf("--slow-test-ms must be a non-negative integer")
		}
		slowTestThresholdMS = parsedMS
	}
	changedSince = parsed.String("changed-since")
	if parsed.Bool("no-parallel-methods") {
		parallelMethods = false
	} else if parsed.Bool("parallel-methods") {
		parallelMethods = true
	}
	if parsed.String("parallelism") != "" {
		parsedParallelism, err := strconv.Atoi(parsed.String("parallelism"))
		if err != nil || parsedParallelism < 0 {
			return testreport.Run{}, usageErrorf("--parallelism must be a non-negative integer")
		}
		parallelismOverride = parsedParallelism
	}
	testTimeout, timeoutSource, err := resolveTestTimeout(parsed.String("test-timeout"), len(parsed.Strings("test-timeout")) > 0)
	if err != nil {
		return testreport.Run{}, err
	}
	timeoutOpts := testTimeoutOptions(testTimeout, timeoutSource)
	gcAggressive = parsed.Bool("gc-aggressive")
	cpuProfilePath = parsed.String("cpu-profile")
	memProfilePath = parsed.String("mem-profile")
	perfJSONPath = parsed.String("perf-json")
	if strings.TrimSpace(perfJSONPath) == "" {
		perfJSONPath = ""
	}
	impactJSONPath = strings.TrimSpace(parsed.String("impact-json"))
	cpuRisk = parsed.Bool("cpu-risk")
	cpuRiskJSONPath = strings.TrimSpace(parsed.String("cpu-risk-json"))
	tracePath = strings.TrimSpace(parsed.String("trace"))
	servicesPath = strings.TrimSpace(parsed.String("services"))
	junitPath = parsed.String("junit")
	coverageGate, err := testreport.ParseCoverageGate(parsed.String("coverage-gate"))
	if err != nil {
		return testreport.Run{}, flagparse.UsageError(err.Error())
	}
	codeCoverage := parsed.Bool("code-coverage") || coverageGate != ""
	if parsed.Bool("synchronous") && !codeCoverage {
		// The flag shapes only the coverage report; without coverage it would
		// do nothing and still ask a test server for a field it may not know.
		return testreport.Run{}, flagparse.UsageError("--synchronous requires --code-coverage or --coverage-gate; it shapes the coverage report and does not change how tests run")
	}
	progressMode = progressModeFromArgs(args, progressMode)
	if servicesPath != "" {
		if err := enterprise.ValidateServiceConfig(servicesPath); err != nil {
			return testreport.Run{}, err
		}
		cliui.NewRenderer(cliui.RendererOptions{Stderr: progressW, Mode: progressMode}).Render(cliui.Event{
			Kind:   cliui.EventInfo,
			Phase:  "test",
			Label:  "services config validated",
			Detail: "runtime virtualization hooks are not enabled yet",
		})
	}
	if parsed.String("limit-mode") != "" {
		mode, err := parseLimitMode(parsed.String("limit-mode"))
		if err != nil {
			return testreport.Run{}, err
		}
		limitMode = mode
	}
	limitProfile = strings.TrimSpace(parsed.String("limit-profile"))
	limitCaps, limitCapsSet, err = parseLimitCapsFromFlags(limitProfile, parsed.String)
	if err != nil {
		return testreport.Run{}, err
	}
	watchMode = parsed.Bool("watch")
	if parsed.Bool("watch-once") {
		watchMode = true
		watchOnce = true
	}
	if tracePath != "" && watchMode {
		return testreport.Run{}, flagparse.UsageError("--trace cannot be combined with --watch or --watch-once")
	}
	daemonMode = parsed.Bool("daemon")
	connectMode = parsed.Bool("connect")
	noServe = parsed.Bool("no-serve")
	readOnly := parsed.Bool("read-only")
	noCache = parsed.Bool("no-cache") || readOnly
	lastFailed = parsed.Bool("last-failed")
	wizard = parsed.Bool("wizard")
	debug = parsed.Bool("debug")
	if _, envelope := stagedJSONOutput(w); debug && envelope {
		// A debug session owns stdout, so it cannot share it with the
		// command envelope. Embedded callers keep JSON-framed reports.
		return testreport.Run{}, flagparse.UsageError("--debug cannot be combined with --json")
	}
	if coverageGate == testreport.CoverageGateRunLocalTests {
		// The RunLocalTests rule is org-wide: it needs every local test's
		// coverage, so a partial selection would fail a passing project.
		for _, partial := range []struct {
			set  bool
			name string
		}{
			{strings.TrimSpace(filter) != "", "--filter"}, {className != "", "--class"}, {methodName != "", "--method"},
			{classFile != "", "--class-file"}, {shardCount > 0, "--shard-count"}, {strings.TrimSpace(changedSince) != "", "--changed-since"},
			{lastFailed, "--last-failed"}, {watchMode, "--watch"}, {writeClassShardsDir != "", "--write-class-shards"},
		} {
			if partial.set {
				return testreport.Run{}, usageErrorf("--coverage-gate RunLocalTests needs every local test; it cannot be combined with %s (use RunSpecifiedTests for a selection)", partial.name)
			}
		}
	}
	if parsed.String("debounce") != "" {
		parsedDebounce, err := time.ParseDuration(parsed.String("debounce"))
		if err != nil {
			return testreport.Run{}, flagparse.UsageError(err.Error())
		}
		debounce = parsedDebounce
	}
	if parsed.String("watch-backend") != "" {
		parsedBackend, err := parseWatchBackend(parsed.String("watch-backend"))
		if err != nil {
			return testreport.Run{}, err
		}
		backend = parsedBackend
	}
	// Own startup cancellation at the command boundary, including discovery,
	// read-only loading and connection setup. Watch runners own their terminal
	// event once delegated, so they must not be finalized a second time here.
	outputHandled := false
	var serverStopErr error
	var progressReporter *cliTestProgressReporter
	defer func() {
		if serverStopErr != nil {
			runErr = errors.Join(runErr, serverStopErr)
		}
		if !wizard && !outputHandled {
			if debug {
				// Stdout carries DAP frames, including while a stopped run exits.
				runErr = reportTestStartupStop(ctx, progressW, finalRun, runErr, "console", false)
			} else {
				runErr = reportTestStartupStop(ctx, w, finalRun, runErr, format, watchMode)
			}
		}
		// Report the command outcome after artifact writes and stop handling.
		if progressReporter != nil {
			if progressMode == cliui.ProgressJSON && handoffProgress != nil {
				handoffProgress(progressReporter)
			} else {
				progressReporter.finish(testCommandExitCode(finalRun, runErr))
			}
		}
	}()
	writeResult := func(result testreport.Run, reason string) (testreport.Run, error) {
		// Commit the report and command outcome together before writing. A
		// cancellation during output cannot revise the status already published.
		var stopErr error
		if reason != "" && serverStopErr == nil && testCommandExitCode(result, nil) != 1 {
			stopErr = ctx.Err()
		}
		outputHandled = true
		return result, errors.Join(stopErr, writeTestStoppedResult(w, result, format, junitPath, reason))
	}
	if err := ctx.Err(); err != nil {
		return testreport.Run{}, err
	}
	// An empty class file takes the report-only route before CPU analysis starts.
	riskPath := cpuRiskJSONPath
	if classFile != "" && len(selectedClasses) == 0 {
		riskPath = ""
	}
	if readOnly {
		switch {
		case wizard:
			return testreport.Run{}, flagparse.UsageError("--read-only cannot be combined with --wizard")
		case debug:
			return testreport.Run{}, flagparse.UsageError("--read-only cannot be combined with --debug")
		case connectMode:
			return testreport.Run{}, flagparse.UsageError("--read-only cannot be combined with --connect")
		case daemonMode:
			return testreport.Run{}, flagparse.UsageError("--read-only cannot be combined with --daemon")
		case watchMode:
			return testreport.Run{}, flagparse.UsageError("--read-only cannot be combined with --watch or --watch-once")
		}
		if writeClassShardsDir != "" {
			return testreport.Run{}, flagparse.UsageError("--read-only cannot be combined with --write-class-shards")
		}
		if err := ctx.Err(); err != nil {
			return testreport.Run{}, err
		}
		readOnlyProject, err := project.Load(root)
		if err := ctx.Err(); err != nil {
			return testreport.Run{}, err
		}
		if err != nil {
			return testreport.Run{}, fmt.Errorf("load project for --read-only: %w", err)
		}
		if err := validateReadOnlyTestOutputPaths(root,
			readOnlyProject.Root,
			cliArtifactDestination{Name: "--junit", Path: junitPath},
			cliArtifactDestination{Name: "--cpu-profile", Path: cpuProfilePath},
			cliArtifactDestination{Name: "--mem-profile", Path: memProfilePath},
			cliArtifactDestination{Name: "--perf-json", Path: perfJSONPath},
			cliArtifactDestination{Name: "--impact-json", Path: impactJSONPath},
			cliArtifactDestination{Name: "--trace", Path: tracePath},
			cliArtifactDestination{Name: "--write-class-shards", Path: writeClassShardsDir},
		); err != nil {
			return testreport.Run{}, err
		}
		if riskPath != "" {
			if err := validateReadOnlyCPURiskPath(root, readOnlyProject.Root, riskPath); err != nil {
				return testreport.Run{}, err
			}
		}
		if err := validateReadOnlyTestArtifactIdentities(root, &readOnlyProject,
			cliArtifactDestination{Name: "--junit", Path: junitPath},
			cliArtifactDestination{Name: "--cpu-profile", Path: strings.TrimSpace(cpuProfilePath)},
			cliArtifactDestination{Name: "--mem-profile", Path: strings.TrimSpace(memProfilePath)},
			cliArtifactDestination{Name: "--perf-json", Path: perfJSONPath},
			cliArtifactDestination{Name: "--impact-json", Path: impactJSONPath},
			cliArtifactDestination{Name: cpuRiskArtifactFlag, Path: riskPath},
			cliArtifactDestination{Name: "--trace", Path: tracePath},
		); err != nil {
			return testreport.Run{}, err
		}
	}
	if impactJSONPath != "" {
		for _, mode := range []struct {
			enabled bool
			name    string
		}{
			{connectMode, "--connect"}, {daemonMode, "--daemon"},
			{watchOnce, "--watch-once"}, {watchMode, "--watch"},
			{wizard, "--wizard"}, {debug, "--debug"},
			{lastFailed, "--last-failed"}, {writeClassShardsDir != "", "--write-class-shards"},
		} {
			if mode.enabled {
				return testreport.Run{}, usageErrorf("--impact-json cannot be combined with %s", mode.name)
			}
		}
		noServe = true
	}
	var riskCollector *cpurisk.Collector
	if cpuRisk || cpuRiskJSONPath != "" {
		for _, mode := range []struct {
			enabled bool
			name    string
		}{
			{connectMode, "--connect"}, {daemonMode, "--daemon"},
			{watchOnce, "--watch-once"}, {watchMode, "--watch"},
			{wizard, "--wizard"}, {debug, "--debug"},
			{lastFailed, "--last-failed"}, {writeClassShardsDir != "", "--write-class-shards"},
		} {
			if mode.enabled {
				return testreport.Run{}, usageErrorf("--cpu-risk cannot be combined with %s", mode.name)
			}
		}
		noServe = true
		riskCollector = cpurisk.NewCollector()
	}
	perfEnabled := perfJSONPath != ""
	if perfEnabled {
		switch {
		case connectMode:
			return testreport.Run{}, flagparse.UsageError("--perf-json cannot be combined with --connect")
		case daemonMode:
			return testreport.Run{}, flagparse.UsageError("--perf-json cannot be combined with --daemon")
		case watchOnce:
			return testreport.Run{}, flagparse.UsageError("--perf-json cannot be combined with --watch-once")
		case watchMode:
			return testreport.Run{}, flagparse.UsageError("--perf-json cannot be combined with --watch")
		case wizard:
			return testreport.Run{}, flagparse.UsageError("--perf-json cannot be combined with --wizard")
		case lastFailed:
			return testreport.Run{}, flagparse.UsageError("--perf-json cannot be combined with --last-failed")
		case writeClassShardsDir != "":
			return testreport.Run{}, flagparse.UsageError("--perf-json cannot be combined with --write-class-shards")
		}
		noServe = true
	}
	if format == "json" && watchMode {
		return testreport.Run{}, flagparse.UsageError("--watch and --watch-once cannot be combined with --json")
	}
	if wizard {
		if err := writeTestWizard(ctx, root, w); err != nil {
			return testreport.Run{}, err
		}
		return testreport.Run{}, nil
	}
	failedHistory := cliArtifactDestination{Name: "automatic failed-test history"}
	if lastFailed || !readOnly {
		path, err := lastFailedPath(root)
		if err != nil {
			return testreport.Run{}, err
		}
		failedHistory.Path = path
		if err := rejectCommandJSONArtifactDestinations(w, failedHistory); err != nil {
			return testreport.Run{}, err
		}
	}
	if lastFailed {
		if strings.TrimSpace(filter) != "" {
			return testreport.Run{}, flagparse.UsageError("--last-failed cannot be combined with --filter")
		}
		failures, err := readLastFailedTests(root)
		if err != nil {
			return testreport.Run{}, err
		}
		if len(failures) == 0 {
			if err := ctx.Err(); err != nil {
				return testreport.Run{}, err
			}
			result := testreport.Run{}
			outputHandled = true
			if format == "json" {
				return result, writeTestStoppedResult(w, result, format, "", "")
			}
			_, err := fmt.Fprint(w, "No failed tests recorded.\n")
			return result, err
		}
		filter = strings.Join(failures, ",")
	}
	durationHistoryExplicit := durationHistoryPath != ""
	defaultDurationHistoryPath := defaultCLIDurationHistoryPath(root)
	if durationHistoryPath == "" {
		if _, err := os.Stat(defaultDurationHistoryPath); err == nil {
			durationHistoryPath = defaultDurationHistoryPath
		}
	}
	durationHistoryWritePath := ""
	if !readOnly && !durationHistoryExplicit && shouldPersistCLIDurationHistory(filter, selectedClasses, methodName, changedSince, shardCount, writeClassShardsDir) {
		durationHistoryWritePath = defaultDurationHistoryPath
	}
	historyDestination := cliArtifactDestination{}
	switch {
	case durationHistoryExplicit:
		historyDestination = cliArtifactDestination{Name: "--duration-history", Path: durationHistoryPath}
	case durationHistoryWritePath != "":
		historyDestination = cliArtifactDestination{Name: "automatic duration history", Path: durationHistoryWritePath}
	case durationHistoryPath != "":
		historyDestination = cliArtifactDestination{Name: "automatic duration history", Path: durationHistoryPath}
	}
	destinations := []cliArtifactDestination{
		{Name: "--perf-json", Path: perfJSONPath},
		{Name: "--impact-json", Path: impactJSONPath},
		{Name: "--cpu-profile", Path: strings.TrimSpace(cpuProfilePath)},
		{Name: "--mem-profile", Path: strings.TrimSpace(memProfilePath)},
		{Name: "--trace", Path: tracePath},
		{Name: "--junit", Path: junitPath},
	}
	if err := rejectCommandJSONArtifactDestinations(w, append(destinations,
		cliArtifactDestination{Name: cpuRiskArtifactFlag, Path: riskPath},
		cliArtifactDestination{Name: "automatic duration history", Path: durationHistoryWritePath},
	)...); err != nil {
		return testreport.Run{}, err
	}
	if err := validateDistinctCLIArtifactDestinations(append(destinations, historyDestination)...); err != nil {
		return testreport.Run{}, err
	}
	var artifacts testArtifactOutputs
	if riskPath != "" {
		destinations = append([]cliArtifactDestination{{Name: cpuRiskArtifactFlag, Path: riskPath}}, destinations...)
		if durationHistoryWritePath != "" {
			destinations = append(destinations, historyDestination)
		}
		if !readOnly {
			destinations = append(destinations, failedHistory)
		}
		var err error
		artifacts, err = validateTestArtifactOutputs(destinations)
		if err != nil {
			return testreport.Run{}, err
		}
	}
	if connectMode {
		switch {
		case watchMode:
			return testreport.Run{}, flagparse.UsageError("--connect cannot be combined with --watch or --watch-once")
		case daemonMode:
			return testreport.Run{}, flagparse.UsageError("--connect cannot be combined with --daemon")
		case debug:
			return testreport.Run{}, flagparse.UsageError("--connect cannot be combined with --debug")
		case strings.TrimSpace(cpuProfilePath) != "":
			return testreport.Run{}, flagparse.UsageError("--connect cannot be combined with --cpu-profile")
		case strings.TrimSpace(memProfilePath) != "":
			return testreport.Run{}, flagparse.UsageError("--connect cannot be combined with --mem-profile")
		case strings.TrimSpace(servicesPath) != "":
			return testreport.Run{}, flagparse.UsageError("--connect cannot be combined with --services")
		case noServe:
			return testreport.Run{}, flagparse.UsageError("--connect cannot be combined with --no-serve")
		}
	}
	if classFile != "" && len(selectedClasses) == 0 {
		for _, output := range []cliArtifactDestination{
			{Name: "--perf-json", Path: perfJSONPath},
			{Name: "--impact-json", Path: impactJSONPath},
			{Name: "--cpu-profile", Path: cpuProfilePath},
			{Name: "--mem-profile", Path: memProfilePath},
		} {
			if strings.TrimSpace(output.Path) != "" {
				return testreport.Run{}, usageErrorf("%s cannot be combined with an empty --class-file selection", output.Name)
			}
		}
		var result testreport.Run
		if emptyClassShard {
			result = testreport.Run{}
		} else {
			message := classFileProblem
			if message == "" {
				message = fmt.Sprintf("--class-file %q must contain at least one test class", classFile)
			}
			result = selectorFailureRun(
				"empty test class file",
				message,
				"An empty explicit class file is not an unrestricted test selection.",
			)
		}
		if err := writeTestTraceFile(tracePath, result, nil); err != nil {
			return result, err
		}
		if junitPath != "" {
			if err := writeJUnitFile(junitPath, result); err != nil {
				return result, err
			}
		}
		return writeResult(result, testRunStopReason(ctx, result, nil))
	}
	stopProfile, err := startCLIProfiler(cpuProfilePath, memProfilePath, artifacts)
	if err != nil {
		return testreport.Run{}, err
	}
	defer vm.HeapBoundDump()
	defer func() {
		if stopProfile != nil {
			_ = stopProfile()
		}
	}()

	if progressMode != cliui.ProgressOff {
		progressReporter = newCLITestProgressReporter(cliui.NewRenderer(cliui.RendererOptions{
			Stderr: progressW,
			Mode:   progressMode,
		}))
	}
	finishExecution := func(result testreport.Run) {
		if progressMode == cliui.ProgressJSON {
			progressReporter.completeTests()
		} else {
			// Clear live terminal progress before writing the human report.
			progressReporter.finish(testCommandExitCode(result, nil))
		}
	}
	testOpts := apextest.Options{
		RuntimeRESTAPIVersion:      runtimeRESTAPIVersion,
		ToolingAPIVersion:          toolingAPIVersion,
		Filter:                     filter,
		SelectedClasses:            selectedClasses,
		SelectedMethod:             methodName,
		LimitMode:                  limitMode,
		LimitCaps:                  limitCaps,
		LimitCapsSet:               limitCapsSet,
		TraceBlocked:               traceBlocked,
		TraceAll:                   tracePath != "",
		SlowTestThresholdMS:        slowTestThresholdMS,
		WorkSink:                   riskWorkSink(riskCollector),
		ParallelMethods:            parallelMethods,
		TimeoutMS:                  timeoutOpts.TimeoutMS,
		TimeoutSource:              timeoutOpts.TimeoutSource,
		NoDiskCache:                noCache,
		RestoredRuntimeMultiWorker: restoresRuntime(os.Getenv("GLADE_TEST_RESTORED_RUNTIME"), selectedClasses, methodName),
		DeferRuntimeCacheWrite:     os.Getenv("GLADE_TEST_RESTORED_RUNTIME") != "1",
		PerfCounters:               perfEnabled,
		CodeCoverage:               codeCoverage,
		CoverageGate:               coverageGate,
		CoverageSynchronous:        parsed.Bool("synchronous"),
	}
	durationHistory, err := loadCLIDurationHistory(durationHistoryPath)
	if err != nil {
		return testreport.Run{}, err
	}
	testOpts.ClassDurationMS = durationHistory.Classes
	testOpts.MethodDurationMS = durationHistory.Methods
	if progressReporter != nil {
		testOpts.Progress = func(progress apextest.TestProgress) {
			if progress.Event == "compile_done" {
				compileDoneMS = progress.DurationMS
			}
			progressReporter.enqueue(progress)
			if afterTestStart != nil && progress.Event == "test_start" {
				afterTestStart()
			}
		}
	}
	switch {
	case parallelismOverride > 0:
		testOpts.Parallelism = parallelismOverride
	case parallelMethods:
		testOpts.Parallelism = runtime.GOMAXPROCS(0)
	default:
		testOpts.Parallelism = 1
	}
	perfExecution = runPerfExecution{
		Arguments:            append([]string{"test"}, args...),
		RequestedParallelism: parallelismOverride,
		EffectiveParallelism: testOpts.Parallelism,
		ParallelMethods:      testOpts.ParallelMethods,
		GoMaxProcs:           runtime.GOMAXPROCS(0),
		DiskCachePolicy:      apextest.ResolveDiskRuntimeCachePolicy(testOpts).Reason,
	}
	effectiveShardCount := shardCount
	if writeClassShardsDir != "" && effectiveShardCount <= 0 {
		effectiveShardCount = testOpts.Parallelism
	}
	if writeClassShardsDir != "" && effectiveShardCount > testdaemon.MaxClassShardCountV1 {
		return testreport.Run{}, usageErrorf("test shard count cannot exceed %d", testdaemon.MaxClassShardCountV1)
	}
	if _, jsonOutput := stagedJSONOutput(w); jsonOutput && writeClassShardsDir != "" {
		for index := range effectiveShardCount {
			path := cliClassShardPath(writeClassShardsDir, effectiveShardCount, index)
			if err := rejectCommandJSONArtifactDestinations(w, cliArtifactDestination{Name: "--write-class-shards", Path: path}); err != nil {
				return testreport.Run{}, err
			}
		}
	}
	applyTestMemoryLimits(gcAggressive)

	if noCache && !connectMode {
		noServe = true
	}
	localOnlyTestOptions := perfEnabled || strings.TrimSpace(cpuProfilePath) != "" || strings.TrimSpace(memProfilePath) != "" || servicesPath != ""
	if localOnlyTestOptions {
		noServe = true
	}
	if !noServe && !watchMode && !daemonMode && !debug {
		perfExecution.ExecutionMode = "server"
		request := testdaemon.NewRunRequestV1(testOpts, changedSince, effectiveShardCount, shardIndex, writeClassShardsDir != "")
		if response, used, err := tryTestServerRequest(ctx, root, connectMode, request); used || err != nil {
			stoppedResponse := response.Op == testdaemon.OpError &&
				(response.Error == context.Canceled.Error() || response.Error == context.DeadlineExceeded.Error())
			if stoppedResponse {
				// Keep the remote stop cause even if a later artifact write fails.
				// The caller's context can still be live when the server stops.
				serverStopErr = context.Canceled
				if response.Error == context.DeadlineExceeded.Error() {
					serverStopErr = context.DeadlineExceeded
				}
				err = nil
			}
			if err != nil && !stoppedResponse {
				return testreport.Run{}, err
			}
			if !response.OK && !stoppedResponse {
				message := strings.TrimSpace(response.Error)
				if message == "" {
					message = "test server run failed"
				}
				return testreport.Run{}, errors.New(message)
			}
			if !stoppedResponse && writeClassShardsDir != "" && (response.Run == nil || response.Run.Summary().Total == 0) {
				if response.ShardPlan == nil {
					return testreport.Run{}, errors.New("test server did not return a class shard plan")
				}
				return testreport.Run{}, writeCLIClassShardPlan(writeClassShardsDir, *response.ShardPlan, effectiveShardCount)
			}
			if response.Run == nil && !stoppedResponse {
				message := strings.TrimSpace(response.Error)
				if message == "" {
					message = "test server run failed"
				}
				return testreport.Run{}, errors.New(message)
			}
			var result testreport.Run
			if response.Run != nil {
				result = *response.Run
			}
			if err := maybeWriteCLIDurationHistory(durationHistoryWritePath, result, durationHistory, nil); err != nil {
				return result, err
			}
			if tracePath != "" {
				if err := writeTestTraceFile(tracePath, result, nil); err != nil {
					return result, err
				}
			}
			if !readOnly {
				if err := writeLastFailedTests(root, result, nil); err != nil {
					return result, err
				}
			}
			if junitPath != "" {
				if err := writeJUnitFile(junitPath, result); err != nil {
					return result, err
				}
			}
			reason := testRunStopReason(ctx, result, serverStopErr)
			if stoppedResponse {
				reason = response.Error
			}
			return writeResult(result, reason)
		}
	}

	// Only a run that stays in this process needs a local project: a test
	// server holds its own.
	if err := requireProject(root); err != nil {
		return testreport.Run{}, err
	}

	if gcFloorRouteEligible(daemonMode, watchMode, debug, connectMode) {
		startTestGCFloorIfEnabled()
	}

	if daemonMode {
		perfExecution.ExecutionMode = "daemon"
		daemon, err := testdaemon.New(root)
		if err != nil {
			return testreport.Run{}, err
		}
		if watchMode {
			perfExecution.ExecutionMode = "watch"
			outputHandled = true
			return runWatchTestsDaemon(ctx, root, daemon, testOpts, watch.Config{Root: root, Debounce: debounce, Backend: backend}, watchOnce, w)
		}
		request := testdaemon.NewRunRequestV1(testOpts, changedSince, effectiveShardCount, shardIndex, writeClassShardsDir != "")
		var setProgressTotal func(int)
		if progressReporter != nil {
			setProgressTotal = progressReporter.setTotal
		}
		result, _, shardPlan, err := daemon.RunRequestV1(ctx, request, testOpts.Progress, setProgressTotal)
		if err != nil {
			return testreport.Run{}, err
		}
		if writeClassShardsDir != "" && result.Summary().Total == 0 {
			if shardPlan == nil {
				return testreport.Run{}, errors.New("test daemon did not return a class shard plan")
			}
			return testreport.Run{}, writeCLIClassShardPlan(writeClassShardsDir, *shardPlan, effectiveShardCount)
		}
		if !readOnly {
			if err := writeLastFailedTests(root, result, nil); err != nil {
				return result, err
			}
		}
		if progressReporter != nil {
			result.DurationMS = time.Since(progressReporter.started).Milliseconds()
			finishExecution(result)
		}
		if stopProfile != nil {
			if stopErr := stopProfile(); stopErr != nil {
				return result, stopErr
			}
			stopProfile = nil
		}
		if err := maybeWriteRunPerfJSON(perfJSONPath, root, result, testRunStopReason(ctx, result, nil), cpuProfilePath, memProfilePath, apextest.PerfCounters{}, 0, 0, perfExecution, nil); err != nil {
			return result, err
		}
		if err := maybeWriteCLIDurationHistory(durationHistoryWritePath, result, durationHistory, nil); err != nil {
			return result, err
		}
		if tracePath != "" {
			if err := writeTestTraceFile(tracePath, result, nil); err != nil {
				return result, err
			}
		}
		if debug {
			return result, serveDAPSnapshot(testRunSnapshot(result), w)
		}
		if junitPath != "" {
			if err := writeJUnitFile(junitPath, result); err != nil {
				return result, err
			}
		}
		return writeResult(result, testRunStopReason(ctx, result, nil))
	}
	if perfEnabled {
		perfRunStarted = time.Now()
	}
	perfExecution.ExecutionMode = "local"
	// The index, the line sizes and the Visualforce declarations read the same
	// classes. One parse of each serves them; the runtime releases it.
	apexast.ShareParses()
	defer apexast.ReleaseSharedParses()
	generation, err := loadTestIndexWithPerfPhasesContext(ctx, root, perfEnabled, !noCache)
	if err != nil {
		return testreport.Run{}, err
	}
	perfExecution.FrontendCacheHit = generation.FrontendCacheHit
	perfExecution.FrontendIndexBuilds = generation.FrontendIndexBuilds
	loadedProject := generation.Project
	index := generation.Index
	buildArtifacts := generation.Artifacts
	preRunPhases := generation.Phases
	if perfEnabled {
		testOpts.PreRunPhaseDurations = preRunPhases
	}
	if progressReporter != nil && len(index.Project.Root) > 0 {
		if _, silent := progressReporter.renderer.(cliui.NullRenderer); !silent {
			progressReporter.warn("startup cache: " + testStartupCacheStatus(index.Project.Root))
		}
		progressReporter.warn("one-shot cache: " + testOneShotCacheStatus(index.Project.Root, testOpts))
		for _, message := range automationWarningMessages(index.Project.Root, projectAutomationDiagnostics(loadedProject)) {
			progressReporter.warn(message)
		}
		if root != index.Project.Root && root == "." {
			root = "."
		}
		if len(index.Types) > 12000 {
			projectPath := index.Project.Root
			progressReporter.warn(fmt.Sprintf("large project index: %d types. For faster startup, run from a scoped project path with --project.", len(index.Types)))
			if projectPath != "" {
				progressReporter.warn(fmt.Sprintf("for this workspace, try: --project %s", projectPath))
			}
		}
	}
	if watchMode {
		perfExecution.ExecutionMode = "watch"
		outputHandled = true
		return runWatchTests(ctx, root, loadedProject, index, testOpts, watch.Config{Root: root, Debounce: debounce, Backend: backend}, watchOnce, w)
	}
	// The watch and daemon routes returned above. This process runs once and
	// no runtime transition can follow, so skip the ambient org fingerprint.
	testOpts.OneShotProcess = true
	var result testreport.Run
	var impactReport apextest.ImpactReport
	if strings.TrimSpace(changedSince) != "" {
		var discoverStarted time.Time
		if perfEnabled {
			discoverStarted = time.Now()
		}
		cases := apextest.Discover(index, testOpts)
		if perfEnabled {
			testOpts.PreRunPhaseDurations.Discover = time.Since(discoverStarted)
			perfSnapshot = preRunPerfSnapshot(testOpts.PreRunPhaseDurations)
		}
		selectorOpts := testOpts
		selectorOpts.Filter = ""
		selectorCases := cases
		if strings.TrimSpace(testOpts.Filter) != "" {
			selectorCases = apextest.Discover(index, selectorOpts)
		}
		if selectorRun, ok := exactTestSelectorFailureRun(selectorCases, className, methodName, selectedClasses, func() []apextest.TestCase {
			classOpts := selectorOpts
			classOpts.SelectedMethod = ""
			return apextest.Discover(index, classOpts)
		}); ok {
			result = selectorRun
		} else {
			selection, err := changedSinceSelection(root, loadedProject, index, changedSince)
			if err != nil {
				return testreport.Run{}, err
			}
			cases = filterSelectedTestCases(cases, selection)
			if strings.TrimSpace(writeClassShardsDir) != "" {
				return testreport.Run{}, writeCLIClassShards(writeClassShardsDir, cases, durationHistoryPath, effectiveShardCount)
			}
			cases, err = applyCLIClassShard(cases, durationHistoryPath, shardCount, shardIndex)
			if err != nil {
				return testreport.Run{}, err
			}
			if progressReporter != nil {
				progressReporter.setTotal(len(cases))
			}
			testOpts.BuildArtifacts = &buildArtifacts
			testOpts.SourceDigests = buildArtifacts.SourceDigests
			if impactJSONPath != "" {
				result, impactReport = apextest.RunCasesWithImpactContext(ctx, index, testOpts, cases, &loadedProject)
			} else {
				result = apextest.RunCasesContext(ctx, index, testOpts, cases)
			}
			if perfEnabled {
				perfSnapshot = apextest.SnapshotPerfCounters()
			}
		}
	} else {
		var discoverStarted time.Time
		if perfEnabled {
			discoverStarted = time.Now()
		}
		cases := apextest.Discover(index, testOpts)
		if perfEnabled {
			testOpts.PreRunPhaseDurations.Discover = time.Since(discoverStarted)
			perfSnapshot = preRunPerfSnapshot(testOpts.PreRunPhaseDurations)
		}
		selectorOpts := testOpts
		selectorOpts.Filter = ""
		selectorCases := cases
		if strings.TrimSpace(testOpts.Filter) != "" {
			selectorCases = apextest.Discover(index, selectorOpts)
		}
		if selectorRun, ok := exactTestSelectorFailureRun(selectorCases, className, methodName, selectedClasses, func() []apextest.TestCase {
			classOpts := selectorOpts
			classOpts.SelectedMethod = ""
			return apextest.Discover(index, classOpts)
		}); ok {
			result = selectorRun
		} else {
			if strings.TrimSpace(writeClassShardsDir) != "" {
				return testreport.Run{}, writeCLIClassShards(writeClassShardsDir, cases, durationHistoryPath, effectiveShardCount)
			}
			cases, err = applyCLIClassShard(cases, durationHistoryPath, shardCount, shardIndex)
			if err != nil {
				return testreport.Run{}, err
			}
			if progressReporter != nil {
				progressReporter.setTotal(len(cases))
			}
			testOpts.BuildArtifacts = &buildArtifacts
			testOpts.SourceDigests = buildArtifacts.SourceDigests
			if impactJSONPath != "" {
				result, impactReport = apextest.RunCasesWithImpactContext(ctx, index, testOpts, cases, &loadedProject)
			} else {
				result = apextest.RunCasesContext(ctx, index, testOpts, cases)
			}
			if perfEnabled {
				perfSnapshot = apextest.SnapshotPerfCounters()
			}
		}
	}
	if impactJSONPath != "" {
		if impactReport.Version == 0 {
			impactReport = apextest.ImpactReport{Version: 1, SharedInputs: []string{}, Tests: []apextest.TestImpact{}}
		}
		if err := writeTestImpactJSON(impactJSONPath, impactReport, artifacts); err != nil {
			return result, err
		}
	}
	if riskCollector != nil {
		if err := writeCPURisk(riskCollector.Report(), cpuRisk, cpuRiskJSONPath, progressW, artifacts); err != nil {
			return result, err
		}
	}
	if progressReporter != nil {
		result.DurationMS = time.Since(progressReporter.started).Milliseconds()
	}
	if progressReporter != nil && compileDoneMS > 10000 && index.Project.Root != "" && index.Project.Root != "." {
		progressReporter.warn(fmt.Sprintf("compile test harness took %dms", compileDoneMS))
		progressReporter.warn(fmt.Sprintf("for this workspace, try: --project %s", index.Project.Root))
	}
	if progressReporter != nil {
		// Pages the loader left out are reported only; results are unchanged.
		if len(loadedProject.VisualforcePageFiles) > 0 {
			for _, message := range visualforce.PageRejectionMessages(index.Project.Root, loadedProject) {
				progressReporter.warn(message)
			}
		}
		finishExecution(result)
	}
	if !perfEnabled && stopProfile != nil {
		stop := stopProfile
		stopProfile = nil
		if stopErr := stop(); stopErr != nil {
			return result, stopErr
		}
	}
	result.Dependencies = append(result.Dependencies, index.Dependencies...)
	var historyStarted time.Time
	if perfEnabled && durationHistoryWritePath != "" && result.Summary().Total > 0 {
		historyStarted = time.Now()
	}
	if err := maybeWriteCLIDurationHistory(durationHistoryWritePath, result, durationHistory, artifacts); err != nil {
		return result, err
	}
	if !historyStarted.IsZero() {
		historyWriteNS = time.Since(historyStarted).Nanoseconds()
	}
	var totalMS int64
	if perfEnabled {
		totalMS = time.Since(perfRunStarted).Milliseconds()
	}
	if perfEnabled && stopProfile != nil {
		stop := stopProfile
		stopProfile = nil
		if stopErr := stop(); stopErr != nil {
			return result, stopErr
		}
	}
	if perfEnabled {
		if err := maybeWriteRunPerfJSON(perfJSONPath, root, result, testRunStopReason(ctx, result, nil), cpuProfilePath, memProfilePath, perfSnapshot, totalMS, historyWriteNS, perfExecution, artifacts); err != nil {
			return result, err
		}
	}
	if tracePath != "" {
		if err := writeTestTraceFile(tracePath, result, artifacts); err != nil {
			return result, err
		}
	}
	if debug {
		return result, serveDAPSnapshot(testRunSnapshot(result), w)
	}
	if !readOnly {
		if err := writeLastFailedTests(root, result, artifacts); err != nil {
			return result, err
		}
	}
	if junitPath != "" {
		if err := artifacts.write(func() error {
			return writeJUnitFile(junitPath, result)
		}); err != nil {
			return result, err
		}
	}
	return writeResult(result, testRunStopReason(ctx, result, nil))
}

// testBuildGeneration is one immutable input snapshot for a local one-shot
// test run. Keeping these values together prevents a type index from being
// analyzed or executed with source artifacts from a different build.
type testBuildGeneration struct {
	FrontendCacheHit    bool
	FrontendIndexBuilds int
	Project             project.Project
	Index               typesys.Index
	Artifacts           typesys.BuildArtifacts
	Phases              apextest.PreRunPhaseDurations
}

func loadTestIndexWithPerfPhases(root string, enabled bool) (testBuildGeneration, error) {
	return loadTestIndexWithPerfPhasesContext(context.Background(), root, enabled)
}

// Loading remains synchronous. Honor cancellation between phases without
// leaving an abandoned parser or index builder running after the command exits.
func loadTestIndexWithPerfPhasesContext(ctx context.Context, root string, enabled bool, allowCache ...bool) (testBuildGeneration, error) {
	cacheAllowed := len(allowCache) == 0 || allowCache[0]
	cacheAllowed = apextest.ResolveDiskRuntimeCachePolicy(apextest.Options{NoDiskCache: !cacheAllowed}).Enabled
	frontendCacheHit := false
	frontendIndexBuilds := 0
	build := func(p project.Project, s gladeschema.Schema) (typesys.Index, typesys.BuildArtifacts) {
		if !cacheAllowed {
			frontendIndexBuilds++
			return typesys.BuildWithArtifacts(p, s)
		}
		frontend := frontendcache.LoadOrBuild(p, s, func() (typesys.Index, typesys.BuildArtifacts) {
			frontendIndexBuilds++
			return typesys.BuildWithArtifacts(p, s)
		})
		frontendCacheHit = frontend.Hit
		if frontend.Reused {
			frontendIndexBuilds++
		}
		return frontend.Index, frontend.Artifacts
	}
	if err := ctx.Err(); err != nil {
		return testBuildGeneration{}, err
	}
	if !enabled {
		p, err := project.LoadForBuild(root, nil)
		if err := ctx.Err(); err != nil {
			return testBuildGeneration{}, err
		}
		if err != nil {
			return testBuildGeneration{}, err
		}
		s, schemaErr := gladeschema.LoadProject(p)
		if err := ctx.Err(); err != nil {
			return testBuildGeneration{}, err
		}
		if schemaErr != nil {
			frontendIndexBuilds++
			index, artifacts := typesys.BuildWithArtifacts(p, gladeschema.Schema{})
			if err := ctx.Err(); err != nil {
				return testBuildGeneration{}, err
			}
			index.Diagnostics = append(index.Diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESCHEMA001",
				Message:  fmt.Sprintf("metadata schema load failed: %v", schemaErr),
			})
			return testBuildGeneration{FrontendCacheHit: frontendCacheHit, FrontendIndexBuilds: frontendIndexBuilds, Project: p, Index: index, Artifacts: artifacts}, nil
		}
		index, artifacts := build(p, s)
		if err := ctx.Err(); err != nil {
			return testBuildGeneration{}, err
		}
		return testBuildGeneration{FrontendCacheHit: frontendCacheHit, FrontendIndexBuilds: frontendIndexBuilds, Project: p, Index: index, Artifacts: artifacts}, nil
	}
	var phases apextest.PreRunPhaseDurations
	started := time.Now()
	p, err := project.LoadForBuild(root, nil)
	phases.ProjectLoad = time.Since(started)
	if err := ctx.Err(); err != nil {
		return testBuildGeneration{Phases: phases}, err
	}
	if err != nil {
		return testBuildGeneration{Phases: phases}, err
	}
	started = time.Now()
	s, schemaErr := gladeschema.LoadProject(p)
	phases.SchemaLoad = time.Since(started)
	if err := ctx.Err(); err != nil {
		return testBuildGeneration{Phases: phases}, err
	}
	started = time.Now()
	if schemaErr != nil {
		frontendIndexBuilds++
		index, artifacts := typesys.BuildWithArtifacts(p, gladeschema.Schema{})
		phases.IndexBuild = time.Since(started)
		if err := ctx.Err(); err != nil {
			return testBuildGeneration{Phases: phases}, err
		}
		index.Diagnostics = append(index.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESCHEMA001",
			Message:  fmt.Sprintf("metadata schema load failed: %v", schemaErr),
		})
		return testBuildGeneration{FrontendCacheHit: frontendCacheHit, FrontendIndexBuilds: frontendIndexBuilds, Project: p, Index: index, Artifacts: artifacts, Phases: phases}, nil
	}
	index, artifacts := build(p, s)
	phases.IndexBuild = time.Since(started)
	if err := ctx.Err(); err != nil {
		return testBuildGeneration{Phases: phases}, err
	}
	return testBuildGeneration{FrontendCacheHit: frontendCacheHit, FrontendIndexBuilds: frontendIndexBuilds, Project: p, Index: index, Artifacts: artifacts, Phases: phases}, nil
}

func validateReadOnlyTestOutputPaths(root string, effectiveRoot string, destinations ...cliArtifactDestination) error {
	projectRoots := make([]string, 0, 2)
	for _, candidate := range []string{root, effectiveRoot} {
		if strings.TrimSpace(candidate) == "" {
			continue
		}
		projectRoot, err := resolveCLIArtifactDestination(candidate)
		if err != nil {
			return fmt.Errorf("resolve project root for --read-only: %w", err)
		}
		alreadySeen := false
		for _, existing := range projectRoots {
			if existing == projectRoot {
				alreadySeen = true
				break
			}
		}
		if !alreadySeen {
			projectRoots = append(projectRoots, projectRoot)
		}
	}
	for _, destination := range destinations {
		if strings.TrimSpace(destination.Path) == "" {
			continue
		}
		path, err := resolveReadOnlyTestOutputPath(destination.Path)
		if err != nil {
			return fmt.Errorf("resolve %s output for --read-only: %w", destination.Name, err)
		}
		for _, projectRoot := range projectRoots {
			rel, err := filepath.Rel(projectRoot, path)
			if err != nil {
				return fmt.Errorf("compare %s output with project root: %w", destination.Name, err)
			}
			if rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
				return fmt.Errorf("%s output must be outside the project when --read-only is used", destination.Name)
			}
		}
	}
	return nil
}

func resolveReadOnlyTestOutputPath(path string) (string, error) {
	if err := rejectAmbiguousReadOnlyParentTraversal(path); err != nil {
		return "", err
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	current := filepath.Clean(absolute)
	for depth := 0; depth < 40; depth++ {
		resolved, err := filepath.EvalSymlinks(current)
		if err == nil {
			return filepath.Clean(resolved), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		ancestor := current
		var suffix []string
		for {
			info, lstatErr := os.Lstat(ancestor)
			if lstatErr == nil {
				if info.Mode()&os.ModeSymlink != 0 {
					target, readErr := os.Readlink(ancestor)
					if readErr != nil {
						return "", readErr
					}
					rawTargetPath := target
					if !filepath.IsAbs(target) {
						rawTargetPath = filepath.Dir(ancestor) + string(filepath.Separator) + target
					}
					if err := rejectAmbiguousReadOnlyParentTraversal(rawTargetPath); err != nil {
						return "", err
					}
					if !filepath.IsAbs(target) {
						target = filepath.Join(filepath.Dir(ancestor), target)
					}
					for index := len(suffix) - 1; index >= 0; index-- {
						target = filepath.Join(target, suffix[index])
					}
					current = filepath.Clean(target)
					break
				}
				resolvedAncestor, resolveErr := filepath.EvalSymlinks(ancestor)
				if resolveErr != nil {
					return "", resolveErr
				}
				for index := len(suffix) - 1; index >= 0; index-- {
					resolvedAncestor = filepath.Join(resolvedAncestor, suffix[index])
				}
				return filepath.Clean(resolvedAncestor), nil
			}
			if !errors.Is(lstatErr, os.ErrNotExist) {
				return "", lstatErr
			}
			parent := filepath.Dir(ancestor)
			if parent == ancestor {
				return current, nil
			}
			suffix = append(suffix, filepath.Base(ancestor))
			ancestor = parent
		}
	}
	return "", errors.New("too many symlinks resolving read-only output")
}

func rejectAmbiguousReadOnlyParentTraversal(path string) error {
	absolute := path
	if !filepath.IsAbs(absolute) {
		workingDir, err := os.Getwd()
		if err != nil {
			return err
		}
		workingDir, err = filepath.EvalSymlinks(workingDir)
		if err != nil {
			return err
		}
		absolute = workingDir + string(filepath.Separator) + absolute
	}
	volume := filepath.VolumeName(absolute)
	current := volume + string(filepath.Separator)
	components := strings.Split(strings.TrimLeft(strings.TrimPrefix(absolute, volume), string(filepath.Separator)), string(filepath.Separator))
	sawSymlink := false
	unresolved := false
	for _, component := range components {
		switch component {
		case "", ".":
			continue
		case "..":
			if sawSymlink || unresolved {
				return errors.New("read-only output path has ambiguous '..' traversal after a symlink or missing component")
			}
			parent := filepath.Dir(current)
			if parent != current {
				current = parent
			}
		default:
			current = filepath.Join(current, component)
			info, err := os.Lstat(current)
			if err == nil {
				if info.Mode()&os.ModeSymlink != 0 {
					sawSymlink = true
				}
				continue
			}
			if !errors.Is(err, os.ErrNotExist) {
				return err
			}
			unresolved = true
		}
	}
	return nil
}

func preRunPerfSnapshot(phases apextest.PreRunPhaseDurations) apextest.PerfCounters {
	return apextest.PerfCounters{
		Enabled: true,
		Phases: apextest.RunnerPhasePerfCounters{
			ProjectLoadNS: phases.ProjectLoad.Nanoseconds(),
			SchemaLoadNS:  phases.SchemaLoad.Nanoseconds(),
			IndexBuildNS:  phases.IndexBuild.Nanoseconds(),
			DiscoverNS:    phases.Discover.Nanoseconds(),
		},
	}
}

func writeTestJSONEnvelope(w io.Writer, result testreport.Run, junitPath string) error {
	return writeTestJSONEnvelopeWithStop(w, result, junitPath, testRunStopReason(context.Background(), result, nil))
}

// requireProject stops a test run or a check in a folder that holds no project
// and no Apex, so that a wrong folder does not look like a passing one. The
// project is loaded only when no manifest is found, and a load error is left to
// the command.
func requireProject(root string) error {
	dir, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	for at := dir; ; at = filepath.Dir(at) {
		for _, marker := range []string{"sfdx-project.json", "glade.yml"} {
			if _, err := os.Stat(filepath.Join(at, marker)); err == nil {
				return nil
			}
		}
		if at == filepath.Dir(at) {
			break
		}
	}
	if p, err := project.Load(root); err != nil || len(p.ApexFiles) > 0 {
		return nil
	}
	return fmt.Errorf("no Salesforce project found in %s; open the folder that has sfdx-project.json, or pass it with --project", dir)
}

// A per-test timeout does not stop a run: subsequent tests can still finish.
// A cancelled case, expired caller context or explicit server stop does.
func testRunStopReason(ctx context.Context, result testreport.Run, runErr error) string {
	for _, suite := range result.Suites {
		for _, testCase := range suite.Cases {
			if testCase.Reason == testreport.ReasonCancelled {
				return "cancelled"
			}
			if testCase.Reason == testreport.ReasonTimeout && errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return "deadline exceeded"
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return err.Error()
	}
	if errors.Is(runErr, context.Canceled) {
		return context.Canceled.Error()
	}
	if errors.Is(runErr, context.DeadlineExceeded) {
		return context.DeadlineExceeded.Error()
	}
	return ""
}

func reportTestStartupStop(ctx context.Context, w io.Writer, result testreport.Run, runErr error, format string, watchMode bool) error {
	reason := testRunStopReason(ctx, result, runErr)
	if reason == "" {
		return runErr
	}
	if stopErr := ctx.Err(); stopErr != nil && !errors.Is(runErr, stopErr) {
		runErr = errors.Join(runErr, stopErr)
	}
	if watchMode {
		return errors.Join(runErr, writeWatchStoppedEventWithReason(reason, 0, result, w))
	}
	// A failed artifact write must not hide completed results or advertise an
	// artifact that was not produced. Keep the write error alongside the report.
	return errors.Join(runErr, writeTestStoppedResult(w, result, format, "", reason))
}

func writeTestRunResult(ctx context.Context, w io.Writer, result testreport.Run, format, junitPath string) error {
	return writeTestStoppedResult(w, result, format, junitPath, testRunStopReason(ctx, result, nil))
}

func writeTestStoppedResult(w io.Writer, result testreport.Run, format, junitPath, reason string) error {
	if format == "json" {
		return writeTestJSONEnvelopeWithStop(w, result, junitPath, reason)
	}
	if err := testreport.WriteConsole(w, result); err != nil {
		return err
	}
	if reason == "" {
		return nil
	}
	completed, cancelled, timedOut := 0, 0, 0
	for _, suite := range result.Suites {
		for _, testCase := range suite.Cases {
			switch testCase.Reason {
			case testreport.ReasonCancelled:
				cancelled++
			case testreport.ReasonTimeout:
				timedOut++
			default:
				completed++
			}
		}
	}
	_, err := fmt.Fprintf(w, "\nTest run stopped (%s): %d completed, %d cancelled, %d timed out.\n", reason, completed, cancelled, timedOut)
	return err
}

func writeTestJSONEnvelopeWithStop(w io.Writer, result testreport.Run, junitPath, stopReason string) error {
	result = result.MaskAssertionKeys()
	return writeCLIJSONEnvelope(w, testJSONEnvelope(result, junitPath, stopReason))
}

func testJSONEnvelope(result testreport.Run, junitPath, stopReason string) cliJSONEnvelope {
	named := result
	if len(result.SetupResults) != 0 {
		named.Suites = append(slices.Clip(result.Suites), testreport.Suite{Cases: result.SetupResults})
	}
	summary := named.Summary()
	artifacts := []any{}
	if strings.TrimSpace(junitPath) != "" {
		artifacts = append(artifacts, map[string]string{"kind": "junit", "path": junitPath})
	}
	return cliJSONEnvelope{
		Command:     "test",
		Status:      testStatusForRun(summary, stopReason),
		ExitCode:    testExitCode(result, summary, stopReason),
		Summary:     summary,
		Tests:       nativeTestResultRows(named),
		Artifacts:   artifacts,
		Suggestions: testreport.NextCommands(summary),
		Data:        testreport.NativePerTestRows(result),
	}
}

const exitTestFailed = 100

func testCommandExitCode(result testreport.Run, err error) int {
	if err != nil {
		return cliExitCode(err)
	}
	return testExitCode(result, result.Summary(), testRunStopReason(context.Background(), result, nil))
}

func testExitCode(result testreport.Run, summary testreport.Summary, stopReason string) int {
	if stopReason != "" {
		return 1
	}
	testFailed := summary.Failed > 0
	for _, suite := range result.Suites {
		for _, testCase := range suite.Cases {
			if testCase.Status == testreport.StatusFail && testCase.Problem != nil && testCase.Problem.Type == "InternalError" {
				// An isolation rollback failure is reported on the affected test row.
				return 1
			}
			if testCase.Status == testreport.StatusCompileError && testCase.Reason == testreport.ReasonDependencySignature {
				testFailed = true
			}
		}
	}
	if testFailed {
		return exitTestFailed
	}
	return exitCodeForOK(summary.OK())
}

func testStatusForRun(summary testreport.Summary, stopReason string) string {
	if stopReason != "" {
		return "stopped"
	}
	if !summary.OK() {
		return "failed"
	}
	if summary.Total == 0 {
		return "empty"
	}
	if summary.Skipped > 0 {
		return "partial"
	}
	return "passed"
}

func exactTestSelectorFailureRun(cases []apextest.TestCase, className, methodName string, selectedClasses []string, discoverClassCases func() []apextest.TestCase) (testreport.Run, bool) {
	className = strings.TrimSpace(className)
	methodName = strings.TrimSpace(methodName)
	if className == "" {
		return missingClassFileEntryRun(cases, selectedClasses)
	}
	if len(cases) > 0 {
		return testreport.Run{}, false
	}
	if methodName != "" && len(discoverClassCases()) > 0 {
		return selectorFailureRun(
			"missing test method",
			fmt.Sprintf("no test method matched --class %q --method %q", className, methodName),
			fmt.Sprintf("Glade found test class %q, but no exact test method named %q.", className, methodName),
		), true
	}
	return selectorFailureRun(
		"missing test class",
		fmt.Sprintf("no test class matched --class %q", className),
		fmt.Sprintf("Glade did not discover an exact test class named %q.", className),
	), true
}

func missingClassFileEntryRun(cases []apextest.TestCase, selectedClasses []string) (testreport.Run, bool) {
	if len(selectedClasses) == 0 {
		return testreport.Run{}, false
	}
	discoveredClasses := make(map[string]struct{}, len(cases))
	for _, testCase := range cases {
		if name := strings.ToLower(strings.TrimSpace(testCase.ClassName)); name != "" {
			discoveredClasses[name] = struct{}{}
		}
	}
	for _, requestedClass := range selectedClasses {
		requestedClass = strings.TrimSpace(requestedClass)
		if requestedClass == "" {
			continue
		}
		if _, ok := discoveredClasses[strings.ToLower(requestedClass)]; ok {
			continue
		}
		selector := fmt.Sprintf("--class %q", requestedClass)
		if len(selectedClasses) > 1 {
			selector = fmt.Sprintf("--class-file entry %q", requestedClass)
		}
		return selectorFailureRun(
			"missing test class",
			fmt.Sprintf("no test class matched %s", selector),
			fmt.Sprintf("Glade did not discover a test class for explicitly requested name %q.", requestedClass),
		), true
	}
	return testreport.Run{}, false
}

func selectorFailureRun(name, message, detail string) testreport.Run {
	return testreport.Run{
		Name: "glade test",
		Suites: []testreport.Suite{{
			Name: "test selector",
			Cases: []testreport.Case{{
				Name:   name,
				Status: testreport.StatusRuntimeError,
				Problem: &testreport.Problem{
					Type:    "Selector",
					Message: message,
					Detail:  detail,
				},
			}},
		}},
	}
}

// nativeTestResultRows returns the "tests" rows of glade test --json. Each
// row is one native test result, so its message has the native result length.
// The envelope's "data" run and every saved artifact keep the full message.
func nativeTestResultRows(result testreport.Run) []map[string]any {
	rows := flattenTestCases(result)
	for _, row := range rows {
		// flattenTestCases gives each row its own Problem copy.
		if problem, ok := row["problem"].(*testreport.Problem); ok {
			problem.Message = problem.NativeResultMessage()
		}
	}
	return rows
}

func flattenTestCases(result testreport.Run) []map[string]any {
	out := []map[string]any{}
	for _, suite := range result.Suites {
		for _, testCase := range suite.Cases {
			name := testCase.Name
			if name == "" {
				switch {
				case testCase.ClassName != "" && testCase.MethodName != "":
					name = testCase.ClassName + "." + testCase.MethodName
				case testCase.ClassName != "":
					name = testCase.ClassName
				case testCase.MethodName != "":
					name = testCase.MethodName
				default:
					name = suite.Name
				}
			}
			row := map[string]any{
				"name":       name,
				"className":  testCase.ClassName,
				"methodName": testCase.MethodName,
				"status":     testCase.Status,
				"durationMs": testCase.DurationMS,
			}
			if testCase.SelectedSourceFile != "" {
				row["selectedSourceFile"] = testCase.SelectedSourceFile
			}
			if testCase.SourceFile != "" {
				row["sourceFile"] = testCase.SourceFile
			}
			if testCase.Reason != "" {
				row["reason"] = testCase.Reason
			}
			if testCase.Problem != nil {
				reported := *testCase.Problem
				reported.Message = testCase.Problem.ResultMessage()
				row["problem"] = &reported
			}
			out = append(out, row)
		}
	}
	return out
}

func writeTestTraceFile(path string, result testreport.Run, artifacts testArtifactOutputs) error {
	if path == "" {
		return nil
	}
	var events []trace.Event
	for _, suite := range result.Suites {
		for _, testCase := range suite.Cases {
			events = append(events, testCase.Trace...)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := artifacts.create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := trace.WriteJSON(file, trace.NewDocument(events)); err != nil {
		return err
	}
	return artifacts.check()
}

const generatedEmptyClassShardMarker = "# glade-empty-class-shard-v1"

type testClassFileSelection struct {
	Classes    []string
	EmptyShard bool
	Problem    string
}

func readTestClassFile(path string) (testClassFileSelection, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return testClassFileSelection{}, fmt.Errorf("read --class-file: %w", err)
	}
	var out []string
	emptyShard := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == generatedEmptyClassShardMarker {
			if emptyShard {
				return testClassFileSelection{Problem: "generated empty-shard marker must appear at most once"}, nil
			}
			emptyShard = true
			continue
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	if emptyShard && len(out) > 0 {
		return testClassFileSelection{Problem: "generated empty-shard marker cannot be combined with test class names"}, nil
	}
	if emptyShard {
		return testClassFileSelection{EmptyShard: true}, nil
	}
	if len(out) == 0 {
		return testClassFileSelection{Problem: fmt.Sprintf("--class-file %q must contain at least one test class", path)}, nil
	}
	return testClassFileSelection{Classes: out}, nil
}

type cliClassShard struct {
	Index           int
	TotalDurationMS int64
	Classes         []string
}

func applyCLIClassShard(cases []apextest.TestCase, historyPath string, shardCount, shardIndex int) ([]apextest.TestCase, error) {
	if shardCount <= 0 {
		return cases, nil
	}
	durations, err := loadCLIClassDurationHistory(historyPath)
	if err != nil {
		return nil, err
	}
	shards := planCLIClassShards(cases, durations, shardCount)
	selected := map[string]bool{}
	for _, className := range shards[shardIndex].Classes {
		selected[className] = true
	}
	out := make([]apextest.TestCase, 0, len(cases))
	for _, testCase := range cases {
		if selected[testCase.ClassName] {
			out = append(out, testCase)
		}
	}
	return out, nil
}

func writeCLIClassShards(dir string, cases []apextest.TestCase, historyPath string, shardCount int) error {
	if shardCount < 1 || shardCount > testdaemon.MaxClassShardCountV1 {
		return fmt.Errorf("test shard count must be between 1 and %d", testdaemon.MaxClassShardCountV1)
	}
	durations, err := loadCLIClassDurationHistory(historyPath)
	if err != nil {
		return err
	}
	return writeCLIClassShardPlan(dir, testdaemon.PlanClassShards(cases, durations, shardCount), shardCount)
}

func writeCLIClassShardPlan(dir string, plan testdaemon.ClassShardPlanV1, expectedCount int) error {
	if err := validateCLIClassShardPlan(plan, expectedCount); err != nil {
		return err
	}
	shards := plan.Shards
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, shard := range shards {
		classes := append([]string(nil), shard.Classes...)
		sort.Strings(classes)
		data := strings.Join(classes, "\n")
		if len(classes) == 0 {
			data = generatedEmptyClassShardMarker
		} else {
			data += "\n"
		}
		path := cliClassShardPath(dir, len(shards), shard.Index)
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func cliClassShardPath(dir string, count, index int) string {
	width := max(3, len(strconv.Itoa(count-1)))
	return filepath.Join(dir, fmt.Sprintf("shard-%0*d.txt", width, index))
}

func validateCLIClassShardPlan(plan testdaemon.ClassShardPlanV1, expectedCount int) error {
	if expectedCount < 1 || expectedCount > testdaemon.MaxClassShardCountV1 {
		return fmt.Errorf("test shard plan count must be between 1 and %d", testdaemon.MaxClassShardCountV1)
	}
	if len(plan.Shards) != expectedCount {
		return fmt.Errorf("test shard plan contains %d shards; expected %d", len(plan.Shards), expectedCount)
	}
	seen := make([]bool, expectedCount)
	for _, shard := range plan.Shards {
		if shard.Index < 0 || shard.Index >= expectedCount {
			return fmt.Errorf("test shard plan index %d is outside 0..%d", shard.Index, expectedCount-1)
		}
		if seen[shard.Index] {
			return fmt.Errorf("test shard plan contains duplicate index %d", shard.Index)
		}
		seen[shard.Index] = true
	}
	return nil
}

func planCLIClassShards(cases []apextest.TestCase, durations map[string]int64, shardCount int) []cliClassShard {
	plan := testdaemon.PlanClassShards(cases, durations, shardCount)
	shards := make([]cliClassShard, 0, len(plan.Shards))
	for _, shard := range plan.Shards {
		shards = append(shards, cliClassShard{
			Index:           shard.Index,
			TotalDurationMS: shard.TotalDurationMS,
			Classes:         append([]string(nil), shard.Classes...),
		})
	}
	return shards
}

type cliDurationHistory struct {
	Classes map[string]int64
	Methods map[string]int64
}

func loadCLIClassDurationHistory(path string) (map[string]int64, error) {
	history, err := loadCLIDurationHistory(path)
	if err != nil {
		return nil, err
	}
	return history.Classes, nil
}

func loadCLIDurationHistory(path string) (cliDurationHistory, error) {
	if strings.TrimSpace(path) == "" {
		return cliDurationHistory{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cliDurationHistory{}, err
	}
	var perf struct {
		ClassDurations  map[string]int64 `json:"classDurations"`
		MethodDurations map[string]int64 `json:"methodDurations"`
		TopSlowClasses  []struct {
			Class      string `json:"class"`
			DurationMS int64  `json:"durationMs"`
		} `json:"topSlowClasses"`
	}
	if err := json.Unmarshal(data, &perf); err != nil {
		return cliDurationHistory{}, err
	}
	out := cliDurationHistory{
		Classes: cleanDurationMap(perf.ClassDurations),
		Methods: cleanDurationMap(perf.MethodDurations),
	}
	for _, class := range perf.TopSlowClasses {
		if strings.TrimSpace(class.Class) != "" && class.DurationMS > 0 {
			if out.Classes == nil {
				out.Classes = map[string]int64{}
			}
			out.Classes[class.Class] = class.DurationMS
		}
	}
	if len(out.Classes) != 0 || len(out.Methods) != 0 {
		return out, nil
	}
	var direct map[string]int64
	if err := json.Unmarshal(data, &direct); err == nil {
		for className, durationMS := range direct {
			if strings.TrimSpace(className) != "" && durationMS > 0 {
				if out.Classes == nil {
					out.Classes = map[string]int64{}
				}
				out.Classes[className] = durationMS
			}
		}
	}
	return out, nil
}

func defaultCLIDurationHistoryPath(root string) string {
	root = strings.TrimSpace(root)
	if root == "" {
		root = "."
	}
	return filepath.Join(root, ".glade", "test-durations.json")
}

func shouldPersistCLIDurationHistory(filter string, selectedClasses []string, methodName, changedSince string, shardCount int, writeClassShardsDir string) bool {
	if strings.TrimSpace(filter) != "" || len(selectedClasses) != 0 || strings.TrimSpace(methodName) != "" || strings.TrimSpace(changedSince) != "" {
		return false
	}
	if shardCount > 0 || strings.TrimSpace(writeClassShardsDir) != "" {
		return false
	}
	return true
}

func maybeWriteCLIDurationHistory(path string, result testreport.Run, previous cliDurationHistory, artifacts testArtifactOutputs) error {
	if strings.TrimSpace(path) == "" || result.Summary().Total == 0 {
		return nil
	}
	return writeCLIDurationHistory(path, result, previous, artifacts)
}

func writeCLIDurationHistory(path string, result testreport.Run, previous cliDurationHistory, artifacts testArtifactOutputs) error {
	observed := durationHistoryObservedRun(result)
	classDurations := mergeCLIDurationMap(previous.Classes, runClassDurations(observed))
	methodDurations := mergeCLIDurationMap(previous.Methods, runMethodDurations(observed))
	payload := struct {
		ClassDurations  map[string]int64 `json:"classDurations,omitempty"`
		MethodDurations map[string]int64 `json:"methodDurations,omitempty"`
	}{
		ClassDurations:  classDurations,
		MethodDurations: methodDurations,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return artifacts.writeFile(path, data, 0o644)
}

// durationHistoryObservedRun returns a copy of result in which every executed
// test method reports at least 1ms. Case durations are truncated to whole
// milliseconds, so a method that finishes in under 1ms reports 0, and the
// history drops non-positive durations. Without the floor, whether a fast
// method appears in the history depends on timing.
//
// Only pass and fail mean the test body ran: the runner reports compile
// errors, setup or preparation failures and cancellations before invocation
// as compile_error, runtime_error or unsupported cases with no duration. Those
// keep their recorded duration and are never given a synthetic entry.
func durationHistoryObservedRun(result testreport.Run) testreport.Run {
	suites := make([]testreport.Suite, len(result.Suites))
	for suiteIndex, suite := range result.Suites {
		cases := make([]testreport.Case, len(suite.Cases))
		for caseIndex, testCase := range suite.Cases {
			executed := testCase.Status == testreport.StatusPass || testCase.Status == testreport.StatusFail
			if executed && testCase.DurationMS <= 0 && strings.TrimSpace(testCase.MethodName) != "" {
				testCase.DurationMS = 1
			}
			cases[caseIndex] = testCase
		}
		suite.Cases = cases
		suites[suiteIndex] = suite
	}
	result.Suites = suites
	return result
}

func mergeCLIDurationMap(previous, observed map[string]int64) map[string]int64 {
	merged := cleanDurationMap(previous)
	for name, durationMS := range cleanDurationMap(observed) {
		if merged == nil {
			merged = map[string]int64{}
		}
		if old := merged[name]; old > 0 {
			merged[name] = mergeCLIDurationMS(old, durationMS)
			continue
		}
		merged[name] = durationMS
	}
	return merged
}

func mergeCLIDurationMS(previous, observed int64) int64 {
	if previous <= 0 {
		return observed
	}
	if observed <= 0 {
		return previous
	}
	return (previous*3 + observed) / 4
}

func cleanDurationMap(in map[string]int64) map[string]int64 {
	if len(in) == 0 {
		return nil
	}
	out := map[string]int64{}
	for name, durationMS := range in {
		name = strings.TrimSpace(name)
		if name != "" && durationMS > 0 {
			out[name] = durationMS
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func writeTestHelp(w io.Writer) error {
	return cliui.WriteTestHelp(w)
}

type cliTestProgressReporter struct {
	renderer    cliui.Renderer
	started     time.Time
	total       int
	done        int
	inflight    int
	passed      int
	failed      int
	errors      int
	setupErrors int
	active      string
	phase       string
	immediate   cliui.Event
	mu          sync.Mutex
	renderMu    sync.Mutex
	finished    bool
	events      chan apextest.TestProgress
	closeOnce   sync.Once
	wg          sync.WaitGroup
}

const progressEventBuffer = 8192

func newCLITestProgressReporter(renderer cliui.Renderer) *cliTestProgressReporter {
	r := &cliTestProgressReporter{
		renderer: renderer,
		started:  time.Now(),
		events:   make(chan apextest.TestProgress, progressEventBuffer),
	}
	r.wg.Add(1)
	go r.loop()
	r.render(cliui.Event{
		Kind:  cliui.EventPhaseStart,
		Phase: "test",
		Label: "Discovering tests",
	})
	return r
}

func progressModeFromArgs(args []string, fallback cliui.ProgressMode) cliui.ProgressMode {
	progress := false
	progressJSON := false
	noProgress := false
	for _, arg := range args {
		name := arg
		if before, _, ok := strings.Cut(arg, "="); ok {
			name = before
		}
		switch name {
		case "--progress":
			progress = true
		case "--progress-json":
			progressJSON = true
		case "--no-progress", "--quiet", "-q":
			noProgress = true
		}
	}
	if !progress && !progressJSON && !noProgress {
		return fallback
	}
	return progressModeForFlags(false, progress, progressJSON, noProgress)
}

func (r *cliTestProgressReporter) enqueue(progress apextest.TestProgress) {
	if r == nil {
		return
	}
	r.events <- progress
}

func (r *cliTestProgressReporter) loop() {
	defer r.wg.Done()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	dirty := false
	flush := func() {
		if r == nil || r.renderer == nil {
			dirty = false
			return
		}
		if ev, ok := r.pendingRender(); ok {
			r.render(ev)
		}
		dirty = false
	}

	for {
		select {
		case progress, ok := <-r.events:
			if !ok {
				flush()
				return
			}
			var closed bool
			dirty, closed = r.drainProgress(progress, flush, dirty)
			if closed {
				flush()
				return
			}
		case <-ticker.C:
			if dirty {
				flush()
			}
		}
	}
}

func (r *cliTestProgressReporter) drainProgress(first apextest.TestProgress, flush func(), dirty bool) (bool, bool) {
	progress := first
	for {
		if r.apply(progress) {
			flush()
			dirty = false
		} else {
			dirty = true
		}
		select {
		case next, ok := <-r.events:
			if !ok {
				return dirty, true
			}
			progress = next
		default:
			return dirty, false
		}
	}
}

func (r *cliTestProgressReporter) setTotal(total int) {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.total = total
	r.phase = "Running tests"
	r.mu.Unlock()
	r.flushNow()
}

func (r *cliTestProgressReporter) apply(progress apextest.TestProgress) bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	name := progress.ClassName
	if progress.MethodName != "" {
		name += "." + progress.MethodName
	}

	switch progress.Event {
	case "setup_start":
		r.active = name
		r.phase = r.leftLabel("setting up " + name)
		return r.total > 0 && r.total <= 100
	case "test_start":
		r.inflight++
		r.active = name
		r.phase = r.leftLabel(fmt.Sprintf("running %s", name))
		return r.total > 0 && r.total <= 100
	case "compile_start":
		r.active = ""
		r.phase = "compile test harness"
		return true
	case "compile_done":
		r.active = ""
		duration := fmt.Sprintf(" %dms", progress.DurationMS)
		if progress.DurationMS <= 0 {
			duration = ""
		}
		r.phase = "compile complete" + duration
		return true
	case "test_done":
		r.done++
		if r.inflight > 0 {
			r.inflight--
		}
		r.active = ""
		r.phase = r.leftLabel("")
		switch testreport.Status(progress.Status) {
		case testreport.StatusPass:
			r.passed++
			if progress.DurationMS >= 10_000 {
				r.immediate = cliui.Event{
					Kind:    cliui.EventWarn,
					Phase:   "test",
					Label:   fmt.Sprintf("slow %s (%s)", name, cliui.FormatDurationMS(progress.DurationMS)),
					Current: r.done,
					Total:   r.total,
				}
				return true
			}
			return false
		case testreport.StatusFail:
			r.failed++
			r.immediate = cliui.Event{
				Kind:    cliui.EventFail,
				Phase:   "test",
				Label:   "FAIL " + name,
				Current: r.done,
				Total:   r.total,
			}
			return true
		case testreport.StatusCompileError, testreport.StatusRuntimeError, testreport.StatusUnsupported:
			r.errors++
			r.immediate = cliui.Event{
				Kind:    cliui.EventFail,
				Phase:   "test",
				Label:   string(progress.Status) + " " + name,
				Current: r.done,
				Total:   r.total,
			}
			return true
		}
	case "setup_done":
		if progress.Status != "pass" {
			r.setupErrors++
			r.immediate = cliui.Event{
				Kind:    cliui.EventFail,
				Phase:   "test",
				Label:   "setup failed " + name,
				Current: r.done,
				Total:   r.total,
			}
			return true
		}
	}
	return false
}

func (r *cliTestProgressReporter) leftLabel(prefix string) string {
	left := r.total - r.done
	if r.inflight > 0 {
		if prefix != "" {
			return fmt.Sprintf("%s · %d running · %d left", prefix, r.inflight, left)
		}
		return fmt.Sprintf("%d running · %d left", r.inflight, left)
	}
	if prefix != "" {
		if left > 0 {
			return fmt.Sprintf("%s · %d left", prefix, left)
		}
		return prefix
	}
	if left > 0 {
		return fmt.Sprintf("%d left", left)
	}
	return ""
}

func (r *cliTestProgressReporter) pendingRender() (cliui.Event, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.immediate.Kind != "" {
		ev := r.immediate
		r.immediate = cliui.Event{}
		return ev, true
	}
	label := strings.TrimSpace(r.phase)
	if label == "" {
		label = r.leftLabel("")
	}
	return cliui.Event{
		Kind:    cliui.EventPhaseTick,
		Phase:   "test",
		Label:   label,
		Current: r.done,
		Total:   r.total,
	}, true
}

func (r *cliTestProgressReporter) flushNow() {
	if ev, ok := r.pendingRender(); ok && r.renderer != nil {
		r.render(ev)
	}
}

func (r *cliTestProgressReporter) render(ev cliui.Event) {
	r.renderMu.Lock()
	defer r.renderMu.Unlock()
	r.renderer.Render(ev)
}

func (r *cliTestProgressReporter) renderFinish(result cliui.Result) {
	r.renderMu.Lock()
	defer r.renderMu.Unlock()
	r.renderer.Finish(result)
}

func (r *cliTestProgressReporter) warn(message string) {
	if r == nil || r.renderer == nil {
		return
	}
	r.render(cliui.Event{
		Kind:  cliui.EventWarn,
		Phase: "test",
		Label: message,
	})
}

func (r *cliTestProgressReporter) completeTests() {
	r.closeOnce.Do(func() {
		close(r.events)
		r.wg.Wait()

		r.mu.Lock()
		defer r.mu.Unlock()
		current := max(r.done, r.total)
		r.render(cliui.Event{
			Kind:    cliui.EventPhaseTick,
			Phase:   "test",
			Label:   "tests complete",
			Current: current,
			Total:   r.total,
		})
	})
}

func (r *cliTestProgressReporter) finish(exitCode int) {
	if r == nil || r.renderer == nil {
		return
	}
	r.completeTests()

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.finished {
		return
	}
	r.finished = true
	elapsed := cliui.FormatDuration(time.Since(r.started))
	label := fmt.Sprintf("%d passed, %d failed, %d errors", r.passed, r.failed, r.errors)
	if r.setupErrors > 0 {
		noun := "setup failures"
		if r.setupErrors == 1 {
			noun = "setup failure"
		}
		label += fmt.Sprintf(" · %d %s", r.setupErrors, noun)
	}
	r.renderFinish(cliui.Result{
		OK:       exitCode == 0,
		Label:    label + " · " + elapsed,
		ExitCode: exitCode,
	})
}

type runPerfSummary struct {
	SchemaVersion   string                `json:"schemaVersion"`
	Command         string                `json:"command"`
	GeneratedAt     string                `json:"generatedAt"`
	Project         string                `json:"project"`
	Status          string                `json:"status"`
	ExitCode        int                   `json:"exitCode"`
	DurationMS      int64                 `json:"durationMs"`
	DiscoverMS      int64                 `json:"discoverMs"`
	CompileMS       int64                 `json:"compileMs"`
	StartupMS       int64                 `json:"startupMs"`
	TotalMS         int64                 `json:"totalMs"`
	HistoryWriteNS  int64                 `json:"historyWriteNs"`
	Execution       runPerfExecution      `json:"execution"`
	Summary         testreport.Summary    `json:"summary"`
	ApexPerf        apextest.PerfCounters `json:"apexPerf"`
	ClassDurations  map[string]int64      `json:"classDurations,omitempty"`
	MethodDurations map[string]int64      `json:"methodDurations,omitempty"`
	TopSlowClasses  []runPerfClass        `json:"topSlowClasses,omitempty"`
	CPUProfilePath  string                `json:"cpuProfilePath,omitempty"`
	MemProfilePath  string                `json:"memProfilePath,omitempty"`
}

type runPerfExecution struct {
	FrontendCacheHit     bool                                  `json:"frontendCacheHit"`
	FrontendIndexBuilds  int                                   `json:"frontendIndexBuilds"`
	Arguments            []string                              `json:"arguments"`
	RequestedParallelism int                                   `json:"requestedParallelism"`
	EffectiveParallelism int                                   `json:"effectiveParallelism"`
	ParallelMethods      bool                                  `json:"parallelMethods"`
	GoMaxProcs           int                                   `json:"gomaxprocs"`
	DiskCachePolicy      apextest.DiskRuntimeCachePolicyReason `json:"diskCachePolicy"`
	ExecutionMode        string                                `json:"executionMode"`
}

type runPerfClass struct {
	Class      string `json:"class"`
	DurationMS int64  `json:"durationMs"`
	Tests      int    `json:"tests"`
}

func startCLIProfiler(cpuProfilePath, memProfilePath string, artifacts testArtifactOutputs) (func() error, error) {
	if strings.TrimSpace(cpuProfilePath) == "" && strings.TrimSpace(memProfilePath) == "" {
		return nil, nil
	}
	var cpuFile *os.File
	if path := strings.TrimSpace(cpuProfilePath); path != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
		file, err := artifacts.create(path)
		if err != nil {
			return nil, err
		}
		if err := pprof.StartCPUProfile(file); err != nil {
			_ = file.Close()
			return nil, err
		}
		if err := artifacts.check(); err != nil {
			pprof.StopCPUProfile()
			_ = file.Close()
			return nil, err
		}
		cpuFile = file
	}
	return func() error {
		if cpuFile != nil {
			pprof.StopCPUProfile()
			if err := cpuFile.Close(); err != nil {
				return err
			}
		}
		if path := strings.TrimSpace(memProfilePath); path != "" {
			return artifacts.write(func() error {
				runtime.GC()
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					return err
				}
				file, err := artifacts.create(path)
				if err != nil {
					return err
				}
				if err := pprof.WriteHeapProfile(file); err != nil {
					_ = file.Close()
					return err
				}
				if err := file.Close(); err != nil {
					return err
				}
				return nil
			})
		}
		return nil
	}, nil
}

func maybeWriteRunPerfJSON(perfJSONPath, root string, result testreport.Run, stopReason, cpuProfilePath, memProfilePath string, counters apextest.PerfCounters, totalMS, historyWriteNS int64, execution runPerfExecution, artifacts testArtifactOutputs) error {
	if strings.TrimSpace(perfJSONPath) == "" {
		return nil
	}
	absRoot, _ := filepath.Abs(root)
	summary := result.Summary()
	phases := counters.Phases
	discoverMS := phases.DiscoverNS / int64(time.Millisecond)
	compileMS := (phases.SemanticGateNS + phases.ProjectCompileNS + phases.TestCompileNS) / int64(time.Millisecond)
	startupNS := phases.ProjectLoadNS + phases.SchemaLoadNS + phases.IndexBuildNS + phases.DiscoverNS + phases.SemanticKeyNS + phases.SemanticGateNS + phases.RuntimeKeyNS +
		phases.CacheValidateNS + phases.CacheDecodeNS + phases.CacheEncodeNS + phases.OrgBuildNS + phases.ProjectCompileNS + phases.TestCompileNS
	perf := runPerfSummary{
		SchemaVersion:   "1.1",
		Command:         "test",
		GeneratedAt:     time.Now().UTC().Format(time.RFC3339),
		Project:         absRoot,
		Status:          testStatusForRun(summary, stopReason),
		ExitCode:        testExitCode(result, summary, stopReason),
		DurationMS:      summary.DurationMS,
		DiscoverMS:      discoverMS,
		CompileMS:       compileMS,
		StartupMS:       startupNS / int64(time.Millisecond),
		TotalMS:         totalMS,
		HistoryWriteNS:  historyWriteNS,
		Execution:       execution,
		Summary:         summary,
		ApexPerf:        counters,
		ClassDurations:  runClassDurations(result),
		MethodDurations: runMethodDurations(result),
		CPUProfilePath:  strings.TrimSpace(cpuProfilePath),
		MemProfilePath:  strings.TrimSpace(memProfilePath),
	}
	perf.TopSlowClasses = runTopSlowClasses(result, 15)
	if err := os.MkdirAll(filepath.Dir(perfJSONPath), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(perf, "", "  ")
	if err != nil {
		return err
	}
	return artifacts.writeFile(perfJSONPath, append(data, '\n'), 0o600)
}

func runClassDurations(result testreport.Run) map[string]int64 {
	out := map[string]int64{}
	for _, suite := range result.Suites {
		for _, testCase := range suite.Cases {
			className := strings.TrimSpace(testCase.ClassName)
			if className == "" {
				className = strings.TrimSpace(suite.Name)
			}
			if className != "" {
				out[className] += testCase.DurationMS
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func runMethodDurations(result testreport.Run) map[string]int64 {
	out := map[string]int64{}
	for _, suite := range result.Suites {
		for _, testCase := range suite.Cases {
			className := strings.TrimSpace(testCase.ClassName)
			if className == "" {
				className = strings.TrimSpace(suite.Name)
			}
			methodName := strings.TrimSpace(testCase.MethodName)
			if className == "" || methodName == "" {
				continue
			}
			out[className+"."+methodName] = testCase.DurationMS
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func runTopSlowClasses(result testreport.Run, limit int) []runPerfClass {
	if limit <= 0 {
		return nil
	}
	totals := map[string]*runPerfClass{}
	for _, suite := range result.Suites {
		for _, testCase := range suite.Cases {
			className := strings.TrimSpace(testCase.ClassName)
			if className == "" {
				className = strings.TrimSpace(suite.Name)
			}
			if className == "" {
				continue
			}
			entry := totals[className]
			if entry == nil {
				entry = &runPerfClass{Class: className}
				totals[className] = entry
			}
			entry.DurationMS += testCase.DurationMS
			entry.Tests++
		}
	}
	if len(totals) == 0 {
		return nil
	}
	classes := make([]runPerfClass, 0, len(totals))
	for _, entry := range totals {
		classes = append(classes, *entry)
	}
	sort.Slice(classes, func(i, j int) bool {
		if classes[i].DurationMS == classes[j].DurationMS {
			return classes[i].Class < classes[j].Class
		}
		return classes[i].DurationMS > classes[j].DurationMS
	})
	if len(classes) > limit {
		classes = classes[:limit]
	}
	return classes
}

const (
	testMemoryLimitMin = 4 << 30
	testMemoryLimitMax = 16 << 30
)

// testMemoryLimit is the default soft memory limit of a test run: half the
// memory of the machine or container, between 4 and 16 GiB. A suite whose live
// heap comes near the limit spends its time in the collector, and with one
// worker per processor a larger machine holds a larger heap. With aggressive
// set, the limit alone starts collections, so every run would fill it. It
// stays at 4 GiB there.
func testMemoryLimit(budget uint64, aggressive bool) int64 {
	if aggressive {
		return testMemoryLimitMin
	}
	return int64(min(max(budget/2, testMemoryLimitMin), testMemoryLimitMax))
}

// testMemoryBudget is replaced by tests that model a machine.
var testMemoryBudget = hostMemoryBudget

// applyTestMemoryLimits sets a default soft memory ceiling for `glade test`
// so the runtime returns memory under pressure instead of growing without
// bound on the long-tail of a clone-heavy workload. Honours an existing
// GOMEMLIMIT environment variable: if the user set one, the runtime will
// already have picked it up and we skip the override.
func applyTestMemoryLimits(aggressive bool) {
	if os.Getenv("GOMEMLIMIT") == "" {
		// Workloads that need more should set GOMEMLIMIT.
		debug.SetMemoryLimit(testMemoryLimit(testMemoryBudget(), aggressive))
	}
	if aggressive {
		// Let the soft memory ceiling drive collection instead of heap growth.
		percent := -1
		if debug.SetMemoryLimit(-1) == math.MaxInt64 {
			// Keep heap-growth collection when the soft limit is disabled.
			percent = 50
		}
		debug.SetGCPercent(percent)
	}
}

// writeTestOrgSetupHint prints the glade.yml lines that doctor suggests when
// tests failed and the project source uses org setup that glade.yml does not
// declare. The failure messages for missing setup are often indirect (for
// example a required-field error), so the hint is tied to source evidence,
// not to message text. It stays on stderr so structured stdout is unchanged.
func riskWorkSink(c *cpurisk.Collector) func(string, string, vm.WorkCounts, []vm.MethodWork) {
	if c == nil {
		return nil
	}
	return c.Record
}

// writeCPURisk prints the advisory report to stderr and optionally writes JSON.
// It never affects the test result.
func writeCPURisk(report cpurisk.Report, text bool, jsonPath string, errW io.Writer, artifacts testArtifactOutputs) error {
	if text && errW != nil {
		fmt.Fprintln(errW)
		if err := cpurisk.WriteText(errW, report, 10); err != nil {
			return err
		}
	}
	if jsonPath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(jsonPath), 0o700); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := cpurisk.WriteJSON(&buf, report); err != nil {
		return err
	}
	return artifacts.writeFile(jsonPath, buf.Bytes(), 0o600)
}

func writeTestOrgSetupHint(w io.Writer, args []string, result testreport.Run) {
	if result.Summary().OK() {
		return
	}
	root := "."
	for i, arg := range args {
		if (arg == "--project" || arg == "-p") && i+1 < len(args) {
			root = args[i+1]
		} else if strings.HasPrefix(arg, "--project=") {
			root = strings.TrimPrefix(arg, "--project=")
		}
	}
	suggestions := project.SuggestOrgSetup(root)
	if len(suggestions) == 0 {
		return
	}
	fmt.Fprintln(w, "\nHint: some failures may come from org setup this project uses but glade.yml does not declare.")
	seen := map[string]bool{}
	configHeading := false
	for _, s := range suggestions {
		if s.YAML == "" {
			fmt.Fprintln(w, "  "+s.Reason)
			continue
		}
		if s.Kind == "scratchFeature" {
			continue
		}
		if seen[s.YAML] {
			continue
		}
		if !configHeading {
			fmt.Fprintln(w, "Add to glade.yml:")
			configHeading = true
		}
		seen[s.YAML] = true
		for _, line := range strings.Split(s.YAML, "\n") {
			fmt.Fprintln(w, "  "+line)
		}
	}
	fmt.Fprintln(w, "Run glade doctor for the evidence.")
}
