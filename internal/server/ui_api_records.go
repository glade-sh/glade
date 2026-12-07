package server

import (
	"encoding/json"
	"net/http"

	"github.com/glade-sh/glade/internal/lwcbrowser"
	"github.com/glade-sh/glade/internal/storage"
)

func (s *Server) handleUIAPIRecordCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodPost)
		return
	}
	var input lwcbrowser.WireCreateRecordRequest
	if rejectOversizeRequestBody(w, r) {
		return
	}
	if err := decodeRequestJSONDocument(w, r, &input); err != nil {
		if !writeRequestBodyLimitError(w, err) {
			writeSalesforceError(w, errMalformedJSON, err.Error())
		}
		return
	}
	objectName, object, ok := findOrgObject(s.Org, input.APIName)
	if !ok {
		writeSalesforceError(w, errUnknownObject)
		return
	}
	record := storage.Record{Object: objectName, Fields: make(map[string]storage.Value, len(input.Fields))}
	for field, raw := range input.Fields {
		if number, ok := raw.(json.Number); ok {
			// UseNumber retains the digits but defers the decoder's range check.
			if _, err := number.Float64(); err != nil {
				writeSalesforceError(w, errMalformedJSON, err.Error())
				return
			}
		}
		value, failure := recordInputStorageValue(object.Definition, s.Org.Namespace, field, raw, "create")
		if failure != nil {
			writeJSON(w, failure.Status, []salesforceError{{ErrorCode: failure.Type, Message: failure.Message}})
			return
		}
		record.Fields[field] = value
	}
	next := s.Org.CloneCopyOnWrite()
	engine := s.newDMLEngine(r, &next)
	result := engine.Insert([]storage.Record{record})[0]
	if !result.Success {
		failure := recordDMLWireError(object.Definition, result, "create", input.Fields)
		if result.StatusCode == "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY" {
			failure.Status = http.StatusForbidden
			failure.RecordBody["statusCode"] = failure.Status
		}
		writeJSON(w, failure.Status, failure.RecordBody)
		return
	}
	if err := s.commitOrg(next); err != nil {
		writeSalesforceError(w, errStoreFailure, err.Error())
		return
	}
	stored := next.Objects[objectName].Records[result.ID]
	writeJSON(w, http.StatusCreated, recordWireMutationPayload(&next, objectName, stored))
}
