package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strconv"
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

// NATIVE testdata/conformance/tooling_anonymous_body/org.tsv, auth.*.absent,
// auth.*.empty, auth.*.valid, and auth.*.control, APIs 50.0–68.0.
// The first capture and the independent rerun each contribute two passes.
func TestToolingAnonymousBodyNativeGETConformance(t *testing.T) {
	const dir = "testdata/conformance/tooling_anonymous_body/"
	type capturedRequest struct {
		method string
		route  string
	}
	requests := map[string]capturedRequest{}
	for _, row := range readToolingAnonymousBodyTSV(t, dir+"cases.tsv", 6) {
		if strings.HasPrefix(row[0], "auth.") {
			requests[row[0]] = capturedRequest{method: row[2], route: row[3]}
		}
	}
	seen := map[string]int{}
	org := testOrg()
	handler := New(&org)
	for _, row := range readToolingAnonymousBodyTSV(t, dir+"org.tsv", 8) {
		request, ok := requests[row[0]]
		if !ok || request.method != http.MethodGet {
			continue
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			seen[row[0]]++
			if row[1] != strconv.Itoa(seen[row[0]]) {
				t.Fatalf("capture repeat = %q, want %d", row[1], seen[row[0]])
			}
			req := httptest.NewRequest(request.method, request.route, nil)
			req.Header.Set("Accept", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if strconv.Itoa(rec.Code) != row[3] || rec.Header().Get("Content-Type") != row[4] || rec.Header().Get("Allow") != "" || row[5] != "\\N" {
				t.Errorf("response status, Content-Type and Allow = %d, %q, %q, want %s, %q, %q",
					rec.Code, rec.Header().Get("Content-Type"), rec.Header().Get("Allow"), row[3], row[4], row[5])
			}
			var got, want any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(row[6]), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("response body = %s, want %s", rec.Body.String(), row[6])
			}
		})
	}
	for api := 50; api <= 68; api++ {
		for _, name := range []string{"absent", "empty", "valid", "control"} {
			key := fmt.Sprintf("auth.%d.%s", api, name)
			if seen[key] != 4 {
				t.Errorf("%s has %d capture rows, want 4", key, seen[key])
			}
		}
	}
	if len(seen) != 19*4 {
		t.Errorf("unique GET cases = %d, want %d", len(seen), 19*4)
	}
}

// NATIVE testdata/conformance/tooling_anonymous_body/org.tsv, auth.*.post,
// APIs 50.0–68.0. Verify the retained responses from both scratch orgs.
func TestToolingAnonymousBodyNativePOSTCapture(t *testing.T) {
	const path = "testdata/conformance/tooling_anonymous_body/org.tsv"
	want := []any{map[string]any{
		"errorCode": "METHOD_NOT_ALLOWED",
		"message":   "HTTP Method 'POST' not allowed. Allowed are HEAD,GET",
	}}
	seen := map[string]int{}
	for _, row := range readToolingAnonymousBodyTSV(t, path, 8) {
		if !strings.HasPrefix(row[0], "auth.") || !strings.HasSuffix(row[0], ".post") {
			continue
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			seen[row[0]]++
			if row[1] != strconv.Itoa(seen[row[0]]) {
				t.Fatalf("capture repeat = %q, want %d", row[1], seen[row[0]])
			}
			if row[3] != "405" || row[4] != "application/json;charset=UTF-8" || row[5] != "HEAD,GET" || row[7] != "HTTP_ERROR" {
				t.Errorf("captured status, Content-Type, Allow, outcome = %s, %q, %q, %q",
					row[3], row[4], row[5], row[7])
			}
			var got any
			if err := json.Unmarshal([]byte(row[6]), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("captured response body = %s, want %v", row[6], want)
			}
		})
	}
	for api := 50; api <= 68; api++ {
		key := fmt.Sprintf("auth.%d.post", api)
		if seen[key] != 4 {
			t.Errorf("%s has %d capture rows, want 4", key, seen[key])
		}
	}
	if len(seen) != 19 {
		t.Errorf("unique POST cases = %d, want 19", len(seen))
	}
}

func readToolingAnonymousBodyTSV(t *testing.T, path string, fields int) [][]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	rows := make([][]string, 0, len(lines)-1)
	for i, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != fields {
			t.Fatalf("%s:%d has %d columns, want %d", path, i+2, len(row), fields)
		}
		rows = append(rows, row)
	}
	return rows
}
