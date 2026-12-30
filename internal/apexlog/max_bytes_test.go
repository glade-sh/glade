package apexlog

import (
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A bounded log never grows past its bound: it says what it leaves out and
// keeps its limits and error.
func TestFormatMaxBytes(t *testing.T) {
	result := &vm.Result{}
	for range 100 {
		result.DebugEvents = append(result.DebugEvents, vm.DebugEvent{Level: "DEBUG", Message: strings.Repeat("x|", 4096), Line: 1})
	}
	const bound = 32 << 10
	log := Format(result, errors.New("ended"), Options{MaxBytes: bound})
	for _, want := range []string{"|GLADE_LOG_TRUNCATED|*** Glade, not Salesforce", "|FATAL_ERROR|ended", "|CUMULATIVE_LIMIT_USAGE_END", "|EXECUTION_FINISHED"} {
		if !strings.Contains(log, want) {
			t.Errorf("no %q in %d bytes", want, len(log))
		}
	}
	if len(log) > bound {
		t.Errorf("%d bytes, bound %d", len(log), bound)
	}
	if log := Format(result, nil, Options{}); strings.Contains(log, "GLADE_LOG_TRUNCATED") || len(log) < 100*8192 {
		t.Errorf("unbounded log has %d bytes", len(log))
	}
}

// A long error text is cut and marked, and the fatal event stays.
func TestFormatMaxBytesKeepsTheFatalEvent(t *testing.T) {
	const bound = 64 << 10
	long := strings.Repeat("|", bound)
	for _, err := range []error{errors.New(long), &vm.RuntimeError{Type: "System.MathException", Message: long, Stack: []vm.StackFrame{{Line: 3}}}} {
		log := Format(&vm.Result{}, err, Options{MaxBytes: bound})
		for _, want := range []string{"|FATAL_ERROR|", "the rest of this error text is left out", "|CUMULATIVE_LIMIT_USAGE_END", "|EXECUTION_FINISHED"} {
			if !strings.Contains(log, want) {
				t.Errorf("no %q in %d bytes", want, len(log))
			}
		}
		if len(log) > bound {
			t.Errorf("%d bytes, bound %d", len(log), bound)
		}
	}
}
