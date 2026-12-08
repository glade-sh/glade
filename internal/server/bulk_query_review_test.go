package server

import (
	"encoding/csv"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestBulkQueryJobAndResultsInvalidatedByOrgIdentityChange(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Original account")
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	jobsPath := serverTestDataPath + "/jobs/query"
	create := neighborHTTPRequest(handler, http.MethodPost, jobsPath, "application/json",
		`{"operation":"query","query":"SELECT Name FROM Account"}`)
	var job struct{ ID string }
	if create.Code != http.StatusOK || json.Unmarshal(create.Body.Bytes(), &job) != nil || job.ID == "" {
		t.Fatalf("create query job: HTTP %d", create.Code)
	}
	jobPath := jobsPath + "/" + job.ID
	results := neighborHTTPRequest(handler, http.MethodGet, jobPath+"/results", "", "")
	rows, err := csv.NewReader(results.Body).ReadAll()
	if results.Code != http.StatusOK || err != nil || len(rows) != 2 || len(rows[1]) != 1 || rows[1][0] != "Original account" {
		t.Fatalf("before identity change: results HTTP %d, CSV rows %q, error %v", results.Code, rows, err)
	}

	previousIdentity := org.OrgID
	fixture := neighborHTTPRequest(handler, http.MethodPost, serverTestDataPath+"/glade/fixture?mode=merge", "application/json",
		`{"version":"glade.storage.v1","org":{"orgId":"replacement-fixture-org"}}`)
	if fixture.Code != http.StatusOK || org.OrgID == previousIdentity {
		t.Fatalf("fixture did not change org identity: HTTP %d", fixture.Code)
	}

	for _, endpoint := range []struct{ name, suffix string }{
		{"job", ""},
		{"results", "/results"},
	} {
		t.Run(endpoint.name, func(t *testing.T) {
			missing := neighborHTTPRequest(handler, http.MethodGet, jobsPath+"/missing"+endpoint.suffix, "", "")
			assertSalesforceError(t, missing, http.StatusNotFound, "NOT_FOUND", "Bulk API v2 query job not found")
			stale := neighborHTTPRequest(handler, http.MethodGet, jobPath+endpoint.suffix, "", "")
			if stale.Code != missing.Code || stale.Body.String() != missing.Body.String() {
				t.Errorf("stale job response HTTP %d does not match unknown job response HTTP %d and body", stale.Code, missing.Code)
			}
		})
	}
}

func TestBulkAPIHistoricalQueryResultsRejectIncompatibleFormat(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "A")
	addAccountForTest(&org, "001000000000002", "B")
	handler := New(&org)

	create := httptest.NewRecorder()
	body := strings.NewReader(`{"operation":"query","query":"SELECT Id FROM Account ORDER BY Id"}`)
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/jobs/query", body))
	if create.Code != http.StatusOK {
		t.Fatalf("create job: HTTP %d: %s", create.Code, create.Body)
	}
	var job struct{ ID string }
	if err := json.Unmarshal(create.Body.Bytes(), &job); err != nil || job.ID == "" {
		t.Fatalf("invalid job response: %s (%v)", create.Body, err)
	}

	path := "/services/data/v47.0/jobs/query/" + job.ID + "/results"
	for _, query := range []string{"maxRecords=1", "locator=1"} {
		t.Run(query, func(t *testing.T) {
			result := httptest.NewRecorder()
			handler.ServeHTTP(result, httptest.NewRequest(http.MethodGet, path+"?"+query, nil))
			assertSalesforceError(t, result, http.StatusConflict, "CONFLICT", "The API version must match the version that was specified in the request that created the job.")
		})
	}
}

func TestBulkQueryResultVersionsNativeConformance(t *testing.T) {
	const first = "001000000000001"
	const second = "001000000000002"
	org := testOrg()
	addAccountForTest(&org, first, "A")
	addAccountForTest(&org, second, "B")
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	f, err := os.Open("testdata/conformance/bulk-query-result-versions/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 83 || strings.Join(rows[0], ",") != "create_api,read_api,query,status,media_type,record_count,locator,csv,code,message" {
		t.Fatal("incomplete Bulk query results captures")
	}

	// The capture labels the two ordered record IDs and the opaque locator, and
	// leaves out the double quotes that every native Bulk query CSV value
	// carries (bulk-query-result-quoting/org.tsv, all objects at 47.0 to 68.0).
	label := strings.NewReplacer("first", first, "second", second)
	expectedCSV := func(labelled string) string {
		var out strings.Builder
		for _, line := range strings.Split(labelled, "/") {
			out.WriteString(strconv.Quote(label.Replace(line)) + "\n")
		}
		return out.String()
	}
	for _, row := range rows[1:] {
		createAPI, readAPI, query := row[0], row[1], row[2]
		t.Run(createAPI+"-to-"+readAPI+"/"+query, func(t *testing.T) {
			create := neighborHTTPRequest(handler, http.MethodPost, "/services/data/v"+createAPI+"/jobs/query", "application/json", `{"operation":"query","query":"SELECT Id FROM Account ORDER BY Id"}`)
			var job struct{ ID string }
			if create.Code != http.StatusOK || json.Unmarshal(create.Body.Bytes(), &job) != nil || job.ID == "" {
				t.Fatalf("create job: HTTP %d: %s", create.Code, create.Body)
			}
			resource := "/jobs/query/" + job.ID + "/results"
			path := "/services/data/v" + readAPI + resource
			if strings.Contains(query, "<issued>") {
				openingPath := "/services/data/v" + createAPI + resource + "?maxRecords=1"
				page := neighborHTTPRequest(handler, http.MethodGet, openingPath, "", "")
				locator := page.Header().Get("Sforce-Locator")
				if page.Code != http.StatusOK || locator == "" || locator == "null" {
					t.Fatalf("opening page: HTTP %d, missing continuation", page.Code)
				}
				query = strings.ReplaceAll(query, "<issued>", url.QueryEscape(locator))
			}
			if query != "" {
				path += "?" + query
			}
			result := neighborHTTPRequest(handler, http.MethodGet, path, "", "")
			if strconv.Itoa(result.Code) != row[3] || result.Header().Get("Content-Type") != row[4] {
				t.Fatalf("results: HTTP %d, content type %q, body %q", result.Code, result.Header().Get("Content-Type"), result.Body)
			}
			if result.Code == http.StatusConflict {
				var errors []salesforceError
				if json.Unmarshal(result.Body.Bytes(), &errors) != nil || len(errors) != 1 || errors[0].ErrorCode != row[8] || errors[0].Message != row[9] {
					t.Errorf("conflict body %s; want %s: %s", result.Body, row[8], row[9])
				}
				return
			}
			if want := expectedCSV(row[7]); result.Body.String() != want {
				t.Errorf("CSV %q, want %q", result.Body, want)
			}
			locator := result.Header().Get("Sforce-Locator")
			if locator != "" && locator != "null" {
				locator = "issued"
			}
			if result.Header().Get("Sforce-NumberOfRecords") != row[5] || locator != row[6] {
				t.Errorf("paging headers %v", result.Header())
			}
		})
	}
	unknown := neighborHTTPRequest(handler, http.MethodGet, "/services/data/v47.0/jobs/query/missing/results?maxRecords=1", "", "")
	assertSalesforceError(t, unknown, http.StatusNotFound, "NOT_FOUND", "unsupported API version v47.0")
}

func TestBulkAPIQueryPageSizeBoundedByRemainingRecords(t *testing.T) {
	size, ok := parseBulkQueryMaxRecords(httptest.NewRecorder(), strconv.Itoa(math.MaxInt), 2)
	if !ok || size != 2 {
		t.Fatalf("page size = %d, ok = %t, want 2 and true", size, ok)
	}
}

func TestBulkQueryResultVersions(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "A")
	addAccountForTest(&org, "001000000000002", "B")
	h := New(&org)
	for _, version := range []string{"v47.0", "v49.0", "v50.0"} {
		base := "/services/data/" + version + "/jobs/query"
		create := neighborHTTPRequest(h, http.MethodPost, base, "application/json", `{"operation":"query","query":"SELECT Name,Id FROM Account ORDER BY Name"}`)
		var job struct{ ID string }
		if create.Code != http.StatusOK || json.Unmarshal(create.Body.Bytes(), &job) != nil || job.ID == "" {
			t.Fatalf("create %s: HTTP %d", version, create.Code)
		}
		path := base + "/" + job.ID + "/results"
		t.Run(version+"/columns", func(t *testing.T) {
			rec := neighborHTTPRequest(h, http.MethodGet, path, "", "")
			want := "\"Id\",\"Name\"\n\"001000000000001\",\"A\"\n\"001000000000002\",\"B\"\n"
			if version == "v50.0" {
				want = "\"Name\",\"Id\"\n\"A\",\"001000000000001\"\n\"B\",\"001000000000002\"\n"
			}
			if rec.Code != http.StatusOK || rec.Body.String() != want {
				t.Fatalf("status %d, CSV %q", rec.Code, rec.Body.String())
			}
		})
		if version != "v47.0" {
			continue
		}
		t.Run("paging", func(t *testing.T) {
			rec := neighborHTTPRequest(h, http.MethodGet, path+"?maxRecords=1", "", "")
			locator := rec.Header().Get("Sforce-Locator")
			if rec.Code != http.StatusOK || locator == "" || locator == "null" || rec.Header().Get("Sforce-NumberOfRecords") != "1" {
				t.Fatalf("first page: status %d, locator %q", rec.Code, locator)
			}
			rec = neighborHTTPRequest(h, http.MethodGet, path+"?locator="+url.QueryEscape(locator), "", "")
			if rec.Code != http.StatusOK || rec.Header().Get("Sforce-Locator") != "null" || rec.Body.String() != "\"Id\",\"Name\"\n\"001000000000002\",\"B\"\n" {
				t.Fatalf("second page: status %d, body %q", rec.Code, rec.Body.String())
			}
		})
	}
}

// NATIVE Account Id,Name results internal/server/testdata/conformance/bulk-query-result-quoting/org.tsv:3 GET jobs/query/<job>/results 47.0
// NATIVE Contact Id,LastName results internal/server/testdata/conformance/bulk-query-result-quoting/org.tsv:5 GET jobs/query/<job>/results 47.0
// NATIVE Account Id,Name results internal/server/testdata/conformance/bulk-query-result-quoting/org.tsv:108 GET jobs/query/<job>/results 68.0
// NATIVE Lead Id,LastName results internal/server/testdata/conformance/bulk-query-result-quoting/org.tsv:111 GET jobs/query/<job>/results 68.0
func TestBulkQueryResultQuotingNativeConformance(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/bulk-query-result-quoting/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	// Bodies are JSON strings, so a row never contains a raw tab or newline.
	var rows [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		rows = append(rows, strings.Split(line, "\t"))
	}
	if len(rows) != 111 || strings.Join(rows[0], ",") != "api,object,query,status,content_type,record_count,body" {
		t.Fatal("incomplete Bulk query quoting captures")
	}
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "A")
	addAccountForTest(&org, "001000000000002", "B, C")
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	// Native values differ from the local seed, so compare each line's quoting layout.
	value := regexp.MustCompile(`"(?:[^"]|"")*"`)
	for _, row := range rows[1:] {
		api, object, query := row[0], row[1], row[2]
		var native string
		if err := json.Unmarshal([]byte(row[6]), &native); err != nil {
			t.Fatal(err)
		}
		if object != "Account" {
			continue
		}
		t.Run(api+"/"+query, func(t *testing.T) {
			create := neighborHTTPRequest(handler, http.MethodPost, "/services/data/v"+api+"/jobs/query", "application/json", `{"operation":"query","query":"`+query+`"}`)
			var job struct{ ID string }
			if create.Code != http.StatusOK || json.Unmarshal(create.Body.Bytes(), &job) != nil || job.ID == "" {
				t.Fatalf("create job: HTTP %d: %s", create.Code, create.Body)
			}
			result := neighborHTTPRequest(handler, http.MethodGet, "/services/data/v"+api+"/jobs/query/"+job.ID+"/results", "", "")
			want := value.ReplaceAllString(native, `""`)
			wantLines := strings.Split(strings.TrimSuffix(want, "\n"), "\n")[:2]
			gotLines := strings.Split(strings.TrimSuffix(value.ReplaceAllString(result.Body.String(), `""`), "\n"), "\n")
			if result.Code != http.StatusOK || result.Header().Get("Content-Type") != row[4] || len(gotLines) < 2 ||
				gotLines[0] != wantLines[0] || gotLines[1] != wantLines[1] || !strings.HasPrefix(result.Body.String(), strings.SplitN(native, "\n", 2)[0]+"\n") ||
				!strings.HasSuffix(result.Body.String(), "\n") || strings.Contains(result.Body.String(), "\r") {
				t.Fatalf("HTTP %d, content type %q, body %q; native %q", result.Code, result.Header().Get("Content-Type"), result.Body, native)
			}
		})
	}
}
