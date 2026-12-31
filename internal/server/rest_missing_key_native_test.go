package server

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The earlier answer stays below API 50.0, and of two missing keys the one of
// the first relationship name is reported.
func missingParentKeyOrderAndVersion(t *testing.T, org *storage.OrgState) {
	t.Helper()
	two := org.Clone()
	lines := two.Objects["MsgR__c"]
	lines.Definition.Fields = maps.Clone(lines.Definition.Fields)
	lines.Definition.Fields["Alt__c"] = storage.Field{APIName: "Alt__c", Type: storage.FieldReference, ReferenceTo: []string{"MsgP__c"}, RelationshipName: "Alt__r"}
	two.Objects["MsgR__c"] = lines
	s := New(&two)
	raw := requestFields{"Par__r": json.RawMessage(`{"Key__c":"second"}`), "Alt__r": json.RawMessage(`{"Key__c":"first"}`)}
	record, err := (&Server{Org: new(storage.OrgState)}).recordFromRawFields("MsgR__c", "", raw)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	for range 40 {
		failure := s.resolveExternalParents(r, "v50.0", record, raw)
		if failure == nil || !strings.Contains(failure.Message, "external ID: first ") {
			t.Fatalf("%+v", failure)
		}
	}
	if failure := s.resolveExternalParents(r, "v49.0", record, raw); failure != nil {
		t.Errorf("below 50.0: %+v", failure)
	}
}

// A parent named by an external Id that no record holds. NATIVE
// server/testdata/conformance/rest_lookup_bad_ids/keys.tsv key01-key06, which
// posted these keys through the lookup's relationship.
func TestRESTMissingExternalKeyNativeConformance(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/rest_lookup_bad_ids/keys.tsv")
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]string{"key01": "none", "key02": "a&b", "key03": "a?b", "key04": "a#b", "key05": "a/b", "key06": "a%b"}
	org := storage.NewOrgState()
	org.Objects["MsgP__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "MsgP__c", KeyPrefix: "a00", Fields: map[string]storage.Field{
			"Name":   {APIName: "Name", Type: storage.FieldString},
			"Key__c": {APIName: "Key__c", Type: storage.FieldString, Length: 80, ExternalID: true},
		}},
		Records: map[storage.ID]storage.Record{},
	}
	org.Objects["MsgR__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "MsgR__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
			"Name":   {APIName: "Name", Type: storage.FieldString},
			"Par__c": {APIName: "Par__c", Label: "Par__c", Type: storage.FieldReference, Required: true, ReferenceTo: []string{"MsgP__c"}, RelationshipName: "Par__r"},
		}, Relations: []storage.Relationship{{Field: "Par__c", ParentObjects: []string{"MsgP__c"}, ParentRelationship: "Par__r", RestrictedDelete: true}}},
		Records: map[storage.ID]storage.Record{},
	}
	handler := New(&org)
	missingParentKeyOrderAndVersion(t, &org)
	compared := 0
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:] {
		row := strings.Split(line, "\t")
		id, api, outcome := row[0], row[1], row[5]
		compared++
		_, body, ok := strings.Cut(outcome, `\n`)
		var want []salesforceError
		if err := json.Unmarshal([]byte(body), &want); !ok || err != nil || len(want) != 1 {
			t.Fatalf("%s: row %q (%v)", id, outcome, err)
		}
		rec := neighborJSONRequest(t, handler, http.MethodPost, "/services/data/v"+api+"/sobjects/MsgR__c", map[string]any{"Name": "x", "Par__r": map[string]any{"Key__c": keys[id]}})
		var got []salesforceError
		if err := json.Unmarshal(rec.Body.Bytes(), &got); rec.Code != http.StatusBadRequest || err != nil || len(got) != 1 {
			t.Errorf("%s at %s: HTTP %d, %s", id, api, rec.Code, rec.Body)
			continue
		}
		if got[0].ErrorCode != want[0].ErrorCode || got[0].Message != want[0].Message || !slices.Equal(got[0].Fields, want[0].Fields) {
			t.Errorf("%s at %s: got %+v, want %+v", id, api, got[0], want[0])
		}
	}
	if compared != 24 || len(handler.Org.Objects["MsgR__c"].Records) != 0 {
		t.Fatalf("compared %d rows, %d records written", compared, len(handler.Org.Objects["MsgR__c"].Records))
	}
}

// A key finds its parent without regard to case. NATIVE the keyFound and keyCase
// rows of the messages capture: 201 at API 50.0, 62.0, 67.0 and 68.0.
func TestRESTExternalKeyFindsParentNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		org := storage.NewOrgState()
		org.Objects["MsgP__c"] = storage.ObjectState{
			Definition: storage.ObjectDefinition{APIName: "MsgP__c", KeyPrefix: "a00", Fields: map[string]storage.Field{
				"Name":   {APIName: "Name", Type: storage.FieldString},
				"Key__c": {APIName: "Key__c", Type: storage.FieldString, Length: 80, ExternalID: true, Unique: true},
			}},
			Records: map[storage.ID]storage.Record{},
		}
		org.Objects["MsgR__c"] = storage.ObjectState{
			Definition: storage.ObjectDefinition{APIName: "MsgR__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
				"Name":   {APIName: "Name", Type: storage.FieldString},
				"Par__c": {APIName: "Par__c", Type: storage.FieldReference, Required: true, ReferenceTo: []string{"MsgP__c"}, RelationshipName: "Par__r"},
			}},
			Records: map[storage.ID]storage.Record{},
		}
		handler := New(&org)
		path := "/services/data/v" + api + "/sobjects/"
		post := func(object string, body map[string]any) *httptest.ResponseRecorder {
			return neighborJSONRequest(t, handler, http.MethodPost, path+object, body)
		}
		if rec := post("MsgP__c", map[string]any{"Name": "p", "Key__c": "found"}); rec.Code != http.StatusCreated {
			t.Fatalf("parent: HTTP %d, %s", rec.Code, rec.Body)
		}
		rec := post("MsgP__c", map[string]any{"Name": "p", "Key__c": "found"})
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "duplicate value found: Key__c duplicates value on record with id: ") {
			t.Errorf("second parent: HTTP %d, %s", rec.Code, rec.Body)
		}
		for _, key := range []string{"found", "FOUND"} {
			if rec := post("MsgR__c", map[string]any{"Name": key, "Par__r": map[string]any{"Key__c": key}}); rec.Code != http.StatusCreated {
				t.Errorf("%s at %s: HTTP %d, %s", key, api, rec.Code, rec.Body)
			}
		}
		var parent storage.ID
		for id := range handler.Org.Objects["MsgP__c"].Records {
			parent = id
		}
		for _, row := range handler.Org.Objects["MsgR__c"].Records {
			if value := row.Fields["Par__c"]; value.ID != parent {
				t.Errorf("saved %+v, parent %s", row.Fields, parent)
			}
		}
		if len(handler.Org.Objects["MsgR__c"].Records) != 2 {
			t.Errorf("%d records at %s", len(handler.Org.Objects["MsgR__c"].Records), api)
		}
	}
}
