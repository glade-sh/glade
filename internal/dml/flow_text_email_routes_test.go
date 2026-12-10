package dml

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

type flowTextEmailObservation struct {
	Matched *bool
	Count   *int
	Body    *string
}

func flowTextEmailNativeRows(t *testing.T, api string) map[string]flowTextEmailObservation {
	t.Helper()
	table := testutil.FlowRuntimeRows(t, "testdata/conformance/flow_text_email", api)
	rows := make(map[string]flowTextEmailObservation)
	for _, line := range strings.Split(strings.TrimSuffix(table, "\n"), "\n")[1:] {
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) != 3 {
			t.Fatalf("API %s: invalid native Flow row %q", api, line)
		}
		if fields[0] != "anonymous" {
			continue
		}
		if _, exists := rows[fields[1]]; exists {
			t.Fatalf("API %s: duplicate native Flow row %s", api, fields[1])
		}
		var row flowTextEmailObservation
		if err := json.Unmarshal([]byte(fields[2]), &row); err != nil {
			t.Fatal(err)
		}
		rows[fields[1]] = row
	}
	return rows
}

// Both engine routes use the text comparisons captured through Flow.Interview.
func TestFlowTextDecisionInterviewAndInvocableRoutes(t *testing.T) {
	for api := range testutil.FlowCaptureAPIs {
		native := flowTextEmailNativeRows(t, api)
		for _, route := range []string{"interview", "invocable"} {
			for _, row := range []struct {
				name, nativeCase, operation, comparison string
				value                                   storage.Value
			}{
				{"FS", "direct_FS", "StartsWith", "hello", storage.StringValue("Hello World")},
				{"FF", "direct_FF", "EndsWith", "world", storage.StringValue("Hello World")},
				{"EB_Contains_operand", "direct_B", "Contains", "world", storage.StringValue("Hello World")},
				{"EC_Contains_operand", "direct_C", "Contains", "x", storage.NullValue()},
			} {
				t.Run(api+"/"+route+"/"+row.name, func(t *testing.T) {
					org := storage.NewOrgState()
					org.APIVersion = api
					engine := NewEngine(&org)
					engine.InvocableFlow = route == "invocable"
					frame := newFlowFrame()
					frame.scalars["inputtext"] = row.value
					got, supported := engine.evaluateFlowFrameBranch(storage.FlowBranch{Criteria: []storage.WorkflowCriteriaItem{{
						Field: "InputText", Operation: row.operation, Value: row.comparison,
					}}}, storage.Record{}, storage.ObjectDefinition{}, frame)
					want := native[row.nativeCase].Matched
					if want == nil {
						t.Fatalf("missing native comparison %s", row.nativeCase)
					}
					if !supported || got != *want {
						t.Fatalf("matched=%t supported=%t; %s native matched=%t", got, supported, row.nativeCase, *want)
					}
				})
			}
		}
	}
}

func TestFlowEmailLoggingInterviewInvocableAndTriggerRoutes(t *testing.T) {
	for api := range testutil.FlowCaptureAPIs {
		native := flowTextEmailNativeRows(t, api)
		for _, route := range []struct{ name, nativePrefix string }{
			{"interview", "direct"}, {"interview_subflow", "subflow"},
			{"invocable", "direct"}, {"invocable_subflow", "subflow"},
			{"trigger", "trigger"}, {"trigger_subflow", "trigger_subflow"},
		} {
			for _, logSend := range []string{"true", "false", "omitted"} {
				t.Run(api+"/"+route.name+"/"+logSend, func(t *testing.T) {
					org := storage.NewOrgState()
					org.APIVersion = api
					storage.EnsureStandardObject(&org, "Account")
					inputs := []storage.WorkflowFieldUpdate{
						{Name: "emailSubject", LiteralValue: "Flow logging route"},
						{Name: "emailBody", LiteralValue: "variable body"},
					}
					if logSend != "omitted" {
						inputs = append(inputs, storage.WorkflowFieldUpdate{Name: "logEmailOnSend", LiteralValue: logSend})
					}
					rule := storage.FlowRule{Name: "LoggingRoute", Active: true, ProcessType: "AutoLaunchedFlow",
						Steps: []storage.FlowStep{{Kind: "action", Action: storage.FlowAction{Name: "Send", ActionType: "emailSimple", ActionName: "emailSimple", Inputs: inputs}}}}
					if route.name == "interview_subflow" || route.name == "invocable_subflow" || route.name == "trigger_subflow" {
						child := rule
						child.Name = "LoggingChild"
						org.Metadata.Flows = []storage.FlowRule{child}
						rule.Steps = []storage.FlowStep{{Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Call", FlowName: child.Name}}}
					}
					trigger := route.name == "trigger" || route.name == "trigger_subflow"
					if trigger {
						rule.TriggerType, rule.RecordTriggerType = "RecordAfterSave", "Create"
						state := org.Objects["Account"]
						state.Definition.FlowRules = []storage.FlowRule{rule}
						org.Objects["Account"] = state
					}
					engine := NewEngine(&org)
					engine.InvocableFlow = route.name == "invocable" || route.name == "invocable_subflow"
					if trigger {
						result := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Logging seed")}}})
						if len(result) != 1 || !result[0].Success {
							t.Fatalf("insert: %+v", result)
						}
					} else if _, err := engine.RunAutolaunchedFlowWithOutput(rule, FlowInterviewInput{}); err != nil {
						t.Fatal(err)
					}
					nativeCase := route.nativePrefix + "_email_" + logSend
					want := native[nativeCase]
					if want.Count == nil {
						t.Fatalf("missing native email count for %s", nativeCase)
					}
					if got := len(org.Objects["EmailMessage"].Records); got != *want.Count {
						t.Fatalf("EmailMessage count=%d; %s native count=%d", got, nativeCase, *want.Count)
					}
					for _, message := range org.Objects["EmailMessage"].Records {
						if want.Body == nil {
							t.Fatalf("missing native email body for %s", nativeCase)
						}
						if got := message.Fields["TextBody"].String; got != *want.Body {
							t.Fatalf("TextBody=%q; %s native body=%q", got, nativeCase, *want.Body)
						}
					}
				})
			}
		}
	}
}
