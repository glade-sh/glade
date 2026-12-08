package pluginhost

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/testutil"
)

func TestLoadManifestFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin.json")
	data := []byte(`{"apiVersion":"glade.plugin.v1","name":"compat","version":"0.1.0","commands":[{"path":["compat"],"summary":"Compat commands."}]}`)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	manifest, err := LoadManifestFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Name != "compat" || manifest.CommandRoots()[0] != "compat" {
		t.Fatalf("unexpected manifest: %#v", manifest)
	}
}

func TestLoadManifestFromExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helper uses sh")
	}
	t.Setenv("GITHUB_TOKEN", "github-secret")
	t.Setenv("SF_ACCESS_TOKEN", "salesforce-secret")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "aws-secret")
	t.Setenv("GLADE_GITHUB_TOKEN", "glade-secret")
	exe := writeShellPlugin(t, t.TempDir(), "compat", `#!/bin/sh
if [ -n "$GITHUB_TOKEN" ] || [ -n "$SF_ACCESS_TOKEN" ] || [ -n "$AWS_SECRET_ACCESS_KEY" ] || [ -n "$GLADE_GITHUB_TOKEN" ]; then
  printf 'ambient credential leaked\n' >&2
  exit 8
fi
if [ -z "$PATH" ]; then
  printf 'basic process environment missing\n' >&2
  exit 9
fi
if [ "$GLADE_PLUGIN_HOST" != "glade" ] || [ "$GLADE_PLUGIN_API_VERSION" != "glade.plugin.v1" ]; then
  printf 'plugin metadata missing\n' >&2
  exit 10
fi
if [ "$1" = "manifest" ] && [ "$2" = "--json" ]; then
  printf '{"apiVersion":"glade.plugin.v1","name":"compat","version":"0.1.0","commands":[{"path":["compat"],"summary":"Compat commands."}]}'
  exit 0
fi
exit 7
`)

	manifest, err := LoadManifestFromExecutable(context.Background(), exe)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Name != "compat" {
		t.Fatalf("unexpected manifest: %#v", manifest)
	}
}

func TestLoadManifestFromExecutableAcceptsCompleteManifestAfterPipeDelay(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helper and process probe use POSIX commands")
	}
	exe := writeShellPlugin(t, t.TempDir(), "compat", `#!/bin/sh
sleep 30 &
child=$!
printf '%s\n' "$child" > "$0.pid"
printf '{"apiVersion":"glade.plugin.v1","name":"compat","version":"0.1.0","commands":[{"path":["compat"],"summary":"Compat commands."}]}'
exit 0
`)
	pidPath := exe + ".pid"
	cleanupNeeded := true
	t.Cleanup(func() {
		if cleanupNeeded {
			bestEffortKillRecordedPID(pidPath)
		}
	})

	manifest, err := LoadManifestFromExecutable(context.Background(), exe)
	if err != nil {
		t.Fatalf("LoadManifestFromExecutable: %v", err)
	}
	if manifest.Name != "compat" {
		t.Fatalf("unexpected manifest: %#v", manifest)
	}

	pid := readRecordedPID(t, pidPath)
	waitForProcessAbsent(t, pid, time.Second)
	cleanupNeeded = false
}

func TestLoadManifestFromExecutableRejectsTruncatedManifestAfterPipeDelay(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helper and process probe use POSIX commands")
	}
	exe := writeShellPlugin(t, t.TempDir(), "compat", `#!/bin/sh
sleep 30 &
child=$!
printf '%s\n' "$child" > "$0.pid"
printf '{"apiVersion":"glade.plugin.v1","name":"compat"'
exit 0
`)
	pidPath := exe + ".pid"
	cleanupNeeded := true
	t.Cleanup(func() {
		if cleanupNeeded {
			bestEffortKillRecordedPID(pidPath)
		}
	})

	_, err := LoadManifestFromExecutable(context.Background(), exe)
	if !errors.Is(err, exec.ErrWaitDelay) {
		t.Fatalf("error = %v, want exec.ErrWaitDelay", err)
	}

	pid := readRecordedPID(t, pidPath)
	waitForProcessAbsent(t, pid, time.Second)
	cleanupNeeded = false
}

func TestLoadManifestFromExecutableCancellationCleansUpDescendant(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helper and process probe use POSIX commands")
	}
	exe := writeShellPlugin(t, t.TempDir(), "compat", `#!/bin/sh
if [ "$1" = "prewarm" ]; then
	exit 0
fi
sleep 30 &
child=$!
printf '%s\n' "$child" > "$0.pid"
wait "$child"
`)
	pidPath := exe + ".pid"
	cleanupNeeded := true
	t.Cleanup(func() {
		if cleanupNeeded {
			bestEffortKillRecordedPID(pidPath)
		}
	})
	if err := exec.Command(exe, "prewarm").Run(); err != nil {
		t.Fatalf("prewarm helper: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		_, err := LoadManifestFromExecutable(ctx, exe)
		errCh <- err
	}()

	pid := readRecordedPID(t, pidPath)
	started := time.Now()
	cancel()
	if err := <-errCh; !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context canceled", err)
	}
	if elapsed := time.Since(started); elapsed >= testutil.Deadline(5*time.Second) {
		// The descendant sleeps 30s; any bound far below that proves the
		// cleanup did not wait for it. The slack absorbs loaded runners.
		t.Fatalf("cancellation cleanup took %s, want <%s", elapsed, testutil.Deadline(5*time.Second))
	}

	waitForProcessAbsent(t, pid, time.Second)
	cleanupNeeded = false
}

func TestLoadManifestFromExecutablePreservesOrdinaryFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helper uses sh")
	}
	exe := writeShellPlugin(t, t.TempDir(), "compat", `#!/bin/sh
printf 'manifest failure sentinel\n' >&2
exit 7
`)

	_, err := LoadManifestFromExecutable(context.Background(), exe)
	if err == nil {
		t.Fatal("LoadManifestFromExecutable unexpectedly succeeded")
	}
	if !strings.Contains(err.Error(), "exit status 7") || !strings.Contains(err.Error(), "manifest failure sentinel") {
		t.Fatalf("error did not preserve exit status and stderr: %v", err)
	}
}

func TestConfigureManifestCommandWithoutStartedProcessReportsProcessDone(t *testing.T) {
	cmd := exec.CommandContext(context.Background(), "unused")
	configureManifestCommand(cmd)

	err := cmd.Cancel()
	if !errors.Is(err, os.ErrProcessDone) {
		t.Fatalf("Cancel error = %v, want os.ErrProcessDone", err)
	}
}

func TestConfigureManifestCommandAfterProcessExitReportsProcessDone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helper uses sh")
	}
	cmd := exec.CommandContext(context.Background(), "sh", "-c", "exit 0")
	configureManifestCommand(cmd)
	if err := cmd.Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}

	err := cmd.Cancel()
	if !errors.Is(err, os.ErrProcessDone) {
		t.Fatalf("Cancel error = %v, want os.ErrProcessDone", err)
	}
}

func TestReadRecordedPIDWaitsForPIDFileContents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "descendant.pid")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(10 * time.Millisecond)
		_ = os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())+"\n"), 0o644)
	}()

	if got := readRecordedPID(t, path); got != os.Getpid() {
		t.Fatalf("PID = %d, want %d", got, os.Getpid())
	}
}

func readRecordedPID(t *testing.T, path string) int {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		data, err := os.ReadFile(path)
		if err == nil {
			text := strings.TrimSpace(string(data))
			if text == "" {
				if time.Now().After(deadline) {
					t.Fatalf("timed out waiting for PID file contents %s", path)
				}
				time.Sleep(5 * time.Millisecond)
				continue
			}
			pid, convErr := strconv.Atoi(text)
			if convErr != nil || pid <= 0 {
				t.Fatalf("invalid recorded PID %q: %v", data, convErr)
			}
			return pid
		}
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("read recorded PID: %v", err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for PID file %s", path)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func waitForProcessAbsent(t *testing.T, pid int, timeout time.Duration) {
	t.Helper()
	timeout = testutil.Deadline(timeout)
	deadline := time.Now().Add(timeout)
	for {
		err := exec.Command("kill", "-0", strconv.Itoa(pid)).Run()
		if err != nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("descendant PID %d remained after %s", pid, timeout)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func bestEffortKillRecordedPID(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return
	}
	_ = exec.Command("kill", "-KILL", strconv.Itoa(pid)).Run()
}

func TestLinkExecutableStoresManifest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helper uses sh")
	}
	root := t.TempDir()
	exe := writeShellPlugin(t, root, "compat", `#!/bin/sh
if [ "$1" = "manifest" ] && [ "$2" = "--json" ]; then
  printf '{"apiVersion":"glade.plugin.v1","name":"compat","version":"0.1.0","commands":[{"path":["compat"],"summary":"Compat commands."},{"path":["surface"],"summary":"Surface commands."}]}'
  exit 0
fi
echo "compat plugin"
`)

	store := NewStore(root)
	plugin, err := store.LinkExecutable(context.Background(), exe, "link:test")
	if err != nil {
		t.Fatal(err)
	}
	if plugin.Name != "compat" || !plugin.Linked || len(plugin.Commands) != 2 {
		t.Fatalf("unexpected linked plugin: %#v", plugin)
	}
	state, err := store.ReadInstalled()
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Plugins) != 1 || state.Plugins[0].Commands[1] != "surface" {
		t.Fatalf("unexpected installed state: %#v", state)
	}
}

func TestLoadManifestFromExecutableRejectsOversizedOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helper uses sh")
	}
	for _, stream := range []string{"stdout", "stderr"} {
		t.Run(stream, func(t *testing.T) {
			padding := `cat "$0.output"`
			if stream == "stderr" {
				padding += " >&2"
			}
			exe := writeShellPlugin(t, t.TempDir(), "compat", `#!/bin/sh
printf '{"apiVersion":"glade.plugin.v1","name":"compat","version":"0.1.0","commands":[{"path":["compat"],"summary":"Compat commands."}]}'
`+padding+"\n")
			if err := os.WriteFile(exe+".output", []byte(strings.Repeat(" ", maxPluginManifestBytes+1)), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := LoadManifestFromExecutable(t.Context(), exe)
			if err == nil || !strings.Contains(err.Error(), stream+" exceeded") {
				t.Fatalf("expected an output limit error for %s, got error: %t", stream, err != nil)
			}
		})
	}
}
