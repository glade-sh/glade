package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRESTQueryLocatorErrorsNativeConformance(t *testing.T) {
	for _, major := range []int{62, 63, 64} {
		t.Run(fmt.Sprint(major), func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			for _, tc := range []struct {
				token, code, message string
			}{
				{"juniper", "INVALID_QUERY_LOCATOR_FORMAT", "The format of the query locator(juniper) isn't valid."},
				{"01g000000000001AAA-200", "QUERY_LOCATOR_EXPIRED", "The query locator(01g000000000001) has expired."},
			} {
				t.Run(tc.code, func(t *testing.T) {
					path := fmt.Sprintf("/services/data/v%d.0/query/%s", major, tc.token)
					rec := restLocatorRequest(handler, http.MethodGet, path, "")
					assertRESTQueryLocatorError(t, rec, tc.code, tc.message)
				})
			}
		})
	}
}

// The local URL batchSize option uses bounded replay slots. Standard pages
// survive 33 completions (query_locator_pages/retention.tsv).
func TestRESTEvictedCompletedQueryLocatorExpires(t *testing.T) {
	handler := restLocatorTestServer(201)
	query := "/services/data/v64.0/query" + restLocatorPagingQuery + "&batchSize=200"
	expired := restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, query, "200"), 201, 200, false)
	restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, expired, "200"), 201, 1, true)
	restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, expired, "200"), 201, 1, true)
	for i := 0; i < maxQueryLocators; i++ {
		next := restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, query, "200"), 201, 200, false)
		restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, next, "200"), 201, 1, true)
	}
	locator := strings.TrimSuffix(path.Base(expired), "-200")
	rec := restLocatorRequest(handler, http.MethodGet, expired, "200")
	assertRESTQueryLocatorError(t, rec, "QUERY_LOCATOR_EXPIRED", fmt.Sprintf("The query locator(%s) has expired.", locator))

	const unissued = "gladeql999999-200"
	rec = restLocatorRequest(handler, http.MethodGet, path.Dir(expired)+"/"+unissued, "200")
	assertRESTQueryLocatorError(t, rec, "INVALID_QUERY_LOCATOR_FORMAT", fmt.Sprintf("The format of the query locator(%s) isn't valid.", unissued))
}

func assertRESTQueryLocatorError(t *testing.T, rec *httptest.ResponseRecorder, code, message string) {
	t.Helper()
	var body []struct {
		ErrorCode            string
		Message              string
		ExtendedErrorDetails []struct {
			ExtendedErrorCode string
			Message           string
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusBadRequest || len(body) != 1 ||
		body[0].ErrorCode != "INVALID_QUERY_LOCATOR" || body[0].Message != "invalid query locator" ||
		len(body[0].ExtendedErrorDetails) != 1 || body[0].ExtendedErrorDetails[0].ExtendedErrorCode != code ||
		body[0].ExtendedErrorDetails[0].Message != message {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
}

func TestRESTQueryLocatorTerminalReplayNativeConformance(t *testing.T) {
	handler := restLocatorTestServer(2101)
	for _, major := range []int{62, 63, 64} {
		t.Run(fmt.Sprint(major), func(t *testing.T) {
			path := fmt.Sprintf("/services/data/v%d.0/query?q=SELECT+Id+FROM+Account+ORDER+BY+Name", major)
			initial := restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, path, "2000"), 2101, 2000, false)
			terminal := restLocatorRequest(handler, http.MethodGet, initial, "2000")
			restLocatorPage(t, terminal, 2101, 101, true)
			replay := restLocatorRequest(handler, http.MethodGet, initial, "2000")
			restLocatorPage(t, replay, 2101, 101, true)
			if terminal.Body.String() != replay.Body.String() {
				t.Fatal("terminal page changed on replay")
			}
		})
	}
}

func restLocatorTestServer(rows int) *Server {
	org := testOrg()
	for i := 1; i <= rows; i++ {
		addAccountForTest(&org, storage.ID(fmt.Sprintf("001%012d", i)), fmt.Sprintf("Account %04d", i))
	}
	return New(&org)
}

func restLocatorRequest(handler *Server, method, path, batch string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	if batch != "" {
		r.Header.Set("Sforce-Query-Options", "batchSize="+batch)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, r)
	return rec
}

func restLocatorPage(t *testing.T, rec *httptest.ResponseRecorder, total, rows int, done bool) string {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	var page struct {
		TotalSize      int
		Done           bool
		Records        []json.RawMessage
		NextRecordsURL string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.TotalSize != total || len(page.Records) != rows || page.Done != done || (page.NextRecordsURL == "") != done {
		t.Fatalf("got total=%d, rows=%d, done=%v, next=%q", page.TotalSize, len(page.Records), page.Done, page.NextRecordsURL)
	}
	return page.NextRecordsURL
}
