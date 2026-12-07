package dml

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestEmailTransactionRetryAfterSQLiteReload(t *testing.T) {
	emailTransactionFixture(t, func(t *testing.T, e *Engine) {
		occupied := occupyEmailRelation(t, e.Org, 2)
		path := filepath.Join(t.TempDir(), "org.db")
		store, err := storage.OpenSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		// Also exercise the unchanged-store fast path: after the failed
		// message the records and successful allocation counters are identical.
		if err := store.Save(*e.Org); err != nil {
			t.Fatal(err)
		}
		message := emailTransactionMessage("Two recipients", true)
		message.Fields["ToAddress"] = storage.StringValue("first@example.invalid;second@example.invalid")
		message.Fields["ToIds"] = storage.ListValue(storage.IDValue(storage.DefaultUserID), storage.IDValue(storage.DefaultUserID))
		if got := e.Insert([]storage.Record{message})[0]; got.Success || got.StatusCode != "DUPLICATE_VALUE" {
			t.Fatalf("collision: %+v", got)
		}
		if err := store.SaveIfChanged(*e.Org); err != nil {
			t.Fatal(err)
		}
		reloaded, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		fresh := NewEngine(&reloaded)
		retry := fresh.Insert([]storage.Record{message})[0]
		if !retry.Success || retry.ID != emailFixtureID(t, &reloaded, "EmailMessage", 1) {
			t.Fatalf("retry after SQLite round-trip: %+v", retry)
		}
		relations := reloaded.Objects["EmailMessageRelation"].Records
		if len(relations) != 3 || relations[occupied.ID].Fields["EmailMessageId"].ID != "" {
			t.Fatalf("relations after retry: %+v", relations)
		}
		for _, slot := range []int{1, 3} {
			if got := relations[emailFixtureID(t, &reloaded, "EmailMessageRelation", uint64(slot))].Fields["EmailMessageId"].ID; got != retry.ID {
				t.Errorf("relation slot %d points to %s, want %s", slot, got, retry.ID)
			}
		}
	})
}

func TestEmailTransactionOuterRollbackPreservesEarlierReportsAndSummary(t *testing.T) {
	emailTransactionFixture(t, func(t *testing.T, e *Engine) {
		const subject = "Duplicate subject"
		row := emailTransactionMessage(subject, true)
		messages := e.Org.Objects["EmailMessage"]
		messages.Definition.DuplicateRules = []storage.DuplicateRule{{
			Name: "ReportSubject", Object: "EmailMessage", Active: true, ActionOnInsert: "Allow",
			OperationsOnInsert: []string{"Report"}, MatchRules: []storage.MatchingRule{{
				Object: "EmailMessage", Name: "SameSubject", Status: "Active",
				Items: []storage.MatchingRuleItem{{Field: "Subject", Method: "Exact", BlankBehavior: "NullNotAllowed"}},
			}},
		}}
		e.Org.Objects["EmailMessage"] = messages
		e.Options.EnforceDuplicateRules = true
		storage.EnsureStandardObject(e.Org, "Case")
		cases := e.Org.Objects["Case"]
		const count = "MessageCount__c"
		cases.Definition.Fields[count] = storage.Field{APIName: count, Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: "EmailMessage.ParentId"}
		parent := storage.ID("500000000000001")
		cases.PutRecord(parent, storage.Record{Object: "Case", ID: parent, Fields: map[string]storage.Value{count: storage.IntegerValue(0)}})
		e.Org.Objects["Case"] = cases
		if seed := e.Insert([]storage.Record{emailTransactionMessage(subject, false)})[0]; !seed.Success {
			t.Fatalf("duplicate-match seed: %+v", seed)
		}
		row.Fields["ParentId"] = storage.IDValue(parent)
		before := e.Insert([]storage.Record{row})[0]
		if !before.Success {
			t.Fatalf("prior insert: %+v", before)
		}
		abort := errors.New("abort outer transaction")
		if err := e.WithTransaction(func(inner *Engine) error {
			got := inner.Insert([]storage.Record{row})[0]
			if !got.Success || inner.Org.Objects["Case"].Records[parent].Fields[count].Integer != 2 {
				t.Fatalf("inner insert: %+v, count=%v", got, inner.Org.Objects["Case"].Records[parent].Fields[count])
			}
			return abort
		}); !errors.Is(err, abort) {
			t.Fatalf("WithTransaction returned %v, want abort", err)
		}
		if len(e.Org.Objects["EmailMessage"].Records) != 2 || len(e.Org.Objects["EmailMessageRelation"].Records) != 1 ||
			e.Org.Objects["Case"].Records[parent].Fields[count].Integer != 1 {
			t.Error("outer rollback did not restore the messages, relations and parent")
		}
		updates := e.TakeSummaryUpdates()
		if len(updates) != 1 || updates[0].Before.Fields[count].Integer != 0 || updates[0].After.Fields[count].Integer != 1 {
			t.Errorf("queued summary after outer rollback = %+v", updates)
		}
		reports := e.TakeDuplicateReports()
		if len(reports) != 1 || reports[0].RecordID != before.ID {
			t.Errorf("queued duplicate reports = %d, want only the prior message's report", len(reports))
		}
	})
}
