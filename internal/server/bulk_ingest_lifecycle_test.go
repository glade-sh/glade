package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

var bulkIngestTestPath = serverTestDataPath + "/jobs/ingest"

func uploadBulkIngestTestJob(t *testing.T, s *Server, name string) string {
	t.Helper()
	return uploadBulkIngestTestJobAt(t, s, bulkIngestTestPath, name)
}

func uploadBulkIngestTestJobAt(t *testing.T, s *Server, path, name string) string {
	t.Helper()
	rec := neighborHTTPRequest(s, http.MethodPost, path, "application/json", `{"object":"Account","operation":"insert"}`)
	var job struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &job); rec.Code != http.StatusOK || err != nil || job.ID == "" {
		t.Fatalf("create job: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}
	rec = neighborHTTPRequest(s, http.MethodPut, path+"/"+job.ID+"/batches", "text/csv", "Name\n"+name+"\n")
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload job: HTTP %d, %s", rec.Code, rec.Body)
	}
	return job.ID
}

func completeBulkIngestTestJob(t *testing.T, s *Server, id string) {
	t.Helper()
	rec := neighborHTTPRequest(s, http.MethodPatch, bulkIngestTestPath+"/"+id, "application/json", `{"state":"UploadComplete"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("close job: HTTP %d, %s", rec.Code, rec.Body)
	}
}

func TestBulkIngestDeleteReleasesCompletedJob(t *testing.T) {
	org := testOrg()
	s := New(&org)
	id := uploadBulkIngestTestJob(t, s, "Imported account")
	path := bulkIngestTestPath + "/" + id
	rec := neighborHTTPRequest(s, http.MethodDelete, path, "", "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("delete open job: HTTP %d, %s", rec.Code, rec.Body)
	}
	completeBulkIngestTestJob(t, s, id)
	job := s.bulkIngestJobs[id]
	if len(job.rows) != 2 || len(job.results) != 1 {
		t.Fatalf("completed job has %d CSV rows, %d results", len(job.rows), len(job.results))
	}
	rec = neighborHTTPRequest(s, http.MethodDelete, path, "", "")
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("delete completed job: HTTP %d, %s", rec.Code, rec.Body)
	}
	if _, exists := s.bulkIngestJobs[id]; exists {
		t.Error("deleted job still retains its upload and results")
	}
	for _, suffix := range []string{"", "/successfulResults", "/failedResults", "/unprocessedrecords"} {
		rec = neighborHTTPRequest(s, http.MethodGet, path+suffix, "", "")
		assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist")
	}
	if len(org.Objects["Account"].Records) != 1 {
		t.Fatal("deleting the job changed inserted records")
	}
}

func TestBulkIngestJobsExpire(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		org := testOrg()
		s := New(&org)
		hasJob := func(id string) bool {
			s.mu.RLock()
			defer s.mu.RUnlock()
			_, exists := s.bulkIngestJobs[id]
			return exists
		}
		openID := uploadBulkIngestTestJob(t, s, "Pending account")
		closedID := uploadBulkIngestTestJob(t, s, "Imported account")
		completeBulkIngestTestJob(t, s, closedID)

		time.Sleep(24 * time.Hour)
		synctest.Wait()
		if hasJob(openID) {
			t.Error("idle open job still retains its upload after 24 hours")
		}
		if !hasJob(closedID) {
			t.Error("completed job expired at the open-job deadline")
		}

		time.Sleep(6 * 24 * time.Hour)
		synctest.Wait()
		if hasJob(closedID) {
			t.Error("idle completed job still retains its upload and results after seven days")
		}
	})
}

func TestBulkIngestJobsInvalidatedByDataReset(t *testing.T) {
	const fixture = `{
		"version":"glade.storage.v1",
		"objects":[{"name":"Account","records":[{"id":"001000000000901","fields":{"Name":{"kind":"string","string":"Replacement account"}}}]}]
	}`
	for _, tc := range []struct {
		name         string
		route        string
		body         string
		wantAccounts int
	}{
		{"fixture replacement", "/glade/fixture?mode=replace", fixture, 1},
		{"data reset", "/glade/reset/data", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			s := New(&org)
			openID := uploadBulkIngestTestJob(t, s, "Pending account from old data")
			closedID := uploadBulkIngestTestJob(t, s, "Imported account from old data")
			completeBulkIngestTestJob(t, s, closedID)

			rec := neighborHTTPRequest(s, http.MethodPost, serverTestDataPath+tc.route, "application/json", tc.body)
			if rec.Code != http.StatusOK {
				t.Fatalf("replace data: HTTP %d, %s", rec.Code, rec.Body)
			}
			rec = neighborHTTPRequest(s, http.MethodPatch, bulkIngestTestPath+"/"+openID, "application/json", `{"state":"UploadComplete"}`)
			if got := len(org.Objects["Account"].Records); got != tc.wantAccounts {
				t.Errorf("accounts after stale upload completion = %d, want %d", got, tc.wantAccounts)
			}
			assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist")
			rec = neighborHTTPRequest(s, http.MethodGet, bulkIngestTestPath+"/"+closedID+"/successfulResults", "", "")
			assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist")
			if len(s.bulkIngestJobs) != 0 {
				t.Fatal("jobs from the old data were retained")
			}
			newID := uploadBulkIngestTestJob(t, s, "Account from new data")
			if newID == openID || newID == closedID {
				t.Fatal("new data reused an old ingest job ID")
			}
			completeBulkIngestTestJob(t, s, newID)
		})
	}
}

func TestBulkIngestJobsSurviveFailedFixtureReplacement(t *testing.T) {
	org := testOrg()
	s := NewWithStore(&org, &failingStore{})
	id := uploadBulkIngestTestJob(t, s, "Pending account")
	rec := neighborHTTPRequest(s, http.MethodPost, serverTestDataPath+"/glade/fixture?mode=replace", "application/json", `{"version":"glade.storage.v1"}`)
	assertSalesforceError(t, rec, http.StatusInternalServerError, "SERVER_ERROR", "store failed")
	s.Store = nil
	completeBulkIngestTestJob(t, s, id)
}

func TestBulkIngestJobsFollowFixtureOrgIdentity(t *testing.T) {
	org := testOrg()
	s := New(&org)
	mergePath := serverTestDataPath + "/glade/fixture?mode=merge"
	id := uploadBulkIngestTestJob(t, s, "Same org upload")
	rec := neighborHTTPRequest(s, http.MethodPost, mergePath, "application/json", `{"version":"glade.storage.v1"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("merge fixture: HTTP %d, %s", rec.Code, rec.Body)
	}
	completeBulkIngestTestJob(t, s, id)

	staleID := uploadBulkIngestTestJob(t, s, "Old org upload")
	const newOrgFixture = `{"version":"glade.storage.v1","org":{"orgId":"replacement-fixture-org"}}`
	rec = neighborHTTPRequest(s, http.MethodPost, mergePath, "application/json", newOrgFixture)
	if rec.Code != http.StatusOK {
		t.Fatalf("merge fixture for different org: HTTP %d, %s", rec.Code, rec.Body)
	}
	rec = neighborHTTPRequest(s, http.MethodPatch, bulkIngestTestPath+"/"+staleID, "application/json", `{"state":"UploadComplete"}`)
	if len(org.Objects["Account"].Records) != 1 {
		t.Error("stale upload wrote records after org identity changed")
	}
	assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist")
	if len(s.bulkIngestJobs) != 0 {
		t.Fatal("jobs from the old org were retained")
	}
}

func TestBulkIngestLifecycleNativeConformance(t *testing.T) {
	for _, row := range neighborHTTPNativeRows(t, "bulk_ingest_lifecycle") {
		t.Run(row.api, func(t *testing.T) {
			org := testOrg()
			s := New(&org)
			base := "/services/data/v" + row.api + "/jobs/ingest"
			upload := func(name string) string {
				t.Helper()
				return uploadBulkIngestTestJobAt(t, s, base, name)
			}
			request := func(method, path, body string) *httptest.ResponseRecorder {
				t.Helper()
				return neighborHTTPRequest(s, method, base+"/"+path, "application/json", body)
			}

			id := upload("Completed account")
			assertSalesforceError(t, request(http.MethodDelete, id, ""), http.StatusBadRequest, "API_ERROR", "job is not terminated")
			if rec := request(http.MethodPatch, id, `{"state":"UploadComplete"}`); rec.Code != http.StatusOK {
				t.Fatalf("complete job: HTTP %d, %s", rec.Code, rec.Body)
			}
			if rec := request(http.MethodDelete, id, ""); rec.Code != http.StatusNoContent {
				t.Fatalf("delete completed job: HTTP %d, %s", rec.Code, rec.Body)
			}
			for _, endpoint := range []string{"", "/successfulResults", "/failedResults", "/unprocessedrecords"} {
				assertSalesforceError(t, request(http.MethodGet, id+endpoint, ""), http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist")
			}

			id = upload("Abandoned account")
			rec := request(http.MethodPatch, id, `{"state":"Aborted"}`)
			var job struct {
				State string `json:"state"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &job); rec.Code != http.StatusOK || err != nil || job.State != "Aborted" {
				t.Fatalf("abort job: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
			}
			if len(s.bulkIngestJobs[id].rows) != 0 {
				t.Error("aborted job retained its upload")
			}
			assertSalesforceError(t, request(http.MethodPatch, id, `{"state":"Aborted"}`), http.StatusBadRequest, "INVALIDJOBSTATE", "Aborting already aborted Job not allowed")
			for _, endpoint := range []string{"/successfulResults", "/failedResults"} {
				rec = request(http.MethodGet, id+endpoint, "")
				if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
					t.Errorf("aborted job %s: HTTP %d, %s", endpoint, rec.Code, rec.Body)
				}
			}
			assertSalesforceError(t, request(http.MethodGet, id+"/unprocessedrecords", ""), http.StatusInternalServerError, "UNKNOWN_EXCEPTION", "An unexpected error occurred")
			assertSalesforceError(t, request(http.MethodPatch, id, `{"state":"UploadComplete"}`), http.StatusBadRequest, "CLIENTINPUTERROR", "only update 'Open' jobs")
			if rec = request(http.MethodDelete, id, ""); rec.Code != http.StatusNoContent {
				t.Errorf("delete aborted job: HTTP %d, %s", rec.Code, rec.Body)
			}
			if len(org.Objects["Account"].Records) != 1 {
				t.Fatal("the aborted upload changed the dataset")
			}
		})
	}
}
