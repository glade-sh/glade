package dml

import (
	"errors"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE flow_criteria_shapes/RUN-FACTS.txt repeats eb_anonymous at API 50
// before and after exhaustion. The relpath EM rows exercise literal addresses.
func TestFlowEmailWithObservedOrgCapacity(t *testing.T) {
	for _, tc := range []struct {
		name      string
		remaining *int
		wantFault bool
	}{
		{"unsampled", nil, false},
		{"available", new(15), false},
		// NATIVE flow_criteria_shapes/org.tsv, API 58.0 eb_anonymous and ec_anonymous.
		{"zero remaining", new(0), true},
		{"exhausted", new(-25), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			org.SingleEmailRemaining = tc.remaining
			frame := newFlowFrame()
			frame.afterSaveTrigger = "Create"
			action := storage.FlowAction{ActionType: "emailSimple", Inputs: []storage.WorkflowFieldUpdate{
				{Name: "emailAddresses", LiteralValue: "probe@example.invalid"},
			}}
			engine := NewEngine(&org)
			err := engine.executeFlowEmailSimple("Notify", action, storage.Record{}, storage.ObjectDefinition{}, nil, frame)
			if !tc.wantFault {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var fault *flowElementFault
			if !errors.As(err, &fault) || fault.code != "EMAIL_NOT_PROCESSED_DUE_TO_PRIOR_ERROR" || fault.text != "Probably Limit Exceeded or 0 recipients" {
				t.Fatalf("expected the captured email capacity fault, got %v", err)
			}
		})
	}
}
