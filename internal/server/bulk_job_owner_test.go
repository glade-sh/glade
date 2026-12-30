package server

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Bulk results hold the uploaded rows and the errors of their records. They are
// for the user who made the job and for users who may manage data integrations,
// which an administrator may.
func TestBulkUploadResultsBelongToTheirCreator(t *testing.T) {
	f := signedInServer(t, "Standard User", "65.0", 1)
	other := f
	other.actor = "005000000000abc"
	users := f.s.Org.Objects["User"]
	profile := users.Records[f.actor].Fields["ProfileId"]
	users.PutRecord(other.actor, storage.Record{Object: "User", ID: other.actor, Fields: map[string]storage.Value{"ProfileId": profile, "IsActive": storage.BooleanValue(true)}})
	f.s.Org.Objects["User"] = users
	administrator := f
	administrator.actor = defaultLocalUserID

	csv := func(user signedInFixture, method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, f.base+path, strings.NewReader(body))
		request.Header.Set("Content-Type", "text/csv")
		request.Header.Set("X-Glade-User-Id", string(user.actor))
		recorder := httptest.NewRecorder()
		f.s.ServeHTTP(recorder, request)
		return recorder
	}
	created := f.request("POST", "jobs/ingest", `{"object":"Entry__c","operation":"insert","contentType":"CSV","lineEnding":"LF"}`)
	var job struct{ ID string }
	if err := json.Unmarshal(created.Body.Bytes(), &job); err != nil || job.ID == "" {
		t.Fatalf("create job = HTTP %d: %s", created.Code, created.Body)
	}
	v2 := "jobs/ingest/" + job.ID
	wantMissing := func(what string, response *httptest.ResponseRecorder) {
		t.Helper()
		if response.Code != http.StatusNotFound || strings.Contains(response.Body.String(), "Private row") {
			t.Errorf("%s by another user = HTTP %d: %.200s", what, response.Code, response.Body)
		}
	}
	wantMissing("upload", csv(other, "PUT", v2+"/batches", "Name\nForeign row\n"))
	if response := csv(f, "PUT", v2+"/batches", "Name\nPrivate row\n"); response.Code != http.StatusCreated {
		t.Fatalf("upload = HTTP %d: %s", response.Code, response.Body)
	}
	wantMissing("abort", other.request("PATCH", v2, `{"state":"Aborted"}`))
	if response := f.request("PATCH", v2, `{"state":"UploadComplete"}`); response.Code != http.StatusOK {
		t.Fatalf("complete = HTTP %d: %s", response.Code, response.Body)
	}
	for _, path := range []string{"", "/successfulResults", "/failedResults", "/unprocessedrecords"} {
		wantMissing("GET"+path, csv(other, "GET", v2+path, ""))
		for name, user := range map[string]signedInFixture{"the creator": f, "an administrator": administrator} {
			if response := csv(user, "GET", v2+path, ""); response.Code != http.StatusOK {
				t.Errorf("GET%s by %s = HTTP %d: %.200s", path, name, response.Code, response.Body)
			}
		}
	}
	wantMissing("delete", csv(other, "DELETE", v2, ""))

	// The right can also come from a permission set.
	sets := f.s.Org.Objects["PermissionSet"]
	sets.PutRecord("0PS000000000abc", storage.Record{Object: "PermissionSet", ID: "0PS000000000abc", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Integrations"), "PermissionsManageDataIntegrations": storage.BooleanValue(true)}})
	f.s.Org.Objects["PermissionSet"] = sets
	assignments := f.s.Org.Objects["PermissionSetAssignment"]
	assignments.PutRecord("0Pa000000000abc", storage.Record{Object: "PermissionSetAssignment", ID: "0Pa000000000abc", Fields: map[string]storage.Value{
		"AssigneeId": storage.IDValue(other.actor), "PermissionSetId": storage.IDValue("0PS000000000abc")}})
	f.s.Org.Objects["PermissionSetAssignment"] = assignments
	if response := csv(other, "GET", v2+"/successfulResults", ""); response.Code != http.StatusOK {
		t.Errorf("results for a user who manages integrations = HTTP %d: %.200s", response.Code, response.Body)
	}
	assignments.DeleteRecord("0Pa000000000abc")
	f.s.Org.Objects["PermissionSetAssignment"] = assignments

	// Bulk API v1 keeps results by job ID too.
	v1 := func(user signedInFixture, method, path, contentType, body string) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, "/services/async/65.0/job"+path, strings.NewReader(body))
		request.Header.Set("Content-Type", contentType)
		request.Header.Set("X-Glade-User-Id", string(user.actor))
		recorder := httptest.NewRecorder()
		f.s.ServeHTTP(recorder, request)
		return recorder
	}
	var made struct {
		ID string `xml:"id"`
	}
	response := v1(f, "POST", "", "application/xml", "<jobInfo><operation>insert</operation><object>Entry__c</object><contentType>CSV</contentType></jobInfo>")
	if err := xml.Unmarshal(response.Body.Bytes(), &made); err != nil || made.ID == "" {
		t.Fatalf("v1 job = HTTP %d: %s", response.Code, response.Body)
	}
	jobPath := "/" + made.ID
	if response = v1(f, "POST", jobPath+"/batch", "text/csv", "Name\nPrivate row\n"); response.Code != http.StatusCreated {
		t.Fatalf("v1 batch = HTTP %d: %s", response.Code, response.Body)
	}
	made.ID = ""
	if err := xml.Unmarshal(response.Body.Bytes(), &made); err != nil || made.ID == "" {
		t.Fatalf("v1 batch: %s", response.Body)
	}
	for _, path := range []string{jobPath + "/batch/" + made.ID, jobPath + "/batch/" + made.ID + "/result"} {
		if response := v1(f, "GET", path, "", ""); response.Code != http.StatusOK {
			t.Errorf("v1 GET %s by the creator = HTTP %d: %.200s", path, response.Code, response.Body)
		}
		if response := v1(administrator, "GET", path, "", ""); response.Code != http.StatusOK {
			t.Errorf("v1 GET %s by an administrator = HTTP %d: %.200s", path, response.Code, response.Body)
		}
		wantMissing("v1 GET "+path, v1(other, "GET", path, "", ""))
	}
	wantMissing("v1 batch", v1(other, "POST", jobPath+"/batch", "text/csv", "Name\nForeign row\n"))
	wantMissing("v1 close", v1(other, "POST", jobPath, "application/xml", "<jobInfo><state>Closed</state></jobInfo>"))
}
