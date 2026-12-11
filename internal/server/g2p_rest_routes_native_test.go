package server

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const g2pRESTOracle = "internal/apextest/testdata/conformance/g2p_rest_routes/org.tsv"
const g2pPageQuery = "SELECT Id, Name FROM Account WHERE Name LIKE 'G2P015 REST %' ORDER BY Name"

// Each request must have one observation at each API. Include the continuation
// destination in the key so a repeated same-version row cannot replace a cross-version row.
func checkG2PRESTCoverage(t *testing.T, rows [][]string) {
	t.Helper()
	expected := make(map[[4]string]bool)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		add := func(behavior, method, route string) {
			expected[[4]string{api, behavior, method, route}] = true
		}
		for object, field := range map[string]string{"Lead": "LastName", "Task": "Subject"} {
			add("present", "GET", "sobjects/"+object+"/{id}?fields=Id,"+field)
			add("missing", "GET", "sobjects/"+object+"/{missing}")
		}
		add("missing", "GET", "sobjects/Account/{missing}")
		add("deleted", "GET", "sobjects/Account/{deleted}")
		add("malformed", "GET", "query/{malformed}")
		for _, source := range []string{"query", "queryAll"} {
			add("open-"+source, "GET", source)
			add("no-query", "HEAD", source)
			add("bad-query", "HEAD", source+"?q=SELECT")
			add("bad-locator", "HEAD", source+"/bogus")
			for _, method := range []string{"HEAD", "OPTIONS", "POST", "PUT", "PATCH", "DELETE"} {
				add("collection", method, source)
				add("locator", method, source+"/{locator}")
			}
			newer, older := major+1, major-1
			if major == 68 {
				newer = 50
			}
			if major == 50 {
				older = 68
			}
			for direction, target := range map[string]int{"same": major, "newer": newer, "older": older} {
				add(source+"-"+direction, "GET", fmt.Sprintf("/services/data/v%d.0/query/{locator}", target))
			}
		}
	}
	for i, row := range rows {
		key := [4]string{row[1], row[2], row[3], row[4]}
		if !expected[key] {
			t.Fatalf("%s:%d duplicate or unexpected request %v", g2pRESTOracle, i+2, key)
		}
		delete(expected, key)
	}
	for key := range expected {
		t.Fatalf("%s is missing %v", g2pRESTOracle, key)
	}
}

func TestG2PRESTRoutesNative(t *testing.T) {
	file, err := os.Open("../../" + g2pRESTOracle)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	header := []string{"ledger", "api", "case", "method", "route", "status", "allow", "body"}
	if len(rows) == 0 || !reflect.DeepEqual(rows[0], header) {
		t.Fatalf("%s is missing its expected header", g2pRESTOracle)
	}
	checkG2PRESTCoverage(t, rows[1:])

	org := testOrg()
	var replacements []string
	for i := 0; i <= 200; i++ {
		id := fmt.Sprintf("001%012d", i+10)
		addAccountForTest(&org, storage.ID(id), fmt.Sprintf("G2P015 REST %03d", i))
		replacements = append(replacements, id, fmt.Sprintf("@account%03d", i))
	}
	recordIDs := map[string]string{"Lead": "00Q000000000070", "Task": "00T000000000070"}
	for object, id := range recordIDs {
		field := map[string]string{"Lead": "LastName", "Task": "Subject"}[object]
		storage.EnsureStandardObject(&org, object)
		org.Objects[object].Records[storage.ID(id)] = storage.Record{ID: storage.ID(id), Object: object, Fields: map[string]storage.Value{field: storage.StringValue("G2P015 REST " + object)}}
		replacements = append(replacements, id, "@"+strings.ToLower(object))
	}
	const deletedID = storage.ID("001000000000900")
	addAccountForTest(&org, deletedID, "G2P015 unavailable")
	accounts := org.Objects["Account"]
	deleted := accounts.Records[deletedID]
	deleted.System.IsDeleted = true
	accounts.PutRecord(deletedID, deleted)
	org.Objects["Account"] = accounts
	scrubIDs := strings.NewReplacer(replacements...)
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	for index, row := range rows[1:] {
		api, behavior, method, route := row[1], row[2], row[3], row[4]
		citation := fmt.Sprintf("NATIVE %s %s:%d %s %s", behavior, g2pRESTOracle, index+2, method+" "+route, api)
		t.Run(citation, func(t *testing.T) {
			base := "/services/data/v" + api + "/"
			query := "?q=" + url.QueryEscape(g2pPageQuery)
			request := func(verb, pathname string, batch bool) *httptest.ResponseRecorder {
				req := httptest.NewRequest(verb, pathname, nil)
				req.Header.Set("Content-Type", "application/json")
				if batch {
					req.Header.Set("Sforce-Query-Options", "batchSize=200")
				}
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				return rec
			}
			newCursor := func(source string) string {
				t.Helper()
				rec := request(http.MethodGet, base+source+query, true)
				var page struct{ NextRecordsURL string }
				if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &page) != nil || page.NextRecordsURL == "" {
					t.Fatalf("cursor opener on %s returned %d without a continuation", source, rec.Code)
				}
				return path.Base(page.NextRecordsURL)
			}
			var rec *httptest.ResponseRecorder
			switch {
			case behavior == "present" || behavior == "missing" || behavior == "deleted":
				object := strings.Split(route, "/")[1]
				missing := map[string]string{"Account": "001000000000001", "Lead": "00Q000000000001", "Task": "00T000000000001"}
				resolved := strings.NewReplacer("{id}", recordIDs[object], "{missing}", missing[object], "{deleted}", string(deletedID)).Replace(route)
				rec = request(method, base+resolved, false)
			case behavior == "no-query" || behavior == "bad-query" || behavior == "bad-locator":
				rec = request(method, base+route, false)
			case behavior == "collection":
				rec = request(method, base+route+query, false)
			case behavior == "locator":
				source, _, _ := strings.Cut(route, "/")
				rec = request(method, base+source+"/"+newCursor(source), false)
			case behavior == "malformed":
				rec = request(method, base+"query/bogus", false)
			case strings.HasPrefix(behavior, "open-"):
				rec = request(method, base+route+query, true)
			default:
				source, _, _ := strings.Cut(behavior, "-")
				rec = request(method, strings.Replace(route, "{locator}", newCursor(source), 1), false)
			}

			var got, want any
			raw := scrubIDs.Replace(rec.Body.String())
			if strings.TrimSpace(raw) != "" {
				if err := json.Unmarshal([]byte(raw), &got); err != nil {
					t.Fatalf("invalid response JSON: %v", err)
				}
			}
			if err := json.Unmarshal([]byte(row[7]), &want); err != nil {
				t.Fatal(err)
			}
			if want == nil && rec.Body.Len() != 0 {
				t.Fatalf("native returned an empty body, got %q", rec.Body.String())
			}
			if strings.HasPrefix(behavior, "open-") && rec.Code == 200 {
				page := got.(map[string]any)
				records, ok := page["records"].([]any)
				if !ok {
					t.Fatal("missing records array")
				}
				encoded, err := json.Marshal(records)
				if err != nil {
					t.Fatal(err)
				}
				page["records"] = map[string]any{"count": float64(len(records)), "sha256": fmt.Sprintf("%x", sha256.Sum256(encoded))}
				if next, ok := page["nextRecordsUrl"].(string); ok {
					page["nextRecordsUrl"] = path.Dir(next) + "/@locator"
				}
			}
			if fmt.Sprint(rec.Code) != row[5] || rec.Header().Get("Allow") != row[6] || !reflect.DeepEqual(got, want) {
				t.Fatalf("HTTP %d Allow %q body %#v; native %s Allow %q body %#v", rec.Code, rec.Header().Get("Allow"), got, row[5], row[6], want)
			}
		})
	}
}

func TestToolingUserRecordAccessCursorFaultNativeConformance(t *testing.T) {
	const dir = "internal/apextest/testdata/conformance/g2p_ura_mode_controls/"
	org := testOrg()
	storage.EnsureStandardObject(&org, "UserRecordAccess")
	handler := New(&org)
	// The incident number varies per invocation. The fault type and both codes are stable.
	want := regexp.MustCompile(`^System\.UnexpectedException: Salesforce System Error: [0-9]+-[0-9]+ \(-1004578378\) \(-1004578378\)$`)
	expected := make(map[string]bool)
	sources := make(map[string]string)
	for _, name := range []string{"cursor", "cursor-with-binds"} {
		sources[name] = readToolingNativeFixture(t, dir+name+".apex")
		for major := 50; major <= 68; major++ {
			expected[fmt.Sprintf("%s/%d.0", name, major)] = true
		}
	}
	for i, line := range strings.Split(strings.TrimSpace(readToolingNativeFixture(t, dir+"org.tsv")), "\n")[1:] {
		row := strings.Split(line, "\t")
		api, name := row[0], row[2]
		script, ok := sources[name]
		if !ok {
			continue
		}
		key := name + "/" + api
		if !expected[key] || row[1] != "anonymous" || row[3] != "uncaught" || !want.MatchString(row[4]) {
			t.Fatalf("unexpected cursor observation at %sorg.tsv:%d", dir, i+2)
		}
		delete(expected, key)
		t.Run(key, func(t *testing.T) {
			t.Logf("NATIVE %s fault %sorg.tsv:%d Tooling GET %s", name, dir, i+2, api)
			result := replayToolingNativeGET(t, handler, api, script)
			if got := stringValue(result.ExceptionMessage); !result.Compiled || result.Success || !want.MatchString(got) {
				t.Fatalf("compiled=%t success=%t exception=%q", result.Compiled, result.Success, got)
			}
		})
	}
	if len(expected) != 0 {
		t.Fatalf("missing %d native cursor rows", len(expected))
	}
}

func TestToolingComputedPaymentNativeConformance(t *testing.T) {
	const path = "internal/apextest/testdata/conformance/g2p_payment_anon/org.tsv"
	file, err := os.Open("../../" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+28*19 {
		t.Fatalf("expected 28 payment probes per API: %d rows, %v", len(rows), err)
	}
	org := testOrg()
	org.Features = []string{"OrderManagement", "PaymentPlatform"}
	handler := New(&org)
	for i, row := range rows[1:] {
		t.Run(row[1]+"/"+row[0], func(t *testing.T) {
			t.Logf("NATIVE %s %s:%d Tooling GET %s", row[0], path, i+2, row[1])
			result := replayToolingNativeGET(t, handler, row[1], row[6])
			outcome := "Pass"
			if !result.Compiled {
				outcome = stringValue(result.CompileProblem)
			} else if !result.Success {
				outcome = stringValue(result.ExceptionMessage)
			}
			if result.Compiled != (row[3] == "true") || result.Success != (row[4] == "true") || outcome != row[5] {
				t.Fatalf("compiled=%t success=%t outcome=%q, native %v", result.Compiled, result.Success, outcome, row[3:6])
			}
		})
	}
}

func TestToolingInactivePrincipalNativeConformance(t *testing.T) {
	const dir = "internal/apextest/testdata/conformance/g2p_ura_principal_controls/"
	org := testOrg()
	handler := seedToolingPrincipalServer(t, dir, &org)
	observe := readToolingNativeFixture(t, dir+"observe.apex") + "\nSystem.assert(false, 'ORIOLE|' + String.join(parts, '|'));"
	remove := readToolingNativeFixture(t, dir+"delete-user.apex")
	for i, line := range strings.Split(strings.TrimSpace(readToolingNativeFixture(t, dir+"org.tsv")), "\n")[1:] {
		row := strings.Split(line, "\t")
		source := observe
		switch row[1] {
		case "anonymous":
		case "delete-control":
			source = remove
		default:
			continue
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			t.Logf("NATIVE %s %sorg.tsv:%d Tooling GET %s", row[2], dir, i+2, row[0])
			result := replayToolingNativeGET(t, handler, row[0], source)
			want := "Assertion Failed: ORIOLE|" + row[4]
			if got := stringValue(result.ExceptionMessage); !result.Compiled || result.Success || !strings.HasSuffix(got, want) {
				t.Fatalf("compiled=%t success=%t outcome=%q, native %q", result.Compiled, result.Success, got, want)
			}
		})
	}
}

func TestToolingInactivePrincipalAndDeleteNativeConformance(t *testing.T) {
	const dir = "internal/apextest/testdata/conformance/g2p_ura_principals/"
	org := testOrg()
	storage.EnsureStandardObject(&org, "Case")
	caseObject := org.Objects["Case"]
	caseObject.Definition.SharingModel = "Private"
	caseObject.Definition.ExternalSharingModel = "Private"
	org.Objects["Case"] = caseObject
	handler := seedToolingPrincipalServer(t, dir, &org)
	sources := map[string]string{
		"inactive":         readToolingNativeFixture(t, dir+"inactive.anonymous.apex"),
		"delete-user":      readToolingNativeFixture(t, dir+"reject-delete.apex"),
		"delete-overloads": readToolingNativeFixture(t, dir+"delete-controls.apex"),
	}
	count := 0
	for i, line := range strings.Split(strings.TrimSpace(readToolingNativeFixture(t, dir+"org.tsv")), "\n")[1:] {
		row := strings.Split(line, "\t")
		if row[1] != "anonymous" {
			continue
		}
		api, name := row[0], row[2]
		script, ok := sources[name]
		if !ok {
			t.Fatalf("unknown anonymous observation at %sorg.tsv:%d", dir, i+2)
		}
		count++
		t.Run(api+"/"+name, func(t *testing.T) {
			t.Logf("NATIVE %s %sorg.tsv:%d Tooling GET %s", name, dir, i+2, api)
			result := replayToolingNativeGET(t, handler, api, script)
			want := "Assertion Failed: G2URA " + row[4]
			if got := stringValue(result.ExceptionMessage); result.Compiled != (row[3] == "true") || result.Success || !strings.HasSuffix(got, want) {
				t.Fatalf("compiled=%t success=%t outcome=%q, native %q", result.Compiled, result.Success, got, want)
			}
		})
	}
	if count != 19*len(sources) {
		t.Fatalf("replayed %d native observations, want %d", count, 19*len(sources))
	}
}

func seedToolingPrincipalServer(t *testing.T, dir string, org *storage.OrgState) *Server {
	t.Helper()
	storage.EnsureStandardObject(org, "UserRecordAccess")
	storage.EnsureDeterministicPlatformData(org)
	handler := New(org)
	for _, seed := range []string{"seed-user.apex", "seed-record.apex"} {
		result := replayToolingNativeGET(t, handler, "68.0", readToolingNativeFixture(t, dir+seed))
		if !result.Success {
			t.Fatalf("%s: %+v", seed, result)
		}
	}
	return handler
}

func readToolingNativeFixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile("../../" + path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func replayToolingNativeGET(t *testing.T, handler *Server, api, source string) toolingExecuteAnonymousSOAPResult {
	t.Helper()
	rec := httptest.NewRecorder()
	target := "/services/data/v" + api + "/tooling/executeAnonymous?anonymousBody=" + url.QueryEscape(source)
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	var result toolingExecuteAnonymousSOAPResult
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
	}
	return result
}
