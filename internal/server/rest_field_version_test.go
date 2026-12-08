package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestRESTDescribeKnowledgeFieldVersions(t *testing.T) {
	f, err := os.Open("../apextest/testdata/conformance/knowledge_version_fields/org.tsv")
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
	server := newRESTWindowProject(t, true)
	count := 0
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("bad row: %q", row)
		}
		if row[1] != "describe" {
			continue
		}
		count++
		parts := strings.SplitN(row[2], ".", 2)
		if len(parts) != 2 {
			t.Fatalf("bad field: %q", row[2])
		}
		t.Run(row[0]+"/"+row[2], func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+row[0]+"/sobjects/"+parts[0]+"/describe", nil)
			req.Header.Set("Content-Type", "application/json")
			server.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
			var payload struct {
				Fields []struct {
					Name string `json:"name"`
				} `json:"fields"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			found := false
			for _, field := range payload.Fields {
				if field.Name == parts[1] {
					found = true
				}
			}
			if found != (row[3] == "true") {
				t.Errorf("%s present=%v, want %s", parts[1], found, row[3])
			}
		})
	}
	if count == 0 {
		t.Fatal("no REST describe rows")
	}
}

// Replay the route-matched query rows, including queries that return no records.
func TestRESTKnowledgeVersionFieldsNativeConformance(t *testing.T) {
	f, err := os.Open("../apextest/testdata/conformance/knowledge_version_fields/org.tsv")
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
	server := newRESTWindowProject(t, true)
	count := 0
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("bad row: %q", row)
		}
		if row[1] != "soql" {
			continue
		}
		count++
		parts := strings.SplitN(row[2], ".", 2)
		if len(parts) != 2 {
			t.Fatalf("bad field: %q", row[2])
		}
		t.Run(row[0]+"/"+row[2], func(t *testing.T) {
			query := "SELECT " + parts[1] + " FROM " + parts[0] + " LIMIT 1"
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+row[0]+"/query?q="+url.QueryEscape(query), nil)
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, req)
			if strings.HasPrefix(row[3], "ERROR|") {
				var errors []salesforceError
				if err := json.Unmarshal(rec.Body.Bytes(), &errors); err != nil {
					t.Fatal(err)
				}
				if rec.Code != http.StatusBadRequest || len(errors) != 1 || errors[0].ErrorCode != "INVALID_FIELD" || errors[0].Message != strings.TrimPrefix(row[3], "ERROR|") {
					t.Fatalf("status %d, body %s; want %s", rec.Code, rec.Body.String(), row[3])
				}
			} else if row[3] == "OK|ROWS=0" {
				var result struct {
					TotalSize *int `json:"totalSize"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				if rec.Code != http.StatusOK || result.TotalSize == nil || *result.TotalSize != 0 {
					t.Fatalf("status %d, body %s", rec.Code, rec.Body.String())
				}
			} else {
				t.Fatalf("unknown outcome %q", row[3])
			}
		})
	}
	if count == 0 {
		t.Fatal("no REST query rows")
	}
}
