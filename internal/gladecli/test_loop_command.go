package gladecli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/flagparse"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/testdaemon"
	"github.com/glade-sh/glade/internal/testreport"
)

type lastFailedState struct {
	ProjectRoot string    `json:"projectRoot"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Failures    []string  `json:"failures"`
}

func runTestDaemonCommand(ctx context.Context, args []string, w io.Writer) error {
	if len(args) == 0 {
		return flagparse.UsageError("usage: glade test daemon status|stop [--project <root>]")
	}
	switch args[0] {
	case "status", "list":
		root, err := parseDaemonProject(args[1:], w)
		if err != nil {
			return err
		}
		return writeTestDaemonStatus(ctx, root, w)
	case "stop":
		root, err := parseDaemonProject(args[1:], w)
		if err != nil {
			return err
		}
		return stopTestDaemon(ctx, root, w)
	default:
		return usageErrorf("unknown test daemon command %q", args[0])
	}
}

func parseDaemonProject(args []string, w io.Writer) (string, error) {
	parsed, err := flagparse.New("glade test daemon").
		Bool("json", "j").
		String("project", "p").
		Parse(args)
	if err != nil {
		return "", err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	root := parsed.String("project")
	if root == "" {
		root = "."
	}
	return absProjectRoot(root)
}

func writeTestDaemonStatus(ctx context.Context, root string, w io.Writer) error {
	if err := testServerSupport(); err != nil {
		_, writeErr := fmt.Fprintf(w, "test daemon: not available\nproject: %s\nreason: %v\n", root, err)
		return writeErr
	}
	socket := testdaemon.ServeSocketPath(root)
	pidPath := testdaemon.ServePIDPath(root)
	if err := testdaemon.ValidateDiscoverySocket(socket); err != nil {
		if errors.Is(err, testdaemon.ErrDiscoveryDirectoryMissing) {
			fmt.Fprintln(w, "test daemon: stopped")
			fmt.Fprintf(w, "project: %s\n", root)
			fmt.Fprintf(w, "socket: %s\n", socket)
			fmt.Fprintln(w, "pid: none")
			return nil
		}
		if !testdaemon.IsServerUnavailable(err) {
			return err
		}
	}
	resp, err := testdaemon.Ping(ctx, socket)
	state := "stopped"
	if err == nil && resp.OK {
		state = "running"
	} else if fileExists(socket) || fileExists(pidPath) {
		state = "stale"
	}
	fmt.Fprintf(w, "test daemon: %s\n", state)
	fmt.Fprintf(w, "project: %s\n", root)
	if state == "running" {
		fmt.Fprintf(w, "ready: %t\n", resp.Ready)
		fmt.Fprintf(w, "warming: %t\n", resp.Warming)
	}
	fmt.Fprintf(w, "socket: %s\n", socket)
	fmt.Fprintf(w, "pid: %s\n", daemonPIDLabel(pidPath))
	return nil
}

func stopTestDaemon(ctx context.Context, root string, w io.Writer) error {
	if err := testServerSupport(); err != nil {
		return err
	}
	socket := testdaemon.ServeSocketPath(root)
	pidPath := testdaemon.ServePIDPath(root)
	if err := testdaemon.ValidateDiscoverySocket(socket); err != nil {
		if errors.Is(err, testdaemon.ErrDiscoveryDirectoryMissing) {
			fmt.Fprintln(w, "test daemon: stopped")
			fmt.Fprintf(w, "project: %s\n", root)
			return nil
		}
		if !testdaemon.IsServerUnavailable(err) {
			return err
		}
	}
	resp, err := testdaemon.Ping(ctx, socket)
	stale := testdaemon.IsServerUnavailable(err) &&
		(errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED))
	if stale && daemonPIDAlive(pidPath) {
		return fmt.Errorf("cannot stop test daemon (pid %s): process is still running; shutdown may still be in progress", daemonPIDLabel(pidPath))
	}
	if err != nil && !stale {
		return fmt.Errorf("cannot stop test daemon (pid %s); stop it with the original binary before restarting: %w", daemonPIDLabel(pidPath), err)
	}
	if err == nil {
		if !resp.OK {
			return fmt.Errorf("cannot stop test daemon (pid %s): ping was rejected", daemonPIDLabel(pidPath))
		}
		if err := testdaemon.Shutdown(ctx, socket); err != nil {
			return err
		}
		waitForDaemonRemoval(socket, pidPath, 2*time.Second)
		if fileExists(socket) || fileExists(pidPath) {
			return fmt.Errorf("test daemon (pid %s) did not stop within 2s", daemonPIDLabel(pidPath))
		}
	}
	_ = os.Remove(socket)
	_ = os.Remove(pidPath)
	fmt.Fprintln(w, "test daemon: stopped")
	fmt.Fprintf(w, "project: %s\n", root)
	return nil
}

func rewriteChangedTestArgs(args []string) ([]string, error) {
	parsed, err := flagparse.New("glade test changed").
		String("project", "p").
		String("since", "").
		String("test-timeout", "").
		String("impact-json", "").
		Bool("json", "j").
		Bool("daemon", "").
		Bool("progress", "").
		Bool("progress-json", "").
		Bool("no-progress", "").
		Bool("quiet", "q").
		Parse(args)
	if err != nil {
		return nil, err
	}
	root := parsed.String("project")
	if root == "" {
		root = "."
	}
	ref := parsed.String("since")
	if ref == "" {
		ref = "HEAD"
	}
	out := []string{"--project", root, "--changed-since", ref}
	if len(parsed.Strings("test-timeout")) > 0 {
		out = append(out, "--test-timeout", parsed.String("test-timeout"))
	}
	if len(parsed.Strings("impact-json")) > 0 {
		out = append(out, "--impact-json", parsed.String("impact-json"))
	}
	for _, flag := range []string{"json", "daemon", "progress", "progress-json", "no-progress", "quiet"} {
		if parsed.Bool(flag) {
			out = append(out, "--"+flag)
		}
	}
	return out, nil
}

func writeTestWizard(ctx context.Context, root string, w io.Writer) error {
	absRoot, err := absProjectRoot(root)
	if err != nil {
		return err
	}
	daemon := "not available on this system"
	if testServerSupport() == nil {
		socket := testdaemon.ServeSocketPath(absRoot)
		if err := testdaemon.ValidateDiscoverySocket(socket); err != nil && !testdaemon.IsServerUnavailable(err) {
			return err
		}
		daemon = "stopped"
		if resp, err := testdaemon.Ping(ctx, socket); err == nil && resp.OK {
			daemon = "running"
			if resp.Warming {
				daemon = "warming"
			}
		}
	}
	fmt.Fprintln(w, "Test wizard")
	fmt.Fprintf(w, "project: %s\n", absRoot)
	fmt.Fprintf(w, "daemon: %s\n", daemon)
	fmt.Fprintf(w, "cache: %s\n", testStartupCacheStatus(absRoot))
	fmt.Fprintf(w, "one-shot cache: %s\n", testOneShotCacheStatus(absRoot, defaultTestRuntimeCacheOptions()))
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Suggested commands:")
	fmt.Fprintf(w, "  glade test changed --project %s --since HEAD\n", absRoot)
	fmt.Fprintf(w, "  glade test --project %s --last-failed\n", absRoot)
	if testServerSupport() == nil {
		fmt.Fprintf(w, "  glade test serve --project %s\n", absRoot)
	}
	fmt.Fprintf(w, "  glade test clear-cache --project %s\n", absRoot)
	return nil
}

// warmTestCommand is the command that keeps the test runtime loaded between runs.
func warmTestCommand(root string) string {
	if testServerSupport() != nil {
		return "glade test --daemon --watch --project " + root
	}
	return "glade test serve --project " + root
}

func defaultTestRuntimeCacheOptions() apextest.Options {
	return apextest.Options{
		ParallelMethods: true,
		Parallelism:     runtime.GOMAXPROCS(0),
	}
}

func testOneShotCacheStatus(root string, opts apextest.Options) string {
	policy := apextest.ResolveDiskRuntimeCachePolicy(opts)
	switch policy.Reason {
	case apextest.DiskRuntimeCacheNoDiskCache:
		return "disabled by --no-cache; the startup cache will not be read or written for this run"
	case apextest.DiskRuntimeCacheDisabledEnvironment:
		return "disabled in this process; the startup cache will not be read or written for this run"
	case apextest.DiskRuntimeCacheParallelMethodBypass:
		return "bypassed for parallel methods with more than one worker; the startup cache will not be read or written for this run. Use " + warmTestCommand(root) + " to keep repeated runs warm"
	}
	return "enabled"
}

func testStartupCacheStatus(root string) string {
	entry, err := startupcache.Read(root, startupcache.SubdirTest)
	if err != nil {
		return "unreadable; run glade test clear-cache --project " + root
	}
	if entry == nil {
		return "missing; next full run will build .glade/test/startup.meta.json"
	}
	if startupcache.FreshRuntime(entry, root, startupcache.Version, apextest.TestRuntimeCacheABI) {
		return "fresh"
	}
	return "stale; next full run will rebuild .glade/test/startup.meta.json"
}

func readLastFailedTests(root string) ([]string, error) {
	path, err := lastFailedPath(root)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var state lastFailedState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	return append([]string(nil), state.Failures...), nil
}

func writeLastFailedTests(root string, result testreport.Run, artifacts testArtifactOutputs) error {
	path, err := lastFailedPath(root)
	if err != nil {
		return err
	}
	absRoot, err := absProjectRoot(root)
	if err != nil {
		return err
	}
	state := lastFailedState{
		ProjectRoot: absRoot,
		UpdatedAt:   time.Now().UTC(),
		Failures:    failedTestFilters(result),
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return artifacts.writeFile(path, data, 0o644)
}

func failedTestFilters(result testreport.Run) []string {
	seen := make(map[string]bool)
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
			if testCase.Problem != nil && testCase.Problem.Type == "Selector" {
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
	return failures
}

func failedTestName(suiteName string, testCase testreport.Case) string {
	switch {
	case testCase.ClassName != "" && testCase.MethodName != "":
		return testCase.ClassName + "." + testCase.MethodName
	case testCase.ClassName != "":
		return testCase.ClassName
	case testCase.Name != "":
		return testCase.Name
	default:
		return suiteName
	}
}

func lastFailedPath(root string) (string, error) {
	root, err := absProjectRoot(root)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, ".glade", "test", "last-failed.json"), nil
}

func absProjectRoot(root string) (string, error) {
	if strings.TrimSpace(root) == "" {
		root = "."
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	return filepath.Clean(absRoot), nil
}

func daemonPIDLabel(pidPath string) string {
	data, err := os.ReadFile(pidPath)
	if err != nil {
		return "none"
	}
	pid := strings.TrimSpace(string(data))
	if pid == "" {
		return "none"
	}
	return pid
}

func daemonPIDAlive(pidPath string) bool {
	pid, err := strconv.Atoi(daemonPIDLabel(pidPath))
	if err != nil || pid <= 0 {
		return false
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	defer process.Release()
	err = process.Signal(syscall.Signal(0))
	return err == nil || errors.Is(err, syscall.EPERM)
}

func waitForDaemonRemoval(socket, pidPath string, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	// Closing the listener unlinks its socket before active requests and
	// runtime cache work drain. The server removes its PID file last.
	for (fileExists(socket) || fileExists(pidPath)) && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
