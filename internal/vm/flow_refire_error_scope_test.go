package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func TestFlowRefireCapturedTriggerFailureScope(t *testing.T) {
	records := []storage.Record{{ID: "a00000000000001"}, {ID: "a00000000000002"}}
	positions := []int{0, 1}
	rule := storage.FlowRule{APIVersion: "62.0", Label: "Synthetic Flow"}
	failures := []dml.Result{{}, {Error: "synthetic rejection", StatusCode: "FIELD_CUSTOM_VALIDATION_EXCEPTION"}}
	if _, ok := flowRefireCapturedTriggerFailure(true, failures, records, positions, 2, rule); !ok {
		t.Fatal("captured record-level rejection was excluded")
	}
	positions = []int{0, 2}
	err, ok := flowRefireCapturedTriggerFailure(true, failures, records, positions, 3, rule)
	if !ok {
		t.Fatal("captured filtered rejection was excluded")
	}
	thrown := err.(*apexThrowError)
	details := thrown.value.Fields["__dmlErrors"]
	if len(details.Coll.GetList()) != 1 || details.Coll.GetList()[0].Fields["index"].Int != 2 {
		t.Fatalf("filtered failure lost original position: %+v", details)
	}
	positions = []int{0, 1}
	failures[1].Fields = []string{"Name"}
	if _, ok := flowRefireCapturedTriggerFailure(true, failures, records, positions, 2, rule); ok {
		t.Fatal("unobserved field-level rejection must retain its previous path")
	}
	failures[1].Fields = nil
	// flow_followups_refire_message/org.tsv, Flow 61.0/test 62.0, rejectSecond.
	rule.APIVersion = "61.0"
	if _, ok := flowRefireCapturedTriggerFailure(false, failures, records, positions, 2, rule); ok {
		t.Fatal("the insert version matrix changed a Flow 61 subcohort or upsert")
	}
	rule.Label = "Synthetic Fault Flow"
	failures[1].Error = "synthetic trigger rejection"
	err, ok = flowRefireCapturedTriggerFailure(true, failures, records, positions, 2, rule)
	if !ok {
		t.Fatal("missing Flow 61 rejection")
	}
	details = err.(*apexThrowError).value.Fields["__dmlErrors"]
	if len(details.Coll.GetList()) != 1 {
		t.Fatalf("Flow 61 reported %d rejected rows, want 1", len(details.Coll.GetList()))
	}
	fields := details.Coll.GetList()[0].Fields
	const want = "We can't save this record because the “Synthetic Fault Flow” process failed. Give your Salesforce admin these details. CANNOT_EXECUTE_FLOW_TRIGGER: This error occurred when the flow tried to update records: FIELD_CUSTOM_VALIDATION_EXCEPTION: synthetic trigger rejection. You can look up ExceptionCode values in the SOAP API Developer Guide."
	if fields["index"].Int != 1 || fields["statusCode"].Text != "FIELD_CUSTOM_VALIDATION_EXCEPTION" ||
		fields["message"].Text != want || fields["id"].Kind != ValueNull || fields["fieldTokens"].Kind != ValueNull {
		t.Fatalf("unexpected Flow 61 rejection: %+v", fields)
	}
	for _, api := range []string{"49.0", "69.0"} {
		rule.APIVersion = api
		if _, ok := flowRefireCapturedTriggerFailure(true, failures, records, positions, 2, rule); ok {
			t.Fatalf("unobserved Flow source version %s must retain its previous path", api)
		}
	}
}
