package dml

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// flowNullRecordVariableRule is a flow with no triggering record: Get Records
// Fetched, Assignment Copy (candidate = Fetched), then Assignment Clear
// (candidate = clearValue). copied=false drops Copy, so the target was never
// assigned before the clear.
func flowNullRecordVariableRule(api string, copied bool) storage.FlowRule {
	rule := storage.FlowRule{
		Name: "RecordNullParent", Active: true, APIVersion: api, ProcessType: "AutoLaunchedFlow",
		Variables: []storage.FlowVariable{
			{Name: "clearValue", DataType: "SObject", ObjectType: "Account", IsInput: true},
			{Name: "candidate", DataType: "SObject", ObjectType: "Account", IsOutput: true},
		},
		Steps: []storage.FlowStep{
			{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Fetched", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true, AssignNullValuesIfNoRecordsFound: true}},
			{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Copy", Target: "candidate", Operator: "Assign", SourceField: "Fetched"}},
			{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Clear", Target: "candidate", Operator: "Assign", SourceField: "clearValue"}},
		},
	}
	if !copied {
		rule.Steps = append(rule.Steps[:1], rule.Steps[2])
	}
	return rule
}

const flowNullRecordVariableMergeBaseError = "flow assignment Clear has unsupported value"

// NATIVE flow-null-record-variable-assignment: the interview completes and the
// target reads null.
//   - copied target, flow API 50.0-68.0, explicit null and omitted input,
//     Flow.Interview and Invocable.Action:
//     flow_lookup_null_assignment/shapes/org.tsv:2-39 outv/<v>/dynnull,
//     outv/<v>/dynomit, outv/<v>/invnull and outv/<v>/invomit (anonymous and
//     istest 50.0-68.0); routes/org.tsv:2-20 outrec/* and
//     neighbours/org.tsv:2-20 outrec/dynomit (flow at API 62.0);
//   - target never assigned: neighbours/org.tsv:2-20 fresh/dynnull,
//     fresh/dynomit, fresh/invnull, fresh/invomit;
//   - source is a non-input variable never set: neighbours/org.tsv:2-20
//     local/dyn and local/inv.
//
// MERGE-BASE PIN: the fresh and local cells at a flow API other than 62.0
// have no row of their own; they run the same code as the outv cells.
//
// The Apex action route seeds an explicit-null record input the same way as
// an omitted one, so the action rows run with no input here.
func TestFlowNullRecordVariableAssignment(t *testing.T) {
	inputs := map[string]FlowInterviewInput{
		"explicit null": {Scalars: map[string]storage.Value{"clearValue": storage.NullValue()}},
		"omitted":       {},
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		for _, action := range []bool{false, true} {
			for inputName, input := range inputs {
				for _, copied := range []bool{true, false} {
					for _, local := range []bool{false, true} {
						if local && inputName != "omitted" {
							continue
						}
						name := fmt.Sprintf("%s/action=%t/%s/copied=%t/local=%t", api, action, inputName, copied, local)
						t.Run(name, func(t *testing.T) {
							org := flowLookupNullOrg(api, true)
							engine := NewEngine(&org)
							engine.InvocableFlow = action
							rule := flowNullRecordVariableRule(api, copied)
							if local {
								rule.Variables[0].IsInput = false
							}
							output, err := engine.RunAutolaunchedFlowWithOutput(rule, input)
							if err != nil {
								t.Fatalf("native interview completes; Glade error: %v", err)
							}
							if value, present := output.Scalars["candidate"]; !present || value.Kind != storage.ValueNull || !output.Assigned["candidate"] {
								t.Fatalf("candidate=%+v present=%t assigned=%t, want assigned null", value, present, output.Assigned["candidate"])
							}
							if record, present := output.Records["candidate"]; present {
								t.Fatalf("candidate still holds a record: %+v", record)
							}
						})
					}
				}
			}
		}
	}
}

// NATIVE flow-null-record-variable-assignment
// flow_lookup_null_assignment/shapes/org.tsv:2-39 anonymous and istest
// 50.0-68.0: the target also reads null when it is an input record the caller
// passed (intgt/*) and when the null source was itself assigned from a null
// variable (chain/*).
func TestFlowNullRecordVariableAssignmentOtherSources(t *testing.T) {
	inputs := map[string]FlowInterviewInput{
		"explicit null": {Scalars: map[string]storage.Value{"clearValue": storage.NullValue()}},
		"omitted":       {},
	}
	given := storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Given")}}
	for _, api := range []string{"50.0", "61.0", "62.0", "67.0", "68.0"} {
		for _, action := range []bool{false, true} {
			for inputName, input := range inputs {
				run := func(name string, rule storage.FlowRule, input FlowInterviewInput) {
					t.Run(fmt.Sprintf("%s/action=%t/%s/%s", api, action, inputName, name), func(t *testing.T) {
						org := flowLookupNullOrg(api, true)
						engine := NewEngine(&org)
						engine.InvocableFlow = action
						output, err := engine.RunAutolaunchedFlowWithOutput(rule, input)
						if err != nil {
							t.Fatalf("native interview completes; Glade error: %v", err)
						}
						if value, present := output.Scalars["candidate"]; !present || value.Kind != storage.ValueNull || !output.Assigned["candidate"] {
							t.Fatalf("candidate=%+v present=%t assigned=%t, want assigned null", value, present, output.Assigned["candidate"])
						}
						if record, present := output.Records["candidate"]; present {
							t.Fatalf("candidate still holds a record: %+v", record)
						}
					})
				}
				target := flowNullRecordVariableRule(api, true)
				target.Variables[1].IsInput = true
				target.Steps = target.Steps[2:]
				passed := FlowInterviewInput{Scalars: input.Scalars, Records: map[string]storage.Record{"candidate": given}}
				run("input target", target, passed)

				chain := flowNullRecordVariableRule(api, true)
				chain.Variables = append(chain.Variables, storage.FlowVariable{Name: "held", DataType: "SObject", ObjectType: "Account"})
				hold := storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Hold", Target: "held", Operator: "Assign", SourceField: "clearValue"}}
				chain.Steps[2].Assignment.SourceField = "held"
				chain.Steps = []storage.FlowStep{chain.Steps[0], chain.Steps[1], hold, chain.Steps[2]}
				run("chained source", chain, input)
			}
		}
	}
}

// MERGE-BASE PIN: no native row covers these shapes, so each keeps the
// merge-base error for an omitted record input. The REST flow action route,
// a subflow frame, a source of another object and the EqualTo operator were
// not captured.
func TestFlowNullRecordVariableAssignmentPinsMergeBase(t *testing.T) {
	cases := []struct {
		name   string
		engine func(*Engine)
		rule   func(*storage.FlowRule)
	}{
		{"REST flow action route", func(e *Engine) { e.InvocableFlow, e.RESTFlowAction = true, true }, nil},
		{"source of another object", nil, func(rule *storage.FlowRule) { rule.Variables[0].ObjectType = "Contact" }},
		{"operator is EqualTo", nil, func(rule *storage.FlowRule) { rule.Steps[2].Assignment.Operator = "EqualTo" }},
	}
	for _, api := range []string{"50.0", "61.0", "62.0", "67.0", "68.0"} {
		for _, tc := range cases {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				org := flowLookupNullOrg(api, true)
				engine := NewEngine(&org)
				engine.InvocableFlow = true
				if tc.engine != nil {
					tc.engine(&engine)
				}
				rule := flowNullRecordVariableRule(api, true)
				if tc.rule != nil {
					tc.rule(&rule)
				}
				_, err := engine.RunAutolaunchedFlowWithOutput(rule, FlowInterviewInput{})
				if err == nil || !strings.Contains(err.Error(), flowNullRecordVariableMergeBaseError) {
					t.Fatalf("merge-base error changed: %v", err)
				}
			})
		}
	}
	// The assignment inside a subflow frame.
	t.Run("subflow frame", func(t *testing.T) {
		org := flowLookupNullOrg("62.0", true)
		child := flowNullRecordVariableRule("62.0", true)
		org.Metadata.Flows = append(org.Metadata.Flows, child)
		parent := storage.FlowRule{Name: "RecordNullCaller", Active: true, APIVersion: "62.0", ProcessType: "AutoLaunchedFlow",
			Steps: []storage.FlowStep{{Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Call", FlowName: "RecordNullParent"}}}}
		engine := NewEngine(&org)
		engine.InvocableFlow = true
		_, err := engine.RunAutolaunchedFlowWithOutput(parent, FlowInterviewInput{})
		if err == nil || !strings.Contains(err.Error(), flowNullRecordVariableMergeBaseError) {
			t.Fatalf("merge-base error changed: %v", err)
		}
	})
}
