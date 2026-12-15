package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

func TestRESTQueryOpenerHistory(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_cursor_open_sequence/org.tsv"
	rows := testutil.ReadCaptureTSV(t, fixture)[1:]
	if len(rows) != 3 {
		t.Fatalf("got %d opener sequences, want 3", len(rows))
	}
	for _, row := range rows {
		t.Run(row[0], func(t *testing.T) {
			var history []struct {
				Status, Rows int
				Done         bool
				FirstSeenAt  int `json:"first_seen_at"`
			}
			if err := json.Unmarshal([]byte(row[16]), &history); err != nil {
				t.Fatal(err)
			}
			if len(history) != 34 {
				t.Fatalf("captured %d openings, want 34", len(history))
			}
			const total = 2001
			h := restLocatorTestServer(total)
			defer h.Close()
			query := restQueryPath(row[1], row[2], "SELECT Id FROM Account WHERE Name LIKE 'Account %' ORDER BY Id") + "&" + row[4]
			firstSeen := make(map[string]int)
			var oldest string
			for i, opener := range history {
				rec := restLocatorRequest(h, http.MethodGet, query, row[3])
				if rec.Code != opener.Status {
					t.Fatalf("opener %d returned HTTP %d, want %d: %s", i+1, rec.Code, opener.Status, rec.Body)
				}
				next := restLocatorPage(t, rec, total, opener.Rows, opener.Done)
				if i == 0 {
					oldest = next
				}
				if _, ok := firstSeen[next]; !ok {
					firstSeen[next] = i + 1
				}
				if firstSeen[next] != opener.FirstSeenAt {
					t.Fatalf("opener %d first matched %d, want %d", i+1, firstSeen[next], opener.FirstSeenAt)
				}
			}
			if got := strconv.Itoa(len(firstSeen)); got != row[7] {
				t.Errorf("got %s distinct locators, want %s", got, row[7])
			}
			last := restLocatorRequest(h, http.MethodGet, oldest, "")
			if strconv.Itoa(last.Code) != row[11] {
				t.Fatalf("oldest continuation returned HTTP %d, want %s", last.Code, row[11])
			}
			page := readRESTQueryPage(t, last)
			if page.TotalSize != total || strconv.Itoa(len(page.Records)) != row[12] || strconv.FormatBool(page.Done) != row[13] || (page.NextRecordsURL == "") != page.Done {
				t.Errorf("oldest page: total %d, rows %d, done %t, continuation %t", page.TotalSize, len(page.Records), page.Done, page.NextRecordsURL != "")
			}
			control := restLocatorRequest(h, http.MethodGet, fmt.Sprintf("/services/data/v%s/%s/bogus", row[1], row[2]), "")
			var got, want []queryLocatorError
			if err := json.Unmarshal([]byte(row[15]), &want); err != nil {
				t.Fatal(err)
			}
			if strconv.Itoa(control.Code) != row[14] || json.Unmarshal(control.Body.Bytes(), &got) != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("bogus locator returned HTTP %d %s, want %s %s", control.Code, control.Body, row[14], row[15])
			}
		})
	}
}

func TestRESTURLBatchSizeOpenerNativePages(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_cursor_url_options/org.tsv"
	rows := testutil.ReadCaptureTSV(t, fixture)[1:]
	if len(rows) != 19*10 {
		t.Fatalf("got %d observations, want ten per API from 50 to 68", len(rows))
	}
	for _, row := range rows {
		t.Run(row[1]+"/"+row[0], func(t *testing.T) {
			total := 2001
			soql := "SELECT Id FROM Account WHERE Name LIKE 'Account %' ORDER BY Id"
			if row[3] != "" {
				total = 201
				soql += " LIMIT 201"
			}
			h := restLocatorTestServer(total)
			defer h.Close()
			request := restQueryPath(row[1], row[2], soql) + "&" + row[4]
			rec := restLocatorRequest(h, http.MethodGet, request, row[3])
			if strconv.Itoa(rec.Code) != row[8] {
				t.Fatalf("opener HTTP %d, want %s: %s", rec.Code, row[8], rec.Body)
			}
			page := readRESTQueryPage(t, rec)
			if page.TotalSize != total || strconv.Itoa(len(page.Records)) != row[9] || strconv.FormatBool(page.Done) != row[10] || (page.NextRecordsURL == "") != page.Done {
				t.Errorf("opener total %d, rows %d, done %t, continuation %t", page.TotalSize, len(page.Records), page.Done, page.NextRecordsURL != "")
			}
		})
	}
}
