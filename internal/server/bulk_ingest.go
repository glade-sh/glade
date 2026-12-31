package server

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"weak"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

const (
	// Local ingest runs synchronously and keeps uploads and results in memory.
	// Limit raw bytes, CSV structure, and retained results independently.
	maxBulkIngestUploadBytes     = 150_000_000 / 4 * 3 // 150 MB after base64 encoding.
	maxBulkIngestCSVBytes        = 1 << 20
	maxBulkIngestJobBodyBytes    = 64 << 10
	maxBulkIngestRows            = 10_000
	maxBulkIngestCells           = 64_000
	maxBulkIngestColumnNameBytes = 256
	maxBulkIngestResultBytes     = 2 << 20
	maxBulkIngestJobs            = 16

	bulkIngestOpenLifetime   = 24 * time.Hour
	bulkIngestResultLifetime = 7 * 24 * time.Hour
)

type bulkIngestJob struct {
	id                string
	version           string
	object            string
	operation         string
	externalIDField   string
	creator           storage.ID
	created, modified time.Time
	header            string
	lineEnding        string
	state             string
	rows              [][]string
	types             []storage.FieldType // of the columns, once the job ran
	results           []bulkIngestResult
	expiresAt         time.Time
	expiry            *time.Timer
}

type bulkIngestResult struct {
	ID      storage.ID
	Success bool
	Created bool
	Error   string
}

// Admit the captured write lifecycle on versions outside the default REST window.
func (s *Server) capturedBulkWriteRoute(r *http.Request, version string, parts []string) bool {
	if len(parts) == 0 {
		var body struct{ Operation string }
		return r.Method == http.MethodPost && r.ContentLength <= maxBulkIngestJobBodyBytes &&
			inspectCapturedRESTBody(r, &body) && capturedBulkWriteOperation(body.Operation)
	}
	job, ok := s.findBulkIngestJob(r, parts[0])
	if !ok || job.version != strings.TrimPrefix(version, "v") || !capturedBulkWriteOperation(job.operation) {
		return false
	}
	if len(parts) == 1 {
		return r.Method == http.MethodGet || r.Method == http.MethodPatch || r.Method == http.MethodDelete
	}
	if len(parts) != 2 {
		return false
	}
	switch parts[1] {
	case "batches":
		return r.Method == http.MethodPut
	case "successfulResults", "failedResults", "unprocessedrecords":
		return r.Method == http.MethodGet
	}
	return false
}

func capturedBulkWriteOperation(operation string) bool {
	switch strings.ToLower(strings.TrimSpace(operation)) {
	case "insert", "update", "upsert", "delete":
		return true
	}
	return false
}

func (s *Server) handleBulkIngest(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	if len(parts) == 0 {
		switch r.Method {
		case http.MethodGet:
			s.listBulkIngestJobs(w, r)
		case http.MethodPost:
			s.createBulkIngestJob(w, r, version)
		default:
			writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
		}
		return
	}
	job, exists := s.findBulkIngestJob(r, parts[0])
	if !exists {
		writeMissingBulkIngestJob(w, r, parts)
		return
	}
	switch {
	case len(parts) == 1:
		switch r.Method {
		case http.MethodGet:
			writeBulkJSON(w, http.StatusOK, job.payload("status"))
		case http.MethodPatch:
			s.updateBulkIngestJob(w, r, job)
		case http.MethodDelete:
			if job.state == "Open" {
				writeBulkJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "API_ERROR", Message: "Error encountered when deleting the job because the job is not terminated"}})
				return
			}
			s.removeBulkIngestJob(job)
			w.Header().Del("Content-Type")
			w.WriteHeader(http.StatusNoContent)
		default:
			writeMethodNotAllowed(w, http.MethodGet, http.MethodPatch, http.MethodDelete)
		}
	case len(parts) == 2 && parts[1] == "batches":
		s.uploadBulkIngestRows(w, r, job)
	case len(parts) == 2 && (parts[1] == "successfulResults" || parts[1] == "failedResults" || parts[1] == "unprocessedrecords"):
		writeBulkIngestResults(w, r, job, parts[1])
	default:
		writeSalesforceError(w, errUnknownEndpoint)
	}
}

func decodeBulkIngestJobBody(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, bool) {
	if r.ContentLength > maxBulkIngestJobBodyBytes {
		writeRequestBodyTooLarge(w)
		return nil, false
	}
	if r.Body == nil || r.Body == http.NoBody {
		return decodeOptionalJSONObject(w, r)
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBulkIngestJobBodyBytes))
	if err != nil {
		if !writeRequestBodyLimitError(w, err) {
			writeSalesforceError(w, errMalformedJSON, err.Error())
		}
		return nil, false
	}
	var input map[string]json.RawMessage
	if err := decodeRESTJSONDocument(r, bytes.NewReader(body), &input); err != nil && err != io.EOF {
		kind := errMalformedJSON
		var extra *extraJSONValue
		if errors.As(err, &extra) {
			kind = errAPIError
		}
		writeSalesforceError(w, kind, err.Error())
		return nil, false
	}
	if input == nil {
		input = map[string]json.RawMessage{}
	}
	return input, true
}

func writeMissingBulkIngestJob(w http.ResponseWriter, r *http.Request, parts []string) {
	switch {
	case len(parts) == 1:
		if !methodAllowed(r, http.MethodGet, http.MethodPatch, http.MethodDelete) {
			writeMethodNotAllowed(w, http.MethodGet, http.MethodPatch, http.MethodDelete)
			return
		}
		if r.Method == http.MethodPatch {
			if _, ok := decodeBulkIngestJobBody(w, r); !ok {
				return
			}
		}
	case len(parts) == 2 && parts[1] == "batches":
		if r.Method != http.MethodPut {
			writeMethodNotAllowed(w, http.MethodPut)
			return
		}
	case len(parts) == 2 && (parts[1] == "successfulResults" || parts[1] == "failedResults" || parts[1] == "unprocessedrecords"):
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
	default:
		writeSalesforceError(w, errUnknownEndpoint)
		return
	}
	writeSalesforceError(w, errUnknownEndpoint, "The requested resource does not exist")
}

func (s *Server) lookupBulkIngestJob(id string) (bulkIngestJob, bool) {
	job, exists := s.bulkIngestJobs[id]
	if exists && !job.expiresAt.IsZero() && !time.Now().Before(job.expiresAt) {
		s.removeBulkIngestJob(job)
		return bulkIngestJob{}, false
	}
	return job, exists
}

func (s *Server) saveBulkIngestJobWithExpiry(job bulkIngestJob, lifetime time.Duration) {
	if job.expiry != nil {
		job.expiry.Stop()
	}
	// Do not keep a server and its org alive after the handler has been discarded.
	server := weak.Make(s)
	id, deadline := job.id, time.Now().Add(lifetime)
	job.expiresAt = deadline
	job.expiry = time.AfterFunc(time.Until(deadline), func() {
		s := server.Value()
		if s == nil {
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		s.ifCurrent(func() {
			// Completion replaces the open-job deadline, even if its timer is waiting for the lock.
			if current, exists := s.bulkIngestJobs[id]; exists && current.expiresAt.Equal(deadline) {
				delete(s.bulkIngestJobs, id)
			}
		})
	})
	if s.bulkIngestJobs == nil {
		s.bulkIngestJobs = make(map[string]bulkIngestJob)
	}
	s.bulkIngestJobs[id] = job
}

func (s *Server) removeBulkIngestJob(job bulkIngestJob) {
	if job.expiry != nil {
		job.expiry.Stop()
	}
	delete(s.bulkIngestJobs, job.id)
}

func (s *Server) clearBulkIngestJobs() {
	for _, job := range s.bulkIngestJobs {
		if job.expiry != nil {
			job.expiry.Stop()
		}
	}
	s.bulkIngestJobs = nil
}

func (s *Server) listBulkIngestJobs(w http.ResponseWriter, r *http.Request) {
	ids := make([]string, 0, len(s.bulkIngestJobs))
	for id := range s.bulkIngestJobs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	jobs := make([]any, 0, len(ids))
	for _, id := range ids {
		if job, exists := s.lookupBulkIngestJob(id); exists {
			jobs = append(jobs, job.payload("status"))
		}
	}
	payload := localBulkJobCollectionPayload()
	payload["records"] = jobs
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) createBulkIngestJob(w http.ResponseWriter, r *http.Request, version string) {
	body, ok := decodeBulkIngestJobBody(w, r)
	if !ok {
		return
	}
	operation := strings.ToLower(strings.TrimSpace(bulkJSONString(body, "operation")))
	switch operation {
	case "insert", "upsert", "update", "delete":
	case "", "query", "queryall", "harddelete", "refresh", "consentimport":
		// Keep the unsupported response for requests without an ingest
		// operation and for operations served by the separate query route.
		writeSalesforceError(w, errUnsupportedFeature, "Bulk API v2 ingest jobs support insert, update, upsert and delete")
		return
	default:
		writeSalesforceError(w, errBulkAPIRequest, "invalid Bulk API v2 ingest operation")
		return
	}
	contentType := strings.TrimSpace(bulkJSONString(body, "contentType"))
	if contentType != "" && !strings.EqualFold(contentType, "CSV") {
		writeSalesforceError(w, errBulkAPIRequest, "Bulk API v2 ingest contentType must be CSV")
		return
	}
	delimiter := bulkJSONString(body, "columnDelimiter")
	if delimiter != "" && delimiter != "COMMA" {
		writeSalesforceError(w, errUnsupportedFeature, "Bulk API v2 ingest supports comma-delimited CSV")
		return
	}
	var lineEnding string
	if raw, exists := body["lineEnding"]; exists {
		if err := json.Unmarshal(raw, &lineEnding); err != nil {
			writeSalesforceError(w, errBulkAPIRequest, "Bulk API v2 ingest lineEnding must be LF or CRLF")
			return
		}
	}
	lineEnding = strings.ToUpper(strings.TrimSpace(lineEnding))
	switch lineEnding {
	case "":
		lineEnding = "LF"
	case "LF", "CRLF":
	default:
		writeSalesforceError(w, errBulkAPIRequest, "Bulk API v2 ingest lineEnding must be LF or CRLF")
		return
	}
	requestedObject := strings.TrimSpace(bulkJSONString(body, "object"))
	objectName, ok := storage.ResolveVisibleObjectName(*s.Org, requestedObject)
	if !ok {
		writeSalesforceError(w, errUnknownObject, "unknown object "+requestedObject)
		return
	}
	externalIDField := strings.TrimSpace(bulkJSONString(body, "externalIdFieldName"))
	if operation == "upsert" && !bulkV1ExternalIDFieldOK(*s.Org, objectName, externalIDField) {
		writeSalesforceError(w, errInvalidField, "Bulk API v2 upsert requires a valid externalIdFieldName")
		return
	}
	if len(s.bulkIngestJobs) >= maxBulkIngestJobs {
		// An expired job's timer may still be waiting for the request lock.
		for id := range s.bulkIngestJobs {
			s.lookupBulkIngestJob(id)
		}
		if len(s.bulkIngestJobs) >= maxBulkIngestJobs {
			writeSalesforceError(w, errRequestLimitExceeded, "Local Bulk API v2 ingest job limit reached")
			return
		}
	}
	s.nextBulkJobID++
	now := time.Now().UTC()
	job := bulkIngestJob{
		creator:         s.currentUser(r, "").ID,
		created:         now,
		modified:        now,
		id:              s.localJobID("750", s.nextBulkJobID),
		version:         strings.TrimPrefix(version, "v"),
		object:          objectName,
		operation:       operation,
		state:           "Open",
		externalIDField: externalIDField,
		lineEnding:      lineEnding,
	}
	s.saveBulkIngestJobWithExpiry(job, bulkIngestOpenLifetime)
	writeBulkJSON(w, http.StatusOK, job.payload("create"))
}

func (s *Server) uploadBulkIngestRows(w http.ResponseWriter, r *http.Request, job bulkIngestJob) {
	if r.Method != http.MethodPut {
		writeMethodNotAllowed(w, http.MethodPut)
		return
	}
	if job.state != "Open" {
		writeSalesforceError(w, errBulkAPIRequest, "Bulk API v2 ingest job is closed")
		return
	}
	if len(job.rows) > 0 {
		message := fmt.Sprintf("Found multiple contents for job: <%s>, please 'Close' / 'Abort' / 'Delete' the current Job then create a new Job and make sure you only do 'PUT' once on a given Job.", job.id)
		writeSalesforceError(w, errBulkAPIRequest, message)
		return
	}
	if r.ContentLength > maxBulkIngestUploadBytes {
		writeRequestBodyTooLarge(w)
		return
	}
	input := &io.LimitedReader{R: http.MaxBytesReader(w, r.Body, maxBulkIngestUploadBytes)}
	buffer := bufio.NewReader(input)
	reader := csv.NewReader(buffer)
	blankLines := 0
	var rows [][]string
	cells := 0
	for {
		// Empty LF and CRLF lines between records count only toward the
		// wire limit. Leave any lines within a quoted record to csv.Reader.
		input.N = maxBulkIngestUploadBytes + 1
		skipped, err := skipBulkIngestBlankLines(buffer)
		blankLines += skipped
		var row []string
		if err == nil {
			// csv.NewReader shares this bufio.Reader. Allow one extra byte
			// to detect overflow while still accepting EOF at the limit.
			remaining := maxBulkIngestCSVBytes - reader.InputOffset()
			input.N = max(0, remaining+1-int64(buffer.Buffered()))
			if len(rows) == 0 {
				// Capture the source spelling of the header. csv.Reader drops quotation
				// marks and may already have buffered the first data row.
				prefix, _ := buffer.Peek(buffer.Buffered())
				var raw bytes.Buffer
				raw.Write(prefix)
				source := input.R
				input.R = io.TeeReader(source, &raw)
				row, err = reader.Read()
				input.R = source
				if err == nil {
					job.header = strings.TrimSuffix(strings.TrimSuffix(string(raw.Bytes()[:reader.InputOffset()]), "\n"), "\r")
				}
			} else {
				row, err = reader.Read()
			}
			if reader.InputOffset() > maxBulkIngestCSVBytes {
				writeRequestBodyTooLarge(w)
				return
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			if !writeRequestBodyLimitError(w, err) {
				if parseErr, ok := err.(*csv.ParseError); ok {
					parseErr.StartLine += blankLines
					parseErr.Line += blankLines
				}
				writeSalesforceError(w, errMalformedRequest, err.Error())
			}
			return
		}
		cells += len(row)
		if len(rows) == maxBulkIngestRows+1 || cells > maxBulkIngestCells {
			writeRequestBodyTooLarge(w)
			return
		}
		if len(rows) == 0 {
			// A column name can be repeated in the error for every data row.
			for _, column := range row {
				if len(column) > maxBulkIngestColumnNameBytes {
					writeRequestBodyTooLarge(w)
					return
				}
			}
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		writeSalesforceError(w, errRequiredFieldMissing, "Bulk API v2 ingest CSV header is required")
		return
	}
	job.rows = rows
	s.bulkIngestJobs[job.id] = job
	w.Header().Del("Content-Type")
	w.WriteHeader(http.StatusCreated)
}

// skipBulkIngestBlankLines is called only between CSV records. Skip in
// buffered chunks so a padded upload does not enter the parser for each line.
func skipBulkIngestBlankLines(input *bufio.Reader) (int, error) {
	lines := 0
	for {
		if _, err := input.Peek(1); err != nil {
			return lines, err
		}
		chunk, _ := input.Peek(input.Buffered())
		end := 0
	scan:
		for end < len(chunk) {
			switch {
			case chunk[end] == '\n':
				end++
			case chunk[end] == '\r' && end+1 < len(chunk) && chunk[end+1] == '\n':
				end += 2
			default:
				break scan
			}
			lines++
		}
		trailingCR := end+1 == len(chunk) && chunk[end] == '\r'
		_, _ = input.Discard(end)
		if end == len(chunk) {
			continue
		}
		if !trailingCR {
			return lines, nil
		}
		// A CR at the buffer boundary may start a blank CRLF line.
		pair, err := input.Peek(2)
		if err != nil {
			return lines, err
		}
		if pair[1] != '\n' {
			return lines, nil
		}
		_, _ = input.Discard(2)
		lines++
	}
}

func (s *Server) updateBulkIngestJob(w http.ResponseWriter, r *http.Request, job bulkIngestJob) {
	body, ok := decodeBulkIngestJobBody(w, r)
	if !ok {
		return
	}
	switch bulkJSONString(body, "state") {
	case "Aborted":
		if job.state != "Open" {
			message := "Aborting a completed job is not allowed"
			if job.state == "Aborted" {
				message = "Aborting already aborted Job not allowed"
			}
			writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "INVALIDJOBSTATE", Message: message}})
			return
		}
		job.modified = time.Now().UTC()
		job.state = "Aborted"
		job.rows = nil
		s.saveBulkIngestJobWithExpiry(job, bulkIngestResultLifetime)
		writeBulkJSON(w, http.StatusOK, job.payload("close"))
		return
	case "UploadComplete":
	default:
		writeSalesforceError(w, errUnsupportedFeature, "Bulk API v2 ingest job updates support UploadComplete and Aborted states")
		return
	}
	if job.state == "Aborted" {
		writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "CLIENTINPUTERROR", Message: "You can only update 'Open' jobs to have 'UploadComplete' status."}})
		return
	}
	if job.state == "JobComplete" {
		writeBulkJSON(w, http.StatusOK, job.payload("status"))
		return
	}
	if len(job.rows) == 0 {
		writeSalesforceError(w, errMalformedRequest, "Bulk API v2 ingest job has no CSV upload")
		return
	}
	var retained []bulkIngestResult
	_, ok = s.runBulkCSVRows(w, r, job.operation, job.object, job.externalIDField, job.rows, true, func(results []bulkCSVResult) bool {
		var fits bool
		retained, fits = retainBulkIngestResults(job, results)
		if fits {
			return true
		}
		writeSalesforceError(w, errRequestLimitExceeded, "Local Bulk API v2 ingest result limit reached")
		return false
	})
	if !ok {
		return
	}
	job.modified = time.Now().UTC()
	job.state = "JobComplete"
	job.results = retained
	if job.operation == "update" || job.operation == "upsert" {
		// A failed row names its record only if there is one. The captured
		// update of a deleted record leaves the first column empty.
		// NATIVE bulk_write_results/org.tsv update 62.0
		for i, result := range retained {
			_, stored, found := storage.LookupRecordByID(s.Org.Objects[job.object].Records, result.ID)
			if !result.Success && (!found || stored.System.IsDeleted) {
				retained[i].ID = ""
			}
		}
	}
	for _, header := range job.rows[0] {
		_, field, _ := storage.ResolveFieldDefinition(s.Org.Objects[job.object].Definition, s.Org.Namespace, strings.TrimSpace(header))
		job.types = append(job.types, field.Type)
	}
	s.saveBulkIngestJobWithExpiry(job, bulkIngestResultLifetime)
	writeBulkJSON(w, http.StatusOK, job.payload("close"))
}

// Keep the CSV diagnostics without retaining the transient DML errors and
// primary diagnostic strings a second time.
func retainBulkIngestResults(job bulkIngestJob, results []bulkCSVResult) ([]bulkIngestResult, bool) {
	const resultBytes = 40 // Rounded up to cover one slice entry on 64-bit platforms.
	remaining := maxBulkIngestResultBytes - len(results)*resultBytes
	retained := make([]bulkIngestResult, len(results))
	for i, result := range results {
		entry := bulkIngestResult{ID: result.ID, Success: result.Success, Created: result.Created}
		if !entry.Success {
			entry.Error = bulkIngestFailure(job, result)
		}
		remaining -= len(entry.ID) + len(entry.Error)
		if remaining < 0 {
			return nil, false
		}
		// A formatted diagnostic can have spare capacity from the string builder.
		entry.Error = strings.Clone(entry.Error)
		retained[i] = entry
	}
	return retained, true
}

func writeBulkJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json;charset=UTF-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func bulkJobPayload(id, operation, object, version, state string, creator storage.ID, created, modified time.Time) map[string]any {
	const layout = "2006-01-02T15:04:05.000-0700"
	return map[string]any{
		"id": id, "operation": operation, "object": object, "state": state,
		"contentType": "CSV", "concurrencyMode": "Parallel", "apiVersion": json.Number(strings.TrimPrefix(version, "v")),
		"createdById": creator, "createdDate": created.UTC().Format(layout), "systemModstamp": modified.UTC().Format(layout),
	}
}

func (job bulkIngestJob) payload(view string) map[string]any {
	state := job.state
	if view == "close" && state == "JobComplete" {
		state = "UploadComplete"
	}
	payload := bulkJobPayload(job.id, job.operation, job.object, job.version, state, job.creator, job.created, job.modified)
	if job.externalIDField != "" {
		payload["externalIdFieldName"] = job.externalIDField
	}
	if view == "close" {
		return payload
	}
	payload["lineEnding"] = job.lineEnding
	payload["columnDelimiter"] = "COMMA"
	if view == "create" {
		payload["contentUrl"] = "services/data/v" + job.version + "/jobs/ingest/" + job.id + "/batches"
		return payload
	}
	failed := 0
	for _, result := range job.results {
		if !result.Success {
			failed++
		}
	}
	payload["jobType"] = "V2Ingest"
	payload["numberRecordsProcessed"] = len(job.results)
	payload["numberRecordsFailed"] = failed
	payload["retries"] = 0
	payload["totalProcessingTime"] = 0
	payload["apexProcessingTime"] = 0
	payload["apiActiveProcessingTime"] = 0
	if canonicalRESTMajor(job.version) >= 60 {
		payload["isPkChunkingSupported"] = false
	}
	return payload
}

func writeBulkIngestResults(w http.ResponseWriter, r *http.Request, job bulkIngestJob, route string) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	contentType := "text/csv"
	if canonicalRESTMajor(job.version) >= 65 {
		contentType += "; charset=UTF-8"
	}
	if job.state == "Aborted" {
		if route == "unprocessedrecords" {
			message := fmt.Sprintf("An unexpected error occurred. Please include this ErrorId if you contact support: %d-%d (-2102055985)", job.created.Unix(), job.modified.Nanosecond())
			writeBulkJSON(w, http.StatusInternalServerError, []salesforceError{{ErrorCode: "UNKNOWN_EXCEPTION", Message: message}})
		} else {
			w.Header().Set("Content-Type", contentType)
			w.WriteHeader(http.StatusOK)
		}
		return
	}
	if job.state != "JobComplete" {
		writeSalesforceError(w, errMalformedRequest, "Bulk API v2 ingest job has not completed")
		return
	}
	var buffer bytes.Buffer
	switch route {
	case "successfulResults":
		buffer.WriteString(`"sf__Id","sf__Created",`)
	case "failedResults":
		buffer.WriteString(`"sf__Id","sf__Error",`)
	}
	buffer.WriteString(job.header)
	writeBulkLineEnding(&buffer, job.lineEnding)
	order := make([]int, 0, len(job.results))
	for _, unread := range []bool{false, true} {
		// Rows that could not be read come after those that a save refused.
		// NATIVE request_values/org.tsv failedResults
		for i, result := range job.results {
			if strings.HasPrefix(result.Error, "INVALID_FIELD:"+bulkCellFailure) == unread {
				order = append(order, i)
			}
		}
	}
	for _, i := range order {
		result := job.results[i]
		var row []string
		switch {
		case route == "successfulResults" && result.Success:
			row = []string{string(result.ID), strconv.FormatBool(result.Created)}
		case route == "failedResults" && !result.Success:
			id := ""
			// From API 53.0, a failed delete echoes the ID in both columns.
			if job.operation == "delete" && canonicalRESTMajor(job.version) >= 53 {
				id = string(result.ID)
			}
			// A failed update, also of an upsert, does so in the captures of 62.0
			// and later, unless a cell could not be read.
			// NATIVE collection_parent_and_flow_text/org.tsv flow.update.*.bulk
			// and bulk2.tsv
			if (job.operation == "update" || job.operation == "upsert") && canonicalRESTMajor(job.version) >= 62 && !strings.HasPrefix(result.Error, "INVALID_FIELD:"+bulkCellFailure) {
				id = string(result.ID)
			}
			row = []string{id, result.Error}
		default:
			continue
		}
		for column, v := range job.rows[i+1] {
			if v == "#N/A" && (job.operation == "insert" || job.operation == "update" && result.Success) {
				v = ""
			}
			if column < len(job.types) {
				v = bulkResultCell(storage.Field{Type: job.types[column]}, v)
			}
			row = append(row, v)
		}
		writeQuotedBulkCSVRow(&buffer, job.lineEnding, row)
	}
	w.Header().Set("Content-Type", contentType)
	_, _ = w.Write(buffer.Bytes())
}

// bulkIngestFailure spells the errors of a row for the failed results.
//
// NATIVE collection_parent_and_flow_text/org.tsv *.bulk
func bulkIngestFailure(job bulkIngestJob, result bulkCSVResult) string {
	failures := result.Errors
	if len(failures) == 0 {
		failures = []dml.Error{{StatusCode: result.StatusCode, Message: result.Error}}
	}
	var text strings.Builder
	for _, failure := range failures {
		message := fieldServiceWireErrorMessage(job.object, failure)
		if job.operation == "insert" && failure.WorkOrderLinePricebookInsert && (job.version == "62.0" || job.version == "67.0") {
			message += ": Product ID"
		}
		code, message, fields := restDMLFieldError(failure.StatusCode, message, failure.Fields, nil)
		if code == "" {
			code = salesforceErrorCode(errDMLFailure)
		}
		text.WriteString(code + ":" + message + ":")
		if len(fields) > 0 {
			text.WriteString(strings.Join(fields, ",") + " ")
		}
		text.WriteString("--")
	}
	return text.String()
}

func writeQuotedBulkCSVRow(buffer *bytes.Buffer, lineEnding string, row []string) {
	for i, v := range row {
		if i > 0 {
			buffer.WriteByte(',')
		}
		buffer.WriteString(`"` + strings.ReplaceAll(v, `"`, `""`) + `"`)
	}
	writeBulkLineEnding(buffer, lineEnding)
}

func writeBulkLineEnding(buffer *bytes.Buffer, lineEnding string) {
	if lineEnding == "CRLF" {
		buffer.WriteByte('\r')
	}
	buffer.WriteByte('\n')
}
