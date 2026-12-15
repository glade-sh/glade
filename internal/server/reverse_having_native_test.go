package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func TestReverseQualifiedHavingNativeConformance(t *testing.T) {
	const dir = "../soql/testdata/reverse_having_qualification"
	rows := validationRows(t, dir, "org.tsv", "api\troute\tquery\terror_code\tmessage_json")
	if len(rows) != 1 {
		t.Fatalf("got %d reverse-qualification receipts", len(rows))
	}
	row := rows[0]
	seed, err := os.ReadFile(dir + "/seed.apex")
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	for _, object := range []string{"Account", "Contact"} {
		storage.EnsureStandardObject(&org, object)
	}
	server := New(&org)
	t.Cleanup(func() { server.Close() })
	base := "/services/data/v" + row[0]
	anon := func(body string) map[string]any {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, base+"/tooling/executeAnonymous?"+url.Values{"anonymousBody": {body}}.Encode(), nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		var payload map[string]any
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &payload) != nil {
			t.Fatalf("anonymous HTTP %d", rec.Code)
		}
		return payload
	}
	if result := anon(string(seed)); result["success"] != true {
		t.Fatalf("seed failed: %v", result)
	}
	var want string
	if err := json.Unmarshal([]byte(row[4]), &want); err != nil {
		t.Fatal(err)
	}
	query := row[2]
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base+"/query?"+url.Values{"q": {query}}.Encode(), nil))
	var errors []salesforceError
	if rec.Code != 400 || json.Unmarshal(rec.Body.Bytes(), &errors) != nil || len(errors) != 1 || errors[0].ErrorCode != row[3] || errors[0].Message != want {
		t.Errorf("reverse REST: HTTP %d, %s", rec.Code, rec.Body)
	}
	relationship := "Didn't understand relationship 'Account' in field path"
	for name, body := range map[string]string{"inline": "System.debug([" + query + "]);", "dynamic": "System.debug(Database.query('" + query + "'));"} {
		result := anon(body)
		if result["success"] != false || !strings.Contains(fmt.Sprint(result["compileProblem"])+fmt.Sprint(result["exceptionMessage"]), relationship) {
			t.Errorf("reverse %s: %v", name, result)
		}
	}
	if _, err := soql.ParseAndExecute(*server.Org, query); err == nil || !strings.Contains(err.Error(), relationship) {
		t.Errorf("db query: %v", err)
	}
	for _, group := range []string{"Account.Account.Industry", "Contact.Account.Industry"} {
		query := "SELECT " + group + ", COUNT(Id) FROM Contact Account GROUP BY " + group + " HAVING Account.Industry != null"
		result, err := soql.ParseAndExecute(*server.Org, query)
		if err != nil || result.Rows != 1 {
			t.Errorf("%s: got %d groups, err=%v", group, result.Rows, err)
			continue
		}
		record := result.Records[0]
		industry := false
		for name, value := range record.Fields {
			if strings.HasSuffix(name, "Industry") && value.String == "Technology" {
				industry = true
			}
		}
		if !industry || record.Fields["expr0"].Integer != 1 {
			t.Errorf("%s: expected Technology and count 1, got %v", group, record.Fields)
		}
	}
}
