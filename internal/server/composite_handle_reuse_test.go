package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

var nextPageURL = regexp.MustCompile(`"nextRecordsUrl":"([^"]+)"`)

// The URL of a composite answer opens the next page of its own query, or no
// page at all. It never opens the page of a query that ran later.
func TestCompositePageURLsAreNotReused(t *testing.T) {
	var (
		byName = `{"method":"GET","referenceId":"page","url":"` + serverTestDataPath + `/query?batchSize=1&q=SELECT+Name+FROM+Account+ORDER+BY+Name"}`
		lost   = `{"method":"GET","referenceId":"lost","url":"` + serverTestDataPath + `/sobjects/Account/001000000000999"}`
		saved  = `{"method":"POST","referenceId":"saved","url":"` + serverTestDataPath + `/sobjects/Account","body":{"Name":"D"}}`
		broken = `{"method":"POST","referenceId":"broken","url":"` + serverTestDataPath + `/sobjects/Account","body":{"Description":"No name"}}`
	)
	graph := func(requests string) string {
		return `{"graphs":[{"graphId":"g","compositeRequest":[` + requests + `]}]}`
	}
	composite := func(atomic bool, requests string) string {
		return fmt.Sprintf(`{"allOrNone":%t,"compositeRequest":[%s]}`, atomic, requests)
	}
	for _, tc := range []struct {
		name, path, body string
		kept             bool
		saves            int
	}{
		{"graph that reads", "/composite/graph", graph(byName), true, 0},
		{"graph with a failed read", "/composite/graph", graph(byName + "," + lost), true, 0},
		{"graph that saves", "/composite/graph", graph(byName + "," + saved), true, 1},
		{"graph that is undone", "/composite/graph", graph(byName + "," + saved + "," + broken), false, 0},
		{"composite that reads", "/composite", composite(true, byName), true, 0},
		{"composite with a failed read", "/composite", composite(true, byName+","+lost), true, 0},
		{"composite that is undone", "/composite", composite(true, byName+","+saved+","+broken), false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			addAccountForTest(&org, "001000000000001", "A")
			addAccountForTest(&org, "001000000000002", "B")
			addAccountForTest(&org, "001000000000003", "C")
			store := &memoryStore{}
			h := NewWithStore(&org, store)
			send := func(method, path, body string) *httptest.ResponseRecorder {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
				return rec
			}
			pageURL := func(rec *httptest.ResponseRecorder) string {
				t.Helper()
				found := nextPageURL.FindStringSubmatch(rec.Body.String())
				if found == nil {
					t.Fatalf("no next page in HTTP %d: %s", rec.Code, rec.Body)
				}
				return found[1]
			}
			answer := send(http.MethodPost, serverTestDataPath+tc.path, tc.body)
			if !tc.kept {
				// The other pages went with the request, and so did their link.
				if nextPageURL.MatchString(answer.Body.String()) || !strings.Contains(answer.Body.String(), `"totalSize":3`) || store.saves != tc.saves {
					t.Errorf("undone request, %d saves = HTTP %d: %s", store.saves, answer.Code, answer.Body)
				}
				return
			}
			first := pageURL(answer)
			if store.saves != tc.saves {
				t.Errorf("%d saves, want %d", store.saves, tc.saves)
			}
			later := pageURL(send(http.MethodGet, serverTestDataPath+"/query?batchSize=1&q=SELECT+Name+FROM+Account+ORDER+BY+Name+DESC", ""))
			if first == later {
				t.Fatalf("a later query got the same URL %s", first)
			}
			rec := send(http.MethodGet, first, "")
			var page struct{ Records []struct{ Name string } }
			if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || rec.Code != http.StatusOK || len(page.Records) != 1 || page.Records[0].Name != "B" {
				t.Errorf("second page = HTTP %d: %s, want B", rec.Code, rec.Body)
			}
		})
	}
}
