package server

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func supportsRESTQueryAllLocator(version, method string) bool {
	major := capturedRESTMajor(version)
	if major >= 65 {
		return true
	}
	if major < 62 {
		return false
	}
	switch method {
	case http.MethodHead, http.MethodOptions, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodPost:
		return true
	default:
		return false
	}
}

func (s *Server) handleRESTQueryAllLocator(w http.ResponseWriter, r *http.Request, token, version string) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		s.writeQueryLocatorPage(w, r, token, version)
	case http.MethodOptions:
		w.WriteHeader(http.StatusOK)
	default:
		const allow = "HEAD,GET"
		w.Header().Set("Allow", allow)
		writeSalesforceError(w, errMethodNotAllowed, fmt.Sprintf("HTTP Method '%s' not allowed. Allowed are %s", r.Method, allow))
	}
}

func restQueryBatchOption(r *http.Request) (string, bool) {
	name, raw, ok := strings.Cut(r.Header.Get("Sforce-Query-Options"), "=")
	return strings.TrimSpace(raw), ok && strings.EqualFold(strings.TrimSpace(name), "batchSize")
}

type queryLocatorErrorDetail struct {
	ErrorCode string `json:"extendedErrorCode"`
	Message   string `json:"message,omitempty"`
}

type queryLocatorError struct {
	salesforceError
	Details []queryLocatorErrorDetail `json:"extendedErrorDetails"`
}

func validRESTQueryLocatorID(id string) bool {
	if suffix, local := strings.CutPrefix(id, localQueryLocatorPrefix); local {
		_, err := strconv.ParseUint(suffix, 10, 64)
		return err == nil && len(suffix) >= 6
	}
	return storage.ValidateID(storage.ID(id)) == nil
}

func writeRESTQueryLocatorError(w http.ResponseWriter, token, locator string, present, expiredLocal bool) {
	id, suffix, hasOffset := strings.Cut(token, "-")
	if hasOffset && id != "" && !validRESTQueryLocatorID(id) {
		writeSalesforceError(w, errInvalidQueryLocator, "bad id "+id)
		return
	}
	detail := queryLocatorErrorDetail{
		ErrorCode: "INVALID_QUERY_LOCATOR_FORMAT",
		Message:   fmt.Sprintf("The format of the query locator(%s) isn't valid.", token),
	}
	if _, _, parsed := parseQueryLocatorToken(token); parsed && id == locator && !strings.HasPrefix(suffix, "+") &&
		(!strings.HasPrefix(locator, localQueryLocatorPrefix) || present) {
		detail = queryLocatorErrorDetail{ErrorCode: "QUERY_LOCATOR_NOT_FOUND"}
	}
	var expiredID string
	switch {
	case expiredLocal:
		expiredID = locator
	case strings.HasPrefix(locator, "01g") && storage.ValidateID(storage.ID(locator)) == nil:
		expiredID = locator[:15]
	}
	if expiredID != "" {
		detail.ErrorCode = "QUERY_LOCATOR_EXPIRED"
		detail.Message = fmt.Sprintf("The query locator(%s) has expired.", expiredID)
	}
	writeJSON(w, http.StatusBadRequest, []queryLocatorError{{
		salesforceError: salesforceError{ErrorCode: "INVALID_QUERY_LOCATOR", Message: "invalid query locator"},
		Details:         []queryLocatorErrorDetail{detail},
	}})
}
