package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/trace"
)

// A run that asked for no log or trace records nothing and allocates nothing.
func TestTraceAndLogCodeUnitsCostNothingUnasked(t *testing.T) {
	result := &Result{}
	event := trace.Event{Name: "apex.log.code_unit_started", Category: "apex.log"}
	if allocations := testing.AllocsPerRun(100, func() {
		appendResultTrace(result, event)
		appendTraceLazy(result, "apex.statement.expr", "apex.statement", func() map[string]any { return map[string]any{"line": 1} })
	}); allocations != 0 || len(result.Trace) != 0 {
		t.Fatalf("allocations %.0f, %d events", allocations, len(result.Trace))
	}
}

// The code units of a Debugonly log stay past the trace cap, and the events
// dropped beside them are still counted.
func TestTraceCapKeepsLogCodeUnits(t *testing.T) {
	result := &Result{traceEnabled: true}
	for i := 0; i < maxTraceEvents; i++ {
		appendResultTrace(result, trace.Instant("apex.statement.expr", "apex.statement", int64(i), nil))
	}
	unit := trace.Instant("apex.log.code_unit_started", "apex.log", 0, nil)
	appendResultTrace(result, unit)
	appendResultTrace(result, trace.Instant("apex.statement.expr", "apex.statement", 0, nil))
	appendResultTrace(result, unit)
	if len(result.Trace) != maxTraceEvents+3 {
		t.Fatalf("trace length %d", len(result.Trace))
	}
	marker := result.Trace[maxTraceEvents]
	if marker.Name != "apex.trace.truncated" || marker.Args["dropped"] != 1 {
		t.Fatalf("marker %#v", marker)
	}
}

// A run past the bound counts what it drops, keeps its limits, and a higher
// bound keeps the events.
func TestTraceBoundCountsDroppedAndKeepsTheEnd(t *testing.T) {
	event := trace.Instant("apex.soql", "apex.soql", 0, nil)
	end := trace.Instant("apex.limits", "apex.limits", 0, nil)
	short := &Result{traceEnabled: true, traceEventLimit: 2}
	long := &Result{traceEnabled: true, traceEventLimit: 20000}
	for i := 0; i < maxTraceEvents+3; i++ {
		appendResultTrace(short, event)
		appendResultTrace(long, event)
	}
	appendResultTrace(short, end)
	if len(short.Trace) != 4 || short.Trace[2].Args["dropped"] != maxTraceEvents+1 || short.Trace[3].Name != "apex.limits" {
		t.Fatalf("short trace %d events, marker %#v", len(short.Trace), short.Trace[2].Args)
	}
	if len(long.Trace) != maxTraceEvents+3 {
		t.Fatalf("long trace %d events", len(long.Trace))
	}
}
