package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// The six MultiCurrency rows for these fields in whole_org_digest_facets/org.tsv
// come from versioned sObject describes of this Developer scratch definition.
func TestWholeOrgCurrencyRESTDescribeNativeConformance(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "FinanceTransaction")
	org.Objects["DigestProbe__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "DigestProbe__c", Fields: map[string]storage.Field{
			"Amount__c": {APIName: "Amount__c", Type: storage.FieldDecimal, DisplayType: "CURRENCY", Precision: 16, Scale: 2},
		},
	}}
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "MultiCurrency"})
	handler := New(&org)
	defer handler.Close()
	for major := 50; major <= 68; major++ {
		version := fmt.Sprintf("%d.0", major)
		for _, object := range []string{"FinanceTransaction", "DigestProbe__c"} {
			t.Run(version+"/"+object, func(t *testing.T) {
				field := readRESTCurrencyField(t, handler, "/services/data/v"+version+"/sobjects/"+object+"/describe")
				editable := object == "DigestProbe__c"
				if field["nillable"] != editable || field["createable"] != true || field["updateable"] != editable {
					t.Errorf("nillable=%v createable=%v updateable=%v, want %t/true/%t", field["nillable"], field["createable"], field["updateable"], editable, editable)
				}
				if choices, ok := field["picklistValues"].([]any); !ok || len(choices) != 1 {
					t.Errorf("picklistValues=%v, want one currency", field["picklistValues"])
				}
			})
		}
	}
}

func readRESTCurrencyField(t *testing.T, handler *Server, path string) map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s returned %d", path, rec.Code)
	}
	var payload struct{ Fields []map[string]any }
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	for _, field := range payload.Fields {
		if field["name"] == "CurrencyIsoCode" {
			return field
		}
	}
	t.Fatalf("GET %s omitted CurrencyIsoCode", path)
	return nil
}

func TestFixtureCurrencyChoicesAcrossDescribeAndStorage(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "FinanceTransaction")
	fixture := storage.Fixture{
		Org: storage.FixtureOrg{Features: []string{"MultiCurrency"}},
		Objects: []storage.FixtureObject{{Name: "CurrencyType", Records: []storage.FixtureRecord{
			{ID: "01L000000000002", Fields: map[string]storage.Value{"IsoCode": storage.StringValue("EUR"), "IsActive": storage.BooleanValue(true)}},
			{ID: "01L000000000003", Fields: map[string]storage.Value{"IsoCode": storage.StringValue("USD"), "IsActive": storage.BooleanValue(true), "IsCorporate": storage.BooleanValue(true)}},
		}}},
	}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	entries := org.Objects["FinanceTransaction"].Definition.Fields["CurrencyIsoCode"].PicklistValues
	if len(entries) != 2 || entries[0].Value != "EUR" || entries[1].Value != "USD" || !entries[1].Default {
		t.Errorf("stored currency choices = %v", entries)
	}
	handler := New(&org)
	defer handler.Close()
	field := readRESTCurrencyField(t, handler, financeTransactionPath+"/describe")
	choices := field["picklistValues"].([]any)
	if len(choices) != 2 || choices[0].(map[string]any)["value"] != "EUR" || choices[1].(map[string]any)["value"] != "USD" {
		t.Errorf("REST currency choices = %v", choices)
	}
	req := httptest.NewRequest("POST", "/lightning/wire/getPicklistValues", strings.NewReader(`{"fieldApiName":"FinanceTransaction.CurrencyIsoCode","recordTypeId":"012000000000001"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var wire struct {
		Data struct{ Values []struct{ Value string } }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &wire); err != nil {
		t.Fatal(err)
	}
	if rec.Code != 200 || len(wire.Data.Values) != 2 || wire.Data.Values[0].Value != "EUR" || wire.Data.Values[1].Value != "USD" {
		t.Errorf("Lightning currency choices = %v (HTTP %d)", wire.Data.Values, rec.Code)
	}
	requireRecordProbeAnonymousSuccess(t, handler, "67.0", `
		List<Schema.PicklistEntry> entries = Schema.SObjectType.FinanceTransaction.fields.CurrencyIsoCode.getDescribe().getPicklistValues();
		System.assertEquals(2, entries.size());
		System.assertEquals('EUR', entries[0].getValue());
		System.assertEquals('USD', entries[1].getValue());
	`)

}

func TestRESTLeadDefaultedCurrencyWithFoldedKey(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Lead")
	storage.ApplyOrgShape(&org, []string{"MultiCurrency"})
	lead := org.Objects["Lead"]
	lead.Definition = lead.Definition.Clone()
	lead.Definition.Fields["currencyisocode"] = lead.Definition.Fields["CurrencyIsoCode"]
	delete(lead.Definition.Fields, "CurrencyIsoCode")
	const id = "00Q000000000001"
	lead.PutRecord(id, storage.Record{ID: id, Object: "Lead", Fields: map[string]storage.Value{"currencyisocode": storage.StringValue("USD")}, InsertDefaults: map[string]storage.Value{"currencyisocode": storage.StringValue("USD")}})
	org.Objects["Lead"] = lead
	handler := New(&org)
	defer handler.Close()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/services/data/v62.0/sobjects/Lead/"+id, nil))
	var row map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &row); err != nil {
		t.Fatal(err)
	}
	if _, duplicate := row["currencyisocode"]; duplicate || row["CurrencyIsoCode"] != "USD" {
		t.Fatal("expected one defaulted CurrencyIsoCode field with USD")
	}
}
