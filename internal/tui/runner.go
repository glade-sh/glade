package tui

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/cliui"
)

type RunResult struct {
	Args     []string
	ExitCode int
	Stdout   string
	Stderr   string
}

type Runner interface {
	Run(context.Context, []string) (RunResult, error)
}

type RunUpdate struct {
	Args   []string
	Event  *cliui.Event
	Stderr string
	Result *RunResult
	Err    error
}

type StreamingRunner interface {
	RunStreaming(context.Context, []string) (<-chan RunUpdate, error)
}

type ExecRunner struct {
	Bin string
	Dir string
}

func (r ExecRunner) Run(ctx context.Context, args []string) (RunResult, error) {
	bin := r.Bin
	if bin == "" {
		bin = os.Args[0]
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = r.Dir
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		code = 1
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		}
	}
	return RunResult{Args: append([]string{}, args...), ExitCode: code, Stdout: stdout.String(), Stderr: stderr.String()}, err
}

func (r ExecRunner) RunStreaming(ctx context.Context, args []string) (<-chan RunUpdate, error) {
	bin := r.Bin
	if bin == "" {
		bin = os.Args[0]
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = r.Dir

	// Let os/exec drain both streams, with a bound if descendants keep them open.
	cmd.WaitDelay = 250 * time.Millisecond
	updates := make(chan RunUpdate, 128)
	runArgs := append([]string{}, args...)
	var stdout bytes.Buffer
	stderr := &streamingStderr{ready: make(chan struct{}, 1)}
	cmd.Stdout = &stdout
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	waitErr := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		stderr.flush()
		close(stderr.ready)
		waitErr <- err
	}()
	go func() {
		defer close(updates)
		stderrOutput := stderr.publish(ctx, runArgs, updates)
		err := <-waitErr
		if err == exec.ErrWaitDelay {
			// The command succeeded and the pipe drain reached its deadline.
			err = nil
		}
		code := 0
		if err != nil {
			code = 1
			if exit, ok := err.(*exec.ExitError); ok {
				code = exit.ExitCode()
			}
		}
		result := RunResult{Args: runArgs, ExitCode: code, Stdout: stdout.String(), Stderr: stderrOutput}
		updates <- RunUpdate{Args: runArgs, Result: &result, Err: err}
	}()
	return updates, nil
}

type streamingStderr struct {
	line bytes.Buffer

	mu      sync.Mutex
	pending []string
	ready   chan struct{}
}

func (s *streamingStderr) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		line, rest, complete := bytes.Cut(p, []byte{'\n'})
		s.line.Write(line)
		if complete {
			s.writeLine()
		}
		p = rest
	}
	return n, nil
}

func (s *streamingStderr) flush() {
	if s.line.Len() > 0 {
		s.writeLine()
	}
}

func (s *streamingStderr) writeLine() {
	line := strings.TrimSuffix(s.line.String(), "\r")
	s.line.Reset()
	// Queue lines so a paused update reader cannot stall os/exec's pipe copy.
	s.mu.Lock()
	s.pending = append(s.pending, line)
	s.mu.Unlock()
	select {
	case s.ready <- struct{}{}:
	default:
	}
}

func (s *streamingStderr) publish(ctx context.Context, args []string, updates chan<- RunUpdate) string {
	var output bytes.Buffer
	for range s.ready {
		s.mu.Lock()
		lines := s.pending
		s.pending = nil
		s.mu.Unlock()
		for _, line := range lines {
			output.WriteString(line)
			output.WriteByte('\n')
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			update := RunUpdate{Args: args}
			if event, ok := parseProgressEventLine(trimmed); ok {
				update.Event = &event
			} else {
				update.Stderr = trimmed
			}
			select {
			case updates <- update:
			case <-ctx.Done():
			}
		}
	}
	return output.String()
}
