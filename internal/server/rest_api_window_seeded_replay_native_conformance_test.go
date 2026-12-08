package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// TestRESTAPIWindowNativeConformance replays the actual REST routes and the
// native default Account seed. The oracle retains only the observed projection.
func TestRESTAPIWindowSeededReplayNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/conformance/rest-api-window/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 90 || strings.Join(rows[0], ",") != "id,api,route,observation" {
		t.Fatal("incomplete native rows")
	}
	query, err := os.ReadFile("testdata/conformance/rest-api-window/query.soql")
	if err != nil {
		t.Fatal(err)
	}
	handler := newEmptyCompileResultsServer(t)
	storage.ApplyProjectOrgShape(handler.Org, []string{"KnowledgeEnabled"})
	for _, object := range []string{"Account", "Contact", "Asset", "WorkOrder", "WorkOrderLineItem", "KnowledgeArticle", "KnowledgeArticleVersion", "Knowledge__kav"} {
		storage.EnsureStandardObject(handler.Org, object)
	}
	accounts := handler.Org.Objects["Account"]
	id := storage.ID("001000000000001")
	accounts.Records[id] = storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Id": storage.IDValue(id), "Name": storage.StringValue("Sample Account for Entitlements")}}
	handler.Org.Objects["Account"] = accounts
	paths := map[string]string{"tooling-tests_plain": "tooling/tests", "tooling-tests_testlevel": "tooling/tests?testLevel=RunLocalTests", "tooling-tests_showall": "tooling/tests?showAllMethods=true"}
	for _, row := range rows[1:] {
		row := row
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			var expected any
			if err := json.Unmarshal([]byte(strings.ReplaceAll(row[3], `\"`, `"`)), &expected); err != nil {
				t.Fatal(err)
			}
			path := paths[row[0]]
			switch row[2] {
			case "rest-describe":
				path = "sobjects/" + strings.TrimPrefix(row[0], "schema-") + "/describe"
			case "rest-query", "rest-query-headerless":
				selected := strings.TrimSpace(string(query))
				if strings.HasPrefix(row[0], "gate-rest-root-id") {
					selected = strings.Replace(selected, "SELECT Name,", "SELECT Id,", 1)
				}
				if row[0] == "gate-rest-extra-from" {
					selected = strings.Replace(selected, "FROM Account LIMIT", "FROM Account, Account.Owner ignored LIMIT", 1)
				}
				path = "query?q=" + url.QueryEscape(selected)
			case "tooling-rest":
				if path == "" {
					t.Fatal("unknown tooling case")
				}
			default:
				t.Fatalf("unknown route %q", row[2])
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+row[1]+"/"+path, nil)
			if row[2] != "rest-query-headerless" {
				req.Header.Set("Content-Type", "application/json")
			}
			handler.ServeHTTP(rec, req)
			if row[0] == "gate-rest-extra-from" || row[0] == "gate-rest-root-id-headerless" {
				want := http.StatusOK
				if row[1] == "57.0" {
					want = http.StatusBadRequest
				}
				if rec.Code != want {
					t.Fatalf("status %d, want %d: %s", rec.Code, want, rec.Body.String())
				}
			}
			var actual any
			if err := json.Unmarshal(rec.Body.Bytes(), &actual); err != nil {
				t.Fatal(err)
			}
			switch want := expected.(type) {
			case map[string]any:
				if status, ok := want["http_status"].(float64); ok && rec.Code != int(status) {
					t.Fatalf("status %d want %v: %s", rec.Code, status, rec.Body.String())
				}
				if fields, ok := want["fields"].(map[string]any); ok {
					body, ok := actual.(map[string]any)
					if !ok {
						t.Fatalf("describe: %s", rec.Body.String())
					}
					got := map[string]bool{}
					for _, item := range body["fields"].([]any) {
						field := item.(map[string]any)
						got[field["name"].(string)] = true
					}
					for name, present := range fields {
						if got[name] != present.(bool) {
							t.Errorf("field %s present=%v want %v", name, got[name], present)
						}
					}
				}
				if nativeErr, ok := want["rest_error"]; ok && !reflect.DeepEqual(actual, nativeErr) {
					t.Errorf("error %s want %v", rec.Body.String(), nativeErr)
				}
			case []any:
				body, ok := actual.(map[string]any)
				if !ok {
					t.Fatalf("query: %s", rec.Body.String())
				}
				records, ok := body["records"].([]any)
				if !ok {
					t.Fatalf("query: %s", rec.Body.String())
				}
				for _, r := range records {
					m := r.(map[string]any)
					if _, ok := m["Id"]; ok {
						m["Id"] = "<id>"
					}
					attrs := m["attributes"].(map[string]any)
					attrs["url"] = "/services/data/v" + row[1] + "/sobjects/Account/<id>"
				}
				if !reflect.DeepEqual(records, want) {
					t.Errorf("records %v want %v", records, want)
				}
			default:
				t.Fatalf("unknown observation %v", want)
			}
		})
	}
}
