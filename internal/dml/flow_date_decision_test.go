package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestBeforeSaveFlowDateDecisionUsesResolvedField(t *testing.T) {
	org := testOrg()
	object := org.Objects["Account"]
	const packaged = "pkg__ReviewDate__c"
	const local = "ReviewDate__c"
	object.Definition.Fields[packaged] = storage.Field{APIName: packaged, Type: storage.FieldDate}
	object.Definition.Fields[local] = storage.Field{APIName: local, Type: storage.FieldDate}
	engine := NewEngine(&org)
	frame := newFlowFrame()
	frame.beforeSaveDecisions = true
	source := storage.Record{Object: "Account", Fields: map[string]storage.Value{
		packaged: storage.DateValue("2026-01-01"),
		local:    storage.DateValue("2028-01-01"),
	}}
	for _, tc := range []struct {
		field string
		match bool
	}{
		{field: packaged, match: false},
		{field: local, match: true},
	} {
		t.Run(tc.field, func(t *testing.T) {
			branch := storage.FlowBranch{Criteria: []storage.WorkflowCriteriaItem{{
				Field: tc.field, Operation: "GreaterThan", Formula: "DATE(2027, 1, 1)",
			}}}
			if got, supported := engine.evaluateFlowFrameBranch(branch, source, object.Definition, frame); !supported || got != tc.match {
				t.Fatalf("match=%v supported=%v, want match=%v supported=true", got, supported, tc.match)
			}
		})
	}
}
