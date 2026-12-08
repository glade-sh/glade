package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestInsertDirectContactRelation(t *testing.T) {
	for _, shape := range []string{"plain", "multiple"} {
		t.Run(shape, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			var features []string
			if shape == "multiple" {
				features = []string{"ContactsToMultipleAccounts"}
			}
			storage.ApplyOrgShape(&org, features)
			e := NewEngine(&org)
			insert := func(name string, fields map[string]storage.Value) storage.ID {
				t.Helper()
				row := e.Insert([]storage.Record{{Object: name, Fields: fields}})[0]
				if !row.Success {
					t.Fatal(row.Error)
				}
				return row.ID
			}
			parent := insert("Account", map[string]storage.Value{"Name": storage.StringValue("Parent")})
			member := insert("Contact", map[string]storage.Value{"LastName": storage.StringValue("Member"), "AccountId": storage.IDValue(parent)})
			insert("Contact", map[string]storage.Value{"LastName": storage.StringValue("Private")})
			rows := org.Objects["AccountContactRelation"].Records
			if shape == "plain" {
				if len(rows) != 0 {
					t.Fatalf("unexpected relationships: %d", len(rows))
				}
				return
			}
			if len(rows) != 1 {
				t.Fatalf("relationships: got %d, want 1", len(rows))
			}
			for _, row := range rows {
				if !row.Fields["IsDirect"].Boolean || !storage.IDsEqual(idFromStorageValue(row.Fields["AccountId"]), parent) || !storage.IDsEqual(idFromStorageValue(row.Fields["ContactId"]), member) {
					t.Fatalf("incorrect generated relationship: %+v", row)
				}
			}
		})
	}
}

func TestUpdateContactPrimaryAccountRelations(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyOrgShape(&org, []string{"ContactsToMultipleAccounts"})
	e := NewEngine(&org)

	accounts := e.Insert([]storage.Record{
		{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Old")}},
		{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("New")}},
	})
	for _, row := range accounts {
		if !row.Success {
			t.Fatal(row.Error)
		}
	}
	oldAccount, newAccount := accounts[0].ID, accounts[1].ID
	contact := e.Insert([]storage.Record{{Object: "Contact", Fields: map[string]storage.Value{
		"LastName": storage.StringValue("Member"), "AccountId": storage.IDValue(oldAccount),
	}}})[0]
	if !contact.Success {
		t.Fatal(contact.Error)
	}
	relations := func() map[storage.ID]storage.Record {
		out := make(map[storage.ID]storage.Record)
		for _, row := range org.Objects["AccountContactRelation"].Records {
			if !row.System.IsDeleted && storage.IDsEqual(idFromStorageValue(row.Fields["ContactId"]), contact.ID) {
				out[idFromStorageValue(row.Fields["AccountId"])] = row
			}
		}
		return out
	}
	oldRelation := relations()[oldAccount].ID
	if oldRelation == "" {
		t.Fatal("initial direct relationship missing")
	}
	move := func(accountID storage.ID) {
		t.Helper()
		row := e.Update([]storage.Record{{Object: "Contact", ID: contact.ID, Fields: map[string]storage.Value{
			"AccountId": storage.IDValue(accountID),
		}}})[0]
		if !row.Success {
			t.Fatal(row.Error)
		}
	}
	move(newAccount)
	rows := relations()
	if len(rows) != 2 || rows[oldAccount].ID != oldRelation || rows[oldAccount].Fields["IsDirect"].Boolean || !rows[newAccount].Fields["IsDirect"].Boolean {
		t.Fatalf("incorrect relationships after reassignment: %+v", rows)
	}
	move(oldAccount)
	rows = relations()
	if len(rows) != 2 || rows[oldAccount].ID != oldRelation || !rows[oldAccount].Fields["IsDirect"].Boolean || rows[newAccount].Fields["IsDirect"].Boolean {
		t.Fatalf("incorrect relationships after promotion: %+v", rows)
	}
}
