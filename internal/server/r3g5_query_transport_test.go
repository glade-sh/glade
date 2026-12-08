package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestR3G5QueryTransportNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/namespaced_standard_field_soql/r3g5-48/"
	queries, err := os.ReadFile(fixture + "queries.json")
	if err != nil {
		t.Fatal(err)
	}
	var requests map[string]map[string]string
	if err := json.Unmarshal(queries, &requests); err != nil {
		t.Fatal(err)
	}
	rows, err := os.ReadFile(fixture + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	org := testOrg()
	org.Metadata.PackageFieldsNarrow = true
	handler := NewWithSource(&org, testSourceMetadata(t))
	t.Cleanup(func() { handler.Close() })
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		row := strings.Split(line, "\t")
		route := strings.TrimPrefix(row[0], "R3G5-48_")
		t.Run(route+"/"+row[1], func(t *testing.T) {
			request, ok := requests[route]
			if !ok {
				t.Fatalf("unrecognized native route %q", route)
			}
			path := "/services/data/v" + row[1] + "/" + route
			var req *http.Request
			if request["method"] == http.MethodPost {
				body, err := json.Marshal(request)
				if err != nil {
					t.Fatal(err)
				}
				req = httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(body)))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(http.MethodGet, path+"?q="+url.QueryEscape(request["query"]), nil)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			code, message, _ := strings.Cut(strings.TrimPrefix(row[5], "HTTP 400 "), " ")
			message, position, _ := strings.Cut(message, " at SOQL ")
			assertSalesforceError(t, rec, http.StatusBadRequest, code, message)
			line, column, _ := strings.Cut(position, ":")
			assertSalesforceError(t, rec, http.StatusBadRequest, code, "ERROR at Row:"+line+":Column:"+column)
		})
	}
}
