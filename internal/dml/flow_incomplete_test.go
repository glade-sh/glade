package dml

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Local safety rule. Empty values are allowed on every route in a complete
// interview. In an incomplete one, refusal precedes the first candidate row.
func TestPassedOverFilterRoutes(t *testing.T) {
	org := storage.NewOrgState()
	e := Engine{Org: &org}
	f := newFlowFrame()
	f.flow = "Save"
	f.scalars["blank"] = storage.StringValue("")
	f.scalars["full"] = storage.StringValue("x")
	f.scalars["list"] = storage.ListValue()
	record, def := storage.Record{}, storage.ObjectDefinition{}
	for _, incomplete := range []bool{false, true} {
		if incomplete {
			// This action is only known to do nothing at run time.
			if _, err := e.applyFlowStep("Save", "", &record, def, storage.FlowStep{Kind: "action", Action: storage.FlowAction{Name: "Notify", ActionType: "quickAction"}}, f); err != nil {
				t.Fatal(err)
			}
		}
		for _, tc := range []struct {
			op, source, formula string
			unsafe              bool
		}{
			{"EqualTo", "blank", "", true}, {"NotIn", "list", "", true}, {"In", "list", "", true}, {"Contains", "blank", "", true},
			{"IsNull", "blank", "", false}, {"EqualTo", "", "", false}, {"NotEqualTo", "full", "", false},
			{"EqualTo", "", "blank & \"x\"", true}, {"EqualTo", "", "full & \"blank\"", false},
		} {
			item := storage.WorkflowCriteriaItem{Operation: tc.op, SourceField: tc.source, Formula: tc.formula}
			for _, kind := range []string{"Get Records", "Delete Records", "Update Records"} {
				use := flowUse{kind: kind, name: "Choose", flow: "Save", object: "Account"}
				_, err := e.flowBindFilters(use, []storage.WorkflowCriteriaItem{item}, record, def, f)
				want := incomplete && tc.unsafe && kind != "Get Records"
				if (err != nil) != want || err != nil && (!strings.Contains(err.Error(), "Notify") || !strings.Contains(err.Error(), "Choose") || !strings.Contains(err.Error(), "Save")) {
					t.Errorf("incomplete=%t %s %+v: %v, want refusal %t", incomplete, kind, tc, err, want)
				}
			}
		}
	}
}

// A Get that ran before the omission leaves no restriction on the result.
func TestPassedOverGetCollection(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	e := Engine{Org: &org}
	record, def := storage.Record{}, storage.ObjectDefinition{}
	for _, explicit := range []bool{false, true} {
		f := newFlowFrame()
		f.flow = "Save"
		f.scalars["key"] = storage.NullValue()
		output := "Find"
		lookup := storage.FlowRecordLookup{Name: "Find", ObjectName: "Account", StoreOutputAutomatically: !explicit, Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "NotEqualTo", SourceField: "key"}}}
		if explicit {
			output = "rows"
			lookup.OutputReference = output
			f.variables[output] = storage.FlowVariable{Name: output, DataType: "SObject", ObjectType: "Account", IsCollection: true}
		}
		get := func() {
			t.Helper()
			if _, err := e.applyFlowStep("Save", "", &record, def, storage.FlowStep{Kind: "recordLookup", RecordLookup: lookup}, f); err != nil {
				t.Fatal(err)
			}
		}
		check := func(want bool) {
			t.Helper()
			for _, step := range []storage.FlowStep{
				{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Change", InputReference: output}},
				{Kind: "recordDelete", RecordDelete: storage.FlowRecordDelete{Name: "Remove", InputReference: output}},
			} {
				_, err := e.flowBindStep("Save", step, record, def, f)
				if (err != nil) != want || err != nil && !strings.Contains(err.Error(), "key (Glade passed over Notify") {
					t.Fatalf("explicit=%t %s got %v, want refusal %t", explicit, step.Kind, err, want)
				}
			}
		}
		get()
		check(false)
		f.passOver("Notify")
		check(false)
		f.scalars["key"] = storage.StringValue("x")
		check(false)
		get()
		check(false)
	}
}

func TestPassedOverSaveIsLocalToOneSource(t *testing.T) {
	org := storage.NewOrgState()
	e := Engine{Org: &org}
	def := storage.ObjectDefinition{FlowRules: []storage.FlowRule{{Name: "Later", Active: true, TriggerType: "RecordAfterSave"}}}
	row := storage.Record{ID: "001000000000001"}
	e.ContinueFlowSave(row.ID, "Earlier")
	later := func() string { return e.newFlowStepFrame("Later", &row, def, nil, nil, nil).incomplete() }
	if got := later(); got != "Earlier" {
		t.Fatalf("later flow lost %q", got)
	}
	row.ID = "001000000000002"
	if got := later(); got != "" {
		t.Fatalf("other row inherited %q", got)
	}
}

func TestPassedOverSelfUpdateKeepsOuterSave(t *testing.T) {
	org := testOrg()
	engine := NewEngine(&org)
	row := storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Before")}}
	saved := engine.Insert([]storage.Record{row})[0]
	if !saved.Success {
		t.Fatal(saved.Error)
	}
	row.ID = saved.ID
	obj := org.Objects["Account"]
	obj.Definition.FlowRules = []storage.FlowRule{{Name: "Nested", Active: true, TriggerType: "RecordBeforeSave", RecordTriggerType: "Update", PassedOver: "Child"}}
	org.Objects["Account"] = obj
	engine.ContinueFlowSave(row.ID, "First")
	row.Fields["Name"] = storage.StringValue("After")
	if err := engine.updateFlowRecord(row, nil); err != nil {
		t.Fatal(err)
	}
	if got := *engine.flowSave(row.ID); got != "First" {
		t.Fatalf("outer save now reports %q", got)
	}
}

func TestPassedOverNamesCalledFlow(t *testing.T) {
	org := testOrg()
	e := NewEngine(&org)
	parent := newFlowFrame()
	parent.flow = "Parent"
	e.subflowInputFrame(storage.FlowRule{Name: "Child", PassedOver: "Notify"}, storage.FlowSubflow{Name: "Call"}, storage.Record{}, storage.ObjectDefinition{}, parent)
	if got := parent.incomplete(); got != "Notify of flow Child" {
		t.Fatalf("omission = %q", got)
	}
}
