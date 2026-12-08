package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestHistoricalRESTToolingLocatorNativeConformance(t *testing.T) {
	h := modeledApexClassLocatorTestServer(t, 420)
	accounts := restLocatorTestServer(620)
	raw, err := os.ReadFile("testdata/conformance/rest-query-locator/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("invalid locator row %q", line)
		}
		name, api, route := fields[0], fields[1], fields[2]
		major, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
		if err != nil {
			t.Fatal(err)
		}
		if major > 61 {
			continue
		}
		key := api + "/" + name + "/" + route
		if seen[key] {
			t.Fatalf("duplicate locator observation %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			base := "/services/data/v" + api + "/"
			var rec *httptest.ResponseRecorder
			if name == "batch-above-with-url" {
				rec = restQueryRequest(accounts, base+route+restLocatorPagingQuery+"&batchSize=260", "batchSize=2200")
			} else {
				issuer := major
				if strings.HasPrefix(name, "tooling-v") {
					if _, err := fmt.Sscanf(name, "tooling-v%d-rest-", &issuer); err != nil {
						t.Fatal(err)
					}
				}
				firstPath := fmt.Sprintf("/services/data/v%d.0/tooling/query?q=SELECT+Id,Name+FROM+ApexClass+WHERE+Name+LIKE+'GladeLoc%%25'+ORDER+BY+Name", issuer)
				rec = restQueryRequest(h, firstPath, "batchSize=200")
				if name != "tooling-issue" {
					u := restLocatorPage(t, rec, 420, 200, false)
					if strings.HasPrefix(name, "tooling-v") {
						u = base + "query/" + path.Base(u)
					}
					rec = restQueryRequest(h, u, "batchSize=200")
					if strings.HasSuffix(name, "-follow") {
						next := restLocatorPage(t, rec, 420, 200, false)
						rec = restQueryRequest(h, next, "batchSize=200")
					}
				}
			}
			var want map[string]any
			if err := json.Unmarshal([]byte(fields[3]), &want); err != nil {
				t.Fatal(err)
			}
			got := map[string]any{"http_status": float64(rec.Code)}
			if rec.Code == http.StatusOK {
				page := readRESTQueryPage(t, rec)
				got["total_size"], got["done"], got["records"] = float64(page.TotalSize), page.Done, float64(len(page.Records))
				if page.NextRecordsURL != "" {
					got["next_path"] = path.Dir(page.NextRecordsURL) + "/<locator>"
				}
			} else {
				var errors any
				if err := json.Unmarshal(rec.Body.Bytes(), &errors); err != nil {
					t.Fatal(err)
				}
				got["errors"] = errors
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("response = %v, want %v", got, want)
			}
		})
	}
	// Each API has 16 cross-surface issuers (middle and terminal page),
	// a Tooling opener and two controls, plus batch errors on both data routes.
	if len(seen) != 12*(16*2+3+2) {
		t.Fatalf("expected 444 historical locator observations, got %d", len(seen))
	}
	for _, query := range []string{"SELECT COUNT(Id) FROM ApexClass", "SELECT COUNT() FROM ApexClass", "SELECT Name FROM ApexClass GROUP BY Name"} {
		rec := restQueryRequest(h, restQueryPath("50.0", "tooling/query", query), "batchSize=200")
		assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "unsupported API version v50.0")
	}
}
