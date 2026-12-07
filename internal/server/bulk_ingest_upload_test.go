package server

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type bulkIngestNewlineReader struct{}

func (bulkIngestNewlineReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = '\n'
	}
	return len(p), nil
}

func TestBulkIngestEncodedUploadLimit(t *testing.T) {
	const maxRawBytes int64 = 112_500_000 // 150,000,000 bytes after base64 encoding.
	const path = "/services/data/v67.0/jobs/ingest/test-job/batches"
	const csvText = "Name\nFirst\n"
	for _, tc := range []struct {
		name          string
		contentLength int64
		bodyBytes     int64
		wantStatus    int
	}{
		{"declared oversize", maxRawBytes + 1, 0, http.StatusRequestEntityTooLarge},
		{"streamed oversize", -1, maxRawBytes + 1, http.StatusRequestEntityTooLarge},
		{"streamed at limit", -1, maxRawBytes, http.StatusCreated},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.NewReader(csvText)
			req := httptest.NewRequest(http.MethodPut, path, body)
			if tc.bodyBytes > 0 {
				padding := io.LimitReader(bulkIngestNewlineReader{}, tc.bodyBytes-int64(len(csvText)))
				req.Body = io.NopCloser(io.MultiReader(body, padding))
			}
			req.ContentLength = tc.contentLength
			req.Header.Set("Content-Type", "text/csv")
			req.Header.Set("X-Glade-Client", "1")
			job := bulkIngestJob{id: "test-job", state: "Open"}
			org := testOrg()
			s := New(&org)
			s.bulkIngestJobs = map[string]bulkIngestJob{job.id: job}
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("HTTP %d, want %d: %s", rec.Code, tc.wantStatus, rec.Body)
			}
			if tc.wantStatus == http.StatusRequestEntityTooLarge && len(s.bulkIngestJobs[job.id].rows) != 0 {
				t.Fatal("oversized body was stored")
			}
		})
	}
}

// bulkIngestTimedReader models a 20 MB/s transport on the synctest clock.
type bulkIngestTimedReader struct {
	source    io.Reader
	transport *case339DeadlineTransport
}

func (r bulkIngestTimedReader) Read(p []byte) (int, error) {
	n, err := r.source.Read(p)
	time.Sleep(time.Duration(n) * time.Second / 20_000_000)
	if !time.Now().Before(r.transport.currentDeadline()) {
		return 0, os.ErrDeadlineExceeded
	}
	return n, err
}

func TestBulkIngestUploadAtLimitRenewsDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const wireBytes = 112_500_000
		const csvText = "Name\nFirst\n"
		body := io.MultiReader(strings.NewReader(csvText), io.LimitReader(bulkIngestNewlineReader{}, wireBytes-int64(len(csvText))))
		w := &case339DeadlineTransport{ResponseRecorder: httptest.NewRecorder()}
		req := httptest.NewRequest(http.MethodPut, "/services/data/v67.0/jobs/ingest/test-job/batches", bulkIngestTimedReader{body, w})
		req.ContentLength = -1
		req.Header.Set("Content-Type", "text/csv")
		req.Header.Set("X-Glade-Client", "1")
		org := testOrg()
		s := New(&org)
		defer s.Close()
		job := bulkIngestJob{id: "test-job", state: "Open"}
		s.bulkIngestJobs = map[string]bulkIngestJob{job.id: job}
		s.ServeHTTP(w, req)
		if w.Code != http.StatusCreated {
			t.Fatalf("HTTP %d, want 201: %s", w.Code, w.Body)
		}
		rows := s.bulkIngestJobs[job.id].rows
		if len(rows) != 2 || !slices.Equal(rows[0], []string{"Name"}) || !slices.Equal(rows[1], []string{"First"}) {
			t.Fatal("expected the header and one data row")
		}
	})
}

func TestBulkIngestCSVByteBudget(t *testing.T) {
	const budget = 1 << 20
	const header = "Name\n"
	const jobID = "test-job"
	path := bulkIngestTestPath + "/" + jobID + "/batches"

	t.Run("blank lines outside records", func(t *testing.T) {
		// Cross the parser's buffer boundary with a blank CRLF line, then
		// reach the CSV byte budget exactly with a quoted multiline field.
		const csvHeader = "Name\r\n"
		padding := strings.Repeat("\n", 4095-len(csvHeader)) + strings.Repeat("\r\n", budget/2)
		field := "first\r\n\r\n" + strings.Repeat("x", budget-len(csvHeader)-len("\"first\r\n\r\n\""))
		body := csvHeader + padding + "\"" + field + "\""
		org := testOrg()
		s := New(&org)
		s.bulkIngestJobs = map[string]bulkIngestJob{jobID: {id: jobID, state: "Open"}}
		rec := neighborHTTPRequest(s, http.MethodPut, path, "text/csv", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("HTTP %d, want 201: %s", rec.Code, rec.Body)
		}
		rows := s.bulkIngestJobs[jobID].rows
		if len(rows) != 2 || !slices.Equal(rows[0], []string{"Name"}) ||
			!slices.Equal(rows[1], []string{strings.ReplaceAll(field, "\r\n", "\n")}) {
			t.Fatal("upload did not retain exactly the header and the normalized multiline row")
		}
	})

	for _, tc := range []struct {
		name string
		data string
	}{
		{"long physical line", header + strings.Repeat("x", 2*budget)},
		{"blank lines inside quotes", header + "\"" + strings.Repeat("\r\n", budget) + "\"\r\n"},
		{"cumulative records", header + strings.Repeat(strings.Repeat("x", 1023)+"\n", 2*budget/1024)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			s := New(&org)
			job := bulkIngestJob{id: jobID, state: "Open"}
			s.bulkIngestJobs = map[string]bulkIngestJob{jobID: job}
			body := strings.NewReader(tc.data)
			req := httptest.NewRequest(http.MethodPut, path, nil)
			req.Body = io.NopCloser(body)
			req.ContentLength = -1
			rec := httptest.NewRecorder()
			// Measure parser reads directly. The HTTP admission layer stages
			// the upload on disk before invoking the parser.
			s.uploadBulkIngestRows(rec, req, job)
			if rec.Code != http.StatusRequestEntityTooLarge {
				t.Errorf("HTTP %d, want 413: %s", rec.Code, rec.Body)
			}
			if read := len(tc.data) - body.Len(); read > budget+4096 {
				t.Errorf("parser consumed %d input bytes, want at most %d including read-ahead", read, budget+4096)
			}
			if got := len(s.bulkIngestJobs[jobID].rows); got != 0 {
				t.Errorf("retained %d rows from a rejected upload", got)
			}
		})
	}
}

func TestBulkIngestSingleUploadNativeConformance(t *testing.T) {
	const errorCode = "BULK_API_ERROR"
	for _, row := range neighborHTTPNativeRows(t, "bulk_ingest_single_upload") {
		t.Run(row.api, func(t *testing.T) {
			org := testOrg()
			s := New(&org)
			path := "/services/data/v" + row.api + "/jobs/ingest"
			rec := neighborJSONRequest(t, s, http.MethodPost, path, map[string]string{
				"object": "Account", "operation": "insert", "contentType": "CSV", "lineEnding": "LF",
			})
			var job struct {
				ID                     string `json:"id"`
				State                  string `json:"state"`
				NumberRecordsProcessed int    `json:"numberRecordsProcessed"`
				NumberRecordsFailed    int    `json:"numberRecordsFailed"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &job); rec.Code != http.StatusOK || err != nil || job.ID == "" || job.State != "Open" {
				t.Fatalf("create job: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
			}

			path += "/" + job.ID
			first := "Glade probe " + row.api + " upload one"
			second := "Glade probe " + row.api + " upload two"
			rec = neighborHTTPRequest(s, http.MethodPut, path+"/batches", "text/csv", "Name\n"+first+"\n")
			if rec.Code != http.StatusCreated {
				t.Fatalf("first upload: HTTP %d, %s", rec.Code, rec.Body)
			}
			rec = neighborHTTPRequest(s, http.MethodPut, path+"/batches", "text/csv", "Name\n"+second+"\n")
			_, template, ok := strings.Cut(row.outcome, errorCode+": ")
			if !ok {
				t.Fatalf("missing captured %s in %q", errorCode, row.outcome)
			}
			if rec.Code != http.StatusBadRequest {
				t.Errorf("second upload: HTTP %d, want 400: %s", rec.Code, rec.Body)
			} else {
				assertSalesforceError(t, rec, http.StatusBadRequest, errorCode, strings.ReplaceAll(template, "{jobId}", job.ID))
			}

			rec = neighborJSONRequest(t, s, http.MethodPatch, path, map[string]string{"state": "UploadComplete"})
			if rec.Code != http.StatusOK {
				t.Fatalf("close job: HTTP %d, %s", rec.Code, rec.Body)
			}
			rec = neighborHTTPRequest(s, http.MethodGet, path, "", "")
			if err := json.Unmarshal(rec.Body.Bytes(), &job); rec.Code != http.StatusOK || err != nil ||
				job.State != "JobComplete" || job.NumberRecordsProcessed != 1 || job.NumberRecordsFailed != 0 {
				t.Fatalf("read job: HTTP %d, %s (%v), want JobComplete, processed 1, failed 0", rec.Code, rec.Body, err)
			}

			for _, result := range []struct {
				route  string
				header []string
				count  int
			}{
				{"successfulResults", []string{"sf__Id", "sf__Created", "Name"}, 1},
				{"failedResults", []string{"sf__Id", "sf__Error", "Name"}, 0},
				{"unprocessedrecords", []string{"Name"}, 0},
			} {
				rec = neighborHTTPRequest(s, http.MethodGet, path+"/"+result.route, "", "")
				rows, err := csv.NewReader(rec.Body).ReadAll()
				if rec.Code != http.StatusOK || err != nil || len(rows) != result.count+1 || !slices.Equal(rows[0], result.header) {
					t.Errorf("%s: HTTP %d, rows %v (%v)", result.route, rec.Code, rows, err)
					continue
				}
				if result.count == 1 && (rows[1][0] == "" || rows[1][1] != "true" || rows[1][2] != first) {
					t.Errorf("successful row = %v, want created row for first upload %q", rows[1], first)
				}
			}
		})
	}
}
