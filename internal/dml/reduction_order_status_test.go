package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// nulls_order_reduction_order_lookup/org.tsv captures a reduction accepted
// after the original order is activated at API 62.0 and 67.0.
func TestReductionOrderAfterActivatingImportedOriginal(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.ApplyProjectOrgShape(&org, []string{"ReductionOrders"})
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, "Order")
			engine := NewEngine(&org)

			account := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{
				"Name": storage.StringValue("Reduction account"),
			}}})[0]
			if !account.Success {
				t.Fatalf("insert account: %+v", account)
			}
			const originalID storage.ID = "801000000000101"
			order, _ := storage.EnsureMutableObjectRecords(&org, "Order")
			order.PutRecord(originalID, storage.Record{ID: originalID, Object: "Order", Fields: map[string]storage.Value{
				"AccountId":     storage.IDValue(account.ID),
				"EffectiveDate": storage.DateValue("2026-01-01"),
				"Status":        storage.StringValue("Draft"),
				"StatusCode":    storage.StringValue("Draft"),
			}})
			reduction := storage.Record{Object: "Order", Fields: map[string]storage.Value{
				"AccountId":        storage.IDValue(account.ID),
				"EffectiveDate":    storage.DateValue("2026-01-01"),
				"Status":           storage.StringValue("Draft"),
				"IsReductionOrder": storage.BooleanValue(true),
				"OriginalOrderId":  storage.IDValue(originalID),
			}}
			draft := engine.Insert([]storage.Record{reduction})[0]
			if draft.Success || draft.StatusCode != "FIELD_INTEGRITY_EXCEPTION" || len(draft.Fields) != 1 || draft.Fields[0] != "OriginalOrderId" {
				t.Fatalf("insert reduction against draft original: %+v", draft)
			}
			activated := engine.Update([]storage.Record{{ID: originalID, Object: "Order", Fields: map[string]storage.Value{
				"Status": storage.StringValue("Activated"),
			}}})[0]
			if !activated.Success {
				t.Fatalf("activate original: %+v", activated)
			}
			if result := engine.Insert([]storage.Record{reduction})[0]; !result.Success {
				t.Fatalf("insert reduction against activated original: %+v", result)
			}
		})
	}
}
