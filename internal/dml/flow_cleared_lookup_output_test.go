package dml

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

var flowClearedLookupOutputInputs = map[string]FlowInterviewInput{
	"explicit null": {Scalars: map[string]storage.Value{"clearValue": storage.NullValue()}},
	"omitted":       {},
}

// flowClearedLookupOutputDecision is a decision with one rule, "<field> Is
// Null true", that sets result to "null", and a default outcome that sets it
// to "record".
func flowClearedLookupOutputDecision(field string) storage.FlowStep {
	return storage.FlowStep{Kind: "decision", Branches: []storage.FlowBranch{
		{Name: "IsGoneNull", Criteria: []storage.WorkflowCriteriaItem{{Field: field, Operation: "isNull", Value: "true"}},
			Steps: []storage.FlowStep{{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Gone", Target: "result", Operator: "Assign", LiteralValue: "null"}}}},
		{Name: "IsGone_Default", Default: true,
			Steps: []storage.FlowStep{{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Kept", Target: "result", Operator: "Assign", LiteralValue: "record"}}}},
	}}
}

func flowClearedLookupOutputRule(api string) storage.FlowRule {
	rule := flowLookupNullRule(api)
	rule.Variables = append(rule.Variables,
		storage.FlowVariable{Name: "result", DataType: "String", IsOutput: true},
		storage.FlowVariable{Name: "candidate", DataType: "SObject", ObjectType: "Account", IsOutput: true})
	return rule
}

// NATIVE flow-lookup-null-assignment flow_lookup_null_assignment/steps/org.tsv:2-20 istest 50.0-68.0
// (qycopy dynnull and dynomit, the flow at each API 50.0-68.0), and
// flow_lookup_null_assignment/shapes/org.tsv:2-39 aftercopy/dynnull and
// aftercopy/dynomit (anonymous and istest): a record variable assigned from a
// cleared Get Records output reads null.
func TestFlowClearedLookupOutputCopyReadsNull(t *testing.T) {
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for name, input := range flowClearedLookupOutputInputs {
			t.Run(api+"/"+name, func(t *testing.T) {
				org := flowLookupNullOrg(api, true)
				engine := NewEngine(&org)
				rule := flowClearedLookupOutputRule(api)
				rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Copy", Target: "candidate", Operator: "Assign", SourceField: "Fetched"}})
				output, err := engine.RunAutolaunchedFlowWithOutput(rule, input)
				if err != nil {
					t.Fatalf("native interview completes; Glade error: %v", err)
				}
				if value, present := output.Scalars["candidate"]; !present || value.Kind != storage.ValueNull || !output.Assigned["candidate"] {
					t.Fatalf("candidate=%+v present=%t, want assigned null", value, present)
				}
				if record, present := output.Records["candidate"]; present {
					t.Fatalf("candidate holds a record: %+v", record)
				}
			})
		}
	}
	// MERGE-BASE PIN: these copies are not the captured shape and keep the
	// earlier result: the fetched record when the output was not cleared or
	// was fetched again, and the output's empty record for a target of
	// another object.
	pins := []struct {
		name   string
		mutate func(*storage.FlowRule)
		id     bool
	}{
		{name: "output not cleared", id: true, mutate: func(rule *storage.FlowRule) { rule.Steps = []storage.FlowStep{rule.Steps[0], rule.Steps[2]} }},
		{name: "output fetched again after the clear", id: true, mutate: func(rule *storage.FlowRule) {
			rule.Steps = []storage.FlowStep{rule.Steps[0], rule.Steps[1], rule.Steps[0], rule.Steps[2]}
		}},
		{name: "target of another object", mutate: func(rule *storage.FlowRule) { rule.Variables[2].ObjectType = "Contact" }},
	}
	for _, pin := range pins {
		t.Run(pin.name, func(t *testing.T) {
			org := flowLookupNullOrg("62.0", true)
			engine := NewEngine(&org)
			rule := flowClearedLookupOutputRule("62.0")
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Copy", Target: "candidate", Operator: "Assign", SourceField: "Fetched"}})
			pin.mutate(&rule)
			output, err := engine.RunAutolaunchedFlowWithOutput(rule, FlowInterviewInput{})
			record, present := output.Records["candidate"]
			if err != nil || !present || (record.ID != "") != pin.id {
				t.Fatalf("candidate=%+v present=%t err=%v, want a record with id=%t", record, present, err, pin.id)
			}
		})
	}
}

// NATIVE flow-lookup-null-assignment flow_lookup_null_assignment/steps/org.tsv:40-96 istest 50.0-68.0
// (dynnull and dynomit, the flow at each API 50.0-68.0): a decision on the output
// before the clear takes the default outcome ("record", lines 59-77), a field
// read before the clear returns the field (78-96), and a decision on a field
// of the output after the clear takes the null outcome (40-58). These ran the
// same before this change; the test keeps them.
func TestFlowLookupOutputStepsAroundClear(t *testing.T) {
	read := storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "ReadName", Target: "result", Operator: "Assign", SourceField: "Fetched.Name"}}
	cases := []struct {
		name   string
		steps  func(lookup, clear storage.FlowStep) []storage.FlowStep
		result string
	}{
		{"decision before the clear", func(lookup, clear storage.FlowStep) []storage.FlowStep {
			return []storage.FlowStep{lookup, flowClearedLookupOutputDecision("Fetched"), clear}
		}, "record"},
		{"field read before the clear", func(lookup, clear storage.FlowStep) []storage.FlowStep {
			return []storage.FlowStep{lookup, read, clear}
		}, "Lookup seed"},
		{"decision on a field after the clear", func(lookup, clear storage.FlowStep) []storage.FlowStep {
			return []storage.FlowStep{lookup, clear, flowClearedLookupOutputDecision("Fetched.Name")}
		}, "null"},
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for _, tc := range cases {
			for name, input := range flowClearedLookupOutputInputs {
				t.Run(fmt.Sprintf("%s/%s/%s", api, tc.name, name), func(t *testing.T) {
					org := flowLookupNullOrg(api, true)
					engine := NewEngine(&org)
					rule := flowClearedLookupOutputRule(api)
					rule.Steps = tc.steps(rule.Steps[0], rule.Steps[1])
					output, err := engine.RunAutolaunchedFlowWithOutput(rule, input)
					if err != nil {
						t.Fatalf("native interview completes; Glade error: %v", err)
					}
					if output.Scalars["result"].String != tc.result {
						t.Fatalf("result=%+v, want %q", output.Scalars["result"], tc.result)
					}
				})
			}
		}
	}
}
