package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestBulkIngestUpsertEmptyAndExplicitNull(t *testing.T) {
	org := testOrg()
	object := org.Objects["Account"]
	for id, externalID := range map[storage.ID]string{
		"001000000000001": "preserve",
		"001000000000002": "clear",
	} {
		object.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{
			"Name":           storage.StringValue(externalID),
			"Description":    storage.StringValue("Before"),
			"External_Id__c": storage.StringValue(externalID),
		}})
	}
	org.Objects["Account"] = object
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	rec := neighborHTTPRequest(handler, http.MethodPost, bulkIngestTestPath, "application/json",
		`{"object":"Account","operation":"upsert","externalIdFieldName":"External_Id__c"}`)
	var job struct{ ID string }
	if err := json.Unmarshal(rec.Body.Bytes(), &job); rec.Code != http.StatusOK || err != nil || job.ID == "" {
		t.Fatalf("create job: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}
	path := bulkIngestTestPath + "/" + job.ID
	rec = neighborHTTPRequest(handler, http.MethodPut, path+"/batches", "text/csv",
		"External_Id__c,Name,Description\npreserve,Preserve,\nclear,Clear,#N/A\n")
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload job: HTTP %d, %s", rec.Code, rec.Body)
	}
	rec = neighborHTTPRequest(handler, http.MethodPatch, path, "application/json", `{"state":"UploadComplete"}`)
	var closed struct{ State string }
	if err := json.Unmarshal(rec.Body.Bytes(), &closed); err != nil || rec.Code != http.StatusOK || closed.State != "UploadComplete" {
		t.Fatalf("close job: HTTP %d, %s", rec.Code, rec.Body)
	}
	rec = neighborHTTPRequest(handler, http.MethodGet, path, "", "")
	var completed struct {
		State                                       string
		NumberRecordsProcessed, NumberRecordsFailed int
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &completed); rec.Code != http.StatusOK || err != nil ||
		completed.State != "JobComplete" || completed.NumberRecordsProcessed != 2 || completed.NumberRecordsFailed != 0 {
		t.Fatalf("complete job: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}

	records := org.Objects["Account"].Records
	preserved := records["001000000000001"].Fields
	if preserved["Name"].String != "Preserve" || preserved["Description"].Kind != storage.ValueString || preserved["Description"].String != "Before" {
		t.Errorf("empty description cell changed the updated row: %#v", preserved)
	}
	cleared := records["001000000000002"]
	_, descriptionPresent := cleared.Fields["Description"]
	if cleared.Fields["Name"].String != "Clear" || descriptionPresent || !cleared.ExplicitNulls["Description"] {
		t.Error("#N/A did not clear the updated description")
	}
}

func TestUIAPIRecordCreatePreservesDecimalDigits(t *testing.T) {
	org := testOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Amount__c"] = storage.Field{
		APIName: "Amount__c", Type: storage.FieldDecimal, Precision: 18,
	}
	org.Objects["Account"] = account
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	const digits = "9007199254740993"
	rec := neighborHTTPRequest(handler, http.MethodPost, "/services/data/v65.0/ui-api/records", "application/json",
		`{"apiName":"Account","fields":{"Name":"Exact","Amount__c":`+digits+`}}`)
	var created struct {
		ID     storage.ID
		Fields struct {
			Amount struct{ Value json.Number } `json:"Amount__c"`
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); rec.Code != http.StatusCreated || err != nil || created.ID == "" {
		t.Fatalf("create record: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}
	if got := org.Objects["Account"].Records[created.ID].Fields["Amount__c"]; got.Kind != storage.ValueDecimal || got.Decimal != digits {
		t.Errorf("stored Amount__c = %#v, want %s", got, digits)
	}
	if got := created.Fields.Amount.Value.String(); got != digits {
		t.Errorf("response Amount__c = %q, want %q", got, digits)
	}
}

func TestUIAPIRecordCreateRejectsOverflow(t *testing.T) {
	org := testOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Amount__c"] = storage.Field{
		APIName: "Amount__c", Type: storage.FieldDecimal, Precision: 18, Scale: 2,
	}
	org.Objects["Account"] = account
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	count := len(account.Records)
	rec := neighborHTTPRequest(handler, http.MethodPost, "/services/data/v65.0/ui-api/records", "application/json",
		`{"apiName":"Account","fields":{"Name":"Overflow","Amount__c":1e309}}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"errorCode":"JSON_PARSER_ERROR"`) {
		t.Errorf("overflow: HTTP %d, %s", rec.Code, rec.Body)
	}
	if got := len(org.Objects["Account"].Records); got != count {
		t.Errorf("stored %d Accounts after rejected create, want %d", got, count)
	}
}

func TestCompositeJSONContentTypeDoesNotDuplicateChildContentType(t *testing.T) {
	handler := newRESTWindowProject(t, false)
	const outerPath = "/services/data/v64.0/composite"
	childPath := "/services/data/v64.0/query?q=" + url.QueryEscape("SELECT Id FROM Account")
	direct := httptest.NewRecorder()
	directRequest := httptest.NewRequest(http.MethodGet, childPath, nil)
	directRequest.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(direct, directRequest)
	if direct.Code != http.StatusOK {
		t.Fatalf("direct GET: HTTP %d, %s", direct.Code, direct.Body)
	}
	for _, tc := range []struct{ name, contentType string }{
		{"headerless", ""},
		{"JSON", "application/json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, outerPath,
				strings.NewReader(`{"compositeRequest":[{"method":"GET","url":"`+childPath+`","referenceId":"query"}]}`))
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			var response struct{ CompositeResponse []compositeSubresponse }
			if err := json.Unmarshal(rec.Body.Bytes(), &response); rec.Code != http.StatusOK || err != nil || len(response.CompositeResponse) != 1 {
				t.Fatalf("composite POST: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
			}
			if got := response.CompositeResponse[0].HTTPStatusCode; got != direct.Code {
				t.Errorf("composite GET: HTTP %d, want %d: %s", got, direct.Code, rec.Body)
			}
		})
	}
}
