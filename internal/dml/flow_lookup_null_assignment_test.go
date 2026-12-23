package dml

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const flowLookupNullMergeBaseError = "flow field update Clear targets unknown or read-only field"

// flowLookupNullRule is the lowered form of a flow with no triggering record:
// Get Records Fetched (first record, stored automatically), then an Assignment
// Clear whose bare target is Fetched and whose value is the record variable
// clearValue.
func flowLookupNullRule(api string) storage.FlowRule {
	return storage.FlowRule{
		Name: "LookupNullParent", Active: true, APIVersion: api, ProcessType: "AutoLaunchedFlow",
		Variables: []storage.FlowVariable{{Name: "clearValue", DataType: "SObject", ObjectType: "Account", IsInput: true}},
		Steps: []storage.FlowStep{
			{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Fetched", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true, AssignNullValuesIfNoRecordsFound: true}},
			{Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Name: "Clear", Field: "Fetched", SourceField: "clearValue"}}},
		},
	}
}

func flowLookupNullOrg(api string, seeded bool) storage.OrgState {
	org := testOrg()
	org.APIVersion = api
	if seeded {
		org.Objects["Account"].Records["001000000000001"] = storage.Record{Object: "Account", ID: "001000000000001", Fields: map[string]storage.Value{"Name": storage.StringValue("Lookup seed")}}
	}
	return org
}

// NATIVE flow-lookup-null-assignment:
//   - explicit null: flow_subflow_scalar_precedence/native/api62/anonymous/org.tsv:2,6 and
//     native/api67/istest/org.tsv:2,6 (direct/dynamic, direct/static), API 62.0 and 67.0;
//     flow_lookup_null_assignment/class_api/org.tsv:2-15, class API 50.0-68.0;
//     flow_lookup_null_assignment/axes/org.tsv:2-39 flowapi/<v>/null, flow API 50.0-68.0.
//   - omitted input: axes/org.tsv:2-39 flowapi/<v>/omitted and flowapi/<v>/invocable.
//   - Get Records without a match: axes/org.tsv:2-39 flowapi/<v>/nomatch.
func TestFlowLookupOutputNullAssignmentClears(t *testing.T) {
	inputs := map[string]FlowInterviewInput{
		"explicit null": {Scalars: map[string]storage.Value{"clearValue": storage.NullValue()}},
		"omitted":       {},
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for name, input := range inputs {
			for _, seeded := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/%s/matched=%t", api, name, seeded), func(t *testing.T) {
					org := flowLookupNullOrg(api, seeded)
					engine := NewEngine(&org)
					output, err := engine.RunAutolaunchedFlowWithOutput(flowLookupNullRule(api), input)
					if err != nil {
						t.Fatalf("native interview completes; Glade error: %v", err)
					}
					if value, present := output.Scalars["fetched"]; !present || value.Kind != storage.ValueNull {
						t.Fatalf("Fetched=%+v present=%t, want null", value, present)
					}
				})
			}
		}
	}
}

// NATIVE flow-lookup-null-assignment axes/org.tsv:2-39 loop/2 and loop/3
// (anonymous and @IsTest, API 50.0-68.0): a Get Records element that runs
// again after the null assignment stores its record again.
func TestFlowLookupOutputNullAssignmentRefetch(t *testing.T) {
	for _, api := range []string{"50.0", "61.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			org := flowLookupNullOrg(api, true)
			rule := flowLookupNullRule(api)
			rule.Steps = append(rule.Steps, rule.Steps[0])
			engine := NewEngine(&org)
			output, err := engine.RunAutolaunchedFlowWithOutput(rule, FlowInterviewInput{})
			if err != nil {
				t.Fatalf("native interview completes; Glade error: %v", err)
			}
			if value, present := output.Scalars["fetched"]; present {
				t.Fatalf("refetched output still superseded by %+v", value)
			}
		})
	}
}

// MERGE-BASE PIN: no native row covers these shapes (a non-null, non-record,
// other-object or dotted source; a literal, formula or action value; a target
// that is no stored first-record Get Records output; a subflow or
// record-triggered frame), so each keeps the merge-base error.
func TestFlowLookupOutputAssignmentPinsMergeBase(t *testing.T) {
	seedRecord := storage.Record{Object: "Account", ID: "001000000000001", Fields: map[string]storage.Value{"Name": storage.StringValue("Lookup seed")}}
	update := func(rule *storage.FlowRule) *storage.WorkflowFieldUpdate { return &rule.Steps[1].FieldUpdates[0] }
	cases := []struct {
		name   string
		mutate func(*storage.FlowRule)
		input  FlowInterviewInput
	}{
		{name: "non-null record value", input: FlowInterviewInput{Records: map[string]storage.Record{"clearValue": seedRecord}}},
		{name: "variable of another object", mutate: func(rule *storage.FlowRule) { rule.Variables[0].ObjectType = "RecordType" }},
		{name: "record collection variable", mutate: func(rule *storage.FlowRule) { rule.Variables[0].IsCollection = true }},
		{name: "null text variable", mutate: func(rule *storage.FlowRule) {
			rule.Variables[0] = storage.FlowVariable{Name: "clearValue", DataType: "String", IsInput: true}
		}},
		{name: "undeclared source", mutate: func(rule *storage.FlowRule) { update(rule).SourceField = "missing" }},
		{name: "dotted source", mutate: func(rule *storage.FlowRule) { update(rule).SourceField = "clearValue.Name" }},
		{name: "literal value", mutate: func(rule *storage.FlowRule) { update(rule).SourceField, update(rule).LiteralValue = "", "text" }},
		{name: "literal beside source", mutate: func(rule *storage.FlowRule) { update(rule).LiteralValue = "text" }},
		{name: "empty string literal", mutate: func(rule *storage.FlowRule) { update(rule).FlowLiteralString = true }},
		{name: "formula value", mutate: func(rule *storage.FlowRule) { update(rule).Formula = "null" }},
		{name: "action output value", mutate: func(rule *storage.FlowRule) { update(rule).ActionOutput = "Act" }},
		{name: "dotted target", mutate: func(rule *storage.FlowRule) { update(rule).Field = "Fetched.Bogus" }},
		{name: "target is not a lookup output", mutate: func(rule *storage.FlowRule) { update(rule).Field = "Other" }},
		{name: "collection Get Records", mutate: func(rule *storage.FlowRule) { rule.Steps[0].RecordLookup.GetFirstRecordOnly = false }},
		{name: "Get Records not stored automatically", mutate: func(rule *storage.FlowRule) { rule.Steps[0].RecordLookup.StoreOutputAutomatically = false }},
		{name: "assignment before Get Records", mutate: func(rule *storage.FlowRule) { rule.Steps[0], rule.Steps[1] = rule.Steps[1], rule.Steps[0] }},
	}
	for _, api := range []string{"50.0", "61.0", "62.0", "67.0", "68.0"} {
		for _, test := range cases {
			t.Run(api+"/"+test.name, func(t *testing.T) {
				org := flowLookupNullOrg(api, true)
				rule := flowLookupNullRule(api)
				if test.mutate != nil {
					test.mutate(&rule)
				}
				engine := NewEngine(&org)
				_, err := engine.RunAutolaunchedFlowWithOutput(rule, test.input)
				if err == nil || !strings.Contains(err.Error(), "targets unknown or read-only field") {
					t.Fatalf("merge-base error changed: %v", err)
				}
			})
		}
		// No native row runs the assignment inside a subflow.
		t.Run(api+"/subflow frame", func(t *testing.T) {
			org := flowLookupNullOrg(api, true)
			org.Metadata.Flows = append(org.Metadata.Flows, flowLookupNullRule(api))
			parent := storage.FlowRule{Name: "LookupNullCaller", Active: true, APIVersion: api, ProcessType: "AutoLaunchedFlow",
				Steps: []storage.FlowStep{{Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Call", FlowName: "LookupNullParent"}}}}
			engine := NewEngine(&org)
			_, err := engine.RunAutolaunchedFlowWithOutput(parent, FlowInterviewInput{})
			if err == nil || !strings.Contains(err.Error(), flowLookupNullMergeBaseError) {
				t.Fatalf("merge-base error changed: %v", err)
			}
		})
		// The record-triggered caller passes a frame without scalar maps.
		t.Run(api+"/record-triggered frame", func(t *testing.T) {
			org := flowLookupNullOrg(api, true)
			definition := org.Objects["Account"].Definition
			record := seedRecord.Clone()
			frame := &flowFrame{lookupOutputs: map[string]flowLookupOutput{"fetched": {record: seedRecord, definition: definition}}}
			engine := NewEngine(&org)
			_, err := engine.applyFlowFieldUpdate("LookupNullParent", "Account", &record, definition, storage.WorkflowFieldUpdate{Name: "Clear", Field: "Fetched", SourceField: "clearValue"}, frame)
			if err == nil || !strings.Contains(err.Error(), flowLookupNullMergeBaseError+" Account.Fetched") {
				t.Fatalf("merge-base error changed: %v", err)
			}
			if frame.lookupOutputs["fetched"].record.ID != seedRecord.ID || frame.scalars != nil {
				t.Fatalf("record-triggered frame changed: %+v", frame.lookupOutputs["fetched"].record)
			}
		})
		t.Run(api+"/record-triggered nil frame", func(t *testing.T) {
			org := flowLookupNullOrg(api, true)
			definition := org.Objects["Account"].Definition
			record := seedRecord.Clone()
			engine := NewEngine(&org)
			_, err := engine.applyFlowFieldUpdate("LookupNullParent", "Account", &record, definition, storage.WorkflowFieldUpdate{Name: "Clear", Field: "Fetched", SourceField: "clearValue"}, nil)
			if err == nil || !strings.Contains(err.Error(), flowLookupNullMergeBaseError+" Account.Fetched") {
				t.Fatalf("merge-base error changed: %v", err)
			}
		})
	}
}
