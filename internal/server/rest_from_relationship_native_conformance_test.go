package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const restFromRelationshipFixture = "testdata/conformance/rest-api-window/invalid-from-relationship/"

func TestRESTInvalidFromRelationshipNativeConformance(t *testing.T) {
	f, err := os.Open(restFromRelationshipFixture + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 20 {
		t.Fatalf("expected 19 captured APIs, got %d", len(rows)-1)
	}
	q, err := os.ReadFile(restFromRelationshipFixture + "query.soql")
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.EnableStandardSpreadSource()
	handler := New(&org)
	defer handler.Close()
	for _, row := range rows[1:] {
		t.Run(row[1], func(t *testing.T) {
			status, body, ok := strings.Cut(row[5], ";body=")
			if !ok || status != "http=400" {
				t.Fatalf("invalid native outcome: %s", row[5])
			}
			var want []salesforceError
			if err := json.Unmarshal([]byte(body), &want); err != nil {
				t.Fatal(err)
			}
			path := "/services/data/v" + row[1] + "/query?q=" + url.QueryEscape(strings.TrimSpace(string(q)))
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			var got []salesforceError
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("status %d invalid JSON: %v", rec.Code, err)
			}
			if rec.Code != http.StatusBadRequest || !reflect.DeepEqual(got, want) {
				t.Errorf("got %d %s, want 400 %s", rec.Code, rec.Body.String(), body)
			}
		})
	}
}

func TestRESTInvalidFromRelationshipUncapturedNeighborsMatchMain(t *testing.T) {
	raw, err := os.ReadFile(restFromRelationshipFixture + "query.soql")
	if err != nil {
		t.Fatal(err)
	}
	query := strings.TrimSpace(string(raw))
	org := storage.NewOrgState()
	org.EnableStandardSpreadSource()
	handler := New(&org)
	defer handler.Close()
	for _, tc := range []struct {
		name, query, contentType string
	}{
		{"different projection", strings.Replace(query, "SELECT Name", "SELECT Id", 1), "application/json"},
		{"two paths", strings.Replace(query, " LIMIT", ", Account.Owner owner LIMIT", 1), "application/json"},
		{"headerless", query, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/services/data/v57.0/query?q="+url.QueryEscape(tc.query), nil)
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			const mainBody = "[{\"errorCode\":\"NOT_FOUND\",\"message\":\"unsupported API version v57.0\"}]\n"
			if rec.Code != http.StatusNotFound || rec.Body.String() != mainBody {
				t.Fatalf("response differs from main: %d %s", rec.Code, rec.Body.String())
			}
		})
	}
}
