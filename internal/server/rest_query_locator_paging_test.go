package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

const restLocatorPagingQuery = "?q=SELECT+Id,Name+FROM+Account+ORDER+BY+Name"

func TestRESTQueryBatchOptionPrecedenceNativeConformance(t *testing.T) {
	handler := restLocatorTestServer(620)
	for version := 62; version <= 68; version++ {
		for _, route := range []string{"query", "queryAll"} {
			t.Run(fmt.Sprintf("v%d/%s", version, route), func(t *testing.T) {
				base := fmt.Sprintf("/services/data/v%d.0/", version)
				request := base + route + restLocatorPagingQuery + "&batchSize=270"
				next := restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, request, "220"), 620, 220, false)
				if !strings.HasPrefix(next, base+"query/") {
					t.Fatalf("nextRecordsUrl = %q, want %squery/<locator>", next, base)
				}
			})
		}
	}
}

func TestRESTQueryBatchOptionBoundariesNativeConformance(t *testing.T) {
	small := restLocatorTestServer(620)
	large := restLocatorTestServer(2101)
	cases := []struct {
		name    string
		handler *Server
		header  string
		options string
		total   int
		records int
		message string
	}{
		{name: "below-minimum", handler: small, header: "20", total: 620, records: 200},
		{name: "comma-repeated-header", handler: small, header: "210, batchSize=260", message: "invalid batch size: 210, batchSize=260 in: Sforce-Query-Options"},
		{name: "above-maximum", handler: large, header: "2200", message: "invalid batch size: 2200"},
		{name: "above-maximum-with-url", handler: small, header: "2200", options: "&batchSize=260", message: "invalid batch size: 2200"},
		{name: "duplicate-url", handler: large, options: "&batchSize=260&batchSize=420", total: 2101, records: 2000},
	}
	for version := 62; version <= 68; version++ {
		base := fmt.Sprintf("/services/data/v%d.0/", version)
		for _, route := range []string{"query", "queryAll"} {
			for _, tc := range cases {
				t.Run(fmt.Sprintf("v%d/%s/%s", version, route, tc.name), func(t *testing.T) {
					req := base + route + restLocatorPagingQuery + tc.options
					rec := restLocatorRequest(tc.handler, http.MethodGet, req, tc.header)
					if tc.message != "" {
						var body []salesforceError
						if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
							t.Fatal(err)
						}
						if rec.Code != http.StatusBadRequest || len(body) != 1 ||
							body[0].ErrorCode != "INVALID_BATCH_SIZE" || body[0].Message != tc.message {
							t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
						}
						return
					}
					next := restLocatorPage(t, rec, tc.total, tc.records, false)
					if !strings.HasPrefix(next, base+"query/") {
						t.Fatalf("nextRecordsUrl = %q, want %squery/<locator>", next, base)
					}
				})
			}
		}
	}
}

func TestRESTQueryLocatorRequestVersionNativeConformance(t *testing.T) {
	handler := restLocatorTestServer(620)
	for issuer := 62; issuer <= 64; issuer++ {
		firstPath := fmt.Sprintf("/services/data/v%d.0/query%s", issuer, restLocatorPagingQuery)
		firstURL := restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, firstPath, "200"), 620, 200, false)
		for request := 62; request <= 64; request++ {
			t.Run(fmt.Sprintf("issued-%d/request-%d", issuer, request), func(t *testing.T) {
				prefix := fmt.Sprintf("/services/data/v%d.0/query/", request)
				next := prefix + path.Base(firstURL)
				for page := 2; page <= 3; page++ {
					next = restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, next, "200"), 620, 200, false)
					if locator, ok := strings.CutPrefix(next, prefix); !ok || locator == "" || strings.Contains(locator, "/") {
						t.Fatalf("page %d nextRecordsUrl = %q, want %s<locator>", page, next, prefix)
					}
				}
			})
		}
	}
}

func modeledApexClassLocatorTestServer(t *testing.T, rows int) *Server {
	t.Helper()
	org := testOrg()
	source, err := NewSourceMetadataFromProject(project.Project{})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= rows; i++ {
		source.addToolingRecord("ApexClass", sequenceID("01p", i), map[string]storage.Value{
			"Name": storage.StringValue(fmt.Sprintf("GladeLoc%04d", i)),
		})
	}
	handler := NewWithSource(&org, source)
	t.Cleanup(func() { handler.Close() })
	return handler
}

func TestRESTModeledToolingCursorLifetime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := modeledApexClassLocatorTestServer(t, 201)
		const query = "/services/data/v67.0/tooling/query?q=SELECT+Id,Name+FROM+ApexClass+ORDER+BY+Name"
		const dataQuery = "/services/data/v67.0/query/"
		oldest := restLocatorPage(t, restLocatorRequest(h, http.MethodGet, query, "200"), 201, 200, false)
		var newest string
		for range maxQueryLocators {
			newest = restLocatorPage(t, restLocatorRequest(h, http.MethodGet, query, "200"), 201, 200, false)
		}
		continued := restLocatorRequest(h, http.MethodGet, dataQuery+path.Base(oldest), "")
		if continued.Code != http.StatusOK {
			t.Errorf("oldest Tooling continuation via data REST after 33 opens returned %d: %s", continued.Code, continued.Body)
		} else {
			restLocatorPage(t, continued, 201, 1, true)
		}

		time.Sleep(48 * time.Hour)
		token := path.Base(newest)
		id, _, _ := parseQueryLocatorToken(token)
		assertRESTQueryLocatorError(t, restLocatorRequest(h, http.MethodGet, dataQuery+token, ""), "QUERY_LOCATOR_EXPIRED", fmt.Sprintf("The query locator(%s) has expired.", id))
	})
}

func TestRESTToolingCursorContinuationNativeConformance(t *testing.T) {
	handler := modeledApexClassLocatorTestServer(t, 420)
	// A local row with the same ID must never replace a Tooling result.
	localID := sequenceID("01p", 201)
	handler.Org.Objects["ApexClass"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "ApexClass", KeyPrefix: "01p", Fields: map[string]storage.Field{
			"Name": {APIName: "Name", Type: storage.FieldString},
		}},
		Records: map[storage.ID]storage.Record{localID: {ID: localID, Object: "ApexClass", Fields: map[string]storage.Value{
			"Name": storage.StringValue("DifferentLocalClass"),
		}}},
	}
	assertPage := func(t *testing.T, request, base, toolingBase string, start, count int, done bool) string {
		t.Helper()
		rec := restLocatorRequest(handler, http.MethodGet, request, "200")
		next := restLocatorPage(t, rec, 420, count, done)
		if prefix := base + "query/"; !done && !strings.HasPrefix(next, prefix) {
			t.Fatalf("nextRecordsUrl = %q, want %s<locator>", next, prefix)
		}
		var page struct {
			Records []map[string]any
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		for i, record := range page.Records {
			id := string(sequenceID("01p", start+i))
			url := base + "sobjects/ApexClass/" + id
			assertQueryRecordShape(t, record, "ApexClass", id, url)
			name := fmt.Sprintf("GladeLoc%04d", start+i)
			if record["Name"] != name {
				t.Fatalf("record %d Name = %v, want %s", i, record["Name"], name)
			}
			if i == 0 {
				// Check the original Tooling record independently of the page route.
				sourceURL := toolingBase + "sobjects/ApexClass/" + id
				linked := restLocatorRequest(handler, http.MethodGet, sourceURL, "")
				if linked.Code != http.StatusOK || !strings.Contains(linked.Body.String(), `"Name":"`+name+`"`) {
					t.Fatalf("GET %s = %d %s, want %s", sourceURL, linked.Code, linked.Body, name)
				}
			}
		}
		return next
	}
	// rest-query-locator/org.tsv records historical Tooling openers and continuations.
	for _, issuer := range []int{50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 65, 66, 67, 68} {
		t.Run(fmt.Sprintf("issued-%d", issuer), func(t *testing.T) {
			toolingBase := fmt.Sprintf("/services/data/v%d.0/tooling/", issuer)
			firstPath := toolingBase + "query?q=SELECT+Id,Name+FROM+ApexClass+ORDER+BY+Name"
			follow := func(t *testing.T, base string) {
				t.Helper()
				first := assertPage(t, firstPath, toolingBase, toolingBase, 1, 200, false)
				next := assertPage(t, base+"query/"+path.Base(first), base, toolingBase, 201, 200, false)
				assertPage(t, next, base, toolingBase, 401, 20, true)
			}
			t.Run("tooling", func(t *testing.T) {
				follow(t, toolingBase)
			})
			if issuer <= 61 {
				return
			}
			for request := 62; request <= 68; request++ {
				t.Run(fmt.Sprintf("rest-%d", request), func(t *testing.T) {
					follow(t, fmt.Sprintf("/services/data/v%d.0/", request))
				})
			}
		})
	}
}

func TestRESTToolingFallbackCursorContinuation(t *testing.T) {
	// User is backed by org records on the Tooling query route.
	// Account is rejected natively before a cursor is issued.
	org := testOrg()
	storage.EnsureStandardObject(&org, "User")
	users := org.Objects["User"]
	for i := 1; i <= 420; i++ {
		id := sequenceID("005", 1000+i)
		users.PutRecord(id, storage.Record{ID: id, Object: "User", Fields: map[string]storage.Value{
			"LastName": storage.StringValue(fmt.Sprintf("GatePagingUser%04d", i)),
		}})
	}
	org.Objects["User"] = users
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	const pagingQuery = "?q=SELECT+Id,LastName+FROM+User+WHERE+LastName+LIKE+%27GatePagingUser%25%27+ORDER+BY+LastName"
	for issuer := 65; issuer <= 68; issuer++ {
		for request := 62; request <= 68; request++ {
			t.Run(fmt.Sprintf("issued-%d/request-%d", issuer, request), func(t *testing.T) {
				firstPath := fmt.Sprintf("/services/data/v%d.0/tooling/query%s", issuer, pagingQuery)
				first := restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, firstPath, "200"), 420, 200, false)
				prefix := fmt.Sprintf("/services/data/v%d.0/query/", request)
				next := restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, prefix+path.Base(first), "200"), 420, 200, false)
				restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, next, "200"), 420, 20, true)
				if !strings.HasPrefix(next, prefix) {
					t.Fatalf("nextRecordsUrl = %q, want %s<locator>", next, prefix)
				}
			})
		}
	}
}

func TestRESTQueryAllLocatorGetNativeConformance(t *testing.T) {
	handler := restLocatorTestServer(620)
	for _, issuer := range []string{"query", "queryAll"} {
		t.Run(issuer, func(t *testing.T) {
			firstPath := "/services/data/v64.0/" + issuer + restLocatorPagingQuery
			firstURL := restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, firstPath, "200"), 620, 200, false)
			for request := 65; request <= 68; request++ {
				t.Run(fmt.Sprint(request), func(t *testing.T) {
					base := fmt.Sprintf("/services/data/v%d.0/", request)
					next := restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, base+"queryAll/"+path.Base(firstURL), "200"), 620, 200, false)
					if !strings.HasPrefix(next, base+"query/") {
						t.Fatalf("nextRecordsUrl = %q, want %squery/<locator>", next, base)
					}
					restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, next, "200"), 620, 200, false)
				})
			}
		})
	}
}

func TestRESTCompletedQueryLocatorsDoNotEvictActive(t *testing.T) {
	handler := restLocatorTestServer(201)
	active := restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, "/services/data/v65.0/query"+restLocatorPagingQuery, "200"), 201, 200, false)
	var completed string
	for i := 0; i < maxQueryLocators; i++ {
		completed = restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, "/services/data/v64.0/query"+restLocatorPagingQuery, "200"), 201, 200, false)
		restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, completed, "200"), 201, 1, true)
	}
	restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, active, "200"), 201, 1, true)
	restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, completed, "200"), 201, 1, true)
}

func TestModeledToolingQueryPageSize(t *testing.T) {
	h := modeledApexClassLocatorTestServer(t, 2001)
	for _, tc := range []struct {
		name, batch string
		count       int
	}{{"default", "", 2000}, {"batchSize", "200", 200}} {
		t.Run(tc.name, func(t *testing.T) {
			rec := restLocatorRequest(h, http.MethodGet, "/services/data/v68.0/tooling/query?q=SELECT+Id,Name+FROM+ApexClass+ORDER+BY+Name", tc.batch)
			next := restLocatorPage(t, rec, 2001, tc.count, false)
			if !strings.HasPrefix(next, "/services/data/v68.0/tooling/query/") {
				t.Fatalf("unexpected continuation %q", next)
			}
			more := restLocatorRequest(h, http.MethodGet, next, tc.batch)
			if more.Code != http.StatusOK || !strings.Contains(more.Body.String(), "/tooling/sobjects/ApexClass/") {
				t.Fatalf("continuation status %d or missing Tooling link", more.Code)
			}
		})
	}
}

func TestModeledToolingQueryDefaultPageSize(t *testing.T) {
	h := modeledApexClassLocatorTestServer(t, 2001)
	for _, version := range []string{"v65.0", "v66.0", "v67.0"} {
		t.Run(version, func(t *testing.T) {
			base := "/services/data/" + version + "/tooling/"
			first := restLocatorRequest(h, http.MethodGet, base+"query?q=SELECT+Id,Name+FROM+ApexClass+ORDER+BY+Name", "")
			next := restLocatorPage(t, first, 2001, 2000, false)
			if !strings.HasPrefix(next, base+"query/") {
				t.Fatalf("unexpected continuation %q", next)
			}
			last := restLocatorRequest(h, http.MethodGet, next, "")
			restLocatorPage(t, last, 2001, 1, true)
			if got := readRESTQueryPage(t, last).Records[0].Name; got != "GladeLoc2001" {
				t.Fatalf("last record = %q", got)
			}
		})
	}
}

func TestToolingQueryAllNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/conformance/tooling-query-all/org.tsv")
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
	if len(rows) != 31 || strings.Join(rows[0], ",") != "method,api,path,batch,status,code,message,has_query,has_query_all" {
		t.Fatal("incomplete Tooling queryAll captures")
	}
	h := modeledApexClassLocatorTestServer(t, 2001)
	for _, row := range rows[1:] {
		method, version, route, batch := row[0], row[1], row[2], row[3]
		wantStatus, wantCode, wantMessage := row[4], row[5], row[6]
		t.Run(version+"/"+method+"/"+route+"/batch="+batch, func(t *testing.T) {
			rec := restLocatorRequest(h, method, "/services/data/v"+version+"/"+route, batch)
			if strconv.Itoa(rec.Code) != wantStatus {
				t.Fatalf("HTTP %d, want %s", rec.Code, wantStatus)
			}
			if rec.Code == http.StatusOK {
				var resources map[string]string
				if err := json.Unmarshal(rec.Body.Bytes(), &resources); err != nil {
					t.Fatal(err)
				}
				_, query := resources["query"]
				_, queryAll := resources["queryAll"]
				if strconv.FormatBool(query) != row[7] || strconv.FormatBool(queryAll) != row[8] {
					t.Errorf("discovery has query=%t, queryAll=%t; want %s, %s", query, queryAll, row[7], row[8])
				}
				return
			}
			var body []salesforceError
			if json.Unmarshal(rec.Body.Bytes(), &body) != nil || len(body) != 1 ||
				body[0].ErrorCode != wantCode || body[0].Message != wantMessage {
				t.Fatalf("HTTP %d, errors %v; want HTTP %s, %s: %s", rec.Code, body, wantStatus, wantCode, wantMessage)
			}
		})
	}
}
