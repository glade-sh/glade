package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRESTQueryMethodAndRecordNativeMatrix(t *testing.T) {
	const evidence = "internal/apextest/testdata/conformance/g2p_rest_queries/org.tsv"
	data, err := os.ReadFile("../../" + evidence)
	if err != nil {
		t.Fatal(err)
	}
	handler := restLocatorTestServer(201)
	t.Cleanup(func() { handler.Close() })
	storage.EnsureStandardObject(handler.Org, "Lead")
	const leadID = "00Q000000000001"
	const missingID = "00Q000000000000"
	lead := handler.Org.Objects["Lead"]
	lead.Records[leadID] = storage.Record{ID: leadID, Object: "Lead", Fields: map[string]storage.Value{
		"LastName": storage.StringValue("G2Rest Lead"),
		"Company":  storage.StringValue("G2Rest"),
	}}
	open := restLocatorRequest(handler, http.MethodGet, "/services/data/v67.0/query"+restLocatorPagingQuery, "200")
	locator := path.Base(restLocatorPage(t, open, 201, 200, false))
	const deletedID = "001000000000202"
	accounts := handler.Org.Objects["Account"]
	accounts.Records[deletedID] = storage.Record{ID: deletedID, Object: "Account", System: storage.SystemFields{IsDeleted: true}}
	const fields = "?fields=Id,LastName,Company"
	query := "?q=" + url.QueryEscape("SELECT Id FROM Account WHERE Name='G2Rest Absent'")
	rows := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(rows) != 1+19*31 {
		t.Fatalf("incomplete native matrix: %d rows", len(rows)-1)
	}
	for index, row := range rows[1:] {
		cols := strings.Split(row, "\t")
		if len(cols) != 7 {
			t.Fatalf("%s:%d: invalid row", evidence, index+2)
		}
		behavior, api, route, method := cols[0], cols[1], cols[2], cols[3]
		t.Run(strings.Join([]string{api, behavior, route, method}, "/"), func(t *testing.T) {
			t.Logf("NATIVE %s %s:%d %s %s", behavior, evidence, index+2, method+" "+route, api)
			requestPath := "/services/data/v" + api + "/"
			switch behavior {
			case "query-method":
				requestPath += strings.Replace(route, "{locator}", locator, 1)
				if !strings.Contains(route, "{locator}") {
					requestPath += query
				}
			case "query-head-invalid":
				requestPath += "query?q=foo"
			case "locator-head-invalid":
				requestPath += strings.Replace(route, "{locator}", "not-a-locator", 1)
			case "account-missing":
				requestPath += "sobjects/Account/001000000000999"
			case "account-deleted":
				requestPath += "sobjects/Account/" + deletedID
			case "lead-present":
				requestPath += "sobjects/Lead/" + leadID + fields
			case "lead-missing":
				requestPath += "sobjects/Lead/" + missingID + fields
			default:
				t.Fatalf("unknown behavior %q", behavior)
			}
			req := httptest.NewRequest(method, requestPath, nil)
			req.Header.Set("Accept", "application/json")
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			status, err := strconv.Atoi(cols[4])
			if err != nil {
				t.Fatal(err)
			}
			if rec.Code != status || rec.Header().Get("Allow") != cols[5] {
				t.Errorf("status %d Allow %q; native %d %q", rec.Code, rec.Header().Get("Allow"), status, cols[5])
			}
			local := rec.Body.String()
			if behavior == "lead-present" {
				local = strings.ReplaceAll(local, leadID, "<id>")
			} else if behavior == "lead-missing" {
				local = strings.ReplaceAll(local, missingID, "<missing>")
			}
			if cols[6] == "null" {
				if local != "" {
					t.Errorf("body %q; native empty", local)
				}
				return
			}
			var want, got any
			if err := json.Unmarshal([]byte(cols[6]), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(local), &got); err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("body %s; native %s", local, cols[6])
			}
		})
	}
}
