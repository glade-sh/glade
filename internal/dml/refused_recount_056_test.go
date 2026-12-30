package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A row that its flow refuses after its workflow wrote to it takes the recount of
// that write back with it. The parent has no lines, so a recount would clear a
// total that was typed in or imported. This is the way of a REST collection with
// allOrNone=false: another row succeeds and the request is kept.
func TestRefusedRowDropsItsAutomationRecount(t *testing.T) {
	const entry storage.ID = "01u000000000001"
	for _, tc := range []struct {
		name, parent, line, link, total, write string
		value                                  string
		ids                                    [2]storage.ID
	}{
		{"opportunity price", "Opportunity", "OpportunityLineItem", "OpportunityId", "Amount", "TotalPrice", "77", [2]storage.ID{"006000000000001", "006000000000002"}},
		{"opportunity other field", "Opportunity", "OpportunityLineItem", "OpportunityId", "Amount", "ServiceDate", "2030-01-01", [2]storage.ID{"006000000000001", "006000000000002"}},
		{"quote other field", "Quote", "QuoteLineItem", "QuoteId", "TotalPrice", "ServiceDate", "2030-01-01", [2]storage.ID{"0Q0000000000001", "0Q0000000000002"}},
		{"quote price", "Quote", "QuoteLineItem", "QuoteId", "TotalPrice", "UnitPrice", "77", [2]storage.ID{"0Q0000000000001", "0Q0000000000002"}},
		{"order price", "Order", "OrderItem", "OrderId", "TotalAmount", "UnitPrice", "77", [2]storage.ID{"801000000000001", "801000000000002"}},
		{"opportunity unit price", "Opportunity", "OpportunityLineItem", "OpportunityId", "Amount", "UnitPrice", "77", [2]storage.ID{"006000000000001", "006000000000002"}},
		{"order other field", "Order", "OrderItem", "OrderId", "TotalAmount", "EndDate", "2030-01-01", [2]storage.ID{"801000000000001", "801000000000002"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			fixture := storage.NewFixture()
			fixture.Org.APIVersion = "67.0"
			parent := func(id storage.ID) storage.FixtureRecord {
				fields := map[string]storage.Value{tc.total: storage.DecimalValue("500")}
				if tc.parent != "Order" {
					fields["Name"] = storage.StringValue(string(id))
				}
				return storage.FixtureRecord{ID: id, Fields: fields}
			}
			fixture.Objects = []storage.FixtureObject{
				{Name: "Product2", Records: []storage.FixtureRecord{{ID: "01t000000000001", Fields: map[string]storage.Value{"Name": storage.StringValue("p")}}}},
				{Name: "PricebookEntry", Records: []storage.FixtureRecord{{ID: entry, Fields: map[string]storage.Value{"Product2Id": storage.IDValue("01t000000000001"), "UnitPrice": storage.DecimalValue("1"), "IsActive": storage.BooleanValue(true)}}}},
				{Name: tc.parent, Records: []storage.FixtureRecord{parent(tc.ids[0]), parent(tc.ids[1])}},
			}
			if err := storage.ApplyFixture(&org, fixture); err != nil {
				t.Fatal(err)
			}
			storage.EnsureStandardObject(&org, tc.line)
			line := org.Objects[tc.line]
			line.Definition.WorkflowRules = []storage.WorkflowRule{{Name: "Write", Active: true, Formula: `Description = "refuse"`, FieldUpdates: []storage.WorkflowFieldUpdate{{Name: "Write", Field: tc.write, LiteralValue: tc.value}}}}
			line.Definition.FlowRules = []storage.FlowRule{{Name: "Refuse", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create", Formula: `Description = "refuse"`, Steps: []storage.FlowStep{{Kind: "customError", CustomError: storage.FlowCustomError{Name: "Refuse", Messages: []storage.FlowCustomErrorMessage{{Message: "refused"}}}}}}}
			org.Objects[tc.line] = line
			row := func(parent storage.ID, note string) storage.Record {
				return storage.Record{Object: tc.line, Fields: map[string]storage.Value{tc.link: storage.IDValue(parent), "PricebookEntryId": storage.IDValue(entry), "Quantity": storage.DecimalValue("1"), "UnitPrice": storage.DecimalValue("10"), "Description": storage.StringValue(note)}}
			}
			engine := NewEngine(&org)
			results := engine.Insert([]storage.Record{row(tc.ids[0], "refuse"), row(tc.ids[1], "keep")})
			if results[0].Success || results[0].Error != "refused" || !results[1].Success {
				t.Fatalf("results: %+v", results)
			}
			for i, want := range []string{"500", "10"} {
				got := org.Objects[tc.parent].Records[tc.ids[i]].Fields[tc.total]
				if !summaryValuesEqual(got, storage.DecimalValue(want)) {
					t.Errorf("parent %d: %s = %+v, want %s", i, tc.total, got, want)
				}
			}
		})
	}
}
