package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A kept total follows the amounts that come and go one by one to the text that a
// new count of the same rows gives.
func TestKeptTotalFollowsTheDecimalPlaces(t *testing.T) {
	org := storage.OrgState{Objects: map[string]storage.ObjectState{
		"Detail__c": {Definition: storage.ObjectDefinition{APIName: "Detail__c", Fields: map[string]storage.Field{
			"Amount__c": {APIName: "Amount__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 16, ScaleSpecified: true},
			"Master__c": {APIName: "Master__c", Type: storage.FieldReference, ReferenceTo: []string{"Master__c"}},
		}}},
	}}
	row := func(id, amount string) *storage.Record {
		return &storage.Record{ID: storage.ID(id), Object: "Detail__c", Fields: map[string]storage.Value{
			"Amount__c": storage.DecimalValue(amount), "Master__c": storage.IDValue("a00000000000001"),
		}}
	}
	steps := []struct{ id, was, is, sum, low, high string }{
		{"a01000000000001", "", "2", "2", "2", "2"},
		{"a01000000000002", "", "10.0", "12.0", "2", "10.0"},
		{"a01000000000003", "", "3.00", "15.00", "2", "10.0"},
		{"a01000000000004", "", "10.000", "25.000", "2", "10.000"},
		{"a01000000000004", "10.000", "", "15.00", "2", "10.0"},
		{"a01000000000003", "3.00", "3", "15.0", "2", "10.0"},
		{"a01000000000002", "10.0", "", "5", "2", "3"},
		{"a01000000000001", "2", "0.5", "3.5", "0.5", "3"},
	}
	for operation, want := range map[string]func(int) string{
		"sum": func(i int) string { return steps[i].sum },
		"min": func(i int) string { return steps[i].low },
		"max": func(i int) string { return steps[i].high },
	} {
		engine := NewEngine(&org)
		child := org.Objects["Detail__c"]
		child.Records = map[storage.ID]storage.Record{}
		calc, ok := engine.summaryCalculation(summaryRelation{parentObject: "Master__c", field: storage.Field{
			Type: storage.FieldSummary, SummaryOperation: operation, SummarizedField: "Detail__c.Amount__c", SummaryForeignKey: "Detail__c.Master__c",
		}})
		if !ok {
			t.Fatalf("%s: no calculation", operation)
		}
		count := func() *summaryAccumulator {
			var acc summaryAccumulator
			for _, record := range child.Records {
				calc.add(&acc, record)
			}
			return &acc
		}
		kept := count()
		for i, step := range steps {
			var change summaryRowChange
			if step.was != "" {
				change.before = row(step.id, step.was)
			}
			delete(child.Records, storage.ID(step.id))
			if step.is != "" {
				change.after = row(step.id, step.is)
				child.Records[storage.ID(step.id)] = *change.after
			}
			if !calc.change(&engine, child, "a00000000000001", kept, change) {
				kept = count()
			}
			for name, acc := range map[string]*summaryAccumulator{"kept": kept, "counted": count()} {
				if got, _ := calc.result(acc); got.Decimal != want(i) {
					t.Errorf("%s step %d %s: %q, want %q", operation, i+1, name, got.Decimal, want(i))
				}
			}
		}
	}
}

// Get Records gives a total as a query does. The stored one, which triggers and
// the parent of $Record read, keeps its places.
//
// NATIVE apextest/testdata/conformance/delete_flow_order/org.tsv sib_none_partial
// F2<107/107.0>, 50.0, 62.0, 67.0, 68.0
func TestFlowGetReadsATotalLikeAQuery(t *testing.T) {
	total := func(amount string) storage.Field {
		return storage.Field{Type: storage.FieldSummary, SummaryOperation: "sum", SummarizedField: "Detail__c." + amount, SummaryForeignKey: "Detail__c.Master__c"}
	}
	stored := map[string]storage.Value{"Whole__c": storage.DecimalValue("107.0"), "Part__c": storage.DecimalValue("107.50"), "Exact__c": storage.DecimalValue("107.00")}
	const id = storage.ID("a00000000000001")
	org := storage.OrgState{Objects: map[string]storage.ObjectState{
		"Detail__c": {Definition: storage.ObjectDefinition{APIName: "Detail__c", Fields: map[string]storage.Field{
			"Amount__c": {APIName: "Amount__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 16, ScaleSpecified: true},
			"Cents__c":  {APIName: "Cents__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 16, Scale: 2, ScaleSpecified: true},
			"Master__c": {APIName: "Master__c", Type: storage.FieldReference, ReferenceTo: []string{"Master__c"}},
		}}},
		"Master__c": {
			Definition: storage.ObjectDefinition{APIName: "Master__c", Fields: map[string]storage.Field{
				"Whole__c": total("Amount__c"), "Part__c": total("Amount__c"), "Exact__c": total("Cents__c"),
			}},
			Records: map[storage.ID]storage.Record{id: {ID: id, Object: "Master__c", Fields: stored}},
		},
	}}
	for _, first := range []bool{true, false} {
		engine := NewEngine(&org)
		got, _, err := engine.flowRecordLookupRecords(storage.FlowRecordLookup{Name: "Get", ObjectName: "Master__c", GetFirstRecordOnly: first}, storage.Record{}, storage.ObjectDefinition{}, newFlowFrame())
		if err != nil || len(got) != 1 {
			t.Fatalf("%d records, %v", len(got), err)
		}
		for name, want := range map[string]string{"Whole__c": "107", "Part__c": "107.5", "Exact__c": "107.00"} {
			if value := got[0].Fields[name]; value.Decimal != want {
				t.Errorf("first %v: %s %q, want %q", first, name, value.Decimal, want)
			}
		}
	}
	if value := org.Objects["Master__c"].Records[id].Fields["Whole__c"]; value.Decimal != "107.0" {
		t.Errorf("the stored total is %q", value.Decimal)
	}
}
