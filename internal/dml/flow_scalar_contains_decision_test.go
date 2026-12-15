package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

// A scalar String input compared with the Contains operator, run through the
// Flow.Interview path (InvocableFlow unset). Contains is false when the left
// side is null and true on a substring match, ignoring case.
func TestAutolaunchedFlowScalarContainsDecision(t *testing.T) {
	rule := storage.FlowRule{
		Name: "ScalarContains", Active: true, ProcessType: "AutoLaunchedFlow",
		Variables: []storage.FlowVariable{
			{Name: "target", DataType: "String", IsInput: true},
			{Name: "route", DataType: "String", IsOutput: true},
		},
		Steps: []storage.FlowStep{{Kind: "decision", Branches: []storage.FlowBranch{
			{Name: "hasAt", Criteria: []storage.WorkflowCriteriaItem{{Field: "target", Operation: "Contains", Value: "Mail."}},
				Steps: []storage.FlowStep{{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "A", Target: "route", Operator: "Assign", LiteralValue: "address"}}}},
			{Name: "other", Default: true,
				Steps: []storage.FlowStep{{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "B", Target: "route", Operator: "Assign", LiteralValue: "id"}}}},
		}}},
	}
	run := func(t *testing.T, api, comparison string, input map[string]storage.Value) string {
		t.Helper()
		rule.Steps[0].Branches[0].Criteria[0].Value = comparison
		org := storage.NewOrgState()
		org.APIVersion = api
		engine := NewEngine(&org)
		out, err := engine.RunAutolaunchedFlowWithOutput(rule, FlowInterviewInput{Scalars: input})
		if err != nil {
			t.Fatal(err)
		}
		return out.Scalars["route"].String
	}

	for _, tc := range []struct {
		name  string
		input map[string]storage.Value
		want  string
	}{
		{"match", map[string]storage.Value{"target": storage.StringValue("x@Mail.example")}, "address"},
		{"lower case value", map[string]storage.Value{"target": storage.StringValue("x@mail.example")}, "address"},
		{"upper case value", map[string]storage.Value{"target": storage.StringValue("X@MAIL.EXAMPLE")}, "address"},
		{"no match", map[string]storage.Value{"target": storage.StringValue("003000000000001")}, "id"},
		{"empty", map[string]storage.Value{"target": storage.StringValue("")}, "id"},
		{"null", map[string]storage.Value{"target": storage.NullValue()}, "id"},
		{"omitted", map[string]storage.Value{}, "id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := run(t, "", "Mail.", tc.input); got != tc.want {
				t.Fatalf("route = %q, want %q", got, tc.want)
			}
		})
	}

	for api := range testutil.FlowCaptureAPIs {
		native := flowTextEmailNativeRows(t, api)
		for _, tc := range []struct {
			id, comparison string
			input          storage.Value
		}{
			{"direct_A", "World", storage.StringValue("Hello World")},
			{"direct_B", "world", storage.StringValue("Hello World")},
			{"direct_C", "x", storage.NullValue()},
			{"direct_D", "x", storage.StringValue("")},
		} {
			t.Run(api+"/"+tc.id, func(t *testing.T) {
				want := native[tc.id].Matched
				if want == nil {
					t.Fatalf("missing native Contains comparison %s", tc.id)
				}
				wantRoute := "id"
				if *want {
					wantRoute = "address"
				}
				if got := run(t, api, tc.comparison, map[string]storage.Value{"target": tc.input}); got != wantRoute {
					t.Fatalf("route = %q, native matched = %t", got, *want)
				}
			})
		}
	}
}
