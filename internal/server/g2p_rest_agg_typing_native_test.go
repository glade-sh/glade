package server

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestG2PRESTAggregateTypingNative(t *testing.T) {
	const evidence = "testdata/conformance/g2p_rest_agg_typing/org.tsv"
	data, err := os.ReadFile(evidence)
	if err != nil {
		t.Fatal(err)
	}

	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	custom := storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "GpAgg__c", KeyPrefix: "a01",
		Fields: map[string]storage.Field{
			"Name":   {APIName: "Name", Type: storage.FieldString},
			"Num__c": {APIName: "Num__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 18, Scale: 2, ScaleSpecified: true},
			"Int__c": {APIName: "Int__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 18, ScaleSpecified: true},
			"Cur__c": {APIName: "Cur__c", Type: storage.FieldDecimal, DisplayType: "CURRENCY", Precision: 16, Scale: 2, ScaleSpecified: true},
			"D__c":   {APIName: "D__c", Type: storage.FieldDate},
		},
	}}
	var urlReplacements []string
	for i, seed := range []struct {
		name                  string
		number, integer, cost storage.Value
		date                  storage.Value
	}{
		{"GpA", storage.DecimalValue("1.5"), storage.IntegerValue(1), storage.IntegerValue(100), storage.DateValue("2024-01-15")},
		{"GpB", storage.DecimalValue("2.25"), storage.IntegerValue(2), storage.DecimalValue("0.5"), storage.DateValue("2023-12-31")},
		{"GpC", storage.IntegerValue(10), storage.IntegerValue(3), storage.DecimalValue("19.99"), storage.DateValue("2025-06-01")},
		{"GpD", storage.DecimalValue("-0.75"), storage.IntegerValue(0), storage.NullValue(), storage.NullValue()},
		{"GpE", storage.DecimalValue("1234567890123.45"), storage.IntegerValue(123456789012345678), storage.DecimalValue("12345678901234.56"), storage.DateValue("2020-02-29")},
	} {
		id := storage.ID(fmt.Sprintf("a01%012d", i+1))
		custom.PutRecord(id, storage.Record{ID: id, Object: "GpAgg__c", Fields: map[string]storage.Value{
			"Name": storage.StringValue(seed.name), "Num__c": seed.number, "Int__c": seed.integer, "Cur__c": seed.cost, "D__c": seed.date,
		}})
		urlReplacements = append(urlReplacements, "/GpAgg__c/"+string(id), "/GpAgg__c/[ID]")
	}
	org.Objects["GpAgg__c"] = custom

	for i, seed := range []struct {
		revenue   storage.Value
		employees int64
	}{
		{storage.IntegerValue(1000), 7},
		{storage.DecimalValue("2500.5"), 12},
	} {
		id := storage.ID(fmt.Sprintf("001%012d", i+1))
		addAccountForTest(&org, id, fmt.Sprintf("GpAggAcc%d", i+1))
		fields := org.Objects["Account"].Records[id].Fields
		fields["AnnualRevenue"] = seed.revenue
		fields["NumberOfEmployees"] = storage.IntegerValue(seed.employees)
		urlReplacements = append(urlReplacements, "/Account/"+string(id), "/Account/[ID]")
	}
	scrubURLs := strings.NewReplacer(urlReplacements...)
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	header, rows, _ := strings.Cut(strings.TrimSuffix(string(data), "\n"), "\n")
	if header != "id\tapi\troute\trun\tquery\toutcome" {
		t.Fatalf("%s: unexpected header", evidence)
	}
	lines := strings.Split(rows, "\n")
	if len(lines) != 13*4*2 {
		t.Fatalf("%s: got %d native rows, want 104", evidence, len(lines))
	}
	for i, row := range lines {
		cols := strings.SplitN(row, "\t", 6)
		if len(cols) != 6 || cols[2] != "rest" {
			t.Fatalf("%s:%d: invalid row", evidence, i+2)
		}
		t.Run(strings.Join([]string{cols[1], cols[0], cols[3]}, "/"), func(t *testing.T) {
			status, expected, _ := strings.Cut(cols[5], "\\n")
			rec := restQueryRequest(handler, restQueryPath(cols[1], "query", cols[4]), "")
			if fmt.Sprintf("HTTP %d", rec.Code) != status {
				t.Fatalf("%s:%d: got HTTP %d, want %s", evidence, i+2, rec.Code, status)
			}
			got := scrubURLs.Replace(rec.Body.String())
			if !reflect.DeepEqual(decodeRESTAggregateTypingJSON(t, got), decodeRESTAggregateTypingJSON(t, expected)) {
				t.Errorf("%s:%d: got %s; native %s", evidence, i+2, got, expected)
			}
		})
	}
}

func decodeRESTAggregateTypingJSON(t *testing.T, body string) any {
	t.Helper()
	if !json.Valid([]byte(body)) {
		t.Fatalf("invalid JSON: %q", body)
	}
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}
