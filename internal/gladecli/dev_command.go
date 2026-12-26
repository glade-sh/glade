package gladecli

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"github.com/glade-sh/glade/internal/flagparse"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/cliui"
	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/redact"
	"github.com/glade-sh/glade/internal/runartifact"
	"github.com/glade-sh/glade/internal/testdaemon"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
	"github.com/glade-sh/glade/internal/watch"
	"golang.org/x/text/encoding/unicode"
)

func runDev(ctx context.Context, args []string, w io.Writer, progressW io.Writer) (testreport.Run, bool, error) {
	if len(args) > 0 {
		switch args[0] {
		case "test":
			result, err := runDevTest(ctx, args[1:], w, progressW)
			return result, true, err
		case "watch":
			result, err := runDevTest(ctx, append(args[1:], "--watch"), w, progressW)
			return result, true, err
		case "vf":
			return testreport.Run{}, false, runDevVF(ctx, args[1:], w, progressW)
		case "lwc":
			return testreport.Run{}, false, runDevLWC(ctx, args[1:], w, progressW)
		case "help", "-h", "--help":
			printDevHelp(w)
			return testreport.Run{}, false, nil
		}
	}
	return testreport.Run{}, false, runDevStatus(args, w)
}

func printDevHelp(w io.Writer) {
	fmt.Fprint(w, strings.TrimSpace(`
Use the human-focused local development cockpit.

Usage:
  glade dev [--project <root>]
  glade dev test [--project <root>] [--class <pattern>|--test <pattern>|--changed|--failed] [--out <runs-dir>]
  glade dev watch [--project <root>] [--out <runs-dir>]
  glade dev vf [--project <root>] [--port <port>|--addr <host:port>] [--ready-file <path>] [--open]
  glade dev lwc [--project <root>] [--db <path>] [--port <port>|--addr <host:port>] [--ready-file <path>]

Test selectors:
  --class and --test use case-insensitive substring matching on the full Class.method test name;
  comma-separated alternatives are allowed; watch ignores them.
  For example, --class refund also matches a method named handlesRefund.

Test wall-clock cap:
  --test-timeout <dur> overrides GLADE_TEST_TIMEOUT (default 10m; 0 disables).

Preview features:
  Visualforce local rendering and the LWC local shell are useful local previews.
  They do not promise full hosted Salesforce parity.
`)+"\n")
}

func runDevStatus(args []string, w io.Writer) error {
	root := "."
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return err
			}
			root = value
		case "--json", "-j":
			requestJSONOutput(w, true)
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}
	p, err := project.Load(root)
	if err != nil {
		return err
	}
	index, err := loadIndex(root)
	if err != nil {
		return err
	}
	classes, tests := countDevApexTypes(index)
	metadata := "loaded"
	for _, diag := range index.Diagnostics {
		if diag.Code == "GLADESCHEMA001" {
			metadata = "load error"
			break
		}
	}
	fmt.Fprintln(w, "Glade dev")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Local feedback loop")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Project       %s\n", devDisplayRoot(root, p.Root))
	fmt.Fprintf(w, "Package dirs  %d\n", len(p.PackageDirectories))
	fmt.Fprintf(w, "Apex classes  %d\n", classes)
	fmt.Fprintf(w, "Apex tests    %d\n", tests)
	fmt.Fprintf(w, "Metadata      %s\n", metadata)
	fmt.Fprintf(w, "Last run      %s\n", devLastRun(filepath.Join(p.Root, ".glade", "runs")))
	fmt.Fprint(w, "\nOn change:\n")
	fmt.Fprint(w, "  run changed tests\n")
	fmt.Fprint(w, "  write artifacts to .glade/runs\n")
	fmt.Fprint(w, "\nNext:\n")
	fmt.Fprintf(w, "  glade dev test --project %s\n", shellPathArg(root))
	fmt.Fprintf(w, "  glade dev watch --project %s\n", shellPathArg(root))
	return nil
}

func devDisplayRoot(inputRoot, loadedRoot string) string {
	root := strings.TrimSpace(inputRoot)
	if root == "" || root == "." {
		return "."
	}
	if filepath.IsAbs(root) {
		return filepath.Base(filepath.Clean(root))
	}
	return filepath.ToSlash(filepath.Clean(root))
}

func shellPathArg(path string) string {
	if path == "" {
		return "."
	}
	return filepath.ToSlash(path)
}

func devLastRun(runsDir string) string {
	latest, err := readLatest(runsDir)
	if err != nil || latest.RunID == "" {
		return "none"
	}
	return latest.RunID
}

func countDevApexTypes(index typesys.Index) (classes int, tests int) {
	for _, typ := range index.Types {
		if typ.Dependency || typ.Kind != apexast.DeclarationClass {
			continue
		}
		classes++
		if typ.IsTest {
			tests++
		}
	}
	return classes, tests
}

func runDevTest(ctx context.Context, args []string, w io.Writer, progressW io.Writer) (finalRun testreport.Run, finalErr error) {
	root := "."
	outRoot := filepath.Join(".glade", "runs")
	filter := ""
	changed := false
	failed := false
	watchMode := false
	watchOnce := false
	jsonOut := false
	progressArgs := []string{}
	timeoutValue := ""
	timeoutSet := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return testreport.Run{}, err
			}
			root = value
		case "--out":
			value, err := takeFlagValue(args, &i, "--out requires a path")
			if err != nil {
				return testreport.Run{}, err
			}
			outRoot = value
		case "--test-timeout":
			value, err := takeFlagValue(args, &i, "--test-timeout requires a value")
			if err != nil {
				return testreport.Run{}, err
			}
			timeoutValue, timeoutSet = value, true
		case "--all":
		case "--class":
			value, err := takeFlagValue(args, &i, "--class requires a value")
			if err != nil {
				return testreport.Run{}, err
			}
			filter = value
		case "--test":
			value, err := takeFlagValue(args, &i, "--test requires a value")
			if err != nil {
				return testreport.Run{}, err
			}
			filter = value
		case "--changed":
			changed = true
		case "--failed":
			failed = true
		case "--watch":
			watchMode = true
		case "--watch-once":
			watchMode = true
			watchOnce = true
		case "--json", "-j":
			jsonOut = requestJSONOutput(w, true)
		case "--progress", "--progress-json", "--no-progress", "--quiet":
			progressArgs = append(progressArgs, args[i])
		default:
			if strings.HasPrefix(args[i], "--test-timeout=") {
				timeoutValue, timeoutSet = strings.TrimPrefix(args[i], "--test-timeout="), true
				continue
			}
			return testreport.Run{}, usageErrorf("unknown flag %q", args[i])
		}
	}
	if watchMode {
		if jsonOut {
			return testreport.Run{}, jsonOutputConflict("dev test watch mode")
		}
		duration, source, err := resolveTestTimeout(timeoutValue, timeoutSet)
		if err != nil {
			return testreport.Run{}, err
		}
		return runDevWatch(ctx, root, outRoot, watchOnce, testTimeoutOptions(duration, source), w)
	}
	if err := rejectCommandJSONArtifactDestinations(w, cliArtifactDestination{Name: "latest.json", Path: filepath.Join(outRoot, "latest.json")}); err != nil {
		return testreport.Run{}, err
	}
	testArgs := []string{"--project", root}
	if timeoutSet {
		testArgs = append(testArgs, "--test-timeout", timeoutValue)
	}
	if filter != "" {
		testArgs = append(testArgs, "--filter", filter)
	}
	if failed {
		failedFilter, err := latestFailedFilter(outRoot)
		if err != nil {
			return testreport.Run{}, err
		}
		if failedFilter == "" {
			if jsonOut {
				env := testJSONEnvelope(testreport.Run{}, "", "")
				env.Command = "dev test"
				return testreport.Run{}, writeCLIJSONEnvelope(w, env)
			}
			fmt.Fprint(w, "No failed tests in latest run.\n")
			return testreport.Run{}, nil
		}
		testArgs = append(testArgs, "--filter", failedFilter)
	}
	if changed {
		testArgs = append(testArgs, "--changed-since", "HEAD")
	}
	if jsonOut {
		testArgs = append(testArgs, "--no-progress")
	}
	testArgs = append(testArgs, progressArgs...)
	var progressReporter *cliTestProgressReporter
	defer func() {
		if output, ok := w.(*commandJSONBuffer); ok {
			output.testProgress = progressReporter
			return
		}
		progressReporter.finish(testCommandExitCode(finalRun, finalErr))
	}()
	// The nested run's report is discarded, but under --json its artifact
	// checks must still see the real stdout.
	var nestedW io.Writer = io.Discard
	if output, ok := stagedJSONOutput(w); ok {
		nestedW = &commandJSONBuffer{destination: output.destination, staged: true}
	}
	result, runErr := runTestWithProgress(ctx, testArgs, nestedW, progressW, func(reporter *cliTestProgressReporter) {
		progressReporter = reporter
	}, nil)
	stopReason := testRunStopReason(ctx, result, runErr)
	if runErr != nil && stopReason == "" {
		return result, runErr
	}
	run, err := writeDevTestArtifacts(outRoot, root, result, nil)
	if stopReason != "" && runErr == nil {
		runErr = ctx.Err()
	}
	if jsonOut {
		env := testJSONEnvelope(result, "", stopReason)
		env.Command = "dev test"
		return result, errors.Join(runErr, err, writeCLIJSONEnvelope(w, env))
	}
	if stopReason != "" {
		return result, errors.Join(runErr, err, writeTestStoppedResult(w, result, "console", "", stopReason))
	}
	if err != nil {
		return result, err
	}
	return result, testreport.WriteConsoleWithOptions(w, result, testreport.ConsoleOptions{ReportPath: run.Path("summary.md")})
}

func latestFailedFilter(outRoot string) (string, error) {
	latest, err := readLatest(outRoot)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(latest.ResultsPath)
	if err != nil {
		return "", err
	}
	var result testreport.Run
	if err := json.Unmarshal(data, &result); err != nil {
		return "", err
	}
	seen := map[string]bool{}
	var failures []string
	for _, suite := range result.Suites {
		for _, testCase := range suite.Cases {
			status := testCase.Status
			if status == "" {
				status = testreport.StatusPass
			}
			if status == testreport.StatusPass || status == testreport.StatusSkipped {
				continue
			}
			name := failedTestName(suite.Name, testCase)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			failures = append(failures, name)
		}
	}
	return strings.Join(failures, ","), nil
}

func writeDevTestArtifacts(outRoot, projectRoot string, result testreport.Run, events []byte) (runartifact.Run, error) {
	run, err := runartifact.Open(outRoot, "", time.Now())
	if err != nil {
		return runartifact.Run{}, err
	}
	summaryPath := run.Path("summary.md")
	resultsPath := run.Path("results.json")
	if err := run.WriteJSON("run.json", map[string]any{
		"project":   projectRoot,
		"runId":     run.ID,
		"createdAt": run.CreatedAt,
	}); err != nil {
		return run, err
	}
	var summary strings.Builder
	if err := testreport.WriteConsole(&summary, result); err != nil {
		return run, err
	}
	if err := run.WriteText("summary.md", summary.String()); err != nil {
		return run, err
	}
	if err := run.WriteJSON("results.json", result.MaskAssertionKeys()); err != nil {
		return run, err
	}
	var junit strings.Builder
	if err := testreport.WriteJUnitXML(&junit, result); err != nil {
		return run, err
	}
	if err := run.WriteText("junit.xml", junit.String()); err != nil {
		return run, err
	}
	if err := run.WriteJSON("selection.json", map[string]any{"project": projectRoot}); err != nil {
		return run, err
	}
	if events == nil {
		events = []byte{}
	}
	if err := run.WriteText("events.ndjson", string(events)); err != nil {
		return run, err
	}
	if err := run.WriteLatest(outRoot, runartifact.Latest{SummaryPath: summaryPath, ResultsPath: resultsPath}); err != nil {
		return run, err
	}
	return run, nil
}

func runDevWatch(ctx context.Context, root, outRoot string, once bool, opts apextest.Options, w io.Writer) (testreport.Run, error) {
	if err := requireProject(root); err != nil {
		return testreport.Run{}, err
	}
	p, index, err := loadProjectIndex(root)
	if err != nil {
		return testreport.Run{}, err
	}
	fmt.Fprintln(w, "Glade dev")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Watching project for Apex changes.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "On change:")
	fmt.Fprintln(w, "  run changed tests")
	fmt.Fprintf(w, "  write artifacts to %s\n", filepath.ToSlash(outRoot))
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Press Ctrl-C to stop.")
	fmt.Fprintln(w)
	var live io.Writer
	if !once {
		live = w
		fmt.Fprintln(w, "Running all tests once, then waiting for changes.")
		fmt.Fprintln(w)
	}
	var events bytes.Buffer
	result, runErr := runWatchTestsReporting(ctx, root, p, index, opts, watch.Config{Root: root}, once, &events, live)
	stopped := ctx.Err() != nil && errors.Is(runErr, ctx.Err())
	if runErr != nil && !stopped {
		return result, runErr
	}
	run, err := writeDevTestArtifacts(outRoot, root, result, events.Bytes())
	if stopped {
		// Every result of a watch that was waiting is already on the screen.
		if errors.Is(runErr, errDevWatchStoppedWaiting) && err == nil {
			_, printErr := fmt.Fprintf(w, "Stopped. Run files are in %s.\n", filepath.ToSlash(filepath.Dir(run.Path("summary.md"))))
			return result, errors.Join(errDevWatchStoppedWaiting, printErr)
		}
		return result, errors.Join(runErr, err, writeTestStoppedResult(w, result, "console", "", ctx.Err().Error()))
	}
	if err != nil {
		return result, err
	}
	return result, testreport.WriteConsoleWithOptions(w, result, testreport.ConsoleOptions{ReportPath: run.Path("summary.md")})
}

// errDevWatchStoppedWaiting marks a watch that was stopped between runs, after
// it showed every result. The command line exits 1 without an error line.
var errDevWatchStoppedWaiting = errors.New("dev watch stopped while waiting")

// writeLiveWatchResult shows one finished run while the watch goes on. The
// next commands belong to the report that ends the session.
func writeLiveWatchResult(live io.Writer, result testreport.Run) error {
	if live == nil {
		return nil
	}
	if err := testreport.WriteConsoleWithOptions(live, result, testreport.ConsoleOptions{OmitNext: true}); err != nil {
		return err
	}
	_, err := fmt.Fprint(live, "\nWaiting for changes. Press Ctrl-C to stop.\n\n")
	return err
}

func reportWatchError(events, live io.Writer, root string, watchErr error) {
	_ = writeJSONLine(events, watch.NewErrorEvent(time.Now().UTC(), watchErr.Error(), root))
	if live != nil {
		fmt.Fprintf(live, "Watch error: %v\n", watchErr)
	}
}

func watchDisplayRoot(root string) string {
	if strings.TrimSpace(root) == "" || root == "." {
		return "current project"
	}
	return filepath.Base(filepath.Clean(root))
}

func runReport(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	if len(args) == 0 || isHelpArg(args[0]) {
		return flagparse.UsageError("usage: glade report assess|cruft|refactor-proof|list|show latest|export latest|clean")
	}
	switch args[0] {
	case "assess", "cruft", "refactor-proof":
		return runEnterpriseReport(ctx, args[0], args[1:], w, progressW)
	case "list":
		runsDir, err := parseReportRunsDirArgs(args[1:], w)
		if err != nil {
			return err
		}
		return runReportList(runsDir, w)
	case "show":
		if len(args) < 2 || args[1] != "latest" {
			return flagparse.UsageError("usage: glade report show latest [--runs-dir <path>] [--json]")
		}
		runsDir, jsonOut, err := parseReportShowArgs(args[2:], w)
		if err != nil {
			return err
		}
		return runReportShowLatest(runsDir, jsonOut, w)
	case "github":
		if len(args) < 2 || args[1] != "latest" {
			return flagparse.UsageError("usage: glade report github latest [--runs-dir <path>]")
		}
		runsDir, err := parseReportRunsDirArgs(args[2:], w)
		if err != nil {
			return err
		}
		return runReportGitHubLatest(runsDir, w)
	case "export":
		if len(args) < 2 || args[1] != "latest" {
			return flagparse.UsageError("usage: glade report export latest --output <path> [--format zip|html] [--runs-dir <path>]")
		}
		runsDir, output, format, err := parseReportExportArgs(args[2:], w)
		if err != nil {
			return err
		}
		if output == "" {
			return flagparse.UsageError("--output is required")
		}
		return runReportExportLatest(runsDir, output, format, w)
	case "clean":
		runsDir, keep, err := parseReportCleanArgs(args[1:], w)
		if err != nil {
			return err
		}
		removed, err := runartifact.Clean(runsDir, keep)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "Removed %d %s.\n", removed, pluralRun(removed))
		return nil
	default:
		return usageErrorf("unknown report command %q", args[0])
	}
}

func parseReportShowArgs(args []string, w io.Writer) (runsDir string, jsonOut bool, err error) {
	runsDir = filepath.Join(".glade", "runs")
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--runs-dir":
			value, err := takeFlagValue(args, &i, "--runs-dir requires a path")
			if err != nil {
				return "", false, err
			}
			runsDir = value
		case "--json", "-j":
			jsonOut = requestJSONOutput(w, true)
		default:
			return "", false, usageErrorf("unknown flag %q", args[i])
		}
	}
	return runsDir, jsonOut, nil
}

func parseReportExportArgs(args []string, w io.Writer) (runsDir string, output string, format string, err error) {
	runsDir = filepath.Join(".glade", "runs")
	format = "zip"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--runs-dir":
			value, err := takeFlagValue(args, &i, "--runs-dir requires a path")
			if err != nil {
				return "", "", "", err
			}
			runsDir = value
		case "--output":
			value, err := takeFlagValue(args, &i, "--output requires a path")
			if err != nil {
				return "", "", "", err
			}
			output = value
		case "--format":
			value, err := takeFlagValue(args, &i, "--format requires a value")
			if err != nil {
				return "", "", "", err
			}
			format = strings.ToLower(strings.TrimSpace(value))
		case "--json", "-j":
			requestJSONOutput(w, true)
		default:
			return "", "", "", usageErrorf("unknown flag %q", args[i])
		}
	}
	switch format {
	case "zip", "html":
	default:
		return "", "", "", flagparse.UsageError("--format must be zip or html")
	}
	return runsDir, output, format, nil
}

func parseReportRunsDirArgs(args []string, w io.Writer) (runsDir string, err error) {
	runsDir = filepath.Join(".glade", "runs")
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--runs-dir":
			value, err := takeFlagValue(args, &i, "--runs-dir requires a path")
			if err != nil {
				return "", err
			}
			runsDir = value
		case "--json", "-j":
			requestJSONOutput(w, true)
		default:
			return "", usageErrorf("unknown flag %q", args[i])
		}
	}
	return runsDir, nil
}

func parseReportCleanArgs(args []string, w io.Writer) (runsDir string, keep int, err error) {
	runsDir = filepath.Join(".glade", "runs")
	keep = 10
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--runs-dir":
			value, err := takeFlagValue(args, &i, "--runs-dir requires a path")
			if err != nil {
				return "", 0, err
			}
			runsDir = value
		case "--keep":
			value, err := takeFlagValue(args, &i, "--keep requires a value")
			if err != nil {
				return "", 0, err
			}
			parsed, parseErr := strconv.Atoi(value)
			if parseErr != nil || parsed < 0 {
				return "", 0, flagparse.UsageError("--keep must be a non-negative integer")
			}
			keep = parsed
		case "--json", "-j":
			requestJSONOutput(w, true)
		default:
			return "", 0, usageErrorf("unknown flag %q", args[i])
		}
	}
	return runsDir, keep, nil
}

func runReportList(runsDir string, w io.Writer) error {
	entries, err := os.ReadDir(runsDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprint(w, "No runs.\n")
			return nil
		}
		return err
	}
	latest, _ := readLatest(runsDir)
	count := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		label := entry.Name()
		if latest.RunID == entry.Name() {
			label += " latest"
		}
		fmt.Fprintln(w, label)
		count++
	}
	if count == 0 {
		fmt.Fprint(w, "No runs.\n")
	}
	return nil
}

func runReportShowLatest(runsDir string, jsonOut bool, w io.Writer) error {
	latest, err := readLatest(runsDir)
	if err != nil {
		return err
	}
	if jsonOut {
		envelope, err := loadLatestReportEnvelope(runsDir, latest)
		if err != nil {
			return err
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(envelope)
	}
	result, err := loadLatestTestResult(latest)
	if err != nil {
		return err
	}
	summary := result.Summary()
	status := "passed"
	if !summary.OK() || summary.Unsupported > 0 {
		status = "failed"
	}
	fmt.Fprintln(w, "Glade report")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Run:     %s\n", filepath.ToSlash(latest.RunDir))
	fmt.Fprintf(w, "Status:  %s\n", status)
	fmt.Fprintf(w, "Tests:   %d passed, %d failed", summary.Passed, summary.Failed)
	if summary.Errors > 0 {
		fmt.Fprintf(w, ", %d errors", summary.Errors)
	}
	if summary.ExcludedClasses > 0 {
		fmt.Fprintf(w, ", %d classes or triggers excluded", summary.ExcludedClasses)
	}
	if summary.NotRun > 0 {
		fmt.Fprintf(w, ", %d files not run by Glade", summary.NotRun)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Artifacts:")
	fmt.Fprintf(w, "  Markdown  %s\n", filepath.ToSlash(latest.SummaryPath))
	fmt.Fprintf(w, "  JSON      %s\n", filepath.ToSlash(latest.ResultsPath))
	junitPath := filepath.Join(latest.RunDir, "junit.xml")
	if _, err := os.Stat(junitPath); err == nil {
		fmt.Fprintf(w, "  JUnit     %s\n", filepath.ToSlash(junitPath))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Open:")
	fmt.Fprintln(w, "  glade report export latest --format html --output glade-report.html")
	return nil
}

func runReportGitHubLatest(runsDir string, w io.Writer) error {
	latest, err := readLatest(runsDir)
	if err != nil {
		return err
	}
	result, err := loadLatestTestResult(latest)
	if err != nil {
		return err
	}
	return testreport.WriteGitHubAnnotations(w, result)
}

func runReportExportLatest(runsDir, output string, format string, w io.Writer) error {
	if err := rejectCommandJSONArtifactDestinations(w, cliArtifactDestination{Name: "--output", Path: output}); err != nil {
		return err
	}
	latest, err := readLatest(runsDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return err
	}
	if format == "html" {
		result, err := loadLatestTestResult(latest)
		if err != nil {
			return err
		}
		file, err := os.Create(output)
		if err != nil {
			return err
		}
		defer file.Close()
		if err := testreport.WriteHTML(file, result, testreport.HTMLReportOptions{Title: "Glade Test Report"}); err != nil {
			return err
		}
		fmt.Fprintf(w, "Exported %s\n", output)
		return nil
	}
	runsRoot, err := os.OpenRoot(runsDir)
	if err != nil {
		return err
	}
	defer runsRoot.Close()
	runsPath, err := filepath.Abs(runsDir)
	if err != nil {
		return err
	}
	runPath, err := filepath.Abs(latest.RunDir)
	if err != nil {
		return err
	}
	physicalRun, err := filepath.EvalSymlinks(runPath)
	if err != nil {
		return err
	}
	outputDir, err := filepath.EvalSymlinks(filepath.Dir(output))
	if err != nil {
		return err
	}
	outputDir, err = filepath.Abs(outputDir)
	if err != nil {
		return err
	}
	outputPath := filepath.Join(outputDir, filepath.Base(output))
	if outputRel, err := filepath.Rel(physicalRun, outputPath); err == nil && filepath.IsLocal(outputRel) {
		return errors.New("report output must be outside the saved run directory")
	}
	rel, err := filepath.Rel(runsPath, runPath)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return errors.New("saved run must be inside the selected runs directory")
	}
	source, err := runsRoot.OpenRoot(rel)
	if err != nil {
		return err
	}
	defer source.Close()
	reportTypes := savedReportTypes(source, runPath, latest)
	var omitted []string
	file, err := os.CreateTemp(outputDir, ".glade-report-*.zip")
	if err != nil {
		return err
	}
	defer file.Close()
	defer os.Remove(file.Name())
	zw := zip.NewWriter(file)
	err = fs.WalkDir(source.FS(), ".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("report export rejects non-regular entry %q", path)
		}
		data, err := source.ReadFile(path)
		if err != nil {
			return err
		}
		switch reportTypes[path] {
		case "json":
			data, _, err = testreport.MaskSavedAssertionKeys(data)
		case "markdown":
			data = recoverMarkdownReport(data)
		case "junit":
			data = recoverJUnitReport(data)
		}
		if err != nil || data == nil {
			omitted = append(omitted, path)
			return nil
		}
		writer, err := zw.Create(path)
		if err != nil {
			return err
		}
		_, err = writer.Write(data)
		return err
	})
	if closeErr := zw.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), outputPath); err != nil {
		return err
	}
	for _, path := range omitted {
		fmt.Fprintf(w, "Omitted %q from export because the saved report could not be decoded\n", redact.New().Text(path))
	}
	fmt.Fprintf(w, "Exported %s\n", output)
	return nil
}

// Recognize both older runs with no recorded paths and reports saved at
// different locations within the run. The archive still reads via os.Root.
func savedReportTypes(source *os.Root, runPath string, latest runartifact.Latest) map[string]string {
	types := map[string]string{"junit.xml": "junit"}
	for _, report := range []struct{ path, fallback, kind string }{
		{latest.SummaryPath, "summary.md", "markdown"},
		{latest.ResultsPath, "results.json", "json"},
	} {
		if absolute, err := filepath.Abs(report.path); report.path != "" && err == nil {
			if rel, err := filepath.Rel(runPath, absolute); err == nil && filepath.IsLocal(rel) && rel != "." {
				name := filepath.ToSlash(rel)
				_, fallbackErr := source.Lstat(report.fallback)
				if name == report.fallback || savedMemberMatches(source, name, report.kind, errors.Is(fallbackErr, fs.ErrNotExist)) {
					types[name] = report.kind
					continue
				}
			}
		}
		if types[report.fallback] == "" {
			types[report.fallback] = report.kind
		}
	}
	return types
}

// Check the artifact itself before treating a relocated path as authoritative.
// A stale latest pointer can name a sibling that was written by another tool.
func savedMemberMatches(source *os.Root, name, kind string, allowTruncated bool) bool {
	info, err := source.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	data, err := source.ReadFile(name)
	if err != nil {
		return false
	}
	if kind == "markdown" {
		return savedConsoleHeader.Match(data) || savedConsoleProblem.Match(data)
	}
	// A truncated recorded object still needs the JSON recovery path, which
	// reports omitted members while preserving the rest of the archive.
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '{' {
		return false
	}
	var report struct{ Suites json.RawMessage }
	if err := json.Unmarshal(data, &report); err != nil {
		return allowTruncated
	}
	return len(report.Suites) > 0 && report.Suites[0] == '['
}

// The saved console summary emits at most one detailed problem. It starts
// after a blank line, with an indented case name followed by the diagnostic.
var savedConsoleProblem = regexp.MustCompile(`(?m)^\r?\n  ([^ \t\r\n]+)\r?\n  `)

// Match the generated suffix as a whole. An assertion can itself contain
// blank lines, a stack-frame example, and any of the footer headings.
// The writer ends the problem with a blank line before the blank line that
// introduces Artifacts. Only one blank line separates its Report and Next.
const savedApexFrame = `(?:(?:Class|Trigger)\.[^:\r\n]+|AnonymousBlock)(?:: line [0-9]+, column [0-9]+)?|External entry point|\(System Code\)`

var savedConsoleHeader = regexp.MustCompile(`^Glade test\r?\n\r?\n[0-9]+ selected, [0-9]+ passed, [0-9]+ failed\r?\n`)

var savedConsoleFooter = regexp.MustCompile(
	`(?:\r?\n(?:\r?\n  (?:` + savedApexFrame + `))+(?:\r?\n\r?\n  [^\r\n]+:[0-9]+)?)?(?:\r?\n)*` +
		`(?:(?:\r?\n){3}Artifacts:\r?\n  Report  ([^\r\n]+)\r?\nReport: ([^\r\n]+))?` +
		`(\r?\n\r?\nNext:)(?:\r?\n  glade (?:test (?:--watch|failed)|dev watch))+\r?\n?$`)

func recoverMarkdownReport(data []byte) []byte {
	problem := savedConsoleProblem.FindSubmatchIndex(data)
	if problem == nil {
		return data
	}
	start, end := problem[1], len(data)
	detail := data[start:]
	line, _, _ := bytes.Cut(detail, []byte("\n"))
	kind, _, typed := bytes.Cut(line, []byte(": "))
	if !typed || !testreport.IsAssertionProblem("", string(kind)) {
		return data
	}
	if boundary := savedConsoleFooter.FindSubmatchIndex(detail); boundary != nil {
		end = start + boundary[0]
		// The detailed failure in a generated summary refers to a failed case
		// in its result list. A header alone can prefix a saved problem fragment.
		listed := false
		if savedConsoleHeader.Match(data[:problem[0]]) {
			name := string(data[problem[2]:problem[3]])
			for line := range strings.SplitSeq(string(data[:problem[0]]), "\n") {
				fields := strings.Fields(line)
				if len(fields) >= 3 && fields[0] == cliui.NewPlainTheme().GlyphFail && fields[1] == name {
					listed = true
					break
				}
			}
		}
		if boundary[2] >= 0 && (!listed || !bytes.Equal(detail[boundary[2]:boundary[3]], detail[boundary[4]:boundary[5]])) {
			end = start + boundary[6]
		}
	}
	message := string(data[start:end])
	masked := redact.New().AssertionKeys(message)
	if masked == message {
		return data
	}
	var out bytes.Buffer
	out.Write(data[:start])
	out.WriteString(masked)
	out.Write(data[end:])
	return out.Bytes()
}

// XML decoding identifies the semantic message attribute, while these ranges
// let the recovery keep the rest of a validated start tag verbatim.
var junitAttribute = regexp.MustCompile(`[ \t\r\n]+[^= \t\r\n]+[ \t\r\n]*=[ \t\r\n]*("[^"]*"|'[^']*')`)

func isJUnitAssertion(element xml.StartElement) bool {
	if element.Name.Local != "failure" && element.Name.Local != "error" {
		return false
	}
	var reason, kind string
	for _, attribute := range element.Attr {
		if attribute.Name.Space != "" {
			continue
		}
		switch attribute.Name.Local {
		case "type":
			kind = attribute.Value
		case "reason":
			reason = attribute.Value
		}
	}
	return testreport.IsAssertionProblem(testreport.Reason(reason), kind) || kind == "assertion" ||
		(element.Name.Local == "failure" && kind == "" && reason == "")
}

type junitTextSpan struct {
	start, end   int64
	decodedStart int
}

var junitEntityDeclaration = regexp.MustCompile(`<!ENTITY\s+([^%\s>]+)\s`)
var junitExternalSubset = regexp.MustCompile(`^DOCTYPE\s+[^\s>]+\s+(?:SYSTEM|PUBLIC)\s`)
var junitEntityReference = regexp.MustCompile(`&([^#;&\s<]+);`)

func recoverJUnitReport(data []byte) []byte {
	// XML's initial code units identify UTF-16 even without a byte-order mark.
	if len(data) >= 2 && (bytes.HasPrefix(data, []byte("\xff\xfe")) || bytes.HasPrefix(data, []byte("\xfe\xff")) || data[0] == 0 || data[1] == 0) {
		if len(data) < 4 || data[0] == 0 && data[1] == 0 || data[2] == 0 && data[3] == 0 {
			return data // No UTF-16 document or a UTF-32 signature.
		}
		order, charset := unicode.BigEndian, "UTF-16BE"
		if data[0] == 0xff || data[1] == 0 {
			order, charset = unicode.LittleEndian, "UTF-16LE"
		}
		// Decode the BOM as U+FEFF so encoding the result preserves its presence.
		encoding := unicode.UTF16(order, unicode.IgnoreBOM)
		decoded, err := encoding.NewDecoder().Bytes(data)
		if err != nil {
			return data
		}
		masked := recoverJUnitText(decoded, charset)
		if masked == nil || bytes.Equal(masked, decoded) {
			return data
		}
		if bytes.ContainsRune(decoded, '\uFFFD') {
			original, _ := encoding.NewEncoder().Bytes(decoded)
			if !bytes.Equal(original, data) {
				return data // Invalid UTF-16 code units cannot be round-tripped.
			}
		}
		encoded, _ := encoding.NewEncoder().Bytes(masked)
		return encoded
	}
	return recoverJUnitText(data, "")
}

func recoverJUnitText(data []byte, wideCharset string) []byte {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var ascii bool
	decoder.CharsetReader = func(label string, input io.Reader) (io.Reader, error) {
		if wideCharset != "" && (strings.EqualFold(label, "UTF-16") || strings.EqualFold(label, wideCharset)) {
			return input, nil
		}
		if !strings.EqualFold(label, "US-ASCII") || bytes.ContainsFunc(data, func(r rune) bool { return r > 127 }) {
			return nil, errors.New("unsupported JUnit encoding")
		}
		ascii = true
		return input, nil
	}
	credentials := redact.New()
	var out bytes.Buffer
	var last int64
	replace := func(start, end int64, text string) {
		out.Write(data[last:start])
		if ascii {
			// Keep non-ASCII character references representable in the original encoding.
			offset := 0
			for i, r := range text {
				if r > 127 {
					xml.EscapeText(&out, []byte(text[offset:i]))
					fmt.Fprintf(&out, "&#%d;", r)
					offset = i + len(string(r))
				}
			}
			text = text[offset:]
		}
		xml.EscapeText(&out, []byte(text))
		last = end
	}

	var parents, completeParents [][]byte
	var completeEnd, completeLast int64
	var completeOutput int
	assertionDepth := 0
	var text strings.Builder
	var ranges []junitTextSpan
	appendField := func(start, end int64, value string) {
		offset := text.Len()
		text.WriteString(value)
		raw := data[start:end]
		if decoder.Entity != nil && !bytes.HasPrefix(raw, []byte("<![CDATA[")) {
			cursor := start
			for _, ref := range junitEntityReference.FindAllSubmatchIndex(raw, -1) {
				if _, opaque := decoder.Entity[string(raw[ref[2]:ref[3]])]; !opaque {
					continue
				}
				before := start + int64(ref[0])
				if before > cursor {
					// This part has only standard XML escapes. Ask the XML
					// decoder for its length in the decoded diagnostic.
					// A literal ]]> is also legal inside an attribute.
					fragment := bytes.ReplaceAll(data[cursor:before], []byte("]]>"), []byte("]]&gt;"))
					part, _ := xml.NewDecoder(bytes.NewReader(fragment)).RawToken()
					ranges = append(ranges, junitTextSpan{cursor, before, offset})
					offset += len(part.(xml.CharData))
				}
				cursor = start + int64(ref[1])
				ranges = append(ranges, junitTextSpan{before, cursor, offset})
				offset++ // The opaque reference decodes to a tab.
			}
			start = cursor
		}
		if start < end {
			ranges = append(ranges, junitTextSpan{start, end, offset})
		}
	}
	maskField := func() {
		maskJUnitAssertionText(credentials, text.String(), ranges, replace)
		text.Reset()
		ranges = ranges[:0]
	}
	for {
		start := decoder.InputOffset()
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			// Unsupported versions and encodings are decoder errors. A DTD
			// entity reference is reported as a syntax error instead.
			var syntax *xml.SyntaxError
			if !errors.As(err, &syntax) || (decoder.Entity != nil && strings.HasPrefix(syntax.Msg, "invalid character entity ")) {
				break
			}
			if completeEnd == 0 {
				return nil
			}
			out.Truncate(completeOutput)
			out.Write(data[completeLast:completeEnd])
			for i := len(completeParents) - 1; i >= 0; i-- {
				fmt.Fprintf(&out, "</%s>", completeParents[i])
			}
			return out.Bytes()
		}
		end := decoder.InputOffset()
		switch t := token.(type) {
		case xml.Directive:
			if bytes.HasPrefix(t, []byte("DOCTYPE")) {
				// Keep declared references opaque. The decoder can still read
				// independent fields on either side without expanding the DTD.
				decoder.Entity = make(map[string]string)
				declarations := junitEntityDeclaration.FindAllSubmatch(t, -1)
				if junitExternalSubset.Match(t) {
					// The external declarations are unavailable. Keep each reference opaque.
					declarations = junitEntityReference.FindAllSubmatch(data[end:], -1)
				}
				for _, declaration := range declarations {
					name := string(declaration[1])
					switch name {
					case "amp", "apos", "gt", "lt", "quot": // encoding/xml always decodes these.
					default:
						decoder.Entity[name] = "\t" // cannot occur in a JSON string
					}
				}
			}
		case xml.StartElement:
			// Use the original qualified name to close a recovered XML prefix.
			tag := data[start+1 : end]
			parents = append(parents, tag[:bytes.IndexAny(tag, " \t\r\n/>")])
			if assertionDepth != 0 || !isJUnitAssertion(t) {
				continue
			}
			assertionDepth = len(parents)
			attributes := junitAttribute.FindAllSubmatchIndex(data[start:end], -1)
			for i, attribute := range t.Attr {
				if attribute.Name.Space != "" || attribute.Name.Local != "message" {
					continue
				}
				if len(attributes) != len(t.Attr) {
					return nil
				}
				matched := attributes[i]
				appendField(start+int64(matched[2])+1, start+int64(matched[3])-1, attribute.Value)
				maskField()
			}
		case xml.CharData:
			if assertionDepth != 0 && len(parents) == assertionDepth {
				appendField(start, end, string(t))
			}
		case xml.EndElement:
			if assertionDepth == len(parents) {
				maskField()
				assertionDepth = 0
			}
			parents = parents[:len(parents)-1]
			if t.Name.Local == "testcase" && assertionDepth == 0 {
				completeEnd, completeLast, completeOutput = end, last, out.Len()
				completeParents = append(completeParents[:0], parents...)
			}
		}
	}
	if last == 0 {
		return data
	}
	out.Write(data[last:])
	return out.Bytes()
}

// Detect keys in the complete direct text, then apply each edit only to the
// spans it covers. A split key is replaced at its start and surrounding XML
// elements and text keep their original order.
func maskJUnitAssertionText(credentials redact.Redactor, text string, spans []junitTextSpan, replace func(int64, int64, string)) {
	type edit struct {
		start, end  int
		replacement string
	}
	var edits []edit
	credentials.VisitAssertionKeyReplacements(text, func(start, end int, replacement string) {
		edits = append(edits, edit{start, end, replacement})
	})
	for i, span := range spans {
		if len(edits) == 0 {
			break
		}
		spanEnd := len(text)
		if i+1 < len(spans) {
			spanEnd = spans[i+1].decodedStart
		}
		var masked strings.Builder
		cursor := span.decodedStart
		for len(edits) > 0 && edits[0].start < spanEnd {
			current := edits[0]
			if current.start >= span.decodedStart {
				masked.WriteString(text[cursor:current.start])
				masked.WriteString(current.replacement)
			}
			cursor = min(current.end, spanEnd)
			if current.end > spanEnd {
				break
			}
			edits = edits[1:]
		}
		if cursor > span.decodedStart {
			masked.WriteString(text[cursor:spanEnd])
			replace(span.start, span.end, masked.String())
		}
	}
}

func loadLatestReportEnvelope(runsDir string, latest runartifact.Latest) (map[string]any, error) {
	result, err := loadLatestTestResult(latest)
	if err != nil {
		return nil, err
	}
	var runMeta map[string]any
	runData, err := os.ReadFile(filepath.Join(latest.RunDir, "run.json"))
	if err == nil {
		if err := json.Unmarshal(runData, &runMeta); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return map[string]any{
		"latest": latest,
		"run":    runMeta,
		"result": result.MaskAssertionKeys(),
	}, nil
}

func loadLatestTestResult(latest runartifact.Latest) (testreport.Run, error) {
	data, err := os.ReadFile(latest.ResultsPath)
	if err != nil {
		return testreport.Run{}, err
	}
	var result testreport.Run
	if err := json.Unmarshal(data, &result); err != nil {
		return testreport.Run{}, err
	}
	return result, nil
}

func readLatest(runsDir string) (runartifact.Latest, error) {
	data, err := os.ReadFile(filepath.Join(runsDir, "latest.json"))
	if err != nil {
		return runartifact.Latest{}, err
	}
	var latest runartifact.Latest
	if err := json.Unmarshal(data, &latest); err != nil {
		return runartifact.Latest{}, err
	}
	return latest, nil
}

func pluralRun(n int) string {
	if n == 1 {
		return "run"
	}
	return "runs"
}

func changedSinceSelection(root string, p project.Project, index typesys.Index, ref string) (watch.TestSelection, error) {
	changes, err := watch.GitChangesSinceInProject(root, ref, p)
	if err != nil {
		return watch.TestSelection{}, err
	}
	return watch.SelectAffectedTests(index, changes), nil
}

func filterSelectedTestCases(cases []apextest.TestCase, selection watch.TestSelection) []apextest.TestCase {
	if selection.Mode == watch.SelectionAll {
		return cases
	}
	if selection.Mode == watch.SelectionNone {
		return cases[:0]
	}
	selected := make(map[string]bool, len(selection.TestClasses))
	for _, className := range selection.TestClasses {
		selected[className] = true
	}
	out := cases[:0]
	for _, testCase := range cases {
		if selected[testCase.ClassName] {
			out = append(out, testCase)
		}
	}
	return out
}

func testRunSnapshot(result testreport.Run) dap.Snapshot {
	summary := result.Summary()
	vars := map[string]vm.Value{
		"total":       vm.Int(int64(summary.Total)),
		"passed":      vm.Int(int64(summary.Passed)),
		"failed":      vm.Int(int64(summary.Failed)),
		"unsupported": vm.Int(int64(summary.Unsupported)),
	}
	frames := make([]dap.StackFrame, 0)
	id := 1
	for _, suite := range result.Suites {
		for _, testCase := range suite.Cases {
			frames = append(frames, dap.StackFrame{
				ID:     id,
				Name:   testCase.ClassName + "." + testCase.MethodName,
				Line:   1,
				Column: 1,
			})
			id++
		}
	}
	return dap.Snapshot{Frames: frames, Vars: vars}
}

func runWatchTests(ctx context.Context, root string, p project.Project, index typesys.Index, opts apextest.Options, cfg watch.Config, once bool, w io.Writer) (testreport.Run, error) {
	return runWatchTestsReporting(ctx, root, p, index, opts, cfg, once, w, nil)
}

// runWatchTestsReporting also writes each finished run and each watch error to
// live, for a person who is watching. A nil live writes only the events.
func runWatchTestsReporting(ctx context.Context, root string, p project.Project, index typesys.Index, opts apextest.Options, cfg watch.Config, once bool, w, live io.Writer) (testreport.Run, error) {
	if cfg.Root == "" {
		cfg.Root = root
	}
	requestedBackend := cfg.Backend
	replacement, err := prepareInitialLocalWatchReplacement(ctx, root, cfg, requestedBackend, watch.CaptureScope)
	if err != nil {
		return testreport.Run{}, reportTestStartupStop(ctx, w, testreport.Run{}, err, "", true)
	}
	index = replacement.index
	graph := replacement.graph
	watcher := replacement.watcher
	cfg = replacement.cfg
	defer func() { _ = watcher.Close() }()
	if err := writeJSONLine(w, watch.NewWatchStartedEvent(time.Now().UTC(), cfg)); err != nil {
		return testreport.Run{}, err
	}
	runID := 1
	result := testreport.Run{Name: "glade test"}
	initialSelection := watch.TestSelection{Mode: watch.SelectionAll, TestClasses: nil, Reason: "initial watch run"}
	coordinator := newWatchRunCoordinator(runID)
	started := coordinator.Start(initialSelection, func(runID int, selection watch.TestSelection) (context.CancelFunc, <-chan watchRunResult) {
		return startWatchRun(ctx, index, opts, selection, runID)
	})
	runDone := started.Done
	defer coordinator.Stop()
	if err := writeJSONLine(w, watch.NewRunStartedEvent(time.Now().UTC(), started.RunID, nil)); err != nil {
		return result, err
	}
	if once {
		select {
		case <-ctx.Done():
			return stopWatchTests(ctx, coordinator, result, w)
		case finished := <-runDone:
			if ctx.Err() != nil {
				return finishStoppedWatchTests(ctx, finished, w)
			}
			result = finished.Result
			if err := writeJSONLine(w, watch.NewRunFinishedEvent(time.Now().UTC(), finished.RunID, watchSummary(result))); err != nil {
				return result, err
			}
			if summary, ok := watchProfileSummary(result); ok {
				if err := writeJSONLine(w, watch.NewProfileSummaryEvent(time.Now().UTC(), finished.RunID, summary)); err != nil {
					return result, err
				}
			}
			if ctx.Err() != nil {
				return result, errors.Join(ctx.Err(), writeWatchStoppedEvent(ctx, finished.RunID, result, w))
			}
			return result, nil
		}
	}
	// stop ends the watch. It is waiting when it reports live and no run is
	// active, so there is nothing left to show.
	stop := func() (testreport.Run, error) {
		waiting := live != nil && coordinator.Done() == nil
		stopped, err := stopWatchTests(ctx, coordinator, result, w)
		if waiting {
			err = errors.Join(err, errDevWatchStoppedWaiting)
		}
		return stopped, err
	}
	for {
		select {
		case <-ctx.Done():
			return stop()
		case finished := <-runDone:
			if ctx.Err() != nil {
				return finishStoppedWatchTests(ctx, finished, w)
			}
			emit, next := coordinator.Complete(finished)
			if emit {
				result = finished.Result
				if err := writeJSONLine(w, watch.NewRunFinishedEvent(time.Now().UTC(), finished.RunID, watchSummary(result))); err != nil {
					return result, err
				}
				if summary, ok := watchProfileSummary(result); ok {
					if err := writeJSONLine(w, watch.NewProfileSummaryEvent(time.Now().UTC(), finished.RunID, summary)); err != nil {
						return result, err
					}
				}
				if err := writeLiveWatchResult(live, result); err != nil {
					return result, err
				}
			}
			if next.Started {
				if err := writeJSONLine(w, watch.NewRunStartedEvent(time.Now().UTC(), next.RunID, next.Selection.TestClasses)); err != nil {
					return result, err
				}
			}
			runDone = coordinator.Done()
		case err, ok := <-watcher.Errors():
			if !ok {
				if ctx.Err() != nil {
					return stop()
				}
				return result, nil
			}
			reportWatchError(w, live, root, err)
		case changes, ok := <-watcher.Changes():
			if !ok {
				if ctx.Err() != nil {
					return stop()
				}
				return result, nil
			}
			if err := writeJSONLine(w, watch.NewChangesEvent(time.Now().UTC(), changes)); err != nil {
				return result, err
			}
			if err := writeJSONLine(w, watch.NewDebouncedEvent(time.Now().UTC(), cfg, changes)); err != nil {
				return result, err
			}
			reload := watchScopeChange(changes)
			var scopeProject *project.Project
			if !reload {
				var update localWatchIndexUpdate
				allowAuthoritativeGraphRefresh := true
				for {
					update, err = tryUpdateWatchIndexStateAllowRefresh(root, cfg.Scope, index, graph, changes, allowAuthoritativeGraphRefresh)
					var drift *testdaemon.WatchStateDriftError
					if !errors.As(err, &drift) || ctx.Err() != nil {
						break
					}
					allowAuthoritativeGraphRefresh = false
				}
				if err != nil {
					reportWatchError(w, live, root, err)
					continue
				}
				reload = !update.reusable
				if update.loaded {
					scopeProject = &update.project
				}
				if update.reusable {
					index = update.index
					graph = update.graph
				}
			}
			if reload {
				var replacement localWatchReplacement
				var loadErr error
				replacement, loadErr = prepareLocalWatchReplacementRetry(ctx, root, cfg, requestedBackend, scopeProject, watch.CaptureScope)
				if loadErr != nil {
					reportWatchError(w, live, root, loadErr)
					continue
				}
				oldWatcher := watcher
				watcher = replacement.watcher
				cfg = replacement.cfg
				index = replacement.index
				graph = replacement.graph
				_ = oldWatcher.Close()
			}
			selection := watch.SelectAffectedTestsWithRefGraph(index, changes, graph)
			if err := writeJSONLine(w, watch.NewTestsSelectedEvent(time.Now().UTC(), selection)); err != nil {
				return result, err
			}
			if selection.Mode == watch.SelectionNone {
				continue
			}
			runIndex := index
			started := coordinator.Request(selection, func(runID int, selection watch.TestSelection) (context.CancelFunc, <-chan watchRunResult) {
				return startWatchRun(ctx, runIndex, opts, selection, runID)
			})
			if started.Started {
				if err := writeJSONLine(w, watch.NewRunStartedEvent(time.Now().UTC(), started.RunID, started.Selection.TestClasses)); err != nil {
					return result, err
				}
				runDone = coordinator.Done()
			}
		}
	}
}

type localWatchReplacement struct {
	watcher watch.BackendWatcher
	cfg     watch.Config
	project project.Project
	index   typesys.Index
	graph   *watch.RefGraph
}

func prepareLocalWatchReplacement(ctx context.Context, root string, cfg watch.Config, requestedBackend watch.Backend) (localWatchReplacement, error) {
	return prepareLocalWatchReplacementWithCapture(ctx, root, cfg, requestedBackend, watch.CaptureScope)
}

func prepareLocalWatchReplacementRetry(ctx context.Context, root string, cfg watch.Config, requestedBackend watch.Backend, initial *project.Project, capture func(watch.Scope) (watch.Snapshot, error)) (localWatchReplacement, error) {
	for {
		if err := ctx.Err(); err != nil {
			return localWatchReplacement{}, err
		}
		var replacement localWatchReplacement
		var err error
		if initial != nil {
			replacement, err = prepareLocalWatchReplacementFromProjectWithCapture(ctx, root, cfg, requestedBackend, *initial, capture)
			initial = nil
		} else {
			replacement, err = prepareLocalWatchReplacementWithCapture(ctx, root, cfg, requestedBackend, capture)
		}
		if err == nil {
			return replacement, nil
		}
		var drift *testdaemon.WatchStateDriftError
		if !errors.As(err, &drift) {
			return localWatchReplacement{}, err
		}
	}
}

func prepareInitialLocalWatchReplacement(ctx context.Context, root string, cfg watch.Config, requestedBackend watch.Backend, capture func(watch.Scope) (watch.Snapshot, error)) (localWatchReplacement, error) {
	for {
		if err := ctx.Err(); err != nil {
			return localWatchReplacement{}, err
		}
		replacement, err := prepareLocalWatchReplacementWithCapture(ctx, root, cfg, requestedBackend, capture)
		if err == nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				_ = replacement.watcher.Close()
				return localWatchReplacement{}, ctxErr
			}
			return replacement, nil
		}
		var drift *testdaemon.WatchStateDriftError
		if !errors.As(err, &drift) {
			return localWatchReplacement{}, err
		}
	}
}

func prepareLocalWatchReplacementWithCapture(ctx context.Context, root string, cfg watch.Config, requestedBackend watch.Backend, capture func(watch.Scope) (watch.Snapshot, error)) (localWatchReplacement, error) {
	scopeProject, err := project.Load(root)
	if err != nil {
		return localWatchReplacement{}, err
	}
	return prepareLocalWatchReplacementFromProjectWithCapture(ctx, root, cfg, requestedBackend, scopeProject, capture)
}

func prepareLocalWatchReplacementFromProjectWithCapture(ctx context.Context, root string, cfg watch.Config, requestedBackend watch.Backend, scopeProject project.Project, capture func(watch.Scope) (watch.Snapshot, error)) (localWatchReplacement, error) {
	return prepareLocalWatchReplacementFromProjectWithGraphBuilder(ctx, root, cfg, requestedBackend, scopeProject, capture, watch.BuildReferenceGraph)
}

func prepareLocalWatchReplacementFromProjectWithGraphBuilder(ctx context.Context, root string, cfg watch.Config, requestedBackend watch.Backend, scopeProject project.Project, capture func(watch.Scope) (watch.Snapshot, error), buildGraph func(typesys.Index) *watch.RefGraph) (localWatchReplacement, error) {
	scope := watch.ProjectScopeWithPrevious(root, scopeProject, cfg.Scope)
	candidateCfg := cfg
	candidateCfg.Backend = requestedBackend
	candidateCfg.Scope = scope
	candidateCfg = candidateCfg.Normalized()
	baseline, err := capture(scope)
	if err != nil {
		return localWatchReplacement{}, err
	}
	candidate, candidateCfg, err := startScopedWatchBackendFromSnapshot(ctx, candidateCfg, requestedBackend, scope, baseline)
	if err != nil {
		return localWatchReplacement{}, err
	}
	replacement := localWatchReplacement{watcher: candidate}
	stable := false
	defer func() {
		if !stable {
			_ = candidate.Close()
		}
	}()
	authoritativeProject, err := project.Load(root)
	if err != nil {
		return localWatchReplacement{}, err
	}
	authoritativeScope := watch.ProjectScopeWithPrevious(root, authoritativeProject, cfg.Scope)
	if !reflect.DeepEqual(scope, authoritativeScope) {
		return localWatchReplacement{}, &testdaemon.WatchStateDriftError{}
	}
	index := buildProjectIndex(authoritativeProject)
	graph := buildGraph(index)
	proof, err := capture(scope)
	if err != nil {
		return localWatchReplacement{}, err
	}
	if changes := watch.DiffSnapshots(baseline, proof); len(changes) != 0 {
		return localWatchReplacement{}, &testdaemon.WatchStateDriftError{Path: changes[0].Path}
	}
	replacement.cfg = candidateCfg
	replacement.project = authoritativeProject
	replacement.index = index
	replacement.graph = graph
	stable = true
	return replacement, nil
}

func startScopedWatchBackend(ctx context.Context, cfg watch.Config, requestedBackend watch.Backend, scope watch.Scope) (watch.BackendWatcher, watch.Config, error) {
	initial, err := watch.CaptureScope(scope)
	if err != nil {
		return nil, cfg, err
	}
	return startScopedWatchBackendFromSnapshot(ctx, cfg, requestedBackend, scope, initial)
}

func startScopedWatchBackendFromSnapshot(ctx context.Context, cfg watch.Config, requestedBackend watch.Backend, scope watch.Scope, initial watch.Snapshot) (watch.BackendWatcher, watch.Config, error) {
	candidateCfg := cfg
	candidateCfg.Backend = requestedBackend
	candidateCfg.Scope = scope
	candidateCfg = candidateCfg.Normalized()
	candidate, backend, err := watch.NewBackendWatcher(ctx, candidateCfg, initial)
	if err != nil {
		return nil, cfg, err
	}
	candidateCfg.Backend = backend
	return candidate, candidateCfg, nil
}

func prepareInitialDaemonWatch(ctx context.Context, daemon *testdaemon.Daemon, cfg watch.Config, requestedBackend watch.Backend, capture func(watch.Scope) (watch.Snapshot, error)) (watch.BackendWatcher, watch.Config, error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, cfg, err
		}
		var watcher watch.BackendWatcher
		candidateCfg := cfg
		err := daemon.ReloadPreparedStable(cfg.Scope, capture, func(_ project.Project, scope watch.Scope, baseline watch.Snapshot) error {
			var prepareErr error
			watcher, candidateCfg, prepareErr = startScopedWatchBackendFromSnapshot(ctx, cfg, requestedBackend, scope, baseline)
			return prepareErr
		})
		if err == nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				if watcher != nil {
					_ = watcher.Close()
				}
				return nil, cfg, ctxErr
			}
			return watcher, candidateCfg, nil
		}
		if watcher != nil {
			_ = watcher.Close()
		}
		var drift *testdaemon.WatchStateDriftError
		if !errors.As(err, &drift) {
			return nil, cfg, err
		}
	}
}

func watchScopeChange(changes []watch.Change) bool {
	for _, change := range changes {
		if change.Kind == watch.FileKindTopology {
			return true
		}
		switch strings.ToLower(filepath.Base(change.Path)) {
		case "sfdx-project.json", "glade.yml":
			return true
		}
	}
	return false
}

func runWatchTestsDaemon(ctx context.Context, root string, daemon *testdaemon.Daemon, opts apextest.Options, cfg watch.Config, once bool, w io.Writer) (testreport.Run, error) {
	if cfg.Root == "" {
		cfg.Root = root
	}
	requestedBackend := cfg.Backend
	watcher, cfg, err := prepareInitialDaemonWatch(ctx, daemon, cfg, requestedBackend, watch.CaptureScope)
	if err != nil {
		return testreport.Run{}, reportTestStartupStop(ctx, w, testreport.Run{}, err, "", true)
	}
	defer func() { _ = watcher.Close() }()
	if err := writeJSONLine(w, watch.NewWatchStartedEvent(time.Now().UTC(), cfg)); err != nil {
		return testreport.Run{}, err
	}
	runID := 1
	result := testreport.Run{Name: "glade test"}
	initialSelection := watch.TestSelection{Mode: watch.SelectionAll, TestClasses: nil, Reason: "initial watch run"}
	initialIndex := daemon.IndexSnapshot()
	coordinator := newWatchRunCoordinator(runID)
	started := coordinator.Start(initialSelection, func(runID int, selection watch.TestSelection) (context.CancelFunc, <-chan watchRunResult) {
		return startWatchRun(ctx, initialIndex, opts, selection, runID)
	})
	runDone := started.Done
	defer coordinator.Stop()
	if err := writeJSONLine(w, watch.NewRunStartedEvent(time.Now().UTC(), started.RunID, nil)); err != nil {
		return result, err
	}
	if once {
		select {
		case <-ctx.Done():
			return stopWatchTests(ctx, coordinator, result, w)
		case finished := <-runDone:
			if ctx.Err() != nil {
				return finishStoppedWatchTests(ctx, finished, w)
			}
			result = finished.Result
			if err := writeJSONLine(w, watch.NewRunFinishedEvent(time.Now().UTC(), finished.RunID, watchSummary(result))); err != nil {
				return result, err
			}
			if summary, ok := watchProfileSummary(result); ok {
				if err := writeJSONLine(w, watch.NewProfileSummaryEvent(time.Now().UTC(), finished.RunID, summary)); err != nil {
					return result, err
				}
			}
			if ctx.Err() != nil {
				return result, errors.Join(ctx.Err(), writeWatchStoppedEvent(ctx, finished.RunID, result, w))
			}
			return result, nil
		}
	}
	for {
		select {
		case <-ctx.Done():
			return stopWatchTests(ctx, coordinator, result, w)
		case finished := <-runDone:
			if ctx.Err() != nil {
				return finishStoppedWatchTests(ctx, finished, w)
			}
			emit, next := coordinator.Complete(finished)
			if emit {
				result = finished.Result
				if err := writeJSONLine(w, watch.NewRunFinishedEvent(time.Now().UTC(), finished.RunID, watchSummary(result))); err != nil {
					return result, err
				}
				if summary, ok := watchProfileSummary(result); ok {
					if err := writeJSONLine(w, watch.NewProfileSummaryEvent(time.Now().UTC(), finished.RunID, summary)); err != nil {
						return result, err
					}
				}
			}
			if next.Started {
				if err := writeJSONLine(w, watch.NewRunStartedEvent(time.Now().UTC(), next.RunID, next.Selection.TestClasses)); err != nil {
					return result, err
				}
			}
			runDone = coordinator.Done()
		case err, ok := <-watcher.Errors():
			if !ok {
				if ctx.Err() != nil {
					return stopWatchTests(ctx, coordinator, result, w)
				}
				return result, nil
			}
			_ = writeJSONLine(w, watch.NewErrorEvent(time.Now().UTC(), err.Error(), root))
		case changes, ok := <-watcher.Changes():
			if !ok {
				if ctx.Err() != nil {
					return stopWatchTests(ctx, coordinator, result, w)
				}
				return result, nil
			}
			if err := writeJSONLine(w, watch.NewChangesEvent(time.Now().UTC(), changes)); err != nil {
				return result, err
			}
			if err := writeJSONLine(w, watch.NewDebouncedEvent(time.Now().UTC(), cfg, changes)); err != nil {
				return result, err
			}
			reload := watchScopeChange(changes)
			if !reload {
				exact, updateErr := daemon.TryUpdateChanges(ctx, changes, cfg.Scope)
				if updateErr != nil {
					_ = writeJSONLine(w, watch.NewErrorEvent(time.Now().UTC(), updateErr.Error(), root))
					continue
				}
				reload = !exact
			}
			if reload {
				var candidateWatcher watch.BackendWatcher
				var candidateCfg watch.Config
				var loadErr error
				for {
					candidateWatcher = nil
					loadErr = daemon.ReloadPreparedStable(cfg.Scope, watch.CaptureScope, func(_ project.Project, candidateScope watch.Scope, baseline watch.Snapshot) error {
						var prepareErr error
						candidateWatcher, candidateCfg, prepareErr = startScopedWatchBackendFromSnapshot(ctx, cfg, requestedBackend, candidateScope, baseline)
						return prepareErr
					})
					var drift *testdaemon.WatchStateDriftError
					if !errors.As(loadErr, &drift) || ctx.Err() != nil {
						break
					}
					if candidateWatcher != nil {
						_ = candidateWatcher.Close()
					}
				}
				if loadErr != nil {
					if candidateWatcher != nil {
						_ = candidateWatcher.Close()
					}
					_ = writeJSONLine(w, watch.NewErrorEvent(time.Now().UTC(), loadErr.Error(), root))
					continue
				}
				oldWatcher := watcher
				watcher = candidateWatcher
				cfg = candidateCfg
				_ = oldWatcher.Close()
			}
			selection, starter := prepareDaemonWatchRun(ctx, daemon, opts, changes)
			if err := writeJSONLine(w, watch.NewTestsSelectedEvent(time.Now().UTC(), selection)); err != nil {
				return result, err
			}
			if selection.Mode == watch.SelectionNone {
				continue
			}
			started := coordinator.Request(selection, starter)
			if started.Started {
				if err := writeJSONLine(w, watch.NewRunStartedEvent(time.Now().UTC(), started.RunID, started.Selection.TestClasses)); err != nil {
					return result, err
				}
				runDone = coordinator.Done()
			}
		}
	}
}

// Stop without starting a queued replacement, and retain the active run's results.
func stopWatchTests(ctx context.Context, coordinator *watchRunCoordinator, result testreport.Run, w io.Writer) (testreport.Run, error) {
	coordinator.Stop()
	if done := coordinator.Done(); done != nil {
		timer := time.NewTimer(2 * time.Second)
		defer timer.Stop()
		select {
		case finished := <-done:
			return finishStoppedWatchTests(ctx, finished, w)
		case <-timer.C:
			return result, errors.Join(ctx.Err(), errors.New("timed out waiting for stopped watch run"), writeWatchStoppedEvent(ctx, coordinator.activeRunID, result, w))
		}
	}
	return result, errors.Join(ctx.Err(), writeWatchStoppedEvent(ctx, coordinator.nextRunID-1, result, w))
}

func finishStoppedWatchTests(ctx context.Context, finished watchRunResult, w io.Writer) (testreport.Run, error) {
	result := finished.Result
	if err := writeJSONLine(w, watch.NewRunFinishedEvent(time.Now().UTC(), finished.RunID, watchSummary(result))); err != nil {
		return result, errors.Join(ctx.Err(), err)
	}
	if summary, ok := watchProfileSummary(result); ok {
		if err := writeJSONLine(w, watch.NewProfileSummaryEvent(time.Now().UTC(), finished.RunID, summary)); err != nil {
			return result, errors.Join(ctx.Err(), err)
		}
	}
	return result, errors.Join(ctx.Err(), writeWatchStoppedEvent(ctx, finished.RunID, result, w))
}

func writeWatchStoppedEvent(ctx context.Context, runID int, result testreport.Run, w io.Writer) error {
	return writeWatchStoppedEventWithReason(ctx.Err().Error(), runID, result, w)
}

func writeWatchStoppedEventWithReason(reason string, runID int, result testreport.Run, w io.Writer) error {
	result = result.MaskAssertionKeys()
	return writeJSONLine(w, map[string]any{
		"schemaVersion": watch.WatchEventSchemaVersion,
		"event":         "watch.stopped",
		"time":          time.Now().UTC(),
		"runId":         runID,
		"status":        "stopped",
		"exitCode":      1,
		"reason":        reason,
		"summary":       result.Summary(),
		"tests":         flattenTestCases(result),
	})
}

type watchRunResult struct {
	RunID  int
	Result testreport.Run
}

type watchRunStarter func(runID int, selection watch.TestSelection) (context.CancelFunc, <-chan watchRunResult)

type watchRunStart struct {
	RunID     int
	Selection watch.TestSelection
	Done      <-chan watchRunResult
	Started   bool
}

type pendingWatchRun struct {
	selection watch.TestSelection
	starter   watchRunStarter
}

type watchRunCoordinator struct {
	nextRunID int

	activeRunID int
	cancel      context.CancelFunc
	done        <-chan watchRunResult
	canceling   bool

	pending *pendingWatchRun
}

func newWatchRunCoordinator(firstRunID int) *watchRunCoordinator {
	return &watchRunCoordinator{nextRunID: firstRunID}
}

func (c *watchRunCoordinator) Start(selection watch.TestSelection, starter watchRunStarter) watchRunStart {
	if c.done != nil {
		return watchRunStart{}
	}
	return c.start(selection, starter)
}

func (c *watchRunCoordinator) Request(selection watch.TestSelection, starter watchRunStarter) watchRunStart {
	if c.done == nil {
		return c.start(selection, starter)
	}
	if c.pending == nil {
		c.pending = &pendingWatchRun{selection: selection, starter: starter}
	} else {
		c.pending.selection = coalesceWatchSelections(c.pending.selection, selection)
		c.pending.starter = starter
	}
	if !c.canceling && c.cancel != nil {
		c.cancel()
		c.canceling = true
	}
	return watchRunStart{}
}

func (c *watchRunCoordinator) Complete(finished watchRunResult) (bool, watchRunStart) {
	if finished.RunID != c.activeRunID {
		return false, watchRunStart{}
	}
	emit := !c.canceling
	c.activeRunID = 0
	c.cancel = nil
	c.done = nil
	c.canceling = false
	if c.pending == nil {
		return emit, watchRunStart{}
	}
	pending := c.pending
	c.pending = nil
	return emit, c.start(pending.selection, pending.starter)
}

func (c *watchRunCoordinator) Done() <-chan watchRunResult {
	return c.done
}

func (c *watchRunCoordinator) Stop() {
	if c.cancel != nil && !c.canceling {
		c.cancel()
		c.canceling = true
	}
}

func (c *watchRunCoordinator) start(selection watch.TestSelection, starter watchRunStarter) watchRunStart {
	runID := c.nextRunID
	c.nextRunID++
	cancel, done := starter(runID, selection)
	c.activeRunID = runID
	c.cancel = cancel
	c.done = done
	c.canceling = false
	return watchRunStart{RunID: runID, Selection: selection, Done: done, Started: true}
}

func coalesceWatchSelections(a, b watch.TestSelection) watch.TestSelection {
	if a.Mode == watch.SelectionNone {
		return b
	}
	if b.Mode == watch.SelectionNone {
		return a
	}
	if a.Mode == watch.SelectionAll || b.Mode == watch.SelectionAll {
		return watch.TestSelection{
			Mode:        watch.SelectionAll,
			TestClasses: unionTestClasses(a.TestClasses, b.TestClasses),
			Reason:      "coalesced watch changes require all tests",
		}
	}
	return watch.TestSelection{
		Mode:        watch.SelectionDirect,
		TestClasses: unionTestClasses(a.TestClasses, b.TestClasses),
		Reason:      "coalesced watch changes reach affected tests",
	}
}

func unionTestClasses(a, b []string) []string {
	canonical := make(map[string]string, len(a)+len(b))
	add := func(names []string) {
		for _, name := range names {
			name = strings.TrimSpace(name)
			key := strings.ToLower(name)
			if key == "" {
				continue
			}
			if _, exists := canonical[key]; exists {
				continue
			}
			canonical[key] = name
		}
	}
	add(a)
	add(b)

	keys := make([]string, 0, len(canonical))
	for key := range canonical {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		out = append(out, canonical[key])
	}
	return out
}

func startWatchRun(ctx context.Context, index typesys.Index, opts apextest.Options, selection watch.TestSelection, runID int) (context.CancelFunc, <-chan watchRunResult) {
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan watchRunResult, 1)
	go func() {
		done <- watchRunResult{
			RunID:  runID,
			Result: runSelectedTestsContext(runCtx, index, opts, selection),
		}
	}()
	return cancel, done
}

func prepareDaemonWatchRun(ctx context.Context, daemon *testdaemon.Daemon, opts apextest.Options, changes []watch.Change) (watch.TestSelection, watchRunStarter) {
	index, selection := daemon.SnapshotSelection(changes)
	return selection, func(runID int, selection watch.TestSelection) (context.CancelFunc, <-chan watchRunResult) {
		return startWatchRun(ctx, index, opts, selection, runID)
	}
}

func updateWatchIndex(root string, index typesys.Index, changes []watch.Change) (typesys.Index, error) {
	if !canIncrementalIndex(changes) {
		return loadIndex(root)
	}
	var changed []string
	var deleted []string
	for _, change := range changes {
		switch change.Op {
		case watch.ChangeDeleted:
			deleted = append(deleted, change.Path)
		default:
			changed = append(changed, change.Path)
		}
	}
	return typesys.UpdateApexFilesChecked(index, changed, deleted)
}

func updateWatchIndexState(root string, index typesys.Index, graph *watch.RefGraph, changes []watch.Change) (typesys.Index, *watch.RefGraph, error) {
	updated, err := updateWatchIndex(root, index, changes)
	if err != nil {
		return index, graph, err
	}
	return updated, graph.Refresh(updated, changes), nil
}

type localWatchIndexUpdate struct {
	project  project.Project
	index    typesys.Index
	graph    *watch.RefGraph
	loaded   bool
	reusable bool
}

func tryUpdateWatchIndexState(root string, currentScope watch.Scope, index typesys.Index, graph *watch.RefGraph, changes []watch.Change) (localWatchIndexUpdate, error) {
	return tryUpdateWatchIndexStateAllowRefresh(root, currentScope, index, graph, changes, true)
}

func tryUpdateWatchIndexStateAllowRefresh(root string, currentScope watch.Scope, index typesys.Index, graph *watch.RefGraph, changes []watch.Change, allowAuthoritativeGraphRefresh bool) (localWatchIndexUpdate, error) {
	return tryUpdateWatchIndexStateWithFuncs(root, currentScope, index, graph, changes, project.Load, func(p project.Project) (typesys.Index, error) {
		return buildProjectIndex(p), nil
	}, watch.CaptureScope, allowAuthoritativeGraphRefresh)
}

func tryUpdateWatchIndexStateWithFuncs(root string, currentScope watch.Scope, index typesys.Index, graph *watch.RefGraph, changes []watch.Change, load func(string) (project.Project, error), build func(project.Project) (typesys.Index, error), capture func(watch.Scope) (watch.Snapshot, error), allowAuthoritativeGraphRefresh ...bool) (localWatchIndexUpdate, error) {
	allowRefresh := len(allowAuthoritativeGraphRefresh) == 0 || allowAuthoritativeGraphRefresh[0]
	return tryUpdateWatchIndexStateWithGraphRefreshAllowed(root, currentScope, index, graph, changes, load, build, capture, func(graph *watch.RefGraph, index typesys.Index, changes []watch.Change) (*watch.RefGraph, error) {
		return graph.Refreshed(index, changes), nil
	}, allowRefresh)
}

func tryUpdateWatchIndexStateWithGraphRefresh(root string, currentScope watch.Scope, index typesys.Index, graph *watch.RefGraph, changes []watch.Change, load func(string) (project.Project, error), build func(project.Project) (typesys.Index, error), capture func(watch.Scope) (watch.Snapshot, error), refreshGraph func(*watch.RefGraph, typesys.Index, []watch.Change) (*watch.RefGraph, error)) (localWatchIndexUpdate, error) {
	return tryUpdateWatchIndexStateWithGraphRefreshAllowed(root, currentScope, index, graph, changes, load, build, capture, refreshGraph, true)
}

func tryUpdateWatchIndexStateWithGraphRefreshAllowed(root string, currentScope watch.Scope, index typesys.Index, graph *watch.RefGraph, changes []watch.Change, load func(string) (project.Project, error), build func(project.Project) (typesys.Index, error), capture func(watch.Scope) (watch.Snapshot, error), refreshGraph func(*watch.RefGraph, typesys.Index, []watch.Change) (*watch.RefGraph, error), allowAuthoritativeGraphRefresh bool) (localWatchIndexUpdate, error) {
	result := localWatchIndexUpdate{index: index, graph: graph}
	if !canIncrementalIndex(changes) {
		return result, nil
	}
	var changed []string
	var deleted []string
	for _, change := range changes {
		switch change.Op {
		case watch.ChangeDeleted:
			deleted = append(deleted, change.Path)
		default:
			changed = append(changed, change.Path)
		}
	}
	var baseline watch.Snapshot
	baselineCaptured := false
	if typesys.RequiresAuthoritativeApexRebuild(index, changed, deleted) {
		var err error
		baseline, err = capture(currentScope)
		if err != nil {
			return result, err
		}
		baselineCaptured = true
	}
	p, err := load(root)
	if err != nil {
		return result, err
	}
	result.project = p
	result.loaded = true
	updated, exact, err := typesys.TryUpdateApexFilesCheckedWithLoadedProject(index, changed, deleted, p)
	if err != nil {
		return result, err
	}
	if exact {
		result.index = updated
		result.graph = graph.Refresh(updated, changes)
		result.reusable = true
		return result, nil
	}
	if !baselineCaptured {
		baseline, err = capture(currentScope)
		if err != nil {
			return result, err
		}
		p, err = load(root)
		if err != nil {
			return result, err
		}
		result.project = p
	}
	if !typesys.MatchesProjectIdentity(index, p) {
		return result, nil
	}
	candidateScope := watch.ProjectScopeWithPrevious(root, p, currentScope)
	if !reflect.DeepEqual(candidateScope, currentScope) {
		return result, nil
	}
	updated, err = build(p)
	if err != nil {
		return result, err
	}
	var refreshedGraph *watch.RefGraph
	graphChanges, digestCoverage := watch.AuthoritativeApexGraphChanges(index, updated)
	if allowAuthoritativeGraphRefresh && digestCoverage && watch.CanRefreshAuthoritativeFallbackGraph(index, updated, graphChanges) {
		refreshedGraph, err = refreshGraph(graph, updated, graphChanges)
		if err != nil {
			return result, err
		}
	} else {
		refreshedGraph = watch.BuildReferenceGraph(updated)
	}
	proof, err := capture(currentScope)
	if err != nil {
		return result, err
	}
	if drift := watch.DiffSnapshots(baseline, proof); len(drift) != 0 {
		return result, &testdaemon.WatchStateDriftError{Path: drift[0].Path}
	}
	result.index = updated
	result.graph = refreshedGraph
	result.reusable = true
	return result, nil
}

func canIncrementalIndex(changes []watch.Change) bool {
	if len(changes) == 0 {
		return false
	}
	for _, change := range changes {
		switch change.Kind {
		case watch.FileKindApexClass, watch.FileKindApexTrigger:
		default:
			return false
		}
	}
	return true
}

func parseWatchBackend(value string) (watch.Backend, error) {
	switch watch.Backend(strings.ToLower(strings.TrimSpace(value))) {
	case watch.BackendAuto:
		return watch.BackendAuto, nil
	case watch.BackendNative:
		return watch.BackendNative, nil
	case watch.BackendPoll:
		return watch.BackendPoll, nil
	default:
		return "", usageErrorf("unknown watch backend %q (expected auto, native, or poll)", value)
	}
}

func runSelectedTests(index typesys.Index, opts apextest.Options, selection watch.TestSelection) testreport.Run {
	return runSelectedTestsContext(context.Background(), index, opts, selection)
}

func runSelectedTestsContext(ctx context.Context, index typesys.Index, opts apextest.Options, selection watch.TestSelection) testreport.Run {
	selectedOpts, ok := watch.ApplyTestSelection(opts, selection)
	if !ok {
		return testreport.Run{Name: "glade test"}
	}
	return apextest.RunContext(ctx, index, selectedOpts)
}

func watchSummary(result testreport.Run) watch.RunSummary {
	s := result.Summary()
	return watch.RunSummary{
		Total:         s.Total,
		Passed:        s.Passed,
		Failed:        s.Failed,
		CompileErrors: s.Errors,
		Unsupported:   s.Unsupported,
		PassedAll:     s.OK() && s.Unsupported == 0,

		ExcludedClasses: result.ExcludedClasses,
		NotRun:          result.NotRun,
	}
}

func watchProfileSummary(result testreport.Run) (watch.ProfileSummary, bool) {
	var summary watch.ProfileSummary
	for _, suite := range result.Suites {
		for _, testCase := range suite.Cases {
			if testCase.Profile == nil {
				continue
			}
			summary.Profiles++
			summary.Events += testCase.Profile.Events
			summary.WallClockMS += testCase.Profile.WallClockMS
			if testCase.Profile.Limits.CPUTimeMS > summary.CPUTimeMS {
				summary.CPUTimeMS = testCase.Profile.Limits.CPUTimeMS
			}
			if len(testCase.Profile.Spans) > 0 && testCase.Profile.Spans[0].DurationMS > summary.TopSpanMS {
				summary.TopSpan = testCase.Profile.Spans[0].Name
				summary.TopSpanMS = testCase.Profile.Spans[0].DurationMS
			}
			if len(testCase.Trace) > 0 {
				summary.TraceEventCount += len(testCase.Trace)
			}
			name := testCase.ClassName
			if testCase.MethodName != "" {
				if name != "" {
					name += "."
				}
				name += testCase.MethodName
			}
			if strings.TrimSpace(name) != "" {
				summary.ProfiledTests = append(summary.ProfiledTests, name)
			}
		}
	}
	return summary, summary.Profiles > 0
}

func writeJSONLine(w io.Writer, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if _, err := w.Write(data); err != nil {
		return err
	}
	_, err = io.WriteString(w, "\n")
	return err
}

func writeJUnitFile(path string, result testreport.Run) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return testreport.WriteJUnitXML(file, result)
}
