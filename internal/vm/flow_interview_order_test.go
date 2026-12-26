package vm

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// The results of a flow come out of Go maps. They need one order, so that the
// same interview is the same value in every run.
func TestFlowInterviewResultsKeepOneOrder(t *testing.T) {
	machine := New(nil)
	org := storage.NewOrgState()
	machine.SetOrg(&org)
	output := dml.FlowInterviewOutput{Scalars: map[string]storage.Value{}, Records: map[string]storage.Record{}, Collections: map[string][]storage.Record{}}
	var want []string
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		output.Scalars["scalar"+name] = storage.StringValue(name)
		output.Records["record"+name] = storage.Record{Object: "Account"}
		output.Collections["records"+name] = []storage.Record{{Object: "Account"}}
	}
	for _, kind := range []string{"scalar", "record", "records"} {
		for _, name := range []string{"a", "b", "c", "d", "e"} {
			want = append(want, kind+name)
		}
	}
	for range 30 {
		values := machine.flowInterviewOutputValue(output, nil)
		var got []string
		for _, key := range orderedValueMapKeys(values) {
			got = append(got, values.Coll.GetMapKeys()[key].Text)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("results = %v, want %v", got, want)
		}
	}
}

// The key of an input is the exact name of the flow's variable. Another spelling
// gives what no input gives. NATIVE flow_inputs_by_case_types/org.tsv shows it for
// every type.
func TestFlowInterviewTakesOnlyTheExactInputName(t *testing.T) {
	for _, tc := range []struct {
		variable    storage.FlowVariable
		first, last string
	}{
		{storage.FlowVariable{DataType: "String"}, "'first'", "'last'"},
		{storage.FlowVariable{DataType: "Number"}, "1", "2"},
		{storage.FlowVariable{DataType: "Boolean"}, "true", "true"},
		{storage.FlowVariable{DataType: "Date"}, "Date.newInstance(2024, 1, 2)", "Date.newInstance(2025, 3, 4)"},
		{storage.FlowVariable{DataType: "String", IsCollection: true}, "new List<String>{ 'first' }", "new List<String>{ 'last' }"},
		{storage.FlowVariable{DataType: "SObject", ObjectType: "Account"}, "new Account(Name = 'first')", "new Account(Name = 'last')"},
		{storage.FlowVariable{DataType: "SObject", ObjectType: "Account", IsCollection: true}, "new List<Account>{ new Account(Name = 'first') }", "new List<Account>{ new Account(Name = 'last') }"},
	} {
		name := tc.variable.DataType
		if tc.variable.IsCollection {
			name += " collection"
		}
		t.Run(name, func(t *testing.T) {
			run := func(inputs string) string {
				program, err := CompileAnonymous("Flow.Interview i = Flow.Interview.createInterview('SproutTyped', new Map<String,Object>{" + inputs + "}); i.start(); String result = JSON.serialize(i.getVariableValue('seed'));")
				if err != nil {
					t.Fatal(err)
				}
				variable := tc.variable
				variable.Name, variable.IsInput, variable.IsOutput = "seed", true, true
				org := storage.NewOrgState()
				org.Metadata.Flows = []storage.FlowRule{{Name: "SproutTyped", Active: true, ProcessType: "AutoLaunchedFlow", Variables: []storage.FlowVariable{variable}}}
				machine := New(nil)
				machine.SetOrg(&org)
				if err := machine.RegisterClass(Class{Name: "Flow.Interview"}); err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Fatalf("%s: %v", inputs, err)
				}
				return machine.Globals["result"].Text
			}
			exact, none := run("'seed'=>"+tc.first), run("")
			if exact == none {
				t.Fatalf("the input does not reach the flow: %s", exact)
			}
			for range 5 {
				for _, inputs := range []string{"'seed'=>" + tc.first + ",'SEED'=>" + tc.last, "'SEED'=>" + tc.last + ",'seed'=>" + tc.first} {
					if got := run(inputs); got != exact {
						t.Fatalf("%s gives %s, want %s", inputs, got, exact)
					}
				}
				if got := run("'SEED'=>" + tc.last); got != none {
					t.Fatalf("another spelling gives %s, want %s as without an input", got, none)
				}
			}
		})
	}
}

// getVariableValue finds a variable by a name in another case. Of two such
// variables it returns the one that was set last, in every run.
func TestFlowInterviewFindsTheVariableSetLast(t *testing.T) {
	machine := New(nil)
	org := storage.NewOrgState()
	org.Metadata.Flows = []storage.FlowRule{scalarInterviewRule("SproutScalar")}
	machine.SetOrg(&org)
	for _, field := range []string{"outputs", "variables"} {
		for range 30 {
			interview := Object("Flow.Interview")
			interview.Fields["flowName"] = String("SproutScalar")
			interview.Fields["started"] = Bool(true)
			values := Map()
			for _, name := range []string{"result", "Result", "resulT"} {
				key := mapKey(String(name))
				values.Coll.GetMap()[key] = String(name)
				values.Coll.GetMapKeys()[key] = String(name)
				values.SetMapOrder(append(values.Coll.GetMapOrder(), key))
			}
			interview.Fields[field] = values
			value, _, _, handled, err := machine.callPlatformObjectMember(interview, "getVariableValue", []Value{String("RESULT")}, &Result{})
			if err != nil || !handled || value.Text != "resulT" {
				t.Fatalf("%s: getVariableValue = %q, handled=%v, err=%v; want the variable set last", field, value.Text, handled, err)
			}
		}
	}
}
