package gladecli

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDBSchemaRefreshPreservesLegacyCurrencyRecordDefault(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	path := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, path)
	seed := filepath.Join(root, "seed.json")
	const id = "a99000000000001"
	writeTestFile(t, seed, `{"objects":[{"name":"UpgradeLocal__c","records":[{"id":"`+id+`"}]}]}`)
	run("seed", seed)
	writeTestFile(t, seed, `{"org":{"features":["MultiCurrency"]},"objects":[]}`)
	run("seed", seed)

	// The generated choice survives SQLite serialization as a describe
	// default. A saved row still gets its currency from the execution context.
	object, row := loadCurrencyDefaultProbe(t, path, id)
	field := object.Definition.Fields["CurrencyIsoCode"]
	if len(field.PicklistValues) != 1 || field.PicklistValues[0].Value != "USD" || !field.PicklistValues[0].Default {
		t.Fatalf("seeded currency choices = %v, want one default USD", field.PicklistValues)
	}
	if value, ok := storage.DefaultValueForRecordField(object.Definition, row, field); ok {
		t.Fatalf("generated currency supplied static record default %v", value)
	}

	// Older databases persist an explicit picklist default without a provenance marker.
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`update object_definitions
		set definition_json = json_set(cast(definition_json as text), '$.fields.CurrencyIsoCode.picklistValues',
			json('[{"value":"USD","label":"U.S. Dollar","active":true,"default":true}]'))
		where name = 'UpgradeLocal__c'`)
	if err != nil {
		t.Fatal(err)
	}

	writeProjectWithWidgetField(t, root, "Refreshed__c")
	requireDBQueryRejectsDestructiveRefresh(t, root, path, "SELECT Id FROM UpgradeLocal__c", "UpgradeLocal__c")
	object, row = loadCurrencyDefaultProbe(t, path, id)
	value, ok := storage.DefaultValueForRecordField(object.Definition, row, object.Definition.Fields["CurrencyIsoCode"])
	if !ok || !storage.ValuesEqual(value, storage.StringValue("USD")) {
		t.Errorf("saved record default = %+v (present %t), want USD", value, ok)
	}
}

func loadCurrencyDefaultProbe(t *testing.T, path string, id storage.ID) (storage.ObjectState, storage.Record) {
	t.Helper()
	store, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	object := org.Objects["UpgradeLocal__c"]
	row, found := object.Records[id]
	if !found {
		t.Fatal("refresh lost the saved row")
	}
	return object, row
}

func TestDBSchemaRefreshPreservesLegacyFinanceTransaction(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	path := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, path)
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"org":{"features":["MultiCurrency"]},"objects":[]}`)
	run("seed", seed)
	const id = "a99000000000001"
	writeTestFile(t, seed, `{"objects":[{"name":"FinanceTransaction","records":[{"id":"`+id+`"}]}]}`)
	run("seed", seed)

	// Older releases did not add CurrencyIsoCode when a seed first created
	// FinanceTransaction after MultiCurrency had already been enabled.
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`UPDATE object_definitions
		SET definition_json = json_remove(cast(definition_json as text), '$.fields.CurrencyIsoCode')
		WHERE name = 'FinanceTransaction'`)
	if err != nil {
		t.Fatal(err)
	}

	writeProjectWithWidgetField(t, root, "Refreshed__c")
	var result struct{ Records []struct{ ID string } }
	decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id FROM FinanceTransaction"), "db query", &result)
	if len(result.Records) != 1 || result.Records[0].ID != id {
		t.Fatalf("query after schema refresh returned %+v, want saved row %s", result.Records, id)
	}
	field := savedFinanceCurrency(t, db)
	if len(field.PicklistValues) != 1 || field.PicklistValues[0].Value != "USD" {
		t.Error("legacy refresh did not persist the active USD choice")
	}
}

func TestDBSchemaRefreshPreservesSavedFinanceCurrency(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	path := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, path)
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"org":{"features":["MultiCurrency"]},"objects":[{"name":"FinanceTransaction","records":[{"id":"a99000000000001"}]}]}`)
	run("seed", seed)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`UPDATE object_definitions SET definition_json = json_set(cast(definition_json as text),
	  '$.fields.CurrencyIsoCode.picklistValues', json('[{"value":"EUR","label":"Euro","active":true,"default":true}]'),
	  '$.fields.CurrencyIsoCode.createable', json('false'))
	  WHERE name = 'FinanceTransaction'`)
	if err != nil {
		t.Fatal(err)
	}
	writeProjectWithWidgetField(t, root, "Refreshed__c")
	run("query", "--json", "SELECT Id FROM FinanceTransaction")
	field := savedFinanceCurrency(t, db)
	if len(field.PicklistValues) != 1 || field.PicklistValues[0].Value != "EUR" || !field.PicklistValues[0].Default || storage.FieldFlagValue(field.Createable, true) {
		t.Errorf("refresh lost saved EUR choice, default or createable flag")
	}
}

func savedFinanceCurrency(t *testing.T, db *sql.DB) storage.Field {
	t.Helper()
	var raw string
	if err := db.QueryRow(`SELECT json_extract(cast(definition_json as text), '$.fields.CurrencyIsoCode')
	    FROM object_definitions WHERE name = 'FinanceTransaction'`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var field storage.Field
	if err := json.Unmarshal([]byte(raw), &field); err != nil {
		t.Fatal(err)
	}
	return field
}
