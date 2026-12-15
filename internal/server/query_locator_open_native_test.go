package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestRESTOpenCursorNativeObservations(t *testing.T) {
	const path = "testdata/conformance/rest-query-locator-open-limit/org.tsv"
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for i, row := range rows[1:] {
		if !strings.HasPrefix(row[0], "rest_") {
			continue
		}
		seen++
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			t.Logf("NATIVE %s:%d %s %s", path, i+2, row[2], row[1])
			h := restLocatorTestServer(201)
			defer h.Close()
			query := restQueryPath(row[1], "query", "SELECT Id FROM Account WHERE Name LIKE 'Account %' ORDER BY Id")
			opened := map[string]bool{}
			var oldest string
			for n := 0; n < 34; n++ {
				next := restLocatorPage(t, restLocatorRequest(h, http.MethodGet, query, "200"), 201, 200, false)
				opened[next] = true
				if n == 0 {
					oldest = next
				}
			}
			last := restLocatorRequest(h, http.MethodGet, oldest, "")
			page := readRESTQueryPage(t, last)
			bad := restLocatorRequest(h, http.MethodGet, "/services/data/v"+row[1]+"/query/bogus", "")
			var rejection []queryLocatorError
			if err := json.Unmarshal(bad.Body.Bytes(), &rejection); err != nil || len(rejection) != 1 {
				t.Fatalf("invalid rejection: %v", err)
			}
			got := fmt.Sprintf("Assertion Failed: OBS|distinct=%d|status=%d|done=%t|records=%d|status=%d|%s|%s", len(opened), last.Code, page.Done, len(page.Records), bad.Code, rejection[0].ErrorCode, rejection[0].Message)
			split := strings.LastIndex(row[7], "|")
			if split < 0 || row[7][:split] != got {
				t.Fatalf("native %s, Glade %s", row[7], got)
			}
			var details []queryLocatorErrorDetail
			if err := json.Unmarshal([]byte(row[7][split+1:]), &details); err != nil || !reflect.DeepEqual(rejection[0].Details, details) {
				t.Fatalf("native details %v, Glade %v: %v", details, rejection[0].Details, err)
			}
		})
	}
	if seen != 4 {
		t.Fatalf("expected both runs at both APIs, got %d", seen)
	}
}

func TestRESTOpenCursorSnapshotsExpireWithoutPaginationTraffic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := restLocatorTestServer(201)
		defer h.Close()
		query := restQueryPath("67.0", "query", "SELECT Id FROM Account ORDER BY Id")
		var oldest string
		for i := range 34 {
			next := restLocatorPage(t, restLocatorRequest(h, http.MethodGet, query, "200"), 201, 200, false)
			if i == 0 {
				oldest = next
			}
		}
		if got := lockedQueryLocatorCount(h); got != 34 {
			t.Fatalf("opened %d cursor snapshots, want 34", got)
		}

		time.Sleep(time.Second)
		restLocatorPage(t, restLocatorRequest(h, http.MethodGet, query, "200"), 201, 200, false)
		time.Sleep(48*time.Hour - time.Second)
		synctest.Wait()
		if got := lockedQueryLocatorCount(h); got != 1 {
			t.Errorf("after idle expiry, retained %d snapshots, want the one newer cursor", got)
		}
		small := restQueryPath("67.0", "query", "SELECT Id FROM Account LIMIT 1")
		restLocatorPage(t, restLocatorRequest(h, http.MethodGet, small, ""), 1, 1, true)
		if got := lockedQueryLocatorCount(h); got != 1 {
			t.Errorf("after nonpaginated query, retained %d snapshots, want the one newer cursor", got)
		}

		time.Sleep(time.Second)
		synctest.Wait()
		if got := lockedQueryLocatorCount(h); got != 0 {
			t.Errorf("after second idle expiry, retained %d snapshots, want 0", got)
		}
		id, _, ok := parseQueryLocatorToken(path.Base(oldest))
		if !ok {
			t.Fatal("malformed continuation")
		}
		assertRESTQueryLocatorError(t, restLocatorRequest(h, http.MethodGet, oldest, ""), "QUERY_LOCATOR_EXPIRED", fmt.Sprintf("The query locator(%s) has expired.", id))
	})
}

func TestRESTOpenCursorWithIgnoredURLBatchSize(t *testing.T) {
	for _, tc := range []struct {
		name, options, header string
		total, firstPage      int
	}{
		{name: "invalid-overridden-by-header", options: "&batchSize=invalid", header: "200", total: 201, firstPage: 200},
		{name: "duplicate-uses-default", options: "&batchSize=260&batchSize=420", total: 2001, firstPage: 2000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := restLocatorTestServer(tc.total)
				defer h.Close()
				query := restQueryPath("67.0", "query", "SELECT Id FROM Account ORDER BY Id") + tc.options
				oldest := restLocatorPage(t, restLocatorRequest(h, http.MethodGet, query, tc.header), tc.total, tc.firstPage, false)
				var newest string
				for range maxQueryLocators {
					newest = restLocatorPage(t, restLocatorRequest(h, http.MethodGet, query, tc.header), tc.total, tc.firstPage, false)
				}
				continued := restLocatorRequest(h, http.MethodGet, oldest, "")
				if continued.Code != http.StatusOK {
					t.Errorf("oldest continuation after 33 opens returned %d: %s", continued.Code, continued.Body)
				} else {
					restLocatorPage(t, continued, tc.total, tc.total-tc.firstPage, true)
				}

				time.Sleep(48 * time.Hour)
				id, _, _ := parseQueryLocatorToken(path.Base(newest))
				assertRESTQueryLocatorError(t, restLocatorRequest(h, http.MethodGet, newest, ""), "QUERY_LOCATOR_EXPIRED", fmt.Sprintf("The query locator(%s) has expired.", id))
			})
		})
	}
}

func TestRESTOpenCursorWithURLBatchSizeFallback(t *testing.T) {
	h := restLocatorTestServer(251)
	defer h.Close()
	query := restQueryPath("67.0", "query", "SELECT Id FROM Account ORDER BY Id") + "&batchSize=50"
	oldest := restLocatorPage(t, restLocatorRequest(h, http.MethodGet, query, "200"), 251, 200, false)
	// Historical opens must leave this active URL-sized cursor usable.
	historical := restQueryPath("50.0", "query", "SELECT Id FROM Account WHERE Name LIKE 'Account %' ORDER BY Id LIMIT 201") + "&batchSize=2001"
	for range 34 {
		restLocatorRequest(h, http.MethodGet, historical, "200")
	}
	restLocatorPage(t, restLocatorRequest(h, http.MethodGet, oldest, ""), 251, 50, false)
	for range maxQueryLocators {
		restLocatorPage(t, restLocatorRequest(h, http.MethodGet, query, "200"), 251, 200, false)
	}
	id, _, _ := parseQueryLocatorToken(path.Base(oldest))
	assertRESTQueryLocatorError(t, restLocatorRequest(h, http.MethodGet, oldest, ""), "QUERY_LOCATOR_EXPIRED", fmt.Sprintf("The query locator(%s) has expired.", id))
}

// API Query Cursor Limits specifies a two-day lifetime starting at API 56.
func TestRESTOpenCursorLifetime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := restLocatorTestServer(201)
		defer h.Close()
		query := restQueryPath("67.0", "query", "SELECT Id FROM Account ORDER BY Id")
		next := restLocatorPage(t, restLocatorRequest(h, http.MethodGet, query, "200"), 201, 200, false)
		time.Sleep(48*time.Hour - time.Nanosecond)
		if got := restLocatorRequest(h, http.MethodHead, strings.Replace(next, "/query/", "/queryAll/", 1), "").Code; got != http.StatusOK {
			t.Fatalf("before deadline: HEAD returned %d", got)
		}
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		if got := lockedQueryLocatorCount(h); got != 0 {
			t.Fatalf("at deadline: retained %d cursor snapshots, want 0", got)
		}
	})
}
func TestRESTOpenCursorCompositeCommitStartsExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := restLocatorTestServer(201)
		defer h.Close()
		query := restQueryPath("67.0", "query", "SELECT Id FROM Account ORDER BY Id")
		body := fmt.Sprintf(`{"compositeRequest":[{"method":"GET","url":%q,"referenceId":"page","httpHeaders":{"Sforce-Query-Options":"batchSize=200"}}]}`, query)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/data/v67.0/composite", strings.NewReader(body)))
		if got := lockedQueryLocatorCount(h); rec.Code != http.StatusOK || got != 1 {
			t.Fatalf("composite status %d, retained %d cursors, want 200 and 1", rec.Code, got)
		}
		time.Sleep(48 * time.Hour)
		synctest.Wait()
		if lockedQueryLocatorCount(h) != 0 {
			t.Fatal("committed child cursor survived its deadline")
		}
	})
}

// lockedQueryLocatorCount reads the cursor count under the server lock, since
// the expiry timer goroutine removes cursors while holding it.
func lockedQueryLocatorCount(s *Server) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.queryLocators)
}

func BenchmarkStaggeredQueryLocatorExpiry(b *testing.B) {
	for _, count := range []int{1000, 10000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				s := &Server{}
				start := time.Now().Add(48 * time.Hour)
				for j := range count {
					s.storeQueryLocator(queryLocatorState{expiresAt: start.Add(time.Duration(j))})
				}
				b.StartTimer()
				for j := range count {
					s.expireQueryLocators(start.Add(time.Duration(j)))
				}
				if len(s.queryLocators) != 0 {
					b.Fatalf("%d cursors survived expiry", len(s.queryLocators))
				}
			}
		})
	}
}

// A composite can expire, complete or evict a cursor before it commits.
func TestQueryLocatorDeadlineHeapAcrossCompositeRemoval(t *testing.T) {
	s := &Server{}
	start := time.Now().Add(48 * time.Hour)
	untimed := s.storeQueryLocator(queryLocatorState{})
	var ids []string
	// Reverse deadline order to exercise heap ordering independently of issuance.
	for i := range maxQueryLocators + 2 {
		ids = append(ids, s.storeQueryLocator(queryLocatorState{expiresAt: start.Add(-time.Duration(i))}))
	}
	child := s.compositeChild(nil)
	for _, id := range ids[1:] {
		child.completeQueryLocator(id, child.queryLocators[id])
	}
	if _, ok := child.queryLocators[ids[1]]; ok {
		t.Fatal("child retained the evicted completed cursor")
	}
	if _, ok := child.queryOrder.expiries.positions[ids[1]]; ok {
		t.Fatal("evicted cursor retained a heap entry")
	}
	child.expireQueryLocators(start.Add(-2 * time.Nanosecond))
	if got := len(child.queryLocators); got != 2 {
		t.Fatalf("child retained %d cursors, want the latest deadline and the untimed cursor", got)
	}
	if _, ok := child.queryLocators[ids[0]]; !ok {
		t.Fatal("child expired the latest deadline early")
	}
	if len(s.queryLocators) != len(ids)+1 || s.queryOrder.expiries.Len() != len(ids) {
		t.Fatal("child changed the parent's cursors or expiry schedule")
	}
	for i := len(ids) - 1; i >= 0; i-- {
		s.expireQueryLocators(start.Add(-time.Duration(i)))
		if _, ok := s.queryLocators[ids[i]]; ok || len(s.queryLocators) != i+1 {
			t.Fatalf("parent did not expire exactly cursor %d at its deadline", i)
		}
	}
	if _, ok := s.queryLocators[untimed]; !ok {
		t.Fatal("untimed cursor was removed")
	}
}

func TestCompositeChildSharesQueryLocatorSnapshot(t *testing.T) {
	h := restLocatorTestServer(201)
	defer h.Close()
	query := restQueryPath("67.0", "query", "SELECT Id FROM Account ORDER BY Id")
	next := restLocatorPage(t, restLocatorRequest(h, http.MethodGet, query, "200"), 201, 200, false)
	id, _, ok := parseQueryLocatorToken(path.Base(next))
	if !ok {
		t.Fatal("malformed continuation")
	}
	parentState := h.queryLocators[id]
	child := h.compositeChild(h.Org)
	childState := child.queryLocators[id]
	if len(parentState.records) == 0 || len(childState.records) != len(parentState.records) || &childState.records[0] != &parentState.records[0] {
		t.Fatal("composite child copied the cursor snapshot")
	}

	child.completeQueryLocator(id, childState)
	if h.queryLocators[id].completed {
		t.Fatal("completing the child cursor changed the parent cursor")
	}
	child.expireQueryLocators(parentState.expiresAt)
	if _, ok := child.queryLocators[id]; ok {
		t.Fatal("child cursor survived its deadline")
	}
	if _, ok := h.queryLocators[id]; !ok || h.queryOrder.expiries.Len() != 1 {
		t.Fatal("expiring the child cursor changed the parent cursor or its expiry schedule")
	}
}

// NATIVE g2p_cursor_url_options/org.tsv large_header at 50.0: 34 openings of
// the LIMIT 201 header query returned distinct locators and the oldest still
// continued with its last row. Pre-56 standard cursors do not share the URL
// batchSize slots.
func TestRESTHistoricalOpenCursorsKeepOldestAcrossNativeOpenings(t *testing.T) {
	h := restLocatorTestServer(251)
	defer h.Close()
	historical := restQueryPath("50.0", "query", "SELECT Id FROM Account WHERE Name LIKE 'Account %' ORDER BY Id LIMIT 201") + "&batchSize=2001"
	oldest := restLocatorPage(t, restLocatorRequest(h, http.MethodGet, historical, "200"), 201, 200, false)
	seen := map[string]bool{oldest: true}
	for range 33 {
		seen[restLocatorPage(t, restLocatorRequest(h, http.MethodGet, historical, "200"), 201, 200, false)] = true
	}
	if len(seen) != 34 {
		t.Fatalf("distinct locators = %d, want 34", len(seen))
	}
	restLocatorPage(t, restLocatorRequest(h, http.MethodGet, oldest, ""), 201, 1, true)
}
