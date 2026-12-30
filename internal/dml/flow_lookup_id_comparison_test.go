package dml

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The owned Flow lookup packet passes an 18-character caller String to an Id
// lookup over the same persisted record. Flow criteria compare record identity
// for a schema-declared Id; an ordinary text field retains text comparison.
func TestFlowLookupInputIDUsesRecordIdentity(t *testing.T) {
	const id15 = "500000000000071"
	const id18 = id15 + "AAA"
	const other15 = "500000000000072"
	const other18 = other15 + "AAA"
	for _, selected := range []struct {
		name, fieldName string
		field           storage.Field
		target, input   storage.Value
		want            bool
	}{
		{"id15String18", "Id", storage.Field{APIName: "Id", Type: storage.FieldID}, storage.IDValue(id15), storage.StringValue(id18), true},
		{"id18String15", "Id", storage.Field{APIName: "Id", Type: storage.FieldID}, storage.IDValue(id18), storage.StringValue(id15), true},
		{"differentId15String18", "Id", storage.Field{APIName: "Id", Type: storage.FieldID}, storage.IDValue(id15), storage.StringValue(other18), false},
		{"differentId18String15", "Id", storage.Field{APIName: "Id", Type: storage.FieldID}, storage.IDValue(id18), storage.StringValue(other15), false},
		{"sameId15", "Id", storage.Field{APIName: "Id", Type: storage.FieldID}, storage.IDValue(id15), storage.StringValue(id15), true},
		{"sameId18", "Id", storage.Field{APIName: "Id", Type: storage.FieldID}, storage.IDValue(id18), storage.StringValue(id18), true},
		{"textKeepsDifferentLengths", "Text__c", storage.Field{APIName: "Text__c", Type: storage.FieldString}, storage.StringValue(id15), storage.StringValue(id18), false},
		{"textKeepsExactMatch", "Text__c", storage.Field{APIName: "Text__c", Type: storage.FieldString}, storage.StringValue(id15), storage.StringValue(id15), true},
		{"textKeepsCaseRule", "Text__c", storage.Field{APIName: "Text__c", Type: storage.FieldString}, storage.StringValue("owned"), storage.StringValue("OWNED"), true},
		// Reference controls retain already-working same-representation cases.
		// No new Flow Reference-field 15/18 observation is claimed here.
		{"referenceSame15", "Link__c", storage.Field{APIName: "Link__c", Type: storage.FieldReference, ReferenceTo: []string{"Case"}}, storage.IDValue(id15), storage.StringValue(id15), true},
		{"referenceDifferent15", "Link__c", storage.Field{APIName: "Link__c", Type: storage.FieldReference, ReferenceTo: []string{"Case"}}, storage.IDValue(id15), storage.StringValue(other15), false},
		// A text that is no Id fails the element (NATIVE flow-filter-operators/more-types
		// Id_Eq_var and Look_Eq_var "no id", istest 62.0).
		{"invalidDifferentLength", "Id", storage.Field{APIName: "Id", Type: storage.FieldID}, storage.IDValue(id15), storage.StringValue(id15 + "invalid"), false},
		{"invalidSameText", "Id", storage.Field{APIName: "Id", Type: storage.FieldID}, storage.IDValue("invalid"), storage.StringValue("invalid"), true},
	} {
		t.Run(selected.name, func(t *testing.T) {
			org := storage.NewOrgState()
			engine := NewEngine(&org)
			definition := storage.ObjectDefinition{APIName: "OwnedRecord__c", Fields: map[string]storage.Field{selected.fieldName: selected.field}}
			target := storage.Record{Object: definition.APIName, Fields: map[string]storage.Value{}}
			if selected.fieldName == "Id" {
				target.ID = selected.target.ID
			} else {
				target.Fields[selected.fieldName] = selected.target
			}
			frame := newFlowFrame()
			frame.scalars[flowFrameKey("InputID")] = selected.input
			for _, operation := range []string{"equals", "notequal"} {
				want := selected.want
				if operation == "notequal" {
					want = !want
				}
				matches, ok := engine.evaluateFlowLookupCriteria(storage.WorkflowCriteriaItem{
					Field: selected.fieldName, Operation: operation, SourceField: "InputID",
				}, target, definition, storage.Record{}, storage.ObjectDefinition{}, frame)
				if strings.HasPrefix(selected.name, "invalid") {
					if ok || matches {
						t.Errorf("%s: matches=%v, resolved=%v; want a failure", operation, matches, ok)
					}
					continue
				}
				if !ok || matches != want {
					t.Errorf("%s: matches=%v, resolved=%v; want %v", operation, matches, ok, want)
				}
			}
		})
	}
}

func TestFlowRecordCriteriaResolvesImportedIDKeys(t *testing.T) {
	const short storage.ID = "001000000000071"
	long := storage.ID(storage.ID18(string(short)))
	other := short + "555"
	for _, tc := range []struct {
		name  string
		input storage.ID
		rows  []storage.ID
		want  storage.ID
	}{
		{"exact short", short, []storage.ID{short, long, other}, short},
		{"exact checksum", long, []storage.ID{short, long, other}, long},
		{"exact other suffix", other, []storage.ID{short, long, other}, other},
		{"checksum input for short key", long, []storage.ID{short, other}, short},
		{"short input for checksum key", short, []storage.ID{long, other}, long},
		{"other suffix has no exact match", other, []storage.ID{short, long}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			account := org.Objects["Account"]
			account.Definition.Fields["Id"] = storage.Field{APIName: "Id", Type: storage.FieldID}
			account.Definition.Fields["Description"] = storage.Field{APIName: "Description", Type: storage.FieldString}
			for _, id := range tc.rows {
				account.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{
					"Name": storage.StringValue("Imported"),
				}})
			}
			org.Objects["Account"] = account
			engine := NewEngine(&org)
			frame := newFlowFrame()
			frame.scalars[flowFrameKey("targetId")] = storage.StringValue(string(tc.input))
			criteria := []storage.WorkflowCriteriaItem{{Field: "Id", Operation: "equals", SourceField: "targetId"}}
			var selected int
			if tc.want != "" {
				selected = 1
			}
			rows, _, err := engine.flowRecordLookupRecords(storage.FlowRecordLookup{
				Name: "Find", ObjectName: "Account", Criteria: criteria,
			}, storage.Record{}, storage.ObjectDefinition{}, frame)
			if err != nil || len(rows) != selected || selected != 0 && rows[0].ID != tc.want {
				t.Errorf("Get Records IDs = %v, err=%v; want only %q", rows, err, tc.want)
			}
			count, err := engine.executeFlowRecordUpdate(storage.FlowRecordUpdate{
				Name: "Update", ObjectName: "Account", Criteria: criteria,
				InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Description", LiteralValue: "updated"}},
			}, storage.Record{}, storage.ObjectDefinition{}, frame)
			if err != nil || count != selected {
				t.Errorf("Update Records updated=%d, err=%v; want %d", count, err, selected)
			}
			for _, id := range tc.rows {
				got := org.Objects["Account"].Records[id].Fields["Description"].String
				if (got == "updated") != (id == tc.want) {
					t.Errorf("stored row %q description=%q; want only %q updated", id, got, tc.want)
				}
			}
		})
	}
}
