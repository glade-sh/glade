package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestOrderAccountClearPreservesStoredAccount(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Order")
	engine := NewEngine(&org)
	account := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Order customer"),
	}}})[0]
	if !account.Success {
		t.Fatalf("insert account: %+v", account)
	}
	order := engine.Insert([]storage.Record{{Object: "Order", Fields: map[string]storage.Value{
		"AccountId": storage.IDValue(account.ID), "EffectiveDate": storage.DateValue("2026-01-01"), "Status": storage.StringValue("Draft"),
	}}})[0]
	if !order.Success {
		t.Fatalf("insert order: %+v", order)
	}
	update := engine.Update([]storage.Record{{Object: "Order", ID: order.ID, ExplicitNulls: map[string]bool{"AccountId": true}}})[0]
	// l1_order_returns/org.tsv rows 2–5 record an empty field list.
	if update.Success || update.StatusCode != "REQUIRED_FIELD_MISSING" || update.Error != "Select an account." || len(update.Fields) != 0 {
		t.Errorf("clear account: %+v", update)
	}
	saved, _ := org.Objects["Order"].Records[order.ID].GetField("AccountId")
	if idFromStorageValue(saved) != account.ID {
		t.Errorf("saved account = %v, want %v", saved, account.ID)
	}
}
