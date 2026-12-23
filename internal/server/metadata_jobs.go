package server

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type metadataLocalJob struct {
	ID         string
	Kind       string
	CheckOnly  bool
	Multipart  bool
	Components []metadataComponent
	Failures   []metadataDeployFailure
	Warnings   []metadataDeployFailure
}

type metadataDeployFailure struct {
	ComponentType string `json:"componentType"`
	FullName      string `json:"fullName"`
	FileName      string `json:"fileName"`
	Problem       string `json:"problem"`
	ProblemType   string `json:"problemType,omitempty"`
	LineNumber    int    `json:"lineNumber,omitempty"`
	ColumnNumber  int    `json:"columnNumber,omitempty"`
	Success       bool   `json:"success"`
}

func (job metadataLocalJob) status() string {
	if len(job.Failures) > 0 {
		return "Failed"
	}
	return "Succeeded"
}

func (s *Server) handleMetadataRESTWithJobs(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	if len(parts) >= 1 {
		switch parts[0] {
		case "retrieveRequest":
			s.handleMetadataRetrieveJob(w, r, parts[1:])
			return
		case "deployRequest":
			s.handleMetadataDeployJob(w, r, parts[1:])
			return
		}
	}
	s.handleMetadataREST(w, r, version, parts)
}

func (s *Server) handleMetadataRetrieveJob(w http.ResponseWriter, r *http.Request, parts []string) {
	switch {
	case len(parts) == 0:
		if r.Method != http.MethodPost {
			writeMethodNotAllowed(w, http.MethodPost)
			return
		}
		if _, ok := decodeOptionalJSONObject(w, r); !ok {
			return
		}
		job := s.createMetadataJob("retrieve", false)
		writeJSON(w, http.StatusOK, metadataJobPayload(job))
	case len(parts) == 1:
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		job, ok := s.lookupMetadataJob(parts[0], "retrieve")
		if !ok {
			writeSalesforceError(w, errUnknownEndpoint, "metadata job not found")
			return
		}
		writeJSON(w, http.StatusOK, metadataJobPayload(job))
	case len(parts) == 2 && parts[1] == "results":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		job, ok := s.lookupMetadataJob(parts[0], "retrieve")
		if !ok {
			writeSalesforceError(w, errUnknownEndpoint, "metadata job not found")
			return
		}
		writeJSON(w, http.StatusOK, metadataRetrieveResultsPayload(job))
	default:
		writeSalesforceError(w, errUnknownEndpoint)
	}
}

func (s *Server) handleMetadataDeployJob(w http.ResponseWriter, r *http.Request, parts []string) {
	switch {
	case len(parts) == 0:
		if r.Method != http.MethodPost {
			writeMethodNotAllowed(w, http.MethodPost)
			return
		}
		if deployMediaType(r) == "multipart/form-data" {
			s.deployMultipart(w, r)
			return
		}
		body, ok := decodeOptionalJSONObject(w, r)
		if !ok {
			return
		}
		if _, hasOptions := body["deployOptions"]; hasOptions && deployMediaType(r) == "application/json" {
			writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "ARGUMENT_OBJECT_PARSE_ERROR", Message: "Deploy options should not be specified for the deploy recent validation request."}})
			return
		}
		checkOnly, err := metadataDeployCheckOnly(body)
		if err != nil {
			writeSalesforceError(w, errInvalidArgumentType, err.Error())
			return
		}
		if message := metadataDeployTestRunUnsupported(body); message != "" {
			writeSalesforceError(w, errUnsupportedFeature, message)
			return
		}
		job := s.createMetadataJob("deploy", checkOnly)
		writeJSON(w, http.StatusOK, metadataJobPayload(job))
	case len(parts) == 1:
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		job, ok := s.lookupMetadataJob(parts[0], "deploy")
		if !ok {
			writeSalesforceError(w, errUnknownEndpoint, "metadata job not found")
			return
		}
		if job.Multipart {
			writeJSON(w, http.StatusOK, map[string]any{"id": job.ID, "deployResult": metadataJobPayload(job)})
			return
		}
		writeJSON(w, http.StatusOK, metadataJobPayload(job))
	case len(parts) == 2 && (parts[1] == "results" || parts[1] == "deployDetails"):
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		job, ok := s.lookupMetadataJob(parts[0], "deploy")
		if !ok {
			writeSalesforceError(w, errUnknownEndpoint, "metadata job not found")
			return
		}
		if parts[1] == "deployDetails" {
			writeJSON(w, http.StatusOK, metadataDeployDetailsPayload(job))
			return
		}
		writeJSON(w, http.StatusOK, metadataDeployResultsPayload(job))
	default:
		writeSalesforceError(w, errUnknownEndpoint)
	}
}

func (s *Server) createMetadataJob(kind string, checkOnly bool) metadataLocalJob {
	if s.metadataJobs == nil {
		s.metadataJobs = make(map[string]metadataLocalJob)
	}
	id := ""
	switch kind {
	case "deploy":
		s.nextMetadataDeployID++
		id = fmt.Sprintf("0Af%012d", s.nextMetadataDeployID)
	case "retrieve":
		s.nextMetadataRetrieveID++
		id = fmt.Sprintf("0Ar%012d", s.nextMetadataRetrieveID)
	}
	job := metadataLocalJob{
		ID:         id,
		Kind:       kind,
		CheckOnly:  checkOnly,
		Components: append([]metadataComponent(nil), s.Source.Components...),
		Failures:   []metadataDeployFailure{},
	}
	if kind == "deploy" {
		s.Source.selectDeployComponents(&job)
	}
	s.metadataJobs[id] = job
	return job
}

func (s *Server) lookupMetadataJob(id, kind string) (metadataLocalJob, bool) {
	job, ok := s.metadataJobs[id]
	if !ok || job.Kind != kind {
		return metadataLocalJob{}, false
	}
	return job, true
}

func metadataJobPayload(job metadataLocalJob) map[string]any {
	payload := map[string]any{
		"id":                    job.ID,
		"done":                  true,
		"status":                job.status(),
		"success":               len(job.Failures) == 0,
		"kind":                  job.Kind,
		"numberComponentsTotal": len(job.Components) + len(job.Failures),
		"componentErrors":       job.Failures,
	}
	if job.Kind == "deploy" {
		payload["checkOnly"] = job.CheckOnly
		payload["numberComponentsDeployed"] = len(job.Components)
	}
	return payload
}

func metadataRetrieveResultsPayload(job metadataLocalJob) map[string]any {
	components := make([]map[string]any, 0, len(job.Components))
	for _, component := range job.Components {
		components = append(components, metadataFileProperties(component))
	}
	return map[string]any{
		"id":         job.ID,
		"done":       true,
		"status":     "Succeeded",
		"success":    true,
		"components": components,
	}
}

func metadataDeployResultsPayload(job metadataLocalJob) map[string]any {
	return map[string]any{
		"id":                 job.ID,
		"done":               true,
		"status":             job.status(),
		"success":            len(job.Failures) == 0,
		"componentSuccesses": metadataDeployComponentRows(job),
		"componentFailures":  append(job.Failures, job.Warnings...),
		"checkOnly":          job.CheckOnly,
	}
}

func metadataDeployDetailsPayload(job metadataLocalJob) map[string]any {
	return map[string]any{
		"id":      job.ID,
		"details": metadataDeployResultsPayload(job),
	}
}

func metadataDeployComponentRows(job metadataLocalJob) []map[string]any {
	rows := make([]map[string]any, 0, len(job.Components))
	for _, component := range job.Components {
		rows = append(rows, map[string]any{
			"componentType": component.Type,
			"fullName":      component.FullName,
			"fileName":      component.FileName,
			"success":       true,
			"changed":       false,
			"created":       false,
			"deleted":       false,
		})
	}
	return rows
}

func metadataDeployCheckOnly(body map[string]json.RawMessage) (bool, error) {
	raw, ok := body["deployOptions"]
	if !ok {
		return false, nil
	}
	var options *struct {
		CheckOnly json.RawMessage `json:"checkOnly"`
	}
	if err := json.Unmarshal(raw, &options); err != nil || options == nil {
		return false, fmt.Errorf("deployOptions must be an object")
	}
	switch string(options.CheckOnly) {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, fmt.Errorf("deployOptions.checkOnly must be a boolean")
	}
}

// The local deploy job does not execute Apex tests. A request that names a
// test level which runs tests must not report a successful job with an empty
// runTestResult, so it is refused before any job or resource is published.
func metadataDeployTestRunUnsupported(body map[string]json.RawMessage) string {
	var options struct {
		TestLevel string            `json:"testLevel"`
		RunTests  []json.RawMessage `json:"runTests"`
	}
	if raw, ok := body["deployOptions"]; !ok || json.Unmarshal(raw, &options) != nil {
		return ""
	}
	request := "testLevel " + options.TestLevel
	switch options.TestLevel {
	case "", "NoTestRun", "Default":
		if len(options.RunTests) == 0 {
			return ""
		}
		request = "runTests"
	}
	return "Metadata deploy with " + request + " is not implemented in the local server: the local deploy job does not run Apex tests; use glade test for local Apex test execution"
}
