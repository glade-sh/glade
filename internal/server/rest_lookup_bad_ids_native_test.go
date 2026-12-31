package server

import (
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE server/testdata/conformance/rest_lookup_bad_ids/org.tsv and prefix.tsv.
func TestRESTLookupBadIDNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/rest_lookup_bad_ids/"
	cells := func(name string) [][]string {
		data, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		var rows [][]string
		for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:] {
			rows = append(rows, strings.Split(line, "\t"))
		}
		return rows
	}
	values := map[string]any{}
	for _, row := range append(cells("cases.tsv"), cells("prefix_cases.tsv")...) {
		var payload struct {
			Request struct {
				Body map[string]any `json:"body"`
			} `json:"request"`
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(row[2], "inline:")), &payload); err != nil {
			t.Fatal(err)
		}
		values[row[0]] = payload.Request.Body["Par__c"]
	}
	org := storage.NewOrgState()
	org.Objects["MsgP__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "MsgP__c", KeyPrefix: "a00", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}},
		Records:    map[storage.ID]storage.Record{},
	}
	org.Objects["MsgR__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "MsgR__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
			"Name":   {APIName: "Name", Type: storage.FieldString},
			"Par__c": {APIName: "Par__c", Label: "Par__c", Type: storage.FieldReference, Required: true, ReferenceTo: []string{"MsgP__c"}, RelationshipName: "Par__r"},
		}, Relations: []storage.Relationship{{Field: "Par__c", ParentObjects: []string{"MsgP__c"}, ParentRelationship: "Par__r", RestrictedDelete: true}}},
		Records: map[storage.ID]storage.Record{},
	}
	// The rows of other prefixes need objects that hold them.
	for name, prefix := range map[string]string{"MsgS__c": "a02", "MsgT__c": "a03"} {
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name, KeyPrefix: prefix}, Records: map[storage.ID]storage.Record{}}
	}
	handler := New(&org)
	compared := 0
	for _, row := range append(cells("org.tsv"), cells("prefix.tsv")...) {
		id, api, outcome := row[0], row[1], row[5]
		if !slices.Contains([]string{"50.0", "62.0", "67.0", "68.0"}, api) {
			continue
		}
		compared++
		_, body, ok := strings.Cut(outcome, `\n`)
		var want []salesforceError
		if err := json.Unmarshal([]byte(body), &want); !ok || err != nil || len(want) != 1 {
			t.Fatalf("%s: row %q (%v)", id, outcome, err)
		}
		rec := neighborJSONRequest(t, handler, http.MethodPost, "/services/data/v"+api+"/sobjects/MsgR__c", map[string]any{"Name": "x", "Par__c": values[id]})
		var got []salesforceError
		if err := json.Unmarshal(rec.Body.Bytes(), &got); rec.Code != http.StatusBadRequest || err != nil || len(got) != 1 {
			t.Errorf("%s at %s: HTTP %d, %s", id, api, rec.Code, rec.Body)
			continue
		}
		if got[0].ErrorCode != want[0].ErrorCode || got[0].Message != want[0].Message || !slices.Equal(got[0].Fields, want[0].Fields) {
			t.Errorf("%s at %s: got %+v, want %+v", id, api, got[0], want[0])
		}
	}
	// Lightning createRecord refuses the same value and writes nothing.
	rec := neighborJSONRequest(t, handler, http.MethodPost, "/lightning/wire/createRecord", map[string]any{"apiName": "MsgR__c", "fields": map[string]any{"Name": "x", "Par__c": "abc&def"}})
	if !strings.Contains(rec.Body.String(), "id value of incorrect type") || len(handler.Org.Objects["MsgR__c"].Records) != 0 {
		t.Errorf("createRecord: HTTP %d, %s", rec.Code, rec.Body)
	}
	if compared != 80 {
		t.Fatalf("compared %d rows", compared)
	}
}
