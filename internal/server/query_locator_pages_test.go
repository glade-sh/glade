package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

const locatorPages = "testdata/conformance/query_locator_pages/"

func TestQueryLocatorPageRoutes(t *testing.T) {
	h := modeledApexClassLocatorTestServer(t, 420)
	for i := 1; i <= 420; i++ {
		addAccountForTest(h.Org, sequenceID("001", i), fmt.Sprintf("GladeLoc%04d", i))
	}
	rows := testutil.ReadCaptureTSV(t, locatorPages+"org.tsv")[1:]
	if len(rows) != 76 {
		t.Fatalf("got %d page chains", len(rows))
	}
	for _, row := range rows {
		t.Run(strings.Join(row[:4], "/"), func(t *testing.T) {
			issuer, source, api, route := row[0], row[1], row[2], row[3]
			object := "Account"
			if source == "tooling/query" {
				object = "ApexClass"
			}
			q := "SELECT Id, Name FROM " + object + " WHERE Name LIKE 'GladeLoc%' ORDER BY Name LIMIT 420"
			get := func(url string) *httptest.ResponseRecorder { return restQueryRequest(h, url, "batchSize=200") }
			first := readRESTQueryPage(t, get(restQueryPath(issuer, source, q)))
			checkRESTQueryPage(t, first, 420, 200, "GladeLoc0001", "GladeLoc0200", "/services/data/v"+issuer+"/"+source+"/")
			mid := get("/services/data/v" + api + "/" + route + "/" + path.Base(first.NextRecordsURL))
			if row[4] == "400" {
				var errors []salesforceError
				if json.Unmarshal(mid.Body.Bytes(), &errors) != nil || mid.Code != http.StatusBadRequest || len(errors) != 1 || errors[0].ErrorCode != row[5] || errors[0].Message != row[6] {
					t.Fatalf("got HTTP %d, errors %v, want %s %s", mid.Code, errors, row[5], row[6])
				}
				restLocatorPage(t, get(first.NextRecordsURL), 420, 200, false)
				return
			}
			page := readRESTQueryPage(t, mid)
			checkRESTQueryPage(t, page, 420, 200, "GladeLoc0201", "GladeLoc0400", row[8]+"/")
			last := get(page.NextRecordsURL)
			replay := get(page.NextRecordsURL)
			if last.Code != 200 || replay.Code != last.Code || replay.Body.String() != last.Body.String() {
				t.Fatalf("last HTTP %d, replay HTTP %d, want identical pages", last.Code, replay.Code)
			}
			terminal := readRESTQueryPage(t, last)
			checkRESTQueryPage(t, terminal, 420, 20, "GladeLoc0401", "GladeLoc0420", "")
			for i, record := range append(page.Records, terminal.Records...) {
				if record.Name != fmt.Sprintf("GladeLoc%04d", 201+i) || record.ID == "" || record.Attributes.URL != row[7]+"/"+record.ID {
					t.Fatalf("record %d: %+v, want path %s", i, record, row[7])
				}
			}
		})
	}
}

func TestQueryLocatorPageWithoutHeader(t *testing.T) {
	h := restLocatorTestServer(421)
	defer h.Close()
	for _, row := range testutil.ReadCaptureTSV(t, locatorPages+"headerless.tsv")[1:] {
		first := restQueryPath(row[0], row[1], "SELECT Name FROM Account ORDER BY Name")
		u := restLocatorPage(t, restQueryRequest(h, first, "batchSize=200"), 421, 200, false)
		for _, link := range []string{"/services/data/v" + row[2] + "/query/" + path.Base(u), u, u} {
			restLocatorPage(t, restQueryRequest(h, link, ""), 421, 221, true)
		}
	}
}

func TestQueryLocatorPageRetention(t *testing.T) {
	rows := testutil.ReadCaptureTSV(t, locatorPages+"retention.tsv")[1:]
	if len(rows) != 13 {
		t.Fatalf("got %d retention cases", len(rows))
	}
	for _, row := range rows {
		api, kind := row[0], row[1]
		t.Run(api+"/"+kind, func(t *testing.T) {
			count, err := strconv.Atoi(row[2])
			if err != nil {
				t.Fatal(err)
			}
			h := restLocatorTestServer(201)
			defer h.Close()
			q := restQueryPath(api, "query", "SELECT Id, Name FROM Account WHERE Name LIKE 'Account %' ORDER BY Name LIMIT 201")
			get := func(url string) *httptest.ResponseRecorder { return restQueryRequest(h, url, "batchSize=200") }
			var first string
			seen := map[string]bool{}
			for i := range count {
				next := restLocatorPage(t, get(q), 201, 200, false)
				if i == 0 {
					first = next
				}
				seen[next] = true
				if kind == "completed" {
					restLocatorPage(t, get(next), 201, 1, true)
				}
			}
			if len(seen) != count {
				t.Fatalf("distinct URLs = %d, want %d", len(seen), count)
			}
			checkRESTQueryPage(t, readRESTQueryPage(t, get(first)), 201, 1, "Account 0201", "Account 0201", "")
		})
	}
}

// API Query Cursor Limits applies the two-day deadline to every API version.
func TestQueryLocatorPageDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := restLocatorTestServer(201)
		defer h.Close()
		u := restLocatorPage(t, restLocatorRequest(h, "GET", "/services/data/v50.0/query"+restLocatorPagingQuery, "200"), 201, 200, false)
		time.Sleep(48*time.Hour - time.Nanosecond)
		restLocatorPage(t, restLocatorRequest(h, "GET", u, "200"), 201, 1, true)
		if n := lockedQueryLocatorCount(h); n != 1 {
			t.Fatalf("%d snapshots left before deadline", n)
		}
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		if n := lockedQueryLocatorCount(h); n != 0 {
			t.Fatalf("%d snapshots left after deadline", n)
		}
	})
}

func TestQueryLocatorPageSharedTypes(t *testing.T) {
	h := modeledApexClassLocatorTestServer(t, 201)
	h.Org.Objects["ApexClass"] = h.Source.ToolingOrg.Objects["ApexClass"]
	storage.EnsureStandardObject(h.Org, "Contact")
	contacts := h.Org.Objects["Contact"]
	for i := 1; i <= 201; i++ {
		addAccountForTest(h.Org, sequenceID("001", i), fmt.Sprintf("Page%d", i))
		id := sequenceID("003", i)
		contacts.PutRecord(id, storage.Record{Object: "Contact", ID: id, Fields: map[string]storage.Value{"LastName": storage.StringValue(fmt.Sprintf("Page%d", i))}})
	}
	h.Org.Objects["Contact"] = contacts
	cross := testutil.ReadCaptureTSV(t, locatorPages+"cross_version.tsv")[1:]
	if len(cross) != 42 {
		t.Fatalf("got %d version changes", len(cross))
	}
	for _, row := range cross {
		t.Run("headerless/"+strings.Join(row[:4], "/"), func(t *testing.T) {
			first := restQueryPath(row[0]+".0", row[2], "SELECT Id FROM "+row[1]+" ORDER BY Id LIMIT 201")
			next := restLocatorPage(t, restQueryRequest(h, first, "batchSize=200"), 201, 200, false)
			for _, u := range []string{"/services/data/v" + row[3] + ".0/query/" + path.Base(next), next, next} {
				restLocatorPage(t, restQueryRequest(h, u, ""), 201, 1, true)
			}
		})
	}
	rows := testutil.ReadCaptureTSV(t, locatorPages+"shared.tsv")[1:]
	if len(rows) != 96 {
		t.Fatalf("got %d shared type requests", len(rows))
	}
	for _, row := range rows {
		t.Run(strings.Join(row[:5], "/"), func(t *testing.T) {
			first := restQueryPath(row[0], row[2], "SELECT Id FROM "+row[1]+" ORDER BY Id LIMIT 201")
			next := restLocatorPage(t, restQueryRequest(h, first, "batchSize=200"), 201, 200, false)
			rec := restQueryRequest(h, "/services/data/v"+row[3]+"/"+row[4]+"/"+path.Base(next), "batchSize=200")
			if row[5] == "400" {
				assertSalesforceError(t, rec, 400, row[7], row[8])
				restLocatorPage(t, restQueryRequest(h, next, "batchSize=200"), 201, 1, true)
				return
			}
			restLocatorPage(t, rec, 201, 1, true)
			item := readRESTQueryPage(t, rec).Records[0]
			if item.ID == "" || item.Attributes.URL != row[6]+"/"+item.ID {
				t.Fatalf("record URL %q, want %s/<id>", item.Attributes.URL, row[6])
			}
		})
	}
}

func TestQueryLocatorPageTypeInventory(t *testing.T) {
	rows := testutil.ReadCaptureTSV(t, locatorPages+"shared_types.tsv")[1:]
	if len(rows) != len(sharedQueryTypeSince) {
		t.Fatalf("shared query types = %d, want %d", len(sharedQueryTypeSince), len(rows))
	}
	for _, row := range rows {
		if since := sharedQueryTypeSince[row[0]]; fmt.Sprintf("%d.0", since) != row[1] {
			t.Errorf("%s: first API %d, want %s", row[0], since, row[1])
		}
	}
}
