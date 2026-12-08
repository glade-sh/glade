package tui

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func shellRunner(t *testing.T) ExecRunner {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell")
	}
	return ExecRunner{Bin: "/bin/sh", Dir: t.TempDir()}
}

func TestExecRunnerRunCapturesOutputAndExitCode(t *testing.T) {
	runner := shellRunner(t)
	result, err := runner.Run(context.Background(), []string{"-c", "echo out; echo err >&2; exit 3"})
	if err == nil {
		t.Fatal("non-zero exit must return an error")
	}
	if result.ExitCode != 3 || result.Stdout != "out\n" || result.Stderr != "err\n" {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Args) != 2 || result.Args[0] != "-c" {
		t.Fatalf("args = %v", result.Args)
	}

	result, err = runner.Run(context.Background(), []string{"-c", "exit 0"})
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("success: %+v %v", result, err)
	}
}

func TestExecRunnerRunMissingBinary(t *testing.T) {
	runner := ExecRunner{Bin: "/nonexistent/glade-test-binary"}
	result, err := runner.Run(context.Background(), []string{"x"})
	if err == nil || result.ExitCode != 1 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if _, err := runner.RunStreaming(context.Background(), []string{"x"}); err == nil {
		t.Fatal("streaming a missing binary must fail to start")
	}
}

func TestExecRunnerRunStreamingSplitsProgressEvents(t *testing.T) {
	runner := shellRunner(t)
	script := `echo '{"kind":"step","message":"working"}' >&2
echo 'plain stderr' >&2
echo '' >&2
echo stdout-line
exit 2`
	updates, err := runner.RunStreaming(context.Background(), []string{"-c", script})
	if err != nil {
		t.Fatal(err)
	}
	var events, lines []string
	var final *RunResult
	var finalErr error
	for update := range updates {
		switch {
		case update.Event != nil:
			events = append(events, string(update.Event.Kind))
		case update.Result != nil:
			final, finalErr = update.Result, update.Err
		case update.Stderr != "":
			lines = append(lines, update.Stderr)
		}
	}
	if len(events) != 1 || events[0] != "step" {
		t.Fatalf("events = %v", events)
	}
	if len(lines) != 1 || lines[0] != "plain stderr" {
		t.Fatalf("stderr lines = %v", lines)
	}
	if final == nil || finalErr == nil || final.ExitCode != 2 || final.Stdout != "stdout-line\n" {
		t.Fatalf("final = %+v err=%v", final, finalErr)
	}
	if !strings.Contains(final.Stderr, "plain stderr") {
		t.Fatalf("result stderr = %q", final.Stderr)
	}
}

func TestExecRunnerRunStreamingSuccess(t *testing.T) {
	runner := shellRunner(t)
	updates, err := runner.RunStreaming(context.Background(), []string{"-c", "echo ok"})
	if err != nil {
		t.Fatal(err)
	}
	var final *RunResult
	for update := range updates {
		if update.Result != nil {
			final = update.Result
			if update.Err != nil {
				t.Fatalf("unexpected error: %v", update.Err)
			}
		}
	}
	if final == nil || final.ExitCode != 0 || final.Stdout != "ok\n" {
		t.Fatalf("final = %+v", final)
	}
}

func TestExecRunnerRunStreamingReadsPastLongDiagnostic(t *testing.T) {
	runner := shellRunner(t)
	diagnostic := strings.Repeat("x", 70<<10)
	event := `{"kind":"step","message":"working"}`
	script := `printf '%s\n%s\r\n%s' "$1" "$2" 'final diagnostic' >&2`
	updates, err := runner.RunStreaming(context.Background(), []string{"-c", script, "sh", diagnostic, event})
	if err != nil {
		t.Fatal(err)
	}
	var eventCount int
	var lines []string
	var final *RunResult
	for update := range updates {
		if update.Err != nil {
			t.Fatal(update.Err)
		}
		switch {
		case update.Event != nil:
			eventCount++
		case update.Stderr != "":
			lines = append(lines, update.Stderr)
		case update.Result != nil:
			final = update.Result
		}
	}
	if eventCount != 1 || len(lines) != 2 || lines[0] != diagnostic || lines[1] != "final diagnostic" {
		t.Fatalf("received %d progress events and %d diagnostic lines", eventCount, len(lines))
	}
	if final == nil || final.Stderr != diagnostic+"\n"+event+"\nfinal diagnostic\n" {
		t.Fatal("the final result did not preserve all stderr lines")
	}
}

func TestProgressReaders(t *testing.T) {
	input := "{\"kind\":\"step\"}\n\nnot json\n{\"message\":\"no kind\"}\n"
	out, err := ReadProgressOutput(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Events) != 1 || out.Stderr != "not json\n{\"message\":\"no kind\"}" {
		t.Fatalf("output = %+v", out)
	}
	events, err := ReadProgressEvents(strings.NewReader("{\"kind\":\"a\"}\n\n{\"kind\":\"b\"}\n"))
	if err != nil || len(events) != 2 {
		t.Fatalf("events = %v err=%v", events, err)
	}
	if _, err := ReadProgressEvents(strings.NewReader("garbage\n")); err == nil {
		t.Fatal("invalid JSON must fail")
	}
}

func TestExecRunnerRunStreamingDrainsBeforeResult(t *testing.T) {
	runner := shellRunner(t)
	// More lines than the update channel can buffer, including a partial last line.
	script := `i=0
while [ "$i" -lt 1024 ]; do
	printf 'line\n' >&2
	i=$((i+1))
done
printf 'last' >&2
printf 'done'`
	updates, err := runner.RunStreaming(t.Context(), []string{"-c", script})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	var final *RunResult
	for update := range updates {
		if final != nil {
			t.Fatal("received an update after the final result")
		}
		if update.Err != nil {
			t.Fatal(update.Err)
		}
		if update.Result != nil {
			final = update.Result
		} else {
			lines = append(lines, update.Stderr)
		}
	}
	wantStderr := strings.Repeat("line\n", 1024) + "last\n"
	if got := strings.Join(lines, "\n") + "\n"; got != wantStderr {
		t.Fatalf("received %d stderr lines, want 1024 lines followed by last", len(lines))
	}
	if final == nil || final.ExitCode != 0 || final.Stdout != "done" || final.Stderr != wantStderr {
		t.Fatal("incomplete final result")
	}
}

func TestExecRunnerRunStreamingDrainsWhileReaderPaused(t *testing.T) {
	runner := shellRunner(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	script := `i=0
while [ "$i" -lt 256 ]; do
	printf 'line\n' >&2
	i=$((i+1))
done
while [ ! -f release ]; do sleep 0.01; done
printf 'child tail\n' >&2
: > done`
	updates, err := runner.RunStreaming(ctx, []string{"-c", script})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		for range updates {
		}
	})
	waitFor := func(ready func() bool, failure string) {
		t.Helper()
		tick := time.NewTicker(5 * time.Millisecond)
		defer tick.Stop()
		for !ready() {
			select {
			case <-tick.C:
			case <-ctx.Done():
				t.Fatal(failure)
			}
		}
	}
	waitFor(func() bool { return len(updates) == cap(updates) }, "update channel did not fill")
	if err := os.WriteFile(filepath.Join(runner.Dir, "release"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	waitFor(func() bool {
		_, err := os.Stat(filepath.Join(runner.Dir, "done"))
		return err == nil
	}, "child did not write its final stderr line")
	// Keep delivery paused beyond the command's 250 ms pipe drain deadline.
	time.Sleep(500 * time.Millisecond)

	var live strings.Builder
	var final *RunResult
	for update := range updates {
		if final != nil {
			t.Fatal("received an update after the final result")
		}
		if update.Err != nil {
			t.Fatal(update.Err)
		}
		if update.Result != nil {
			final = update.Result
		} else {
			live.WriteString(update.Stderr)
			live.WriteByte('\n')
		}
	}
	want := strings.Repeat("line\n", 256) + "child tail\n"
	if live.String() != want {
		t.Errorf("live stderr: got %d bytes, want %d, final line received: %t", live.Len(), len(want), strings.HasSuffix(live.String(), "child tail\n"))
	}
	if final == nil {
		t.Fatal("no final result")
	}
	if final.ExitCode != 0 || final.Stderr != want {
		t.Errorf("final result: exit %d, got %d stderr bytes, want %d, final line captured: %t", final.ExitCode, len(final.Stderr), len(want), strings.HasSuffix(final.Stderr, "child tail\n"))
	}
}

func TestExecRunnerRunStreamingWithInheritedPipe(t *testing.T) {
	for _, pipe := range []struct {
		name   string
		script string
	}{
		{name: "stderr", script: "sleep 3 >/dev/null &"},
		{name: "stdout", script: "sleep 3 2>/dev/null &"},
	} {
		t.Run(pipe.name, func(t *testing.T) {
			runner := shellRunner(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			updates, err := runner.RunStreaming(ctx, []string{"-c", pipe.script + " exit 0"})
			if err != nil {
				t.Fatal(err)
			}
			select {
			case update, ok := <-updates:
				if !ok || update.Result == nil || update.Result.ExitCode != 0 || update.Err != nil {
					t.Fatalf("expected a successful result, got %+v", update)
				}
				if _, ok := <-updates; ok {
					t.Fatal("received an update after the final result")
				}
			case <-time.After(time.Second):
				t.Fatal("runner did not finish after the shell exited")
			}
		})
		t.Run(pipe.name+"/canceled", func(t *testing.T) {
			runner := shellRunner(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			updates, err := runner.RunStreaming(ctx, []string{"-c", pipe.script + " echo ready >&2; wait"})
			if err != nil {
				t.Fatal(err)
			}
			deadline := time.After(time.Second)
			select {
			case update := <-updates:
				if update.Stderr != "ready" {
					t.Fatalf("expected the shell to report readiness, got %+v", update)
				}
			case <-deadline:
				t.Fatal("shell did not report readiness")
			}
			cancel()
			select {
			case update, ok := <-updates:
				if !ok || update.Result == nil || update.Result.ExitCode == 0 || update.Err == nil {
					t.Fatalf("expected a canceled result, got %+v", update)
				}
			case <-time.After(time.Second):
				t.Fatal("runner did not finish after cancellation")
			}
		})
	}
}
