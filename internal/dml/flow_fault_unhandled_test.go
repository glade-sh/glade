package dml

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Only the unhandled faults with native rows get the new wording: Update,
// Delete and Get Records, and Create Records rejected with STRING_TOO_LONG.
// Other Create codes and the reference-type rejections keep origin behavior.
func TestFlowUnhandledFaultCoverage(t *testing.T) {
	rule := storage.FlowRule{Name: "Probe", TriggerType: "RecordAfterSave"}
	cases := []struct {
		name  string
		fault *flowElementFault
		want  bool
		// record is the record-triggered result when it differs from want.
		record *bool
	}{
		{"update", &flowElementFault{verb: "update", code: "STRING_TOO_LONG", text: "t"}, true, nil},
		{"delete", &flowElementFault{verb: "delete", code: "DELETE_FAILED", text: "t"}, true, nil},
		{"lookup", &flowElementFault{verb: "look up", text: "t"}, true, nil},
		{"create string too long", &flowElementFault{verb: "create", code: "STRING_TOO_LONG", text: "t"}, true, nil},
		{"create required field", &flowElementFault{verb: "create", code: "REQUIRED_FIELD_MISSING", text: "t"}, false, nil},
		// Record-triggered: NATIVE conformance/s043-flowcreate-fault/org.tsv:2-5.
		// Flow.Interview.start: uncaptured.
		{"create validation", &flowElementFault{verb: "create", code: "FIELD_CUSTOM_VALIDATION_EXCEPTION", text: "t"}, false, &[]bool{true}[0]},
		{"create duplicate", &flowElementFault{verb: "create", code: "DUPLICATE_VALUE", text: "t"}, false, nil},
		{"create reference type", &flowElementFault{verb: "create", code: "FIELD_INTEGRITY_EXCEPTION", text: "t"}, false, nil},
		{"create malformed id", &flowElementFault{verb: "create", code: "MALFORMED_ID", text: "t"}, false, nil},
		{"no captured text", &flowElementFault{err: errors.New("x")}, false, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := c.want
			if c.record != nil {
				want = *c.record
			}
			if _, ok := flowUnhandledTriggerError(rule, c.fault); ok != want {
				t.Fatalf("record-triggered: got %v, want %v", ok, want)
			}
			if _, ok := FlowUnhandledDetail(c.fault); ok != c.want {
				t.Fatalf("autolaunched: got %v, want %v", ok, c.want)
			}
		})
	}
}

func TestFlowFaultUsesInvokedRuleVersion(t *testing.T) {
	for _, version := range []string{"62", "67"} {
		t.Run(version, func(t *testing.T) {
			fixture := filepath.Join("..", "apextest", "testdata", "conformance", "platform_event_flow_elements", "faults", "native", "api"+version, "org.tsv")
			rows, err := os.ReadFile(fixture)
			if err != nil {
				t.Fatal(err)
			}
			var want, processWant struct{ Published []string }
			for _, line := range strings.Split(string(rows), "\n") {
				if data, ok := strings.CutPrefix(line, "R16\tdeliver\t"); ok {
					if err := json.Unmarshal([]byte(data), &processWant); err != nil {
						t.Fatal(err)
					}
				}
				if data, ok := strings.CutPrefix(line, "A16\tdeliver\t"); ok {
					if err := json.Unmarshal([]byte(data), &want); err != nil {
						t.Fatal(err)
					}
				}
			}
			if len(want.Published) != 1 {
				t.Fatal("missing A16 delivery fault")
			}
			org := testOrg()
			org.APIVersion = "62.0"
			account := org.Objects["Account"]
			account.Definition.Fields["Short__c"] = storage.Field{APIName: "Short__c", Label: "Short", Type: storage.FieldString, Length: 5}
			org.Objects["Account"] = account
			rule := storage.FlowRule{Name: "FltAuto", APIVersion: version + ".0", SourceStatus: "Draft", Active: true,
				Steps: []storage.FlowStep{{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Create", ObjectName: "Account", InputAssignments: []storage.WorkflowFieldUpdate{
					{Field: "Name", LiteralValue: "Probe"}, {Field: "Short__c", LiteralValue: "toolongvalue"},
				}}}},
			}
			org.Metadata.Flows = []storage.FlowRule{{Name: rule.Name, APIVersion: "62.0", SourceStatus: "Active", Active: true}, rule}
			engine := NewEngine(&org)
			engine.FlowFaultInTest = func() bool { return true }
			err = engine.RunAutolaunchedFlow(rule, FlowInterviewInput{})
			got, ok := FlowUnhandledDetail(err)
			if !ok || "System.FlowException: "+got != want.Published[0] {
				t.Fatalf("fault %q, want %q (error %v)", got, want.Published[0], err)
			}
			t.Run("process", func(t *testing.T) {
				if len(processWant.Published) != 1 {
					t.Fatal("missing R16 delivery fault")
				}
				inserted := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Source")}}})
				if len(inserted) != 1 || !inserted[0].Success {
					t.Fatal(inserted)
				}
				rule.Name = "FltRecAfter"
				rule.TriggerType = "RecordAfterSave"
				rule.ProcessType = "Workflow"
				account = org.Objects["Account"]
				account.Definition.FlowRules = []storage.FlowRule{rule}
				org.Objects["Account"] = account
				err := engine.RunProcesses("Account", []storage.Record{{Object: "Account", ID: inserted[0].ID}})
				want, ok := strings.CutPrefix(processWant.Published[0], "System.DmlException: Insert failed. First exception on row 0; first error: STRING_TOO_LONG, ")
				if !ok || err == nil || err.Error() != strings.TrimSuffix(want, ": []") {
					t.Fatalf("process fault %v, want %s", err, want)
				}
			})
		})
	}
}
