package vm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

const failingCatchSource = `Integer zero = 0;
try {
	Integer a = 1 / zero;
} catch (Exception e) {
	System.debug('catch');
	%s
} finally {
	System.debug('finally');
}
System.debug('after');`

// The debugger stops in the finally block after a failing catch body too.
func TestDebugStepEntersFinallyAfterFailingCatch(t *testing.T) {
	program, err := CompileAnonymous(fmt.Sprintf(failingCatchSource, "Integer b = 1 / zero;"))
	if err != nil {
		t.Fatal(err)
	}
	var stdout strings.Builder
	machine := New(&stdout)
	var lines []int
	machine.SetDebugHooks(DebugHooks{Step: true, OnPause: func(pause DebugPause) DebugAction {
		lines = append(lines, pause.Location.Line)
		return DebugActionContinue
	}})
	_, err = machine.Execute(program)
	var failure *RuntimeError
	if !errors.As(err, &failure) || failure.Message != "Divide by 0" {
		t.Fatalf("err = %v", err)
	}
	if n := len(failure.Stack); n == 0 || failure.Stack[n-1].Line != 6 {
		t.Errorf("stack = %+v, want line 6", failure.Stack)
	}
	if got := fmt.Sprint(lines); got != "[1 2 3 5 6 8]" {
		t.Errorf("lines = %s", got)
	}
	if stdout.String() != "catch\nfinally\n" {
		t.Errorf("stdout = %q", stdout.String())
	}
}

type cancelWriter struct {
	strings.Builder
	cancel context.CancelFunc
}

func (w *cancelWriter) Write(p []byte) (int, error) {
	w.cancel()
	return w.Builder.Write(p)
}

// A run that is cancelled, stopped by the debugger or that needs a feature Glade
// does not have ends where it is, without the finally block.
func TestFinallyDoesNotRunAfterRunEndsInCatch(t *testing.T) {
	for name, body := range map[string]string{
		"cancelled":     "for (Integer i = 0; i < 10; i++) { zero = 0; }",
		"debugger stop": "zero = 0;",
		"unsupported":   "MissingType.missingMethod();",
	} {
		t.Run(name, func(t *testing.T) {
			program, err := CompileAnonymous(fmt.Sprintf(failingCatchSource, body))
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			stdout := &cancelWriter{cancel: func() {}}
			machine := New(stdout)
			machine.SetContext(ctx)
			var right func(error) bool
			switch name {
			case "cancelled":
				stdout.cancel = cancel
				right = func(err error) bool { return errors.Is(err, context.Canceled) }
			case "debugger stop":
				machine.SetDebugHooks(DebugHooks{Breakpoints: []DebugBreakpoint{{Line: 6}}, OnPause: func(DebugPause) DebugAction { return DebugActionStop }})
				right = func(err error) bool { var stop *DebugStopError; return errors.As(err, &stop) }
			case "unsupported":
				right = func(err error) bool { return err != nil && strings.Contains(err.Error(), "MissingType") }
			}
			if _, err = machine.Execute(program); !right(err) {
				t.Errorf("err = %v", err)
			}
			if stdout.String() != "catch\n" {
				t.Errorf("stdout = %q", stdout.String())
			}
		})
	}
}
