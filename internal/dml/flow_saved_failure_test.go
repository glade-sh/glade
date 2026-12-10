package dml

import (
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Only the captured failures map to a singleton row error; an invalid
// reference type in a Create Records element keeps its earlier error path.
func TestFlowSavedRecordFailureResultIsLimitedToCapturedFailures(t *testing.T) {
	rule := storage.FlowRule{Name: "Synthetic"}
	typed := flowCoreRecordCreateTriggerError(rule, &flowCreateReferenceTypeError{code: "FIELD_INTEGRITY_EXCEPTION", label: "Account", value: "x"})
	if _, ok := FlowSavedRecordFailureResult(typed); ok {
		t.Fatal("reference-type failure mapped to a row error")
	}
	if !(&flowElementFault{code: "DUPLICATES_DETECTED"}).savedRowFailure() || !(&flowElementFault{verb: flowApexActionVerb}).savedRowFailure() {
		t.Fatal("captured failure lost its row error")
	}
	if (&flowElementFault{verb: "create", code: "STRING_TOO_LONG"}).savedRowFailure() {
		t.Fatal("uncaptured failure marked as a row error")
	}
	other, ok := flowUnhandledTriggerError(rule, &flowElementFault{err: dmlErrorf("STRING_TOO_LONG", nil, "x"), verb: "create", code: "STRING_TOO_LONG", text: "long"})
	if !ok {
		t.Fatal("string fault not reported")
	}
	if _, ok := FlowSavedRecordFailureResult(other); ok {
		t.Fatal("other unhandled create fault mapped to a row error")
	}
}

// A Send Email fault that names its triggering row fails that row as a process
// failure, which every operation and batch size reports per row. A fault
// without a row keeps the singleton row error.
func TestFlowEmailRowFaultFailsItsRow(t *testing.T) {
	rule := storage.FlowRule{Name: "Synthetic", TriggerType: "RecordAfterSave"}
	thrown := &TriggerException{Detail: "System.IllegalArgumentException: boom"}
	err, ok := flowUnhandledTriggerError(rule, (&Engine{}).flowEmailTriggerExceptionFault(thrown, "001000000000001AAA"))
	if !ok {
		t.Fatal("trigger exception fault not reported")
	}
	var failure *ProcessFailure
	if !errors.As(err, &failure) || !failure.Failed["001000000000001AAA"] || len(failure.Failed) != 1 {
		t.Fatalf("row fault = %#v, want a process failure of its row", err)
	}
	if failure.Result.StatusCode != "CANNOT_EXECUTE_FLOW_TRIGGER" || !strings.Contains(failure.Result.Error, "System.IllegalArgumentException: boom") {
		t.Fatalf("row result = %+v", failure.Result)
	}
	unnamed, ok := flowUnhandledTriggerError(rule, (&Engine{}).flowEmailTriggerExceptionFault(thrown, ""))
	if !ok || errors.As(unnamed, &failure) {
		t.Fatalf("fault without a row = %#v, want the singleton row error", unnamed)
	}
	if _, ok := FlowSavedRecordFailureResult(unnamed); !ok {
		t.Fatal("fault without a row lost its singleton row error")
	}
}
