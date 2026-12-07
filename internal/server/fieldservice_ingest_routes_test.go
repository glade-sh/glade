package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// R5G3-23 captured the same REST, composite and Bulk ingest behavior at both versions.
func TestFieldServiceShiftValidationRoutes(t *testing.T) {
	const invalid = `{"StartTime":"2027-01-04T13:00:00.000Z","EndTime":"2027-01-04T13:00:00.000Z"}`
	const expectedError = `[{"errorCode":"FIELD_INTEGRITY_EXCEPTION","fields":["EndTime"],"message":"The End Time must be later than the Start Time.: End Time"}]`
	for _, version := range []string{"62.0", "67.0"} {
		t.Run(version, func(t *testing.T) {
			org := testOrg()
			storage.EnsureStandardObject(&org, "Shift")
			handler := New(&org)
			root := "/services/data/v" + version
			path := root + "/sobjects/Shift"
			t.Run("rest", func(t *testing.T) {
				response := fieldServiceRouteRequest(handler, http.MethodPost, path, "application/json", invalid)
				assertFieldServiceJSON(t, response, http.StatusBadRequest, expectedError)
			})
			t.Run("composite", func(t *testing.T) {
				body := fmt.Sprintf(`{"allOrNone":false,"compositeRequest":[{"method":"POST","url":%q,"referenceId":"shift","body":%s}]}`, path, invalid)
				response := fieldServiceRouteRequest(handler, http.MethodPost, root+"/composite", "application/json", body)
				assertFieldServiceJSON(t, response, http.StatusOK, `{"compositeResponse":[{"body":`+expectedError+`,"httpHeaders":{},"httpStatusCode":400,"referenceId":"shift"}]}`)
			})
			t.Run("bulk", func(t *testing.T) {
				data := "StartTime,EndTime\n2027-01-04T13:00:00.000Z,2027-01-04T13:00:00.000Z\n"
				response := runFieldServiceIngest(t, handler, root, "Shift", data, 1)
				assertFieldServiceFailedResults(t, version, "Shift", response.Body.String())
			})
		})
	}
}

func TestFieldServiceWorkOrderLinePricebookRoutes(t *testing.T) {
	for _, version := range []string{"62.0", "67.0"} {
		t.Run(version, func(t *testing.T) {
			org := testOrg()
			for _, name := range []string{"WorkOrder", "WorkOrderLineItem", "Pricebook2", "PricebookEntry"} {
				storage.EnsureStandardObject(&org, name)
			}
			const orderID = "0WO000000000001"
			const entryID = "01u000000000001"
			seedFieldServiceLookup(&org, "WorkOrder", orderID, "Pricebook2Id", "01s000000000001")
			seedFieldServiceLookup(&org, "PricebookEntry", entryID, "Pricebook2Id", "01s000000000002")
			handler := New(&org)
			root := "/services/data/v" + version
			entryless := fmt.Sprintf(`{"WorkOrderId":%q}`, orderID)
			incompatible := fmt.Sprintf(`{"WorkOrderId":%q,"PricebookEntryId":%q}`, orderID, entryID)
			t.Run("rest", func(t *testing.T) {
				path := root + "/sobjects/WorkOrderLineItem"
				response := fieldServiceRouteRequest(handler, http.MethodPost, path, "application/json", entryless)
				var result struct{ Success bool }
				if response.Code != http.StatusCreated || json.Unmarshal(response.Body.Bytes(), &result) != nil || !result.Success {
					t.Fatalf("entryless response = %d %s", response.Code, response.Body)
				}
				response = fieldServiceRouteRequest(handler, http.MethodPost, path, "application/json", incompatible)
				var errors []salesforceError
				if response.Code != http.StatusBadRequest || json.Unmarshal(response.Body.Bytes(), &errors) != nil {
					t.Fatalf("incompatible response = %d %s", response.Code, response.Body)
				}
				assertPricebookRouteErrors(t, errors)
			})
			t.Run("collection", func(t *testing.T) {
				const attributes = `"attributes":{"type":"WorkOrderLineItem"}`
				body := fmt.Sprintf(`{"allOrNone":false,"records":[{%s,%s,{%s,%s]}`, attributes, entryless[1:], attributes, incompatible[1:])
				response := fieldServiceRouteRequest(handler, http.MethodPost, root+"/composite/sobjects", "application/json", body)
				var records []struct {
					Success bool
					Errors  []struct {
						StatusCode string
						Fields     []string
					}
				}
				if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &records) != nil || len(records) != 2 {
					t.Fatalf("collection response = %d %s", response.Code, response.Body)
				}
				for _, record := range records {
					if record.Success {
						t.Fatalf("collection unexpectedly succeeded: %s", response.Body)
					}
					var errors []salesforceError
					for _, entry := range record.Errors {
						errors = append(errors, salesforceError{ErrorCode: entry.StatusCode, Fields: entry.Fields})
					}
					assertPricebookRouteErrors(t, errors)
				}
			})
			t.Run("bulk", func(t *testing.T) {
				data := fmt.Sprintf("WorkOrderId,PricebookEntryId\n%s,\n%s,%s\n", orderID, orderID, entryID)
				response := runFieldServiceIngest(t, handler, root, "WorkOrderLineItem", data, 2)
				normalized := strings.NewReplacer(orderID, "<parent>", entryID, "<entry>").Replace(response.Body.String())
				assertFieldServiceFailedResults(t, version, "WorkOrderLineItem", normalized)
			})
		})
	}
}

func assertFieldServiceFailedResults(t *testing.T, version, object, body string) {
	t.Helper()
	runs := map[string]bool{}
	for _, row := range readBulkWriteEvidence(t, "org.tsv", 13) {
		if row[0] != "insert-invalid" || row[1] != version || row[2] != object || row[4] != "failedResults" {
			continue
		}
		var captured string
		if err := json.Unmarshal([]byte(row[12]), &captured); err != nil {
			t.Fatal(err)
		}
		if body != captured {
			t.Errorf("failed results = %q, native run %s returned %q", body, row[3], captured)
		}
		runs[row[3]] = true
	}
	if !runs["1"] || !runs["2"] {
		t.Fatal("missing native failed results capture")
	}
}

func seedFieldServiceLookup(org *storage.OrgState, name string, id storage.ID, field string, target storage.ID) {
	object := org.Objects[name]
	object.PutRecord(id, storage.Record{ID: id, Object: name, Fields: map[string]storage.Value{field: storage.IDValue(target)}})
	org.Objects[name] = object
}

func assertPricebookRouteErrors(t *testing.T, errors []salesforceError) {
	t.Helper()
	if len(errors) != 2 {
		t.Fatalf("got %d errors, want 2: %#v", len(errors), errors)
	}
	for _, entry := range errors {
		if entry.ErrorCode != "FIELD_INTEGRITY_EXCEPTION" || !reflect.DeepEqual(entry.Fields, []string{"PricebookEntryId"}) {
			t.Fatalf("error = %#v, want field integrity error on PricebookEntryId", entry)
		}
	}
}

func runFieldServiceIngest(t *testing.T, handler http.Handler, root, object, data string, failed int) *httptest.ResponseRecorder {
	t.Helper()
	base := root + "/jobs/ingest"
	createBody := fmt.Sprintf(`{"object":%q,"operation":"insert","contentType":"CSV"}`, object)
	if object == "WorkOrderLineItem" {
		createBody = fmt.Sprintf(`{"object":%q,"operation":"insert","contentType":"CSV","lineEnding":"LF"}`, object)
	}
	response := fieldServiceRouteRequest(handler, http.MethodPost, base, "application/json", createBody)
	var job struct{ ID string }
	if (response.Code != http.StatusOK && response.Code != http.StatusCreated) || json.Unmarshal(response.Body.Bytes(), &job) != nil || job.ID == "" {
		t.Fatalf("create ingest job = %d %s", response.Code, response.Body)
	}
	path := base + "/" + job.ID
	response = fieldServiceRouteRequest(handler, http.MethodPut, path+"/batches", "text/csv", data)
	if response.Code != http.StatusCreated && response.Code != http.StatusNoContent && response.Code != http.StatusOK {
		t.Fatalf("upload ingest data = %d %s", response.Code, response.Body)
	}
	response = fieldServiceRouteRequest(handler, http.MethodPatch, path, "application/json", `{"state":"UploadComplete"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("close ingest job = %d %s", response.Code, response.Body)
	}
	response = fieldServiceRouteRequest(handler, http.MethodGet, path, "", "")
	var completed struct {
		State                  string
		NumberRecordsProcessed int
		NumberRecordsFailed    int
	}
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &completed) != nil ||
		completed.State != "JobComplete" || completed.NumberRecordsProcessed != failed || completed.NumberRecordsFailed != failed {
		t.Fatalf("completed ingest job = %d %s", response.Code, response.Body)
	}
	response = fieldServiceRouteRequest(handler, http.MethodGet, path+"/failedResults", "", "")
	if response.Code != http.StatusOK {
		t.Fatalf("failed ingest results = %d %s", response.Code, response.Body)
	}
	return response
}

func fieldServiceRouteRequest(handler http.Handler, method, path, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	return response
}

func assertFieldServiceJSON(t *testing.T, response *httptest.ResponseRecorder, status int, expected string) {
	t.Helper()
	var got, want any
	if response.Code != status || json.Unmarshal(response.Body.Bytes(), &got) != nil ||
		json.Unmarshal([]byte(expected), &want) != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("response = %d %s, want %d %s", response.Code, response.Body, status, expected)
	}
}
