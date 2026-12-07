package dml

import (
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestBypassedAutomaticLookupLoopTakesExit(t *testing.T) {
	org := testOrg()
	org.Objects["Contact"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Contact", KeyPrefix: "003"},
		Records: map[storage.ID]storage.Record{
			"003000000000001": {Object: "Contact", ID: "003000000000001"},
		},
	}
	engine := NewEngine(&org)
	var actions []string
	engine.FlowActionInvoker = func(action storage.FlowAction, _ storage.Record) error {
		actions = append(actions, action.Name)
		return nil
	}
	lookup := storage.FlowRecordLookup{Name: "GetRows", ObjectName: "Contact", StoreOutputAutomatically: true}
	definition := org.Objects["Account"].Definition
	definition.FlowRules = []storage.FlowRule{{
		Name: "Probe", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Update",
		RecordLookups: []storage.FlowRecordLookup{lookup},
	}}
	record := storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Bypass")}}
	steps := []storage.FlowStep{
		{Kind: "decision", Branches: []storage.FlowBranch{
			{Name: "Bypass", Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "Bypass"}}},
			{Name: "RunLookup", Default: true, Steps: []storage.FlowStep{{Kind: "recordLookup", RecordLookup: lookup}}},
		}},
		{Kind: "loop", Loop: storage.FlowLoop{
			Name: "Each", CollectionReference: lookup.Name, IterationOrder: "Asc",
			Steps: []storage.FlowStep{{Kind: "action", Action: storage.FlowAction{Name: "MarkIteration"}}},
		}},
		{Kind: "action", Action: storage.FlowAction{Name: "MarkCompletion"}},
	}

	if _, err := engine.applyFlowSteps("Probe", "Account", &record, definition, steps, nil, nil); err != nil {
		t.Fatalf("run bypass path: %v", err)
	}
	if want := []string{"MarkCompletion"}; !slices.Equal(actions, want) {
		t.Fatalf("actions = %v, want %v", actions, want)
	}
}

func TestSkippedLookupLoopRequiresAutomaticCollection(t *testing.T) {
	for _, tc := range []struct {
		name   string
		lookup storage.FlowRecordLookup
	}{
		{"different_name", storage.FlowRecordLookup{Name: "Other", StoreOutputAutomatically: true}},
		{"single_record", storage.FlowRecordLookup{Name: "GetRows", StoreOutputAutomatically: true, GetFirstRecordOnly: true}},
		{"manual_output", storage.FlowRecordLookup{Name: "GetRows", OutputReference: "OutputRows"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			engine := NewEngine(&org)
			definition := org.Objects["Account"].Definition
			tc.lookup.ObjectName = "Contact"
			definition.FlowRules = []storage.FlowRule{{
				Name: "Probe", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Update",
				RecordLookups: []storage.FlowRecordLookup{tc.lookup},
			}}
			record := storage.Record{Object: "Account"}
			loop := storage.FlowStep{Kind: "loop", Loop: storage.FlowLoop{Name: "Each", CollectionReference: "GetRows", IterationOrder: "Asc"}}
			_, err := engine.applyFlowSteps("Probe", "Account", &record, definition, []storage.FlowStep{loop}, nil, nil)
			if err == nil || !strings.Contains(err.Error(), "references unknown collection GetRows") {
				t.Fatalf("expected unknown collection fault, got %v", err)
			}
		})
	}
}

func TestFaultedLookupLoopRetainsUnknownCollectionError(t *testing.T) {
	org := testOrg()
	engine := NewEngine(&org)
	definition := org.Objects["Account"].Definition
	lookup := storage.FlowRecordLookup{Name: "GetRows", ObjectName: "MissingLookupObject", StoreOutputAutomatically: true}
	loop := storage.FlowStep{Kind: "loop", Loop: storage.FlowLoop{Name: "Each", CollectionReference: lookup.Name}}
	definition.FlowRules = []storage.FlowRule{{
		Name: "Probe", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Update",
		RecordLookups: []storage.FlowRecordLookup{lookup},
	}}
	record := storage.Record{Object: "Account"}
	steps := []storage.FlowStep{{Kind: "recordLookup", RecordLookup: lookup, FaultBranch: []storage.FlowStep{loop}}}
	_, err := engine.applyFlowSteps("Probe", "Account", &record, definition, steps, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "references unknown collection GetRows") {
		t.Fatalf("expected the fault branch to retain its unresolved collection error, got %v", err)
	}
}
