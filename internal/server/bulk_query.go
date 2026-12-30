package server

import (
	"bytes"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// The Bulk 2.0 query-job route is served from v47.0, independently of the
// default local REST version window.
func (s *Server) bulkQueryJobRESTVersion(r *http.Request, parts []string, version string) bool {
	if len(parts) < 5 || parts[3] != "jobs" || parts[4] != "query" {
		return false
	}
	major := canonicalRESTMajor(version)
	// Admit historical paged reads for known jobs.
	if r.Method == http.MethodGet && len(parts) == 7 && parts[6] == "results" {
		query := r.URL.Query()
		if query.Has("locator") || query.Has("maxRecords") {
			if _, ok := s.lookupBulkQueryJob(r, parts[5]); !ok {
				return false
			}
		}
	}
	return strings.HasPrefix(version, "v") && major >= 47 &&
		restVersionUnservedNatively(version) == restVersionServed
}

func (s *Server) handleBulkJobsWithQueryPaging(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	if len(parts) < 1 {
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeJSON(w, http.StatusOK, bulkJobsDiscoveryPayload(version))
		return
	}
	switch parts[0] {
	case "query":
		s.handleBulkQueryJobWithPaging(w, r, version, parts[1:])
	case "ingest":
		s.handleBulkIngest(w, r, version, parts[1:])
	default:
		writeSalesforceError(w, errUnknownEndpoint)
	}
}

func (s *Server) handleBulkQueryJobWithPaging(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	switch {
	case len(parts) == 0:
		if !methodAllowed(r, http.MethodGet, http.MethodPost) {
			writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
			return
		}
		if r.Method == http.MethodPost {
			s.createBulkQueryJob(w, r, version)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Bulk API v2 query jobs collection listing is not implemented in the local server")
	case len(parts) == 1:
		if !methodAllowed(r, http.MethodGet, http.MethodPatch, http.MethodDelete) {
			writeMethodNotAllowed(w, http.MethodGet, http.MethodPatch, http.MethodDelete)
			return
		}
		if r.Method == http.MethodGet {
			s.writeBulkQueryJobRecord(w, r, parts[0])
			return
		}
		if r.Method == http.MethodPatch {
			if _, ok := decodeOptionalJSONObject(w, r); !ok {
				return
			}
		}
		writeSalesforceError(w, errUnsupportedFeature, "Bulk API v2 query job mutation is not implemented in the local server")
	case len(parts) == 2 && parts[1] == "results":
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		s.writeBulkQueryJobPagedResults(w, r, version, parts[0])
	default:
		writeSalesforceError(w, errUnknownEndpoint)
	}
}

// API 50 changed the Bulk query CSV format from alphabetical to SELECT order.
// Result reads are compatible across versions that use the same format.
func bulkQueryUsesSelectOrder(version string) bool {
	return canonicalRESTMajor(version) >= 50
}

func (s *Server) writeBulkQueryJobPagedResults(w http.ResponseWriter, r *http.Request, version, id string) {
	job, ok := s.lookupBulkQueryJob(r, id)
	if !ok {
		writeSalesforceError(w, errUnknownEndpoint, "Bulk API v2 query job not found")
		return
	}
	if bulkQueryUsesSelectOrder(job.version) != bulkQueryUsesSelectOrder(version) {
		writeSalesforceError(w, errBulkResultVersion)
		return
	}
	start, ok := parseBulkQueryLocator(w, r.URL.Query().Get("locator"), job.id, len(job.records))
	if !ok {
		return
	}
	maxRecords, ok := parseBulkQueryMaxRecords(w, r.URL.Query().Get("maxRecords"), len(job.records)-start)
	if !ok {
		return
	}
	end := start + maxRecords
	var buffer bytes.Buffer
	writeQuotedBulkCSVRow(&buffer, "LF", job.fields)
	for _, record := range job.records[start:end] {
		row := make([]string, 0, len(job.fields))
		for _, field := range job.fields {
			row = append(row, bulkCSVValue(record, field))
		}
		writeQuotedBulkCSVRow(&buffer, "LF", row)
	}
	locator := "null"
	if end < len(job.records) {
		locator = job.id + "-" + strconv.Itoa(end)
	}
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Sforce-Locator", locator)
	w.Header().Set("Sforce-NumberOfRecords", strconv.Itoa(end-start))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buffer.Bytes())
}

func parseBulkQueryLocator(w http.ResponseWriter, raw, jobID string, total int) (int, bool) {
	if raw == "" || raw == "null" && total == 0 {
		return 0, true
	}
	id, offset, ok := parseQueryLocatorToken(raw)
	if !ok || id != jobID || offset >= total {
		writeBulkJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "INVALID_QUERY_VALUE", Message: fmt.Sprintf("Query parameter 'locator' has invalid value: %s", raw)}})
		return 0, false
	}
	return offset, true
}

func parseBulkQueryMaxRecords(w http.ResponseWriter, raw string, remaining int) (int, bool) {
	if raw == "" {
		return remaining, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		writeSalesforceError(w, errInvalidQueryValue, "maxRecords value needs to be a valid long. Was <"+raw+">")
		return 0, false
	}
	if value <= 0 {
		writeSalesforceError(w, errMalformedQuery, "maxRecords must be a positive integer")
		return 0, false
	}
	return min(value, remaining), true
}
