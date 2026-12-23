package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The null assignment to a Get Records output applies only when the target
// does not resolve as a field. An interview without a triggering record has
// no definition, so this condition needs a direct call with one.
// NATIVE flow-lookup-null-assignment "target is no field":
// flow_lookup_null_assignment/axes/org.tsv:2-39 flowapi/<v>/omitted, istest
// and anonymous, API 50.0-68.0.
// MERGE-BASE PIN "target is a field": no native row has a field named like
// the Get Records element, so the field update keeps its earlier route.
func TestFlowLookupOutputNullAssignmentYieldsToRealField(t *testing.T) {
	for _, realField := range []bool{false, true} {
		t.Run(map[bool]string{false: "target is no field", true: "target is a field"}[realField], func(t *testing.T) {
			org := testOrg()
			lookupDefinition := org.Objects["Account"].Definition
			definition := storage.ObjectDefinition{}
			if realField {
				definition = storage.ObjectDefinition{APIName: "Probe__c", Fields: map[string]storage.Field{"Fetched": {APIName: "Fetched", Type: storage.FieldString}}}
			}
			fetched := storage.Record{Object: "Account", ID: "001000000000001", Fields: map[string]storage.Value{"Name": storage.StringValue("Lookup seed")}}
			frame := newFlowFrame()
			frame.apexInterview = true
			frame.variables["clearvalue"] = storage.FlowVariable{Name: "clearValue", DataType: "SObject", ObjectType: "Account", IsInput: true}
			frame.records["clearvalue"] = storage.Record{Object: "Account", Fields: map[string]storage.Value{}}
			frame.nullRecordDefaults["clearvalue"] = true
			frame.lookupOutputs["fetched"] = flowLookupOutput{record: fetched, definition: lookupDefinition}
			record := storage.Record{Fields: map[string]storage.Value{}}
			engine := NewEngine(&org)
			_, err := engine.applyFlowFieldUpdate("LookupNullParent", "", &record, definition, storage.WorkflowFieldUpdate{Name: "Clear", Field: "Fetched", SourceField: "clearValue"}, frame)
			value, cleared := frame.scalars["fetched"]
			if realField {
				if cleared || frame.lookupOutputs["fetched"].record.ID != fetched.ID {
					t.Fatalf("field update replaced the Get Records output: %+v err=%v", value, err)
				}
				return
			}
			if err != nil || !cleared || value.Kind != storage.ValueNull || frame.lookupOutputs["fetched"].record.ID != "" {
				t.Fatalf("output not cleared: err=%v value=%+v present=%t", err, value, cleared)
			}
		})
	}
}
