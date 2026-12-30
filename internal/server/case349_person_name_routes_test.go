package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Salesforce rejects explicit same-name writes at APIs 62 and 67. REST
// reports the error at request level and Composite reports it per row.
func TestCase349PersonNameExplicitWriteRoutes(t *testing.T) {
	file, err := os.Open("testdata/conformance/person_account_explicit_write/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 7
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 9 {
		t.Fatalf("expected eight captured PATCH results, got %d", len(rows)-1)
	}
	for _, row := range rows[1:] {
		api, field, route := row[0], row[1], row[2]
		t.Run(api+"/"+field+"/"+route, func(t *testing.T) {
			wantStatus, err := strconv.Atoi(row[3])
			if err != nil {
				t.Fatal(err)
			}
			org := testOrg()
			storage.ApplyOrgShape(&org, []string{"PersonAccounts"})
			storage.EnsureStandardObject(&org, "Contact")
			engine := dml.NewEngine(&org)
			inserted := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"LastName": storage.StringValue("Synthetic")}}})
			if len(inserted) != 1 || !inserted[0].Success {
				t.Fatal(inserted)
			}
			id := string(inserted[0].ID)
			base := "/services/data/v" + api
			path := base + "/sobjects/Account/" + id
			body := fmt.Sprintf(`{"Name":"Synthetic",%q:"4155550123"}`, field)
			if route == "composite" {
				path = base + "/composite/sobjects"
				body = fmt.Sprintf(`{"allOrNone":false,"records":[{"attributes":{"type":"Account"},"Id":%q,"Name":"Synthetic",%q:"4155550123"}]}`, id, field)
			}
			handler := New(&org)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, path, strings.NewReader(body)))
			var response []struct {
				salesforceError
				Success *bool `json:"success"`
				Errors  []struct {
					StatusCode string   `json:"statusCode"`
					Fields     []string `json:"fields"`
				} `json:"errors"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &response); rec.Code != wantStatus || err != nil || len(response) != 1 {
				t.Fatalf("status=%d, want %d; body=%s; decode=%v", rec.Code, wantStatus, rec.Body, err)
			}
			code, fields := response[0].ErrorCode, response[0].Fields
			if route == "composite" {
				if response[0].Success == nil || *response[0].Success || len(response[0].Errors) != 1 {
					t.Fatalf("expected one failed Composite row: %s", rec.Body)
				}
				code, fields = response[0].Errors[0].StatusCode, response[0].Errors[0].Fields
			}
			if code != row[4] || strings.Join(fields, ",") != row[5] {
				t.Fatalf("want %s with fields %s, got %s", row[4], row[5], rec.Body)
			}

			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base+"/sobjects/Account/"+id+"?fields=IsPersonAccount,"+field, nil))
			var stored map[string]json.RawMessage
			if err := json.Unmarshal(rec.Body.Bytes(), &stored); rec.Code != http.StatusOK || err != nil || string(stored["IsPersonAccount"]) != "true" || string(stored[field]) != row[6] {
				t.Fatalf("expected a Person Account with %s=%s after the rejected write: status=%d body=%s; decode=%v", field, row[6], rec.Code, rec.Body, err)
			}
		})
	}
}

// Queried-name provenance is transient: clones retain it but JSON does not.
func TestCase349PersonNameRequestProvenanceIsTransient(t *testing.T) {
	record, err := (&Server{Org: new(storage.OrgState)}).recordFromRawFields("Account", "001000000000101", map[string]json.RawMessage{"Name": json.RawMessage(`"Synthetic"`)})
	if err != nil {
		t.Fatal(err)
	}
	mark, ok := any(&record).(interface{ MarkDMLNameUnassigned() })
	if !ok {
		t.Fatal("queried-name provenance unavailable")
	}
	mark.MarkDMLNameUnassigned()
	marked, ok := any(record.Clone()).(interface{ DMLNameUnassigned() bool })
	if !ok || !marked.DMLNameUnassigned() {
		t.Fatal("queried-name provenance missing from clone")
	}
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "dmlNameUnassigned") {
		t.Fatalf("provenance serialized: %s", data)
	}
}
