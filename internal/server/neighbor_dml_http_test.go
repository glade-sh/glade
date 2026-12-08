package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const neighborDMLObject = "JuniperRow__c"

type neighborHTTPNativeRow struct {
	id, api, route, outcome string
}

func neighborHTTPNativeRows(t *testing.T, family string) []neighborHTTPNativeRow {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata", "conformance", family, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 9
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) < 2 {
		t.Fatal("missing native outcomes")
	}
	rows := make([]neighborHTTPNativeRow, 0, len(records)-1)
	for _, record := range records[1:] {
		rows = append(rows, neighborHTTPNativeRow{record[0], record[1], record[2], record[5]})
	}
	return rows
}

func neighborHTTPVersionRows(t *testing.T, family string, casesPerVersion int) map[string][]neighborHTTPNativeRow {
	t.Helper()
	byVersion := make(map[string][]neighborHTTPNativeRow)
	seen := make(map[[3]string]bool)
	for _, row := range neighborHTTPNativeRows(t, family) {
		key := [3]string{row.id, row.api, row.route}
		if seen[key] {
			t.Fatalf("duplicate native case %v", key)
		}
		seen[key] = true
		byVersion[row.api] = append(byVersion[row.api], row)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		if count := len(byVersion[api]); count != casesPerVersion {
			t.Fatalf("%s at API %s has %d native cases, want %d", family, api, count, casesPerVersion)
		}
	}
	return byVersion
}

func neighborDMLServer() *Server {
	org := storage.NewOrgState()
	const parent = "JuniperParent__c"
	org.Objects[parent] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: parent, KeyPrefix: "a01",
			Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}},
		},
		Records: map[storage.ID]storage.Record{},
	}
	org.Objects[neighborDMLObject] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: neighborDMLObject, KeyPrefix: "a02",
			Fields: map[string]storage.Field{
				"Name":      {APIName: "Name", Type: storage.FieldString},
				"Parent__c": {APIName: "Parent__c", Label: "Parent__c", Type: storage.FieldReference, ReferenceTo: []string{parent}, RelationshipName: "Parent__r"},
				"Key__c":    {APIName: "Key__c", Type: storage.FieldString, Length: 5, ExternalID: true},
			},
			Relations: []storage.Relationship{
				{Field: "Parent__c", ParentObjects: []string{parent}, ParentRelationship: "Parent__r", SetNullOnDelete: true},
			},
		},
		Records: map[storage.ID]storage.Record{},
	}
	return New(&org)
}

func neighborHTTPRequest(handler *Server, method, path, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Glade-Client", "1")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func neighborJSONRequest(t *testing.T, handler *Server, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return neighborHTTPRequest(handler, method, path, "application/json", string(raw))
}

func neighborCompositeWrite(t *testing.T, handler *Server, base, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	rec := neighborJSONRequest(t, handler, http.MethodPost, base+"/composite", map[string]any{
		"allOrNone": false,
		"compositeRequest": []map[string]any{
			{"method": method, "url": path, "referenceId": "write", "body": body},
		},
	})
	var result struct {
		Responses []struct {
			Status int             `json:"httpStatusCode"`
			Body   json.RawMessage `json:"body"`
		} `json:"compositeResponse"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); rec.Code != http.StatusOK || err != nil || len(result.Responses) != 1 {
		t.Fatalf("composite: HTTP %d, %s (decode %v)", rec.Code, rec.Body, err)
	}
	response := httptest.NewRecorder()
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(result.Responses[0].Status)
	_, _ = response.Write(result.Responses[0].Body)
	return response
}

func neighborWriteError(t *testing.T, rec *httptest.ResponseRecorder, code, message, field string) {
	t.Helper()
	assertSalesforceError(t, rec, http.StatusBadRequest, code, message)
	var items []salesforceError
	if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(items[0].Fields, ","); items[0].Fields == nil || got != field {
		t.Errorf("fields = %q, want %q", got, field)
	}
}

func neighborAssertNoRows(t *testing.T, handler *Server, base, soql string) {
	t.Helper()
	rec := neighborHTTPRequest(handler, http.MethodGet, base+"/query?q="+url.QueryEscape(soql), "", "")
	var result struct {
		TotalSize *int `json:"totalSize"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); rec.Code != http.StatusOK || err != nil || result.TotalSize == nil || *result.TotalSize != 0 {
		t.Fatalf("query %q: HTTP %d, %s (decode %v), want zero rows", soql, rec.Code, rec.Body, err)
	}
}

func neighborBulkWriteFailure(t *testing.T, handler *Server, base, operation, externalField, column, value, code, message string) {
	t.Helper()
	body := map[string]string{"object": neighborDMLObject, "operation": operation, "contentType": "CSV"}
	if externalField != "" {
		body["externalIdFieldName"] = externalField
	}
	rec := neighborJSONRequest(t, handler, http.MethodPost, base+"/jobs/ingest", body)
	var job struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &job); (rec.Code != http.StatusOK && rec.Code != http.StatusCreated) || err != nil || job.ID == "" {
		t.Fatalf("bulk create: HTTP %d, %s (decode %v)", rec.Code, rec.Body, err)
	}
	path := base + "/jobs/ingest/" + url.PathEscape(job.ID)
	rec = neighborHTTPRequest(handler, http.MethodPut, path+"/batches", "text/csv", "Name,"+column+"\nBulk,"+value+"\n")
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated && rec.Code != http.StatusNoContent {
		t.Fatalf("bulk upload: HTTP %d, %s", rec.Code, rec.Body)
	}
	rec = neighborJSONRequest(t, handler, http.MethodPatch, path, map[string]string{"state": "UploadComplete"})
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
		t.Fatalf("bulk close: HTTP %d, %s", rec.Code, rec.Body)
	}
	rec = neighborHTTPRequest(handler, http.MethodGet, path, "", "")
	var result struct {
		State                  string `json:"state"`
		NumberRecordsProcessed int    `json:"numberRecordsProcessed"`
		NumberRecordsFailed    int    `json:"numberRecordsFailed"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); rec.Code != http.StatusOK || err != nil ||
		result.State != "JobComplete" || result.NumberRecordsProcessed != 1 || result.NumberRecordsFailed != 1 {
		t.Fatalf("bulk status: HTTP %d, %s (decode %v), want JobComplete with one failed row", rec.Code, rec.Body, err)
	}
	rec = neighborHTTPRequest(handler, http.MethodGet, path+"/failedResults", "", "")
	rows, err := csv.NewReader(rec.Body).ReadAll()
	if rec.Code != http.StatusOK || err != nil || len(rows) != 2 {
		t.Fatalf("bulk errors: HTTP %d, rows %v (decode %v)", rec.Code, rows, err)
	}
	for i, header := range rows[0] {
		if header == "sf__Error" && strings.Contains(rows[1][i], code) && strings.Contains(rows[1][i], message) {
			return
		}
	}
	t.Errorf("bulk error row = %v, want %s and %q", rows[1], code, message)
}
