package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const restPaginationSOQL = "SELECT Id, Name FROM Account WHERE Name LIKE 'Glade pagination%' ORDER BY Name"

type restQueryPage struct {
	TotalSize int
	Done      bool
	Records   []struct {
		ID         string
		Name       string
		Attributes struct{ URL string }
		Account    *struct{ ID, Name string }
	}
	NextRecordsURL string
}

func restQueryFixture(t *testing.T, count int) *Server {
	t.Helper()
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	for n := 0; n < count; n++ {
		addAccountForTest(&org, storage.ID(fmt.Sprintf("001%012d", n+1)), fmt.Sprintf("Glade pagination %04d", n))
	}
	org.Objects["Account"].Records["001000000000001"].Fields["Industry"] = storage.StringValue("Technology")
	storage.EnsureStandardObject(&org, "Contact")
	contacts := org.Objects["Contact"]
	const contactID = "003000000000031AAA"
	contacts.PutRecord(contactID, storage.Record{ID: contactID, Object: "Contact", Fields: map[string]storage.Value{
		"LastName": storage.StringValue("Glade projection"), "AccountId": storage.IDValue("001000000000001"),
	}})
	org.Objects["Contact"] = contacts
	h := New(&org)
	t.Cleanup(func() { h.Close() })
	return h
}

func restQueryPath(version, route, soql string) string {
	return "/services/data/v" + version + "/" + route + "?q=" + url.QueryEscape(soql)
}

func restQueryRequest(h *Server, path string, options string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Content-Type", "application/json")
	if options != "" {
		req.Header.Set("Sforce-Query-Options", options)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func readRESTQueryPage(t *testing.T, rec *httptest.ResponseRecorder) restQueryPage {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
	}
	var page restQueryPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	return page
}

func checkRESTQueryPage(t *testing.T, page restQueryPage, total, count int, first, last, nextPrefix string) {
	t.Helper()
	if page.TotalSize != total || len(page.Records) != count || page.Done != (nextPrefix == "") {
		t.Fatalf("total=%d count=%d done=%v next=%q; want total=%d count=%d next prefix %q",
			page.TotalSize, len(page.Records), page.Done, page.NextRecordsURL, total, count, nextPrefix)
	}
	if (nextPrefix == "" && page.NextRecordsURL != "") || !strings.HasPrefix(page.NextRecordsURL, nextPrefix) {
		t.Fatalf("next URL %q; want prefix %q", page.NextRecordsURL, nextPrefix)
	}
	if count > 0 && (page.Records[0].Name != first || page.Records[count-1].Name != last) {
		t.Fatalf("first=%q last=%q; want %q to %q", page.Records[0].Name, page.Records[count-1].Name, first, last)
	}
}

// R5G3-38 and R5G3-40 exercised direct query admission at APIs 62.0–64.0.
func TestRESTQueryOlderAdmission(t *testing.T) {
	h := restQueryFixture(t, 4001)
	for _, route := range []string{"query", "queryAll"} {
		path := restQueryPath("50.0", route, "SELECT Name, COUNT(Id) FROM Account GROUP BY Name")
		for _, params := range []string{"", "&batchSize=1"} {
			if page := readRESTQueryPage(t, restQueryRequest(h, path+params, "")); page.TotalSize != 4001 {
				t.Fatalf("API 50.0 %s%s: total %d", route, params, page.TotalSize)
			}
		}
	}
	for _, api := range []string{"62.0", "63.0", "64.0"} {
		for _, route := range []string{"query", "queryAll"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				const parent = "SELECT Contact.Account.Id FROM Contact"
				page := readRESTQueryPage(t, restQueryRequest(h, restQueryPath(api, route, parent), ""))
				checkRESTQueryPage(t, page, 1, 1, "", "", "")
				if page.Records[0].Account == nil || page.Records[0].Account.ID != "001000000000001" {
					t.Fatal("expected the selected Account Id")
				}
				const parentName = "SELECT Id, Account.Name FROM Contact"
				page = readRESTQueryPage(t, restQueryRequest(h, restQueryPath(api, route, parentName), ""))
				checkRESTQueryPage(t, page, 1, 1, "", "", "")
				if account := page.Records[0].Account; account == nil || account.Name != "Glade pagination 0000" {
					t.Fatalf("Account projection = %+v", account)
				}
				const parentAlias = "SELECT toLabel(Account.Industry) Id FROM Contact"
				page = readRESTQueryPage(t, restQueryRequest(h, restQueryPath(api, route, parentAlias), ""))
				checkRESTQueryPage(t, page, 1, 1, "", "", "")
				if page.Records[0].Account != nil {
					t.Fatal("expected a null Account when the Id alias contains the industry label")
				}
				const semiJoin = "SELECT Id, Name FROM Account WHERE Id IN (SELECT AccountId FROM Contact)"
				page = readRESTQueryPage(t, restQueryRequest(h, restQueryPath(api, route, semiJoin), ""))
				checkRESTQueryPage(t, page, 1, 1, "Glade pagination 0000", "Glade pagination 0000", "")
			})
		}
	}
	t.Run("62.0/account-first-page", func(t *testing.T) {
		page := readRESTQueryPage(t, restQueryRequest(h, restQueryPath("62.0", "query", restPaginationSOQL), ""))
		checkRESTQueryPage(t, page, 4001, 2000, "Glade pagination 0000", "Glade pagination 1999", "/services/data/v62.0/query/")
	})
}

// R5G3-40 followed one locator at API 63.0 and then API 64.0.
func TestRESTQueryOlderCrossVersionLocator(t *testing.T) {
	h := restQueryFixture(t, 4001)
	first := readRESTQueryPage(t, restQueryRequest(h, restQueryPath("62.0", "query", restPaginationSOQL), ""))
	checkRESTQueryPage(t, first, 4001, 2000, "Glade pagination 0000", "Glade pagination 1999", "/services/data/v62.0/query/")
	secondURL := strings.Replace(first.NextRecordsURL, "/v62.0/", "/v63.0/", 1)
	second := readRESTQueryPage(t, restQueryRequest(h, secondURL, ""))
	checkRESTQueryPage(t, second, 4001, 2000, "Glade pagination 2000", "Glade pagination 3999", "/services/data/v63.0/query/")
	if url := second.Records[0].Attributes.URL; !strings.HasPrefix(url, "/services/data/v63.0/sobjects/Account/") {
		t.Fatalf("record URL = %q", url)
	}
	lastURL := strings.Replace(second.NextRecordsURL, "/v63.0/", "/v64.0/", 1)
	last := readRESTQueryPage(t, restQueryRequest(h, lastURL, ""))
	checkRESTQueryPage(t, last, 4001, 1, "Glade pagination 4000", "Glade pagination 4000", "")
	if url := last.Records[0].Attributes.URL; !strings.HasPrefix(url, "/services/data/v64.0/sobjects/Account/") {
		t.Fatalf("record URL = %q", url)
	}
}

// R5G3-39 replayed the terminal page and compared malformed and unknown tokens.
func TestRESTQueryLocatorReplayAndErrors(t *testing.T) {
	h := restQueryFixture(t, 4001)
	first := readRESTQueryPage(t, restQueryRequest(h, restQueryPath("62.0", "query", restPaginationSOQL), ""))
	second := readRESTQueryPage(t, restQueryRequest(h, strings.Replace(first.NextRecordsURL, "/v62.0/", "/v63.0/", 1), ""))
	lastURL := strings.Replace(second.NextRecordsURL, "/v63.0/", "/v64.0/", 1)
	terminal := restQueryRequest(h, lastURL, "")
	checkRESTQueryPage(t, readRESTQueryPage(t, terminal), 4001, 1, "Glade pagination 4000", "Glade pagination 4000", "")
	replay := restQueryRequest(h, lastURL, "")
	if replay.Code != terminal.Code || replay.Body.String() != terminal.Body.String() {
		t.Fatalf("terminal replay HTTP %d: %s", replay.Code, replay.Body)
	}
	for _, row := range readRESTQueryRegressionRows(t) {
		token, isLocatorError := strings.CutPrefix(row[2], "locator-error-")
		if !isLocatorError {
			continue
		}
		t.Run(row[0]+"/"+token, func(t *testing.T) {
			path := "/services/data/v" + row[0] + "/query/" + url.PathEscape(token)
			rec := restQueryRequest(h, path, "")
			checkRESTQueryNativeError(t, rec, row[3], row[4])
		})
	}
}

func TestRESTQueryHeadKeepsActiveLocators(t *testing.T) {
	for _, route := range []string{"query", "queryAll"} {
		t.Run(route, func(t *testing.T) {
			h := restQueryFixture(t, 2)
			path := restQueryPath("67.0", route, restPaginationSOQL) + "&batchSize=1"
			var oldest string
			for i := range maxQueryLocators {
				page := readRESTQueryPage(t, restQueryRequest(h, path, ""))
				if page.Done || page.NextRecordsURL == "" {
					t.Fatalf("GET did not paginate: %+v", page)
				}
				if i == 0 {
					oldest = page.NextRecordsURL
				}
			}

			head := httptest.NewRecorder()
			h.ServeHTTP(head, httptest.NewRequest(http.MethodHead, path, nil))
			page := readRESTQueryPage(t, restQueryRequest(h, oldest, ""))
			checkRESTQueryPage(t, page, 2, 1, "Glade pagination 0001", "Glade pagination 0001", "")
			if head.Code != http.StatusOK || head.Body.Len() != 0 {
				t.Fatalf("HEAD returned HTTP %d with %d body bytes", head.Code, head.Body.Len())
			}

			rejected := httptest.NewRecorder()
			h.ServeHTTP(rejected, httptest.NewRequest(http.MethodHead, strings.Replace(path, "batchSize=1", "batchSize=0", 1), nil))
			if rejected.Code != http.StatusBadRequest || rejected.Body.Len() != 0 {
				t.Fatalf("HEAD with invalid batch size returned HTTP %d with %d body bytes", rejected.Code, rejected.Body.Len())
			}
		})
	}
}

// Terminal replay is native at APIs 62.0 through 64.0 (R5G3-39), so completed locators are retained there.
func TestRESTQueryCompletedLocatorsDoNotEvictUnfinished(t *testing.T) {
	h := restQueryFixture(t, 2*(maxQueryLocators+1))
	const nextPrefix = "/services/data/v64.0/query/"
	first := readRESTQueryPage(t, restQueryRequest(h, restQueryPath("64.0", "query", restPaginationSOQL+" LIMIT 2")+"&batchSize=1", ""))
	checkRESTQueryPage(t, first, 2, 1, "Glade pagination 0000", "Glade pagination 0000", nextPrefix)

	var oldestCompletedURL, latestCompletedURL string
	for i := 1; i <= maxQueryLocators; i++ {
		query := fmt.Sprintf("%s LIMIT 2 OFFSET %d", restPaginationSOQL, 2*i)
		path := restQueryPath("64.0", "query", query) + "&batchSize=1"
		unrelated := readRESTQueryPage(t, restQueryRequest(h, path, ""))
		if unrelated.Done || unrelated.NextRecordsURL == "" {
			t.Fatalf("unrelated query %d did not paginate: %+v", i, unrelated)
		}
		last := readRESTQueryPage(t, restQueryRequest(h, unrelated.NextRecordsURL, ""))
		name := fmt.Sprintf("Glade pagination %04d", 2*i+1)
		checkRESTQueryPage(t, last, 2, 1, name, name, "")
		if i == 1 {
			oldestCompletedURL = unrelated.NextRecordsURL
		}
		latestCompletedURL = unrelated.NextRecordsURL
	}

	last := readRESTQueryPage(t, restQueryRequest(h, first.NextRecordsURL, ""))
	checkRESTQueryPage(t, last, 2, 1, "Glade pagination 0001", "Glade pagination 0001", "")

	t.Run("terminal-replay-retention", func(t *testing.T) {
		replay := readRESTQueryPage(t, restQueryRequest(h, first.NextRecordsURL, ""))
		checkRESTQueryPage(t, replay, 2, 1, "Glade pagination 0001", "Glade pagination 0001", "")
		latest := readRESTQueryPage(t, restQueryRequest(h, latestCompletedURL, ""))
		name := fmt.Sprintf("Glade pagination %04d", 2*maxQueryLocators+1)
		checkRESTQueryPage(t, latest, 2, 1, name, name, "")
		oldest := restQueryRequest(h, oldestCompletedURL, "")
		if oldest.Code != http.StatusBadRequest || !strings.Contains(oldest.Body.String(), "QUERY_LOCATOR_EXPIRED") {
			t.Fatalf("oldest completed locator HTTP %d: %s", oldest.Code, oldest.Body)
		}
	})
}

// R5G3-41 used queryAll for the continuation and received a query next URL.
func TestRESTQueryAllLocatorRoute(t *testing.T) {
	h := restQueryFixture(t, 4001)
	for _, api := range []string{"65.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			query := "/services/data/v" + api + "/query/"
			first := readRESTQueryPage(t, restQueryRequest(h, restQueryPath(api, "queryAll", restPaginationSOQL), ""))
			checkRESTQueryPage(t, first, 4001, 2000, "Glade pagination 0000", "Glade pagination 1999", query)
			allURL := strings.Replace(first.NextRecordsURL, "/query/", "/queryAll/", 1)
			next := readRESTQueryPage(t, restQueryRequest(h, allURL, ""))
			checkRESTQueryPage(t, next, 4001, 2000, "Glade pagination 2000", "Glade pagination 3999", query)
			last := readRESTQueryPage(t, restQueryRequest(h, next.NextRecordsURL, ""))
			checkRESTQueryPage(t, last, 4001, 1, "Glade pagination 4000", "Glade pagination 4000", "")
		})
	}
}

// R5G3-43 requests a 260-row page from a 620-row result on both routes.
func TestRESTQueryOptionsBatchSize(t *testing.T) {
	h := restQueryFixture(t, 620)
	const nextPrefix = "/services/data/v67.0/query/"
	for _, route := range []string{"query", "queryAll"} {
		t.Run(route, func(t *testing.T) {
			path := restQueryPath("67.0", route, restPaginationSOQL+" LIMIT 620")
			first := readRESTQueryPage(t, restQueryRequest(h, path, "batchSize=260"))
			checkRESTQueryPage(t, first, 620, 260, "Glade pagination 0000", "Glade pagination 0259", nextPrefix)
			last := readRESTQueryPage(t, restQueryRequest(h, first.NextRecordsURL, ""))
			checkRESTQueryPage(t, last, 620, 360, "Glade pagination 0260", "Glade pagination 0619", "")
			again := readRESTQueryPage(t, restQueryRequest(h, path, "batchSize=260"))
			resized := readRESTQueryPage(t, restQueryRequest(h, again.NextRecordsURL, "batchSize=200"))
			checkRESTQueryPage(t, resized, 620, 200, "Glade pagination 0260", "Glade pagination 0459", nextPrefix)
		})
	}
	for _, row := range readRESTQueryRegressionRows(t) {
		options, control := strings.CutPrefix(row[2], "query-options-control-")
		if !control {
			continue
		}
		t.Run(options, func(t *testing.T) {
			path := restQueryPath(row[0], row[1], restPaginationSOQL+" LIMIT 620")
			rec := restQueryRequest(h, path, options)
			if row[3] != "200" {
				checkRESTQueryNativeError(t, rec, row[3], row[4])
				return
			}
			var want struct {
				TotalSize, Count  int
				First, Last, Next string
			}
			if err := json.Unmarshal([]byte(row[4]), &want); err != nil {
				t.Fatal(err)
			}
			checkRESTQueryPage(t, readRESTQueryPage(t, rec), want.TotalSize, want.Count, want.First, want.Last, want.Next+"/")
		})
	}
}

func checkRESTQueryNativeError(t *testing.T, rec *httptest.ResponseRecorder, status, body string) {
	t.Helper()
	if fmt.Sprint(rec.Code) != status {
		t.Fatalf("HTTP %d, want %s: %s", rec.Code, status, rec.Body)
	}
	var got, want []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(body), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("body %s, want %s", rec.Body, body)
	}
}
