package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBulkIngestUploadStopsAtRowBudget(t *testing.T) {
	const rowBudget = 10_000
	const jobID = "test-job"
	org := testOrg()
	s := New(&org)
	job := bulkIngestJob{id: jobID, state: "Open"}
	s.bulkIngestJobs = map[string]bulkIngestJob{jobID: job}

	data := "Name\n" + strings.Repeat("Test\n", 2*rowBudget)
	body := strings.NewReader(data)
	req := httptest.NewRequest(http.MethodPut, bulkIngestTestPath+"/"+jobID+"/batches", nil)
	req.Body = io.NopCloser(body)
	req.ContentLength = -1
	rec := httptest.NewRecorder()
	s.uploadBulkIngestRows(rec, req, job)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("HTTP status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
	if read := len(data) - body.Len(); read > (rowBudget+2)*len("Test\n")+4096 {
		t.Errorf("CSV reader consumed %d bytes after the row limit, including read-ahead", read)
	}
	if got := len(s.bulkIngestJobs[jobID].rows); got != 0 {
		t.Errorf("retained %d rows from a rejected upload", got)
	}

	rec = neighborHTTPRequest(s, http.MethodPut, bulkIngestTestPath+"/"+jobID+"/batches", "text/csv", "Name\nValid\n")
	if rec.Code != http.StatusCreated {
		t.Errorf("retry HTTP status = %d, want %d", rec.Code, http.StatusCreated)
	}
}

func TestBulkIngestRetainedJobBudget(t *testing.T) {
	const jobBudget = 16
	const createBody = `{"object":"Account","operation":"insert"}`
	org := testOrg()
	s := New(&org)

	id := uploadBulkIngestTestJob(t, s, "Completed account")
	completeBulkIngestTestJob(t, s, id)
	for i := 1; i < jobBudget; i++ {
		rec := neighborHTTPRequest(s, http.MethodPost, bulkIngestTestPath, "application/json", createBody)
		if rec.Code != http.StatusOK {
			t.Fatalf("create job %d: HTTP status = %d", i+1, rec.Code)
		}
	}
	rec := neighborHTTPRequest(s, http.MethodPost, bulkIngestTestPath, "application/json", createBody)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("create above budget: HTTP status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if got := len(s.bulkIngestJobs); got != jobBudget {
		t.Errorf("retained jobs = %d, want %d", got, jobBudget)
	}
	rec = neighborHTTPRequest(s, http.MethodDelete, bulkIngestTestPath+"/"+id, "", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete completed job: HTTP status = %d", rec.Code)
	}
	rec = neighborHTTPRequest(s, http.MethodPost, bulkIngestTestPath, "application/json", createBody)
	if rec.Code != http.StatusOK {
		t.Errorf("create after releasing capacity: HTTP status = %d", rec.Code)
	}
}

func TestBulkIngestRetainedResultBudget(t *testing.T) {
	org := testOrg()
	s := New(&org)
	const id = "test-job"
	s.bulkIngestJobs = map[string]bulkIngestJob{id: {
		id: id, object: "Account", operation: "insert", state: "Open",
	}}

	// A bad relationship header is repeated in each row's error message.
	path := bulkIngestTestPath + "/" + id
	csv := "Missing." + strings.Repeat("Field", 45) + "\n" + strings.Repeat("Value\n", 7_000)
	rec := neighborHTTPRequest(s, http.MethodPut, path+"/batches", "text/csv", csv)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload HTTP status = %d, want %d", rec.Code, http.StatusCreated)
	}
	rec = neighborHTTPRequest(s, http.MethodPatch, path, "application/json", `{"state":"UploadComplete"}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("completion HTTP status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	job := s.bulkIngestJobs[id]
	if job.state != "Open" || len(job.results) != 0 {
		t.Errorf("job state = %s, retained results = %d", job.state, len(job.results))
	}
}

func TestBulkIngestColumnNameBudget(t *testing.T) {
	const id = "test-job"
	org := testOrg()
	s := New(&org)
	s.bulkIngestJobs = map[string]bulkIngestJob{id: {id: id, state: "Open"}}
	path := bulkIngestTestPath + "/" + id + "/batches"
	csv := strings.Repeat("A", 257) + "\nExample\n"
	rec := neighborHTTPRequest(s, http.MethodPut, path, "text/csv", csv)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("upload HTTP status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
	if len(s.bulkIngestJobs[id].rows) != 0 {
		t.Error("retained rows with an oversized column name")
	}
}
