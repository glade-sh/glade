package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestApexRestWildcardDispatchStripsEscapedServicePrefix(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(writeApexRestProject(t, map[string]string{
		"Echo.cls": `@RestResource(urlMapping='/echo/*')
global class Echo {
  @HttpGet global static String read() { return RestContext.request.requestURI; }
}`,
	}))
	for target, want := range map[string]string{
		"/services/%61pexrest/echo/value?mode=count":       `"/echo/value"`,
		"/%73ervices/%61pexrest/echo/a%2Fb%20c?mode=count": `"/echo/a%2Fb%20c"`,
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != want {
			t.Errorf("GET %s: HTTP %d, requestURI %s, want HTTP 200 and %s", target, rec.Code, got, want)
		}
	}
}

func TestApexRestWildcardRequestNativeConformance(t *testing.T) {
	const evidence = "internal/apextest/testdata/conformance/g2p_rest_wildcard/org.tsv"
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "g2p_rest_wildcard")
	raw, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if lines[0] != "case\tapi\tverb\tpath\tstatus\trequestURI\tresourcePath\tparams\tcount\tpersisted" {
		t.Fatal("unexpected native capture header")
	}
	for n := 50; n <= 68; n++ {
		version := strconv.Itoa(n) + ".0"
		t.Run(version, func(t *testing.T) {
			index := loadApexRestUpdateCountProject(t, filepath.Join(fixture, "project"), version)
			org := testOrg()
			handler := New(&org)
			handler.SetProjectIndex(index)
			seen := map[string]bool{}
			for i, line := range lines[1:] {
				row := strings.Split(line, "\t")
				if len(row) != 10 {
					t.Fatalf("invalid native row at line %d", i+2)
				}
				if row[1] != version {
					continue
				}
				if seen[row[0]] {
					t.Fatalf("duplicate native row %q", row[0])
				}
				seen[row[0]] = true
				t.Run(row[0], func(t *testing.T) {
					citation := fmt.Sprintf("NATIVE %s %s:%d HTTP %s %s", row[0], evidence, i+2, row[2], version)
					t.Log(citation)
					checkWildcardRequest(t, handler, row, citation)
				})
			}
			cases := []string{"echo-patch", "echo-get", "echo-post", "echo-put", "echo-delete", "plain", "root", "nested", "encoded-space", "encoded-slash", "repeated", "empty", "encoded", "malformed", "single"}
			if n != 62 && n != 67 && n != 68 {
				cases = append(cases, "count", "count-control")
			}
			for _, c := range cases {
				if !seen[c] {
					t.Errorf("missing %s capture", c)
				}
			}
		})
	}
}

func checkWildcardRequest(t *testing.T, handler http.Handler, row []string, citation string) {
	t.Helper()
	request := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(rec, req)
		return rec
	}
	const accounts = "/services/data/v68.0/sobjects/Account"
	var ids []string
	newAccount := func() string {
		t.Helper()
		rec := request(http.MethodPost, accounts, `{"Name":"Disposable status fixture"}`)
		var result struct{ ID string }
		if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &result) != nil || result.ID == "" {
			t.Fatalf("seed Account: HTTP %d %s", rec.Code, rec.Body)
		}
		ids = append(ids, result.ID)
		return result.ID
	}
	var body []byte
	switch row[0] {
	case "single":
		body, _ = json.Marshal(map[string]string{"id": newAccount()})
	case "count", "count-control":
		body, _ = json.Marshal([]any{newAccount(), nil, newAccount()})
	}
	rec := request(row[2], "/services/apexrest"+row[3], string(body))
	if strconv.Itoa(rec.Code) != row[4] {
		t.Fatalf("%s: HTTP %d, want %s: %s", citation, rec.Code, row[4], rec.Body)
	}
	if row[8] != "-" && strings.TrimSpace(rec.Body.String()) != row[8] {
		t.Errorf("%s: returned count %s, want %s", citation, rec.Body, row[8])
	}
	if row[9] != "-" {
		count := 0
		for _, id := range ids {
			rec := request(http.MethodGet, accounts+"/"+id+"?fields=Description", "")
			var account struct{ Description string }
			if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &account) != nil {
				t.Fatalf("read Account: HTTP %d %s", rec.Code, rec.Body)
			}
			if account.Description == "Updated" {
				count++
			}
		}
		if strconv.Itoa(count) != row[9] {
			t.Errorf("%s: persisted %d updates, want %s", citation, count, row[9])
		}
	}
	if row[5] == "-" {
		return
	}
	var fields struct {
		RequestURI   string            `json:"requestURI"`
		ResourcePath string            `json:"resourcePath"`
		Params       map[string]string `json:"params"`
	}
	if row[0] == "single" {
		fields.RequestURI = rec.Header().Get("X-Probe-URI")
		fields.ResourcePath = rec.Header().Get("X-Probe-Resource")
		fields.Params = map[string]string{"mode": rec.Header().Get("X-Probe-Mode")}
	} else if err := json.Unmarshal(rec.Body.Bytes(), &fields); err != nil {
		t.Fatalf("%s: decode response: %v: %s", citation, err, rec.Body)
	}
	var params map[string]string
	if err := json.Unmarshal([]byte(row[7]), &params); err != nil {
		t.Fatal(err)
	}
	if fields.RequestURI != row[5] || fields.ResourcePath != row[6] || !reflect.DeepEqual(fields.Params, params) {
		t.Errorf("%s: requestURI=%q resourcePath=%q params=%v, want %q %q %v", citation, fields.RequestURI, fields.ResourcePath, fields.Params, row[5], row[6], params)
	}
}

func TestApexRestWildcardMappingNativeConformance(t *testing.T) {
	const evidence = "internal/apextest/testdata/conformance/g2p_rest_mapping/org.tsv"
	path := filepath.Join("..", "apextest", "testdata", "conformance", "g2p_rest_mapping", "org.tsv")
	rows := readApexRestUpdateCountRows(t, path)
	if len(rows) != 19 {
		t.Fatalf("got %d deploy rows, want 19", len(rows))
	}
	for i, row := range rows {
		if row[0] != strconv.Itoa(i+50)+".0" || row[3] != "false" || !strings.Contains(row[4], "wildcard") {
			t.Fatalf("invalid deploy capture %v", row)
		}
		t.Run(row[0], func(t *testing.T) {
			t.Logf("NATIVE wildcard-mapping %s:%d %s %s", evidence, i+2, row[1], row[0])
			root := t.TempDir()
			path := filepath.Join(root, "Prefix.cls")
			writeServerTestFile(t, path, fmt.Sprintf("@RestResource(urlMapping='%s') global class Prefix { @HttpPatch global static void run() { RestContext.response.addHeader('X-Invoked', 'yes'); } }", row[2]))
			idx := typesys.Build(project.Project{Root: root, SourceAPIVersion: row[0], ApexFiles: []string{path}}, schema.Schema{})
			org := testOrg()
			handler := New(&org)
			handler.SetProjectIndex(idx)
			rec := httptest.NewRecorder()
			target := "/services/apexrest" + strings.TrimSuffix(row[2], "*") + "x?mode=count"
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, target, nil))
			if rec.Header().Get("X-Invoked") != "" || !strings.Contains(rec.Body.String(), "No local @RestResource route matched") {
				t.Errorf("invalid mapping dispatched: HTTP %d, X-Invoked=%q, body=%s", rec.Code, rec.Header().Get("X-Invoked"), rec.Body)
			}
			result := sema.Analyze(idx)
			for _, d := range result.Diagnostics {
				if d.Code == "GLADESEMA033" && d.Message == row[4] {
					return
				}
			}
			t.Fatalf("expected native diagnostic %q, got %v", row[4], result.Diagnostics)
		})
	}
}
