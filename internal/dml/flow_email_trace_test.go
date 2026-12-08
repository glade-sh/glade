package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestFlowEmailTraceIncludesTriggeringRecord(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	engine := NewEngine(&org)
	insert := func(name string) storage.ID {
		t.Helper()
		result := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(name)}}})
		if len(result) != 1 || !result[0].Success {
			t.Fatalf("insert Account: %+v", result)
		}
		return result[0].ID
	}
	related := insert("Email activity parent")
	account := org.Objects["Account"]
	account.Definition.FlowRules = []storage.FlowRule{{
		Name: "TraceEmail", Active: true, ProcessType: "AutoLaunchedFlow",
		TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{{Kind: "action", Action: storage.FlowAction{
			Name: "Send", ActionType: "emailSimple", ActionName: "emailSimple",
			Inputs: []storage.WorkflowFieldUpdate{
				{Name: "emailAddresses", LiteralValue: "trace@example.com"},
				{Name: "emailSubject", LiteralValue: "Trace"},
				{Name: "relatedRecordId", LiteralValue: string(related)},
				{Name: "logEmailOnSend", LiteralValue: "true"},
			},
		}}},
	}}
	org.Objects["Account"] = account
	var events []map[string]any
	engine.AutomationTracer = func(name string, fields map[string]any) {
		if name == "apex.flow.email" {
			events = append(events, fields)
		}
	}
	trigger := insert("Triggering account")
	if len(events) != 1 || events[0]["record"] != string(trigger) {
		t.Fatalf("email trace = %v, want triggering record %s", events, trigger)
	}
}
