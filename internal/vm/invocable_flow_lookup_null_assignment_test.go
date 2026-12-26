package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func invocableFlowLookupNullRule() storage.FlowRule {
	return storage.FlowRule{
		Name: "LookupNullParent", Active: true, APIVersion: "62.0", ProcessType: "AutoLaunchedFlow",
		Variables: []storage.FlowVariable{
			{Name: "clearValue", DataType: "SObject", ObjectType: "Account", IsInput: true},
			{Name: "result", DataType: "String", IsOutput: true},
		},
		Steps: []storage.FlowStep{
			{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Fetched", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true}},
			{Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Name: "Clear", Field: "Fetched", SourceField: "clearValue"}}},
		},
	}
}

func invocableFlowLookupNullInvocation(values map[string]Value) Value {
	invocation := typedMap("Map<String,Object>")
	for name, value := range values {
		key := String(name)
		encoded := mapKey(key)
		invocation.Coll.GetMap()[encoded] = value
		invocation.Coll.GetMapKeys()[encoded] = key
		invocation.SetMapOrder(append(invocation.Coll.GetMapOrder(), encoded))
	}
	return invocation
}

// NATIVE flow-lookup-null-assignment
// flow_subflow_scalar_precedence/native/api62/anonymous/org.tsv:4,12,13 and
// native/api67/istest/org.tsv:4,12,13 (explicit null, API 62.0 and 67.0);
// flow_lookup_null_assignment/axes/org.tsv:2-39 flowapi/<v>/invocable (omitted
// input, API 50.0-68.0); flow_lookup_null_assignment/routes/org.tsv:2-20
// decide/invomit, readfield/invomit and neighbours/org.tsv:2-20
// decide/invnull, readfield/invnull (a decision or a field read after the
// clear, istest, class API 50.0-68.0);
// flow_lookup_null_assignment/steps/org.tsv:2-96 istest 50.0-68.0, invnull and
// invomit with the flow at each API 50.0-68.0: a copy of the output and a
// literal assignment after the clear, a decision on a field of the output
// after the clear, a decision on the output before the clear and a field
// read before the clear all succeed.
// MERGE-BASE PIN: every want=false case keeps the general gate's refusal; no
// native row covers those shapes.
func TestInvocableFlowLookupNullAssignmentAdmission(t *testing.T) {
	update := func(rule *storage.FlowRule) *storage.WorkflowFieldUpdate { return &rule.Steps[1].FieldUpdates[0] }
	account := Object("Account")
	cases := []struct {
		name       string
		mutate     func(*storage.FlowRule)
		invocation map[string]Value
		want       bool
	}{
		{name: "omitted input", want: true},
		{name: "explicit null input", invocation: map[string]Value{"clearValue": Null}, want: true},
		{name: "non-null record input", invocation: map[string]Value{"clearValue": account}},
		{name: "variable of another object", mutate: func(rule *storage.FlowRule) { rule.Variables[0].ObjectType = "Contact" }},
		{name: "record collection variable", mutate: func(rule *storage.FlowRule) { rule.Variables[0].IsCollection = true }},
		{name: "text variable", mutate: func(rule *storage.FlowRule) { rule.Variables[0].DataType = "String" }},
		{name: "undeclared source", mutate: func(rule *storage.FlowRule) { update(rule).SourceField = "missing" }},
		{name: "dotted source", mutate: func(rule *storage.FlowRule) { update(rule).SourceField = "clearValue.Name" }},
		{name: "literal value", mutate: func(rule *storage.FlowRule) { update(rule).LiteralValue = "text" }},
		{name: "empty string literal", mutate: func(rule *storage.FlowRule) { update(rule).FlowLiteralString = true }},
		{name: "formula value", mutate: func(rule *storage.FlowRule) { update(rule).Formula = "null" }},
		{name: "action output value", mutate: func(rule *storage.FlowRule) { update(rule).ActionOutput = "Act" }},
		{name: "dotted target", mutate: func(rule *storage.FlowRule) { update(rule).Field = "Fetched.Name" }},
		{name: "target is not a lookup output", mutate: func(rule *storage.FlowRule) { update(rule).Field = "Other" }},
		{name: "collection Get Records", mutate: func(rule *storage.FlowRule) { rule.Steps[0].RecordLookup.GetFirstRecordOnly = false }},
		{name: "Get Records not stored automatically", mutate: func(rule *storage.FlowRule) {
			rule.Steps[0].RecordLookup.StoreOutputAutomatically = false
			rule.Steps[0].RecordLookup.OutputAssignments = []storage.FlowAssignment{{Target: "result", SourceField: "Name"}}
		}},
		{name: "assignment before Get Records", mutate: func(rule *storage.FlowRule) { rule.Steps[0], rule.Steps[1] = rule.Steps[1], rule.Steps[0] }},
		{name: "Get Records writes the variable", mutate: func(rule *storage.FlowRule) { rule.Steps[0].RecordLookup.OutputReference = "clearValue" }},
		{name: "subflow writes the variable", mutate: func(rule *storage.FlowRule) {
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Call", FlowName: "Absent", OutputAssignments: []storage.FlowAssignment{{Target: "clearValue", SourceField: "out"}}}})
		}},
		{name: "decision on the output after the clear", invocation: map[string]Value{"clearValue": Null}, want: true, mutate: func(rule *storage.FlowRule) {
			rule.Steps = append(rule.Steps, invocableFlowLookupNullDecision())
		}},
		{name: "decision on the output after the clear, input omitted", want: true, mutate: func(rule *storage.FlowRule) {
			rule.Steps = append(rule.Steps, invocableFlowLookupNullDecision())
		}},
		{name: "field read after the clear", invocation: map[string]Value{"clearValue": Null}, want: true, mutate: func(rule *storage.FlowRule) {
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "ReadName", Target: "result", Operator: "Assign", SourceField: "Fetched.Name"}})
		}},
		{name: "field read after the clear, input omitted", want: true, mutate: func(rule *storage.FlowRule) {
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "ReadName", Target: "result", Operator: "Assign", SourceField: "Fetched.Name"}})
		}},
		{name: "literal assignment after the clear", want: true, mutate: func(rule *storage.FlowRule) {
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Lit", Target: "result", Operator: "Assign", LiteralValue: "lit"}})
		}},
		{name: "copy of the output after the clear", want: true, mutate: func(rule *storage.FlowRule) {
			rule.Variables = append(rule.Variables, storage.FlowVariable{Name: "outRec", DataType: "SObject", ObjectType: "Account", IsOutput: true})
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Copy", Target: "outRec", Operator: "Assign", SourceField: "Fetched"}})
		}},
		{name: "copy of the output to a record of another object after the clear", mutate: func(rule *storage.FlowRule) {
			rule.Variables = append(rule.Variables, storage.FlowVariable{Name: "outRec", DataType: "SObject", ObjectType: "Contact", IsOutput: true})
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Copy", Target: "outRec", Operator: "Assign", SourceField: "Fetched"}})
		}},
		{name: "literal assignment to a record field after the clear", mutate: func(rule *storage.FlowRule) {
			rule.Variables = append(rule.Variables, storage.FlowVariable{Name: "outRec", DataType: "SObject", ObjectType: "Account", IsOutput: true})
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Lit", Target: "outRec.Name", Operator: "Assign", LiteralValue: "lit"}})
		}},
		{name: "field read into a record field after the clear", mutate: func(rule *storage.FlowRule) {
			rule.Variables = append(rule.Variables, storage.FlowVariable{Name: "outRec", DataType: "SObject", ObjectType: "Account", IsOutput: true})
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "ReadName", Target: "outRec.Name", Operator: "Assign", SourceField: "Fetched.Name"}})
		}},
		{name: "field read of another record after the clear", mutate: func(rule *storage.FlowRule) {
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "ReadName", Target: "result", Operator: "Assign", SourceField: "clearValue.Name"}})
		}},
		{name: "field read with the Add operator after the clear", mutate: func(rule *storage.FlowRule) {
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "ReadName", Target: "result", Operator: "Add", SourceField: "Fetched.Name"}})
		}},
		{name: "decision on a field of the output after the clear", want: true, mutate: func(rule *storage.FlowRule) {
			decision := invocableFlowLookupNullDecision()
			decision.Branches[0].Criteria[0].Field = "Fetched.Name"
			rule.Steps = append(rule.Steps, decision)
		}},
		{name: "decision on IsNull false after the clear", mutate: func(rule *storage.FlowRule) {
			decision := invocableFlowLookupNullDecision()
			decision.Branches[0].Criteria[0].Value = "false"
			rule.Steps = append(rule.Steps, decision)
		}},
		{name: "decision with another operator after the clear", mutate: func(rule *storage.FlowRule) {
			decision := invocableFlowLookupNullDecision()
			decision.Branches[0].Criteria[0].Operation = "equals"
			rule.Steps = append(rule.Steps, decision)
		}},
		{name: "decision with two conditions after the clear", mutate: func(rule *storage.FlowRule) {
			decision := invocableFlowLookupNullDecision()
			decision.Branches[0].Criteria = append(decision.Branches[0].Criteria, decision.Branches[0].Criteria[0])
			rule.Steps = append(rule.Steps, decision)
		}},
		{name: "decision outcome reads a field after the clear", mutate: func(rule *storage.FlowRule) {
			decision := invocableFlowLookupNullDecision()
			decision.Branches[1].Steps[0].Assignment = storage.FlowAssignment{Name: "Kept", Target: "result", Operator: "Assign", SourceField: "Fetched.Name"}
			rule.Steps = append(rule.Steps, decision)
		}},
		{name: "decision with two rules after the clear", mutate: func(rule *storage.FlowRule) {
			decision := invocableFlowLookupNullDecision()
			decision.Branches = []storage.FlowBranch{decision.Branches[0], decision.Branches[0], decision.Branches[1]}
			rule.Steps = append(rule.Steps, decision)
		}},
		{name: "decision outcome with two assignments after the clear", mutate: func(rule *storage.FlowRule) {
			decision := invocableFlowLookupNullDecision()
			decision.Branches[0].Steps = append(decision.Branches[0].Steps, decision.Branches[0].Steps[0])
			rule.Steps = append(rule.Steps, decision)
		}},
		{name: "decision before the clear", want: true, mutate: func(rule *storage.FlowRule) {
			rule.Steps = []storage.FlowStep{rule.Steps[0], invocableFlowLookupNullDecisionThenClear(rule.Steps[1])}
		}},
		{name: "decision before the clear, explicit null input", invocation: map[string]Value{"clearValue": Null}, want: true, mutate: func(rule *storage.FlowRule) {
			rule.Steps = []storage.FlowStep{rule.Steps[0], invocableFlowLookupNullDecisionThenClear(rule.Steps[1])}
		}},
		{name: "decision before the clear with a step after it", mutate: func(rule *storage.FlowRule) {
			read := storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "ReadName", Target: "result", Operator: "Assign", SourceField: "Fetched.Name"}}
			rule.Steps = []storage.FlowStep{rule.Steps[0], invocableFlowLookupNullDecisionThenClear(rule.Steps[1]), read}
		}},
		{name: "decision before the clear that clears in one outcome", mutate: func(rule *storage.FlowRule) {
			decision := invocableFlowLookupNullDecisionThenClear(rule.Steps[1])
			decision.Branches[1].Steps = decision.Branches[1].Steps[:1]
			decision.Branches[1].FieldUpdates = nil
			rule.Steps = []storage.FlowStep{rule.Steps[0], decision}
		}},
		{name: "decision before the clear on a field of the output", mutate: func(rule *storage.FlowRule) {
			decision := invocableFlowLookupNullDecisionThenClear(rule.Steps[1])
			decision.Branches[0].Criteria[0].Field = "Fetched.Name"
			rule.Steps = []storage.FlowStep{rule.Steps[0], decision}
		}},
		{name: "decision followed by a top-level clear", mutate: func(rule *storage.FlowRule) {
			rule.Steps = []storage.FlowStep{rule.Steps[0], invocableFlowLookupNullDecision(), rule.Steps[1]}
		}},
		{name: "assignment before the clear", want: true, mutate: func(rule *storage.FlowRule) {
			read := storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "ReadName", Target: "result", Operator: "Assign", SourceField: "Fetched.Name"}}
			rule.Steps = []storage.FlowStep{rule.Steps[0], read, rule.Steps[1]}
		}},
		{name: "literal assignment before the clear", mutate: func(rule *storage.FlowRule) {
			lit := storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Lit", Target: "result", Operator: "Assign", LiteralValue: "lit"}}
			rule.Steps = []storage.FlowStep{rule.Steps[0], lit, rule.Steps[1]}
		}},
		{name: "copy of the output before the clear", mutate: func(rule *storage.FlowRule) {
			rule.Variables = append(rule.Variables, storage.FlowVariable{Name: "outRec", DataType: "SObject", ObjectType: "Account", IsOutput: true})
			copyStep := storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Copy", Target: "outRec", Operator: "Assign", SourceField: "Fetched"}}
			rule.Steps = []storage.FlowStep{rule.Steps[0], copyStep, rule.Steps[1]}
		}},
		{name: "field read of a Get Records output the flow never clears", mutate: func(rule *storage.FlowRule) {
			other := storage.FlowStep{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Other", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true}}
			read := storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "ReadName", Target: "result", Operator: "Assign", SourceField: "Other.Name"}}
			rule.Steps = append(rule.Steps, other, read)
		}},
		{name: "decision on a Get Records output the flow never clears", mutate: func(rule *storage.FlowRule) {
			other := storage.FlowStep{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Other", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true}}
			decision := invocableFlowLookupNullDecision()
			decision.Branches[0].Criteria[0].Field = "Other"
			rule.Steps = append(rule.Steps, other, decision)
		}},
		{name: "assignment writes the variable", mutate: func(rule *storage.FlowRule) {
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Set", Target: "clearValue", Operator: "Assign", SourceField: "Fetched"}})
		}},
		{name: "decision branch writes the variable", mutate: func(rule *storage.FlowRule) {
			decision := invocableFlowLookupNullDecision()
			decision.Branches[1].Steps[0].Assignment = storage.FlowAssignment{Name: "Kept", Target: "clearValue.Name", Operator: "Assign", LiteralValue: "x"}
			rule.Steps = append(rule.Steps, decision)
		}},
		{name: "field update inside a decision", mutate: func(rule *storage.FlowRule) {
			decision := invocableFlowLookupNullDecision()
			decision.Branches[0].Steps = append(decision.Branches[0].Steps, rule.Steps[1])
			rule.Steps = append(rule.Steps, decision)
		}},
		{name: "another step kind", mutate: func(rule *storage.FlowRule) {
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Save", InputReference: "Fetched"}})
		}},
		{name: "loop step", mutate: func(rule *storage.FlowRule) {
			rule.Steps = []storage.FlowStep{{Kind: "loop", Loop: storage.FlowLoop{Name: "Each", Steps: rule.Steps}}}
		}},
		{name: "connector targets", mutate: func(rule *storage.FlowRule) {
			rule.StepTargets = map[string][]storage.FlowStep{"clear": {rule.Steps[1]}}
		}},
		{name: "no field update", mutate: func(rule *storage.FlowRule) { rule.Steps = rule.Steps[:1] }},
		{name: "flow the general gate refuses without the update", mutate: func(rule *storage.FlowRule) {
			rule.Variables = append(rule.Variables, storage.FlowVariable{Name: "many", DataType: "SObject", ObjectType: "Account", IsCollection: true, IsInput: true})
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			rule := invocableFlowLookupNullRule()
			if test.mutate != nil {
				test.mutate(&rule)
			}
			machine := New(nil)
			if got := machine.invocableFlowNullLookupAssignmentAdmitted(rule, invocableFlowLookupNullInvocation(test.invocation)); got != test.want {
				t.Fatalf("admitted=%t, want %t", got, test.want)
			}
		})
	}
}

// invocableFlowLookupNullDecision is a decision on the cleared output: Fetched
// IsNull true sets result to "null", the default outcome to "record".
func invocableFlowLookupNullDecision() storage.FlowStep {
	return storage.FlowStep{Kind: "decision", Branches: []storage.FlowBranch{
		{Name: "IsGoneNull", Criteria: []storage.WorkflowCriteriaItem{{Field: "Fetched", Operation: "isNull", Value: "true"}},
			Steps: []storage.FlowStep{{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Gone", Target: "result", Operator: "Assign", LiteralValue: "null"}}}},
		{Name: "IsGone_Default", Default: true,
			Steps: []storage.FlowStep{{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Kept", Target: "result", Operator: "Assign", LiteralValue: "record"}}}},
	}}
}

// invocableFlowLookupNullDecisionThenClear is the loaded form of a decision
// on the output whose outcomes both lead to the clear: each outcome carries
// its assignment and a copy of the clear.
func invocableFlowLookupNullDecisionThenClear(clear storage.FlowStep) storage.FlowStep {
	decision := invocableFlowLookupNullDecision()
	for index := range decision.Branches {
		decision.Branches[index].Steps = append(decision.Branches[index].Steps, clear)
		decision.Branches[index].FieldUpdates = clear.FieldUpdates
	}
	return decision
}

// MERGE-BASE PIN: no native row runs this flow through the REST flow action, which shares
// runInvocableFlowAction; it keeps the general gate's refusal.
func TestInvocableFlowLookupNullAssignmentRESTRoutePinsMergeBase(t *testing.T) {
	_, success, err := New(nil).runInvocableFlowAction(invocableFlowLookupNullRule(), invocableFlowLookupNullInvocation(nil), &Result{}, "guid")
	if success || err == nil || !strings.Contains(err.Error(), "Invocable.Action.invoke hosted Flow action LookupNullParent") {
		t.Fatalf("success=%t err=%v", success, err)
	}
}
