package server

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func (s *Server) handleFlowLookupAction(w http.ResponseWriter, r *http.Request, name string) {
	var payload struct {
		Inputs []json.RawMessage `json:"inputs"`
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxLocalRequestBodyBytes))
	if err != nil {
		if !writeRequestBodyLimitError(w, err) {
			writeSalesforceError(w, errMalformedJSON)
		}
		return
	}
	if err := json.Unmarshal(data, &payload); err != nil || len(payload.Inputs) == 0 {
		writeSalesforceError(w, errMalformedRequest)
		return
	}
	machine, err := s.visualforceRuntime()
	if err != nil {
		writeSalesforceError(w, errUnsupportedFeature, err.Error())
		return
	}
	user := s.currentUser(r, "")
	if id := selectedUserID(r, ""); (id != "" && !storage.IDsEqual(id, user.ID)) || user.System.IsDeleted {
		writeSalesforceError(w, errMalformedRequest, "invalid execution user")
		return
	}
	machine.SetCurrentUser(user)
	status := http.StatusOK
	results := make([]map[string]any, 0, len(payload.Inputs))
	for _, raw := range payload.Inputs {
		input, err := visualforceRemotingVMValue(raw)
		if err != nil || input.Kind != vm.ValueMap {
			writeSalesforceError(w, errMalformedRequest)
			return
		}
		out, code, message, err := machine.RunRESTFlowLookup(name, input)
		if err != nil {
			writeSalesforceError(w, errUnsupportedFeature, err.Error())
			return
		}
		result := map[string]any{
			"actionName": name, "isSuccess": code == "", "errors": nil,
			"outputValues": s.apexRestJSONValue(out), "expectedError": false,
			"invocationId": nil, "outcome": nil, "sortOrder": -1, "version": 1,
		}
		if code != "" {
			status = http.StatusBadRequest
			result["errors"] = []map[string]any{{"statusCode": code, "message": message, "fields": []string{}}}
		}
		results = append(results, result)
	}
	writeJSON(w, status, results)
}
