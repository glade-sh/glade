package dml

import (
	"errors"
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

// NATIVE email_activity_routes/rejection/org.tsv:6-9. Only the trigger's
// addError result identifies a failed parent. A thrown error stays intact.
func TestFlowEmailRowFaultFailsItsRow(t *testing.T) {
	engine, account, _ := flowEmailActivityTestEngine(t)
	action := storage.FlowAction{Name: "Send", ActionType: "emailSimple", Inputs: []storage.WorkflowFieldUpdate{
		{Name: "emailAddresses", LiteralValue: "test@example.invalid"},
		{Name: "logEmailOnSend", LiteralValue: "true"},
		{Name: "relatedRecordId", LiteralValue: string(account)},
	}}
	send := func() error {
		return engine.executeFlowEmailSimple("Synthetic", action, storage.Record{ID: account}, storage.ObjectDefinition{}, nil, nil)
	}
	rejection := Result{StatusCode: "FIELD_CUSTOM_VALIDATION_EXCEPTION", Error: "rejected"}
	engine.FlowEmailAfterInsert = func(storage.Record) ([]Result, error) { return []Result{rejection}, nil }
	err := send()
	var failure *ProcessFailure
	if !errors.As(err, &failure) || !failure.Failed[account] || len(failure.Failed) != 1 {
		t.Fatalf("row fault = %#v, want a process failure of its row", err)
	}
	if failure.Result.StatusCode != rejection.StatusCode || failure.Result.Error != rejection.Error {
		t.Fatalf("row result = %+v", failure.Result)
	}
	thrown := errors.New("System.IllegalArgumentException: boom")
	engine.FlowEmailAfterInsert = func(storage.Record) ([]Result, error) { return nil, thrown }
	if err := send(); err != thrown {
		t.Fatalf("trigger error = %v, want original error", err)
	}
	rule := storage.FlowRule{Name: "Synthetic", TriggerType: "RecordAfterSave"}
	unnamed, ok := flowUnhandledTriggerError(rule, engine.flowEmailRelatedRecordFault())
	if !ok || errors.As(unnamed, &failure) {
		t.Fatalf("fault without a row = %#v, want the singleton row error", unnamed)
	}
	if _, ok := FlowSavedRecordFailureResult(unnamed); !ok {
		t.Fatal("fault without a row lost its singleton row error")
	}
}
