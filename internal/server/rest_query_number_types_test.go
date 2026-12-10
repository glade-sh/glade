package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

func TestRESTQueryNumberTypesNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/rest-query-number-types/"
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	accounts := org.Objects["Account"]
	for i, fields := range []map[string]storage.Value{
		{"Name": storage.StringValue("Sample Account for Entitlements")},
		{"Name": storage.StringValue("GpR1 One"), "Industry": storage.StringValue("Technology"), "NumberOfEmployees": storage.IntegerValue(10)},
		{"Name": storage.StringValue("GpR1 Two"), "NumberOfEmployees": storage.IntegerValue(20)},
	} {
		id := storage.ID(fmt.Sprintf("001%012d", i+1))
		accounts.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: fields})
	}
	org.Objects["Account"] = accounts

	custom := storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "GpNb__c", KeyPrefix: "a0N",
		Fields: map[string]storage.Field{
			"Name":    {APIName: "Name", Type: storage.FieldString},
			"Val__c":  {APIName: "Val__c", Type: storage.FieldDecimal},
			"Text__c": {APIName: "Text__c", Type: storage.FieldString},
		},
	}}
	var ids []string
	for i := range 4 {
		id := storage.ID(fmt.Sprintf("a0N%012d", i+1))
		custom.PutRecord(id, storage.Record{ID: id, Object: "GpNb__c", Fields: map[string]storage.Value{
			"Name": storage.StringValue(fmt.Sprintf("GpR1 nb %d", i)), "Val__c": storage.DecimalValue(strconv.Itoa(i % 2)),
		}})
		ids = append(ids, fmt.Sprintf("@n%d", i), string(id))
	}
	org.Objects["GpNb__c"] = custom
	seedIDs := strings.NewReplacer(ids...)
	h := New(&org)
	t.Cleanup(func() { h.Close() })

	cases := testutil.ReadCaptureTSV(t, dir+"cases.tsv")[1:]
	if len(cases) != 4 {
		t.Fatalf("got %d native request cases, want 4", len(cases))
	}
	requests := map[string]string{}
	for _, c := range cases {
		if len(c) != 6 || c[2] != "rest" || c[3] != "GET" {
			t.Fatalf("invalid REST request case %v", c)
		}
		for major := 50; major <= 68; major++ {
			api := fmt.Sprintf("%d.0", major)
			path := strings.ReplaceAll(c[4], "{api}", api)
			requests[c[1]+"/"+api+"/"+c[0]] = path + "?q=" + url.QueryEscape(c[5])
		}
	}
	table, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range strings.Split(strings.TrimSuffix(string(table), "\n"), "\n")[1:] {
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 {
			t.Fatalf("org.tsv:%d: malformed observation", i+2)
		}
		key := strings.Join(row[:3], "/")
		path, ok := requests[key]
		if !ok {
			t.Fatalf("org.tsv:%d: unexpected or duplicate observation %s", i+2, key)
		}
		delete(requests, key)
		t.Run(key, func(t *testing.T) {
			status, body, ok := strings.Cut(row[3], `\n`)
			if !ok {
				t.Fatalf("org.tsv:%d: missing HTTP response body", i+2)
			}
			rec := restQueryRequest(h, path, "")
			if fmt.Sprintf("HTTP %d", rec.Code) != status {
				t.Fatalf("org.tsv:%d: got HTTP %d %s, want %s", i+2, rec.Code, rec.Body, status)
			}
			want := seedIDs.Replace(body)
			if !reflect.DeepEqual(decodeQueryNumberBody(t, rec.Body.String()), decodeQueryNumberBody(t, want)) {
				t.Fatalf("org.tsv:%d: got %s\nwant %s", i+2, rec.Body, want)
			}
		})
	}
	if len(requests) != 0 {
		t.Fatalf("missing %d native observations", len(requests))
	}

	// The older API window admits the captured Number read. A text field or
	// a different ordering retains the existing unsupported-version response.
	t.Run("historical admission controls", func(t *testing.T) {
		for _, query := range []string{
			"SELECT Name, Text__c FROM GpNb__c ORDER BY Name",
			"SELECT Name, Val__c FROM GpNb__c ORDER BY Name DESC",
		} {
			rec := restQueryRequest(h, restQueryPath("50.0", "query", query), "")
			assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "unsupported API version v50.0")
		}
	})
}

func decodeQueryNumberBody(t *testing.T, body string) any {
	t.Helper()
	if !json.Valid([]byte(body)) {
		t.Fatalf("invalid JSON body %q", body)
	}
	var value any
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		t.Fatal(err)
	}
	return value
}
