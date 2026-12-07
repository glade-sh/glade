package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func emailTransactionFixture(t *testing.T, run func(*testing.T, *Engine)) {
	t.Helper()
	for _, mode := range []string{"standalone", "ambient"} {
		t.Run(mode, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "EmailMessage")
			storage.EnsureStandardObject(&org, "EmailMessageRelation")
			engine := NewEngine(&org)
			engine.DeferAutomation = true
			if mode == "ambient" {
				engine.IsolationJournal = storage.NewIsolationJournal(&org)
			}
			run(t, &engine)
		})
	}
}

func emailTransactionMessage(subject string, addressed bool) storage.Record {
	message := storage.Record{Object: "EmailMessage", Fields: map[string]storage.Value{
		"Subject": storage.StringValue(subject), "Status": storage.StringValue("3"),
	}}
	if addressed {
		message.Fields["ToAddress"] = storage.StringValue("recipient@example.invalid")
		message.Fields["ToIds"] = storage.ListValue(storage.IDValue(storage.DefaultUserID))
	}
	return message
}

func TestEmailTransactionRestoresSummaryUpdates(t *testing.T) {
	for _, parent := range []string{"same parent", "different parent"} {
		t.Run(parent, func(t *testing.T) {
			emailTransactionFixture(t, func(t *testing.T, engine *Engine) {
				storage.EnsureStandardObject(engine.Org, "Case")
				cases := engine.Org.Objects["Case"]
				const count = "MessageCount__c"
				cases.Definition.Fields[count] = storage.Field{
					APIName: count, Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: "EmailMessage.ParentId",
				}
				first := storage.ID("500000000000001")
				second := first
				if parent == "different parent" {
					second = storage.ID("500000000000002")
				}
				for _, id := range []storage.ID{first, second} {
					cases.PutRecord(id, storage.Record{ID: id, Object: "Case", Fields: map[string]storage.Value{count: storage.IntegerValue(0)}})
				}
				engine.Org.Objects["Case"] = cases
				occupyEmailRelation(t, engine.Org, 2)
				accepted := emailTransactionMessage("Accepted", true)
				accepted.Fields["ParentId"] = storage.IDValue(first)
				rejected := emailTransactionMessage("Rejected", true)
				rejected.Fields["ParentId"] = storage.IDValue(second)
				results := engine.Insert([]storage.Record{accepted, rejected})
				if !results[0].Success || results[1].StatusCode != "DUPLICATE_VALUE" {
					t.Fatalf("message results: %+v", results)
				}
				stored := engine.Org.Objects["Case"].Records
				if stored[first].Fields[count].Integer != 1 || (first != second && stored[second].Fields[count].Integer != 0) {
					t.Errorf("stored Case totals after rollback: %v, %v", stored[first].Fields[count], stored[second].Fields[count])
				}
				updates := engine.TakeSummaryUpdates()
				if len(updates) != 1 || updates[0].Object != "Case" || updates[0].Before.ID != first || updates[0].After.ID != first ||
					updates[0].Before.Fields[count].Integer != 0 || updates[0].After.Fields[count].Integer != 1 {
					t.Fatalf("queued parent updates = %+v, want the successful row's 0 to 1 change only", updates)
				}
			})
		})
	}
}
