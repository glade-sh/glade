package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func fieldServiceIngestObject(name string) string {
	switch {
	case strings.EqualFold(name, "Shift"):
		return "Shift"
	case strings.EqualFold(name, "WorkOrderLineItem"):
		return "WorkOrderLineItem"
	default:
		return ""
	}
}

func fieldServiceInsertObject(parts []string) string {
	if len(parts) == 5 && parts[0] == "services" && parts[1] == "data" && parts[3] == "sobjects" {
		return fieldServiceIngestObject(parts[4])
	}
	return ""
}

// R5G3-23 captured these Field Service REST paths at 62.0 as well as
// 67.0. Gate the envelopes by object before admitting the older version.
func (s *Server) capturedFieldServiceRESTRequest(r *http.Request, parts []string, version string) bool {
	if version != "v62.0" {
		return false
	}
	if r.Method == http.MethodPost && fieldServiceInsertObject(parts) != "" {
		return true
	}
	route := parts[3:]
	switch route[0] {
	case "composite":
		if r.Method != http.MethodPost {
			return false
		}
		if len(route) == 1 {
			var envelope compositeRequestEnvelope
			if !inspectCapturedRESTBody(r, &envelope) || len(envelope.CompositeRequest) == 0 {
				return false
			}
			for _, subrequest := range envelope.CompositeRequest {
				target, err := url.Parse(subrequest.URL)
				if err != nil || !strings.EqualFold(subrequest.Method, http.MethodPost) {
					return false
				}
				subpath := splitPath(target.EscapedPath())
				if fieldServiceInsertObject(subpath) == "" || subpath[2] != version {
					return false
				}
			}
			return true
		}
		if len(route) == 2 && route[1] == "sobjects" {
			var envelope struct {
				Records []struct {
					Attributes struct{ Type string }
				}
			}
			if !inspectCapturedRESTBody(r, &envelope) || len(envelope.Records) == 0 {
				return false
			}
			for _, record := range envelope.Records {
				if fieldServiceIngestObject(record.Attributes.Type) == "" {
					return false
				}
			}
			return true
		}
	case "jobs":
		if len(route) < 2 || route[1] != "ingest" {
			return false
		}
		if len(route) == 2 {
			var body struct {
				Object      string `json:"object"`
				Operation   string `json:"operation"`
				ContentType string `json:"contentType"`
			}
			return r.Method == http.MethodPost && inspectCapturedRESTBody(r, &body) &&
				fieldServiceIngestObject(body.Object) != "" && strings.EqualFold(body.Operation, "insert") &&
				(body.ContentType == "" || strings.EqualFold(body.ContentType, "CSV"))
		}
		job, ok := s.findBulkIngestJob(r, route[2])
		return ok && job.version == version && fieldServiceIngestObject(job.object) != ""
	}
	return false
}

// The original handler still owns validation of the accepted envelope.
func inspectCapturedRESTBody(r *http.Request, dest any) bool {
	if r.Body == nil || r.ContentLength > maxLocalRequestBodyBytes {
		return false
	}
	original := r.Body
	data, err := io.ReadAll(io.LimitReader(original, maxLocalRequestBodyBytes+1))
	r.Body = struct {
		io.Reader
		io.Closer
	}{Reader: io.MultiReader(bytes.NewReader(data), original), Closer: original}
	return err == nil && len(data) <= maxLocalRequestBodyBytes && json.Unmarshal(data, dest) == nil
}

func fieldServiceRESTInsertResult(object string, result dml.Result) dml.Result {
	if fieldServiceIngestObject(object) != "Shift" || len(result.Errors) == 0 {
		return result
	}
	result.Errors = slices.Clone(result.Errors)
	for i, failure := range result.Errors {
		result.Errors[i].Message = fieldServiceWireErrorMessage(object, failure)
	}
	return result
}

// Shift's REST and Bulk errors include the field's label after the DML message.
func fieldServiceWireErrorMessage(object string, failure dml.Error) string {
	if fieldServiceIngestObject(object) == "Shift" &&
		failure.StatusCode == "FIELD_INTEGRITY_EXCEPTION" &&
		len(failure.Fields) == 1 && failure.Fields[0] == "EndTime" {
		return failure.Message + ": End Time"
	}
	return failure.Message
}

// In an external-key Bulk upsert, a missing parent in the new line items
// rejects the insert group. Existing lines matched by the key still update.
func filterBulkLineItemInserts(org *storage.OrgState, key string, records []storage.Record, rowIndexes []int, results []bulkCSVResult) ([]storage.Record, []int) {
	object := org.Objects["WorkOrderLineItem"]
	field, _ := storage.ResolveFieldName(object.Definition, org.Namespace, key)
	// An update by ID can assign or clear the match key. Let DML resolve
	// those jobs in row order, since the starting keys do not classify them.
	for _, r := range records {
		_, hasKey := r.GetField(field)
		if r.ID != "" && (hasKey || r.HasExplicitNull(field)) {
			return records, rowIndexes
		}
	}

	isNew := func(r storage.Record) bool {
		value, hasKey := r.GetField(field)
		return r.ID == "" && hasKey && dml.IsUnmatchedExternalID(object, field, value)
	}
	missingParent := slices.ContainsFunc(records, func(r storage.Record) bool {
		_, hasParent := r.GetField("WorkOrderId")
		return !hasParent && isNew(r)
	})
	if !missingParent {
		return records, rowIndexes
	}
	keep := 0
	for i, r := range records {
		if isNew(r) {
			results[rowIndexes[i]] = bulkCSVResult{StatusCode: "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", Error: "insufficient access rights on cross-reference id"}
			continue
		}
		records[keep], rowIndexes[keep] = r, rowIndexes[i]
		keep++
	}
	return records[:keep], rowIndexes[:keep]
}
