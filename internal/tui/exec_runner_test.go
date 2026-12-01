package tui

import (
	"context"
	"runtime"
	"strings"
	"testing"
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
