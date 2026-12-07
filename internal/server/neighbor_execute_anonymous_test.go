package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const neighborExactContactAlias = `
Account parent = new Account(Name='Alias parent');
insert parent;
insert new Contact(LastName='Alias child', AccountId=parent.Id, LeadSource='Web');
List<Account> found = [SELECT Id, (SELECT Id, toLabel(LeadSource) AccountId FROM Contacts)
                       FROM Account WHERE Id=:parent.Id WITH USER_MODE];`

func TestNeighborToolingExecuteAnonymousNativeRouting(t *testing.T) {
	org := testOrg()
	storage.EnsureStandardObject(&org, "Contact")
	handler := New(&org)
	for _, version := range []string{"60.0", "61.0", "62.0"} {
		t.Run("GET/"+version, func(t *testing.T) {
			path := "/services/data/v" + version + "/tooling/executeAnonymous"
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			var result toolingExecuteAnonymousSOAPResult
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || result.Compiled || result.Success || result.Line != 1 ||
				result.Column != 1 || stringValue(result.CompileProblem) != "Unexpected token '<EOF>'." {
				t.Errorf("empty GET status = %d, body = %s", rec.Code, rec.Body.String())
			}

			query := url.Values{"anonymousBody": {"System.assert(false, 'probe executed');"}}
			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path+"?"+query.Encode(), nil))
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "probe executed") {
				t.Errorf("unrelated GET status = %d, body = %s", rec.Code, rec.Body.String())
			}
		})
	}
	for _, version := range []string{"67.0", "68.0"} {
		t.Run("POST/"+version, func(t *testing.T) {
			path := "/services/data/v" + version + "/tooling/executeAnonymous"
			body, err := json.Marshal(map[string]string{"anonymousBody": neighborExactContactAlias})
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assertSalesforceError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED",
				"HTTP Method 'POST' not allowed. Allowed are HEAD,GET")
			if got := rec.Header().Get("Allow"); got != "HEAD,GET" {
				t.Errorf("Allow = %q, want HEAD,GET", got)
			}
		})
	}
	if len(org.Objects["Account"].Records) != 0 || len(org.Objects["Contact"].Records) != 0 {
		t.Fatal("failed anonymous requests committed records")
	}
}

func TestNeighborToolingExecuteAnonymousValidatesChildAliasQuery(t *testing.T) {
	org := testOrg()
	storage.EnsureStandardObject(&org, "Contact")
	handler := New(&org)
	const source = `
try {
    List<Account> rows = [SELECT Id, (SELECT Id, toLabel(LeadSource) AccountId FROM Contacts)
                          FROM Account WHERE Id = 'bad' WITH USER_MODE];
    System.assert(false, 'Expected a QueryException');
} catch (QueryException e) {
    System.assertEquals('invalid ID field: bad', e.getMessage());
}`
	query := url.Values{"anonymousBody": {source}}
	path := "/services/data/v68.0/tooling/executeAnonymous?" + query.Encode()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	var result toolingExecuteAnonymousSOAPResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusOK ||
		!result.Compiled || !result.Success {
		t.Fatalf("Tooling status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
