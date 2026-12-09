package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRESTHistoricalQueryContinuationNativeConformance(t *testing.T) {
	org := testOrg()
	for i := 0; i < 407; i++ {
		id := storage.ID(fmt.Sprintf("001%012d", i+1))
		addAccountForTest(&org, id, fmt.Sprintf("Fir Oracle Multi %03d", i))
	}
	handler := New(&org)
	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Sforce-Query-Options", "batchSize=200")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	// Follow the URL as issued by each historical opener, including queryAll.
	for _, version := range []string{"v50.0", "v61.0"} {
		for _, route := range []string{"query", "queryAll"} {
			t.Run(route+"/"+version+"/own-cursor", func(t *testing.T) {
				base := "/services/data/" + version
				next := base + "/" + route + "?q=" + url.QueryEscape("SELECT Id FROM Account WHERE Name LIKE 'Fir Oracle Multi %'")
				for i, count := range []int{200, 200, 7} {
					rec := get(next)
					page := restProbePage(t, rec)
					if rec.Code != http.StatusOK || page.TotalSize != 407 || len(page.Records) != count || page.Done != (i == 2) {
						t.Fatalf("page %d: HTTP %d, total %d, records %d, done %t", i+1, rec.Code, page.TotalSize, len(page.Records), page.Done)
					}
					next = page.NextRecordsURL
					if page.Done && next != "" || !page.Done && !strings.HasPrefix(next, base+"/query/") {
						t.Fatalf("page %d: unexpected nextRecordsUrl %q", i+1, next)
					}
				}
			})
		}
	}

	for _, row := range restProbeRows(t, "R4G2-review-paged") {
		route := strings.TrimSuffix(strings.TrimPrefix(row[0], "R4G2-review-paged_"), "_rest")
		version := "v" + row[1]
		t.Run(route+"/"+version, func(t *testing.T) {
			var want []struct {
				Status, TotalSize, Count int
				Done                     bool
				RecordVersion            string
				NextPath                 string
			}
			if err := json.Unmarshal([]byte(row[5]), &want); err != nil || len(want) != 2 {
				t.Fatalf("invalid native observation %q: %v", row[5], err)
			}
			const issuedBase = "/services/data/v67.0/"
			query := "SELECT Name FROM Account WHERE Name LIKE 'Fir Oracle Multi %' ORDER BY Name"
			first := restProbePage(t, get(issuedBase+route+"?q="+url.QueryEscape(query)))
			token, ok := strings.CutPrefix(first.NextRecordsURL, issuedBase+"query/")
			if !ok {
				t.Fatalf("invalid issued continuation URL %q", first.NextRecordsURL)
			}
			next := "/services/data/" + version + "/query/" + token
			for _, expected := range want {
				rec := get(next)
				page := restProbePage(t, rec)
				if rec.Code != expected.Status || page.TotalSize != expected.TotalSize || page.Done != expected.Done || len(page.Records) != expected.Count {
					t.Fatalf("HTTP %d, total %d, done %t, %d records, native %+v", rec.Code, page.TotalSize, page.Done, len(page.Records), expected)
				}
				recordPath := "/services/data/" + expected.RecordVersion + "/sobjects/Account/"
				for _, record := range page.Records {
					attributes, _ := record["attributes"].(map[string]any)
					recordURL, _ := attributes["url"].(string)
					if !strings.HasPrefix(recordURL, recordPath) {
						t.Fatalf("record URL %q does not use %q", recordURL, recordPath)
					}
				}
				if expected.NextPath == "" && page.NextRecordsURL != "" || expected.NextPath != "" && !strings.HasPrefix(page.NextRecordsURL, expected.NextPath) {
					t.Fatalf("continuation URL %q, native path %q", page.NextRecordsURL, expected.NextPath)
				}
				next = page.NextRecordsURL
			}
		})
	}
}

func TestRESTHistoricalQueryAndRecordNativeConformance(t *testing.T) {
	const present = storage.ID("001000000000002")
	const missing = storage.ID("001000000000001")
	org := testOrg()
	addAccountForTest(&org, present, "Fir Oracle Parent")
	handler := New(&org)

	for _, row := range restProbeRows(t, "R4G2-review-read") {
		name := strings.TrimSuffix(strings.TrimPrefix(row[0], "R4G2-review-read_"), "_rest")
		t.Run(name+"/"+row[1], func(t *testing.T) {
			var want struct {
				Status, Count                        int
				ErrorCode, RecordVersion, RecordType string
			}
			if err := json.Unmarshal([]byte(row[5]), &want); err != nil {
				t.Fatal(err)
			}
			base := "/services/data/v" + row[1]
			path := base + "/sobjects/Account/" + string(present)
			queryRoute, isQuery := strings.CutPrefix(name, "ordinary-")
			if isQuery {
				query := "SELECT Id FROM Account WHERE Name='Fir Oracle Parent'"
				path = base + "/" + queryRoute + "?q=" + url.QueryEscape(query)
			}
			if name == "Account-missing" {
				path = base + "/sobjects/Account/" + string(missing)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if want.ErrorCode != "" {
				assertSalesforceError(t, rec, want.Status, want.ErrorCode, "")
				return
			}
			if rec.Code != want.Status {
				t.Fatalf("HTTP %d, native %d: %s", rec.Code, want.Status, rec.Body)
			}
			var record map[string]any
			if isQuery {
				page := restProbePage(t, rec)
				if page.TotalSize != want.Count || len(page.Records) != want.Count {
					t.Fatalf("query page %+v, native %d records", page, want.Count)
				}
				record = page.Records[0]
			} else if err := json.Unmarshal(rec.Body.Bytes(), &record); err != nil {
				t.Fatal(err)
			}
			wantURL := "/services/data/" + want.RecordVersion + "/sobjects/Account/" + string(present)
			attributes, _ := record["attributes"].(map[string]any)
			if attributes["url"] != wantURL || want.RecordType != "" && attributes["type"] != want.RecordType {
				t.Fatalf("record attributes %v, native URL %q and type %q", attributes, wantURL, want.RecordType)
			}
		})
	}
}
