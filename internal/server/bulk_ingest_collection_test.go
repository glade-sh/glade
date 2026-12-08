package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The Bulk API 2.0 Get Information About All Ingest Jobs response contains a
// JobInfo per job, in indeterminate order. COMMA is the default CSV delimiter.
// https://developer.salesforce.com/docs/platform/api-asynch/guide/get-all-jobs.html
func TestBulkIngestCollectionJobInfo(t *testing.T) {
	org := testOrg()
	s := New(&org)
	t.Cleanup(func() { s.Close() })
	type jobInfo struct{ ID, State, ColumnDelimiter string }
	checkJob := func(rec *httptest.ResponseRecorder, wantState string) string {
		t.Helper()
		var job jobInfo
		if err := json.Unmarshal(rec.Body.Bytes(), &job); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("job response: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
		}
		if job.ID == "" || job.State != wantState || job.ColumnDelimiter != "COMMA" {
			t.Errorf("job = %+v, want ID, state %q and COMMA", job, wantState)
		}
		return job.ID
	}
	open := uploadBulkIngestTestJob(t, s, "Waiting")
	if id := checkJob(neighborHTTPRequest(s, http.MethodGet, bulkIngestTestPath+"/"+open, "", ""), "Open"); id != open {
		t.Errorf("open job ID = %q, want %q", id, open)
	}
	created := neighborHTTPRequest(s, http.MethodPost, bulkIngestTestPath, "application/json",
		`{"object":"Account","operation":"insert","columnDelimiter":"COMMA"}`)
	aborted := checkJob(created, "Open")
	closed := neighborHTTPRequest(s, http.MethodPatch, bulkIngestTestPath+"/"+aborted, "application/json",
		`{"state":"Aborted"}`)
	// The native PATCH confirmation omits the delimiter; GET returns the full JobInfo.
	var confirmation struct {
		ID, State       string
		ColumnDelimiter json.RawMessage
	}
	if err := json.Unmarshal(closed.Body.Bytes(), &confirmation); err != nil || closed.Code != http.StatusOK {
		t.Fatalf("abort response: HTTP %d, %s (%v)", closed.Code, closed.Body, err)
	}
	if confirmation.ID != aborted || confirmation.State != "Aborted" || confirmation.ColumnDelimiter != nil {
		t.Fatalf("abort confirmation = %+v, want job %q in Aborted state with no delimiter", confirmation, aborted)
	}
	if id := checkJob(neighborHTTPRequest(s, http.MethodGet, bulkIngestTestPath+"/"+aborted, "", ""), "Aborted"); id != aborted {
		t.Errorf("aborted job ID = %q, want %q", id, aborted)
	}

	rec := neighborHTTPRequest(s, http.MethodGet, bulkIngestTestPath, "", "")
	var jobs struct {
		Done    bool
		Records []jobInfo
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &jobs); err != nil || rec.Code != http.StatusOK || !jobs.Done || len(jobs.Records) != 2 {
		t.Fatalf("list ingest jobs: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}
	want := map[string]string{open: "Open", aborted: "Aborted"}
	for _, job := range jobs.Records {
		state, ok := want[job.ID]
		if !ok || job.State != state || job.ColumnDelimiter != "COMMA" {
			t.Errorf("job %+v, want known job with state %q and delimiter COMMA", job, state)
		}
		delete(want, job.ID)
	}
	if len(want) != 0 {
		t.Errorf("missing jobs: %v", want)
	}
}
