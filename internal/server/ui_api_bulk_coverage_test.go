package server

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Salesforce documents a 201 response that contains the created record.
// https://developer.salesforce.com/docs/platform/lwc/guide/reference-create-record.html
// https://developer.salesforce.com/docs/platform/user-interface/guide/ui-api-errors.html
func TestUIAPIRecordCreateDocumentedResponse(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	path := serverTestDataPath + "/ui-api/records"

	rec := neighborHTTPRequest(handler, http.MethodPost, path, "application/json", `{"apiName":`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed record input: HTTP %d, want 400", rec.Code)
	}
	if len(org.Objects["Account"].Records) != 0 {
		t.Fatal("malformed input created a record")
	}

	const name = "UI API coverage account"
	rec = neighborJSONRequest(t, handler, http.MethodPost, path, map[string]any{
		"apiName": "Account",
		"fields":  map[string]string{"Name": name},
	})
	var record struct {
		ID      string
		APIName string
		Fields  struct{ Name struct{ Value string } }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &record); rec.Code != http.StatusCreated || err != nil ||
		record.ID == "" || record.APIName != "Account" || record.Fields.Name.Value != name {
		t.Fatalf("create record: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}

	rec = neighborHTTPRequest(handler, http.MethodGet, serverTestDataPath+"/sobjects/Account/"+record.ID, "", "")
	var stored struct{ Name string }
	if err := json.Unmarshal(rec.Body.Bytes(), &stored); rec.Code != http.StatusOK || err != nil || stored.Name != name {
		t.Fatalf("read created record: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}
}

// The Bulk API documents that an upsert requires an external ID field, and
// that closed jobs no longer accept CSV uploads.
// https://developer.salesforce.com/docs/platform/api-asynch/guide/create-job.html
// https://developer.salesforce.com/docs/platform/api-asynch/guide/close-job.html
func TestBulkIngestRejectsInvalidJobRequests(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	for _, tc := range []struct{ name, body string }{
		{"missing external ID", `{"object":"Account","operation":"upsert"}`},
		{"non-external ID field", `{"object":"Account","operation":"upsert","externalIdFieldName":"Description"}`},
		{"invalid content type", `{"object":"Account","operation":"insert","contentType":"JSON"}`},
		{"invalid operation", `{"object":"Account","operation":"create"}`},
		{"invalid line ending", `{"object":"Account","operation":"insert","lineEnding":"CR"}`},
		{"numeric line ending", `{"object":"Account","operation":"insert","lineEnding":1}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := neighborHTTPRequest(handler, http.MethodPost, bulkIngestTestPath, "application/json", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("create job: HTTP %d, want HTTP 400", rec.Code)
			}
		})
	}
	if len(handler.bulkIngestJobs) != 0 {
		t.Fatal("invalid request created an ingest job")
	}

	id := uploadBulkIngestTestJob(t, handler, "Original account")
	completeBulkIngestTestJob(t, handler, id)
	path := bulkIngestTestPath + "/" + id + "/batches"
	rec := neighborHTTPRequest(handler, http.MethodPut, path, "text/csv", "Name\nSecond account\n")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("upload to completed job: HTTP %d, want HTTP 400", rec.Code)
	}
	if len(org.Objects["Account"].Records) != 1 {
		t.Fatal("rejected upload modified the number of committed accounts")
	}
}

// The Bulk API create and job-info responses return the chosen lineEnding.
// https://developer.salesforce.com/docs/platform/api-asynch/guide/create-job.html
// https://developer.salesforce.com/docs/platform/api-asynch/guide/get-job-info.html
func TestBulkIngestJobLineEnding(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	for _, tc := range []struct {
		name, body, want string
	}{
		{"default LF", `{"object":"Account","operation":"insert"}`, "LF"},
		{"explicit CRLF", `{"object":"Account","operation":"insert","lineEnding":"CRLF"}`, "CRLF"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := neighborHTTPRequest(handler, http.MethodPost, bulkIngestTestPath, "application/json", tc.body)
			var created struct{ ID, LineEnding string }
			if err := json.Unmarshal(rec.Body.Bytes(), &created); rec.Code != http.StatusOK || err != nil || created.ID == "" {
				t.Fatalf("create job: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
			}
			if created.LineEnding != tc.want {
				t.Errorf("create job lineEnding = %q, want %q", created.LineEnding, tc.want)
			}
			rec = neighborHTTPRequest(handler, http.MethodGet, bulkIngestTestPath+"/"+created.ID, "", "")
			var stored struct{ LineEnding string }
			if err := json.Unmarshal(rec.Body.Bytes(), &stored); rec.Code != http.StatusOK || err != nil || stored.LineEnding != tc.want {
				t.Errorf("get job lineEnding = %q, want %q (HTTP %d, %v)", stored.LineEnding, tc.want, rec.Code, err)
			}
		})
	}
}

func TestUIAPIRecordCreateTrailingData(t *testing.T) {
	for _, suffix := range []string{" trailing", "{}"} {
		org := testOrg()
		handler := New(&org)
		rec := neighborHTTPRequest(handler, http.MethodPost, serverTestDataPath+"/ui-api/records", "application/json", `{"apiName":"Account","fields":{"Name":"Trailing input"}}`+suffix)
		if rec.Code != http.StatusBadRequest || len(org.Objects["Account"].Records) != 0 {
			t.Errorf("suffix %q: status %d, accounts %d", suffix, rec.Code, len(org.Objects["Account"].Records))
		}
	}
}
