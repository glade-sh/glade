package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
)

// These captures cover zero-week Birthdate filters in REST query, queryAll
// and composite, plus mixed date-list diagnostics in REST query.
func capturedRESTDateWindowRequest(r *http.Request, parts []string, version string) bool {
	if len(parts) != 4 || !strings.HasPrefix(version, "v") ||
		canonicalRESTMajor(version) < oldestPlatformRESTAPIVersion || restVersionUnservedNatively(version) != restVersionServed {
		return false
	}
	switch parts[3] {
	case "query", "queryAll":
		return r.Method == http.MethodGet && capturedRESTDateQuery(r.URL, version, parts[3] == "query" && version == "v62.0")
	case "composite":
		return r.Method == http.MethodPost && capturedRESTZeroWeekComposite(r, version)
	default:
		return false
	}
}

func capturedRESTDateQuery(requestURL *url.URL, version string, allowMixedDateError bool) bool {
	base := "/services/data/" + version + "/"
	path := requestURL.EscapedPath()
	if path != base+"query" && path != base+"queryAll" {
		return false
	}
	params, err := url.ParseQuery(requestURL.RawQuery)
	if err != nil || len(params) != 1 || len(params["q"]) != 1 {
		return false
	}
	queryText := params.Get("q")
	query, err := soql.Parse(queryText)
	if err != nil {
		if !allowMixedDateError {
			return false
		}
		_, ok := mixedDateListRESTMessage(queryText, err)
		return ok
	}
	return capturedRESTZeroWeekQuery(query)
}

func capturedRESTZeroWeekQuery(query soql.Query) bool {
	if !strings.EqualFold(query.Object, "Contact") ||
		len(query.Fields) != 1 || !strings.EqualFold(query.Fields[0], "LastName") ||
		len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 ||
		query.Where == nil || query.Where.Not || len(query.Where.And) != 2 ||
		len(query.Order) != 1 || !strings.EqualFold(query.Order[0].Field, "LastName") || query.Order[0].Desc {
		return false
	}
	idFilter, dateFilter := query.Where.And[0], query.Where.And[1]
	return !idFilter.Not && strings.EqualFold(idFilter.Field, "Id") && idFilter.Op == "IN" && len(idFilter.Values) != 0 &&
		!dateFilter.Not && strings.EqualFold(dateFilter.Field, "Birthdate") && dateFilter.ZeroWeekComparison
}

func mixedDateListRESTMessage(query string, err error) (string, bool) {
	var detail *soql.QueryError
	if !errors.As(err, &detail) || detail.MixedDateListOffset == nil {
		return "", false
	}
	offset := *detail.MixedDateListOffset
	if offset < 0 || offset >= len(query) {
		return "", false
	}
	lineStart := strings.LastIndexByte(query[:offset], '\n') + 1
	row := strings.Count(query[:lineStart], "\n") + 1
	line, _, _ := strings.Cut(query[lineStart:], "\n")
	column := offset - lineStart + 1
	const excerptRadius = 30
	start := max(0, column-1-excerptRadius)
	for start > 0 && !strings.ContainsRune(" \t\r", rune(line[start])) && !strings.ContainsRune(" \t\r", rune(line[start-1])) {
		start--
	}
	end := min(len(line), column+excerptRadius)
	for end < len(line) && !strings.ContainsRune(" \t\r,", rune(line[end])) {
		end++
	}
	return fmt.Sprintf("\n%s\n%s^\nERROR at Row:%d:Column:%d\n%s",
		line[start:end], strings.Repeat(" ", column-1-start), row, column, detail.Message), true
}

func capturedRESTZeroWeekComposite(r *http.Request, version string) bool {
	if r.Body == nil || r.ContentLength > maxLocalRequestBodyBytes ||
		r.URL.EscapedPath() != "/services/data/"+version+"/composite" || r.URL.RawQuery != "" {
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxLocalRequestBodyBytes+1))
	r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(raw), r.Body))
	var envelope compositeRequestEnvelope
	if err != nil || len(raw) > maxLocalRequestBodyBytes || json.Unmarshal(raw, &envelope) != nil || envelope.AllOrNone || len(envelope.CompositeRequest) == 0 {
		return false
	}
	for _, subrequest := range envelope.CompositeRequest {
		target, err := url.ParseRequestURI(subrequest.URL)
		if err != nil || subrequest.Method != http.MethodGet || !capturedRESTDateQuery(target, version, false) {
			return false
		}
	}
	return true
}

func writeCapturedDateCompositeVersionError(w http.ResponseWriter, version string) bool {
	major := canonicalRESTMajor(version)
	switch {
	case major < 34:
		writeSalesforceError(w, errUnknownEndpoint, nativeRESTResourceNotFoundMessage)
	case major < 37:
		writeJSON(w, http.StatusForbidden, []salesforceError{{
			ErrorCode: "API_DISABLED_FOR_ORG",
			Message:   "Composite Api is not enabled.",
		}})
	default:
		return false
	}
	return true
}
