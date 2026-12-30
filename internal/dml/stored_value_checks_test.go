package dml

import (
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A record holds a picklist value that has become inactive and a number that is too large.
// Which write goes through is the third column of the capture.
// NATIVE save_ends_values/kept.tsv, REST and anonymous Apex 62.0.
func TestHeldValueThatTheFieldNoLongerTakes(t *testing.T) {
	native, err := os.ReadFile("../apextest/testdata/conformance/save_ends_values/kept.tsv")
	if err != nil {
		t.Fatal(err)
	}
	saved := map[string]bool{}
	for _, line := range strings.Split(string(native), "\n")[1:] {
		if row := strings.Split(line, "\t"); len(row) > 5 {
			saved[strings.TrimPrefix(row[0], "kept.")] = row[4] == "true"
		}
	}
	definition := storage.ObjectDefinition{APIName: "Row__c", Fields: map[string]storage.Field{
		"Num__c":   {APIName: "Num__c", Label: "Num", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 4, ScaleSpecified: true},
		"Other__c": {APIName: "Other__c", Label: "Other", Type: storage.FieldString, DisplayType: "STRING", Length: 255},
		"Pick__c": {APIName: "Pick__c", Label: "Pick", Type: storage.FieldPicklist, DisplayType: "PICKLIST", RestrictedPicklist: true, PicklistValues: []storage.PicklistValue{
			{Value: "Aa", Active: true}, {Value: "Old"},
		}},
	}}
	held := storage.Record{Object: "Row__c", ID: "a01000000000001AAA", Fields: map[string]storage.Value{"Num__c": storage.DecimalValue("123457"), "Pick__c": storage.StringValue("Old")}}
	old, other := map[string]storage.Value{"Pick__c": storage.StringValue("Old")}, map[string]storage.Value{"Other__c": storage.StringValue("changed")}
	number := map[string]storage.Value{"Num__c": storage.DecimalValue("123457")}
	whole := map[string]storage.Value{"Num__c": storage.DecimalValue("123457"), "Pick__c": storage.StringValue("Old"), "Other__c": storage.StringValue("changed")}
	cases := map[string]struct {
		writer storedValueWriter
		sent   map[string]storage.Value
	}{
		"apexOther": {statementWriter, other}, "apexSamePick": {statementWriter, old}, "apexSameNum": {statementWriter, number}, "apexWhole": {statementWriter, whole},
		"restOther": {statementWriter, other}, "restSamePick": {statementWriter, old}, "restSameNum": {statementWriter, number},
		"fb_other": {beforeSaveFlowWriter, other}, "fb_old": {beforeSaveFlowWriter, old}, "fa_other": {ownRecordFlowWriter, other}, "fa_old": {ownRecordFlowWriter, old},
		"fa_samenum": {ownRecordFlowWriter, number}, "wf_old": {workflowWriter, old},
	}
	for name, c := range cases {
		want, captured := saved[name]
		if !captured {
			t.Fatalf("no row for %s", name)
		}
		engine := &Engine{Org: &storage.OrgState{}}
		sent := storage.Record{Object: "Row__c", ID: held.ID, Fields: maps.Clone(c.sent)}
		var err error
		if c.writer == statementWriter {
			err = engine.checkStoredValues(storedValues{writer: c.writer, definition: definition, record: &sent, existing: []storage.Record{held}})
		} else {
			record, again := held.Clone(), []string{}
			for field, value := range c.sent {
				record.Fields[field], again = value, append(again, field)
			}
			err = engine.checkAutomationValues(c.writer, storage.FlowRule{}, definition, held, &record, again...)
		}
		if (err == nil) != want {
			t.Errorf("%s: saved %t, want %t: %v", name, err == nil, want, err)
		}
	}
	// The same values are refused in a record that does not hold them.
	for _, writer := range []storedValueWriter{statementWriter, workflowWriter, ownRecordFlowWriter} {
		engine := &Engine{Org: &storage.OrgState{}}
		sent := storage.Record{Object: "Row__c", ID: held.ID, Fields: maps.Clone(old)}
		if err := engine.checkStoredValues(storedValues{writer: writer, definition: definition, record: &sent, existing: []storage.Record{{Object: "Row__c", ID: held.ID}}}); err == nil {
			t.Errorf("writer %d stored a new inactive value", writer)
		}
	}
}

// NATIVE save_ends_values/org.tsv:47-48,105-106 istest 62.0.
// Only the refusal carries the scale. No row supports rounding a stored value.
func TestFlowNumberRefusalScale(t *testing.T) {
	field := storage.Field{APIName: "Cost__c", Type: storage.FieldDecimal, DisplayType: "CURRENCY", Precision: 8, Scale: 2, ScaleSpecified: true}
	def := storage.ObjectDefinition{APIName: "Line__c", Fields: map[string]storage.Field{field.APIName: field}}
	for _, c := range []struct{ api, declared, number, want string }{
		{"62.0", "Number:2", "123456789", "123456789.00"},
		{"62.0", "Number:2", "123456789.123", "123456789.123"},
		{"62.0", "Number:2", "1.239", ""},
		{"62.0", "Number", "123456789", "123456789"},
		{"62.0", "Number:3", "123456789", "123456789"},
		{"61.0", "Number:2", "123456789", "123456789"},
		{"63.0", "Number:2", "123456789", "123456789"},
	} {
		engine := Engine{SourceAPIVersion: "62.0"}
		record := storage.Record{Object: def.APIName, Fields: map[string]storage.Value{field.APIName: storage.DecimalValue(c.number)}}
		rule := storage.FlowRule{APIVersion: c.api, TriggerType: "RecordBeforeSave", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: field.APIName, Formula: "Qty__c * 1000", FormulaType: c.declared}}}
		err := engine.checkAutomationValues(beforeSaveFlowWriter, rule, def, storage.Record{}, &record)
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), "the number "+c.want+" is too large")) {
			t.Errorf("%+v: %v", c, err)
		}
		if got := record.Fields[field.APIName].Decimal; got != c.number {
			t.Errorf("stored %s as %s", c.number, got)
		}
	}
}
