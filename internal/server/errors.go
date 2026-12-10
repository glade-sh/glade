package server

import (
	"encoding/xml"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
)

type salesforceError struct {
	ErrorCode string   `json:"errorCode" xml:"errorCode"`
	Message   string   `json:"message" xml:"message"`
	Fields    []string `json:"fields,omitzero" xml:"fields,omitempty"`
}

type serverErrorKind string

const (
	errUnknownEndpoint      serverErrorKind = "unknown_endpoint"
	errUnknownObject        serverErrorKind = "unknown_object"
	errUnknownRecord        serverErrorKind = "unknown_record"
	errUnknownSObject       serverErrorKind = "unknown_sobject_endpoint"
	errUnknownGLADE         serverErrorKind = "unknown_glade_endpoint"
	errUnknownTooling       serverErrorKind = "unknown_tooling_endpoint"
	errUnknownComposite     serverErrorKind = "unknown_composite_endpoint"
	errMethodNotAllowed     serverErrorKind = "method_not_allowed"
	errMalformedJSON        serverErrorKind = "malformed_json"
	errInvalidBatchSize     serverErrorKind = "invalid_batch_size"
	errInvalidArgumentType  serverErrorKind = "invalid_argument_type"
	errMalformedQuery       serverErrorKind = "malformed_query"
	errInvalidQueryLocator  serverErrorKind = "invalid_query_locator"
	errMalformedID          serverErrorKind = "malformed_id"
	errMalformedRequest     serverErrorKind = "malformed_request"
	errBulkResultVersion    serverErrorKind = "bulk_query_version_conflict"
	errInvalidQueryValue    serverErrorKind = "invalid_query_value"
	errBulkAPIRequest       serverErrorKind = "bulk_api_request"
	errInvalidField         serverErrorKind = "invalid_field"
	errAPIError             serverErrorKind = "api_error"
	errInvalidReset         serverErrorKind = "invalid_reset"
	errInvalidFixture       serverErrorKind = "invalid_fixture"
	errUnsupportedFeature   serverErrorKind = "unsupported_feature"
	errDMLFailure           serverErrorKind = "dml_failure"
	errStoreFailure         serverErrorKind = "store_failure"
	errRequiredFieldMissing serverErrorKind = "required_field_missing"
	errDuplicateValue       serverErrorKind = "duplicate_value"
	errRequestLimitExceeded serverErrorKind = "request_limit_exceeded"
)

type serverErrorSpec struct {
	status  int
	code    string
	message string
}

var serverErrorSpecs = map[serverErrorKind]serverErrorSpec{
	errUnknownEndpoint:      {status: http.StatusNotFound, code: "NOT_FOUND", message: "unknown endpoint"},
	errUnknownObject:        {status: http.StatusNotFound, code: "NOT_FOUND", message: "unknown object"},
	errUnknownRecord:        {status: http.StatusNotFound, code: "NOT_FOUND", message: "record not found"},
	errUnknownSObject:       {status: http.StatusNotFound, code: "NOT_FOUND", message: "unknown sobject endpoint"},
	errUnknownGLADE:         {status: http.StatusNotFound, code: "NOT_FOUND", message: "unknown glade endpoint"},
	errUnknownTooling:       {status: http.StatusNotFound, code: "NOT_FOUND", message: "unknown tooling endpoint"},
	errUnknownComposite:     {status: http.StatusNotFound, code: "NOT_FOUND", message: "unknown composite endpoint"},
	errMethodNotAllowed:     {status: http.StatusMethodNotAllowed, code: "METHOD_NOT_ALLOWED", message: "method not allowed"},
	errMalformedJSON:        {status: http.StatusBadRequest, code: "JSON_PARSER_ERROR", message: "malformed JSON"},
	errInvalidBatchSize:     {status: http.StatusBadRequest, code: "INVALID_BATCH_SIZE", message: "invalid batch size"},
	errInvalidArgumentType:  {status: http.StatusBadRequest, code: "INVALID_ARGUMENT_TYPE", message: "invalid argument type"},
	errMalformedRequest:     {status: http.StatusBadRequest, code: "MALFORMED_REQUEST", message: "malformed request"},
	errMalformedQuery:       {status: http.StatusBadRequest, code: "MALFORMED_QUERY", message: "malformed query"},
	errInvalidQueryLocator:  {status: http.StatusBadRequest, code: "INVALID_QUERY_LOCATOR", message: "invalid query locator"},
	errMalformedID:          {status: http.StatusBadRequest, code: "MALFORMED_ID", message: "malformed id"},
	errBulkResultVersion:    {status: http.StatusConflict, code: "CONFLICT", message: "The API version must match the version that was specified in the request that created the job."},
	errInvalidQueryValue:    {status: http.StatusBadRequest, code: "INVALID_QUERY_VALUE", message: "Invalid query parameter value"},
	errBulkAPIRequest:       {status: http.StatusBadRequest, code: "BULK_API_ERROR", message: "invalid Bulk API request"},
	errInvalidField:         {status: http.StatusBadRequest, code: "INVALID_FIELD", message: "invalid field"},
	errAPIError:             {status: http.StatusBadRequest, code: "API_ERROR", message: "API error"},
	errInvalidReset:         {status: http.StatusBadRequest, code: "INVALID_RESET", message: "invalid reset"},
	errInvalidFixture:       {status: http.StatusBadRequest, code: "INVALID_FIXTURE", message: "invalid fixture"},
	errUnsupportedFeature:   {status: http.StatusNotImplemented, code: "UNSUPPORTED_FEATURE", message: "unsupported feature"},
	errDMLFailure:           {status: http.StatusBadRequest, code: "DML_EXCEPTION", message: "DML operation failed"},
	errStoreFailure:         {status: http.StatusInternalServerError, code: "SERVER_ERROR", message: "store failure"},
	errRequiredFieldMissing: {status: http.StatusBadRequest, code: "REQUIRED_FIELD_MISSING", message: "required field missing"},
	errDuplicateValue:       {status: http.StatusBadRequest, code: "DUPLICATE_VALUE", message: "duplicate value"},
	errRequestLimitExceeded: {status: http.StatusBadRequest, code: "REQUEST_LIMIT_EXCEEDED", message: "request limit exceeded"},
}

func writeSalesforceError(w http.ResponseWriter, kind serverErrorKind, message ...string) {
	spec, ok := serverErrorSpecs[kind]
	if !ok {
		spec = serverErrorSpec{status: http.StatusInternalServerError, code: "SERVER_ERROR", message: "server error"}
	}
	msg := spec.message
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	writeJSON(w, spec.status, []salesforceError{{ErrorCode: spec.code, Message: msg}})
}

func writeRequestBodyLimitError(w http.ResponseWriter, err error) bool {
	var maxErr *http.MaxBytesError
	if !errors.As(err, &maxErr) {
		return false
	}
	writeRequestBodyTooLarge(w)
	return true
}

func rejectOversizeRequestBody(w http.ResponseWriter, r *http.Request) bool {
	if r != nil && r.ContentLength > maxLocalRequestBodyBytes {
		writeRequestBodyTooLarge(w)
		return true
	}
	return false
}

func writeRequestBodyTooLarge(w http.ResponseWriter) {
	writeJSON(w, http.StatusRequestEntityTooLarge, []salesforceError{{
		ErrorCode: salesforceErrorCode(errRequestLimitExceeded),
		Message:   "request body too large",
	}})
}

func salesforceErrorCode(kind serverErrorKind) string {
	spec, ok := serverErrorSpecs[kind]
	if !ok {
		return "SERVER_ERROR"
	}
	return spec.code
}

func writeMethodNotAllowed(w http.ResponseWriter, allowed ...string) {
	if len(allowed) > 0 {
		w.Header().Set("Allow", strings.Join(allowed, ", "))
	}
	writeSalesforceError(w, errMethodNotAllowed)
}

func writeUnavailableDescribe(w http.ResponseWriter, r *http.Request) {
	detail := salesforceError{ErrorCode: "NOT_FOUND", Message: nativeRESTResourceNotFoundMessage}
	accept, _, _ := mime.ParseMediaType(r.Header.Get("Accept"))
	if accept == "application/xml" {
		w.Header().Set("Content-Type", "application/xml;charset=UTF-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, strings.TrimSpace(xml.Header))
		body := struct {
			XMLName xml.Name `xml:"Errors"`
			Error   salesforceError
		}{Error: detail}
		_ = xml.NewEncoder(w).Encode(body)
		return
	}
	writeJSONContentType(w, http.StatusNotFound, "application/json;charset=UTF-8", []salesforceError{detail})
}
