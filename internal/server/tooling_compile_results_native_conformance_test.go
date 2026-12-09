package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestToolingCompileResultsNativeConformance(t *testing.T) {
	file, err := os.Open("testdata/conformance/tooling-compile-results/org.tsv")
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
	if len(rows) != 23 || strings.Join(rows[0], ",") != "id,api,route,http_status" {
		t.Fatal("incomplete native matrix")
	}
	bodiesFile, err := os.Open("testdata/conformance/tooling-compile-results/bodies.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer bodiesFile.Close()
	bodiesReader := csv.NewReader(bodiesFile)
	bodiesReader.Comma = '\t'
	bodyRows, err := bodiesReader.ReadAll()
	if err != nil || len(bodyRows) != 7 {
		t.Fatalf("invalid body capture: %v", err)
	}
	if strings.Join(bodyRows[0], ",") != "id,api,http_status,body" {
		t.Fatal("invalid body capture header")
	}
	handlers := map[string]*Server{
		"tooling-compile_results":     newEmptyCompileResultsServer(t),
		"tooling-compile_results-lwc": newLWCOnlyCompileResultsServer(t),
	}
	bodies := map[string]string{}
	for _, row := range bodyRows[1:] {
		key := row[0] + "/" + row[1]
		if handlers[row[0]] == nil || (row[1] != "50.0" && row[1] != "67.0" && row[1] != "68.0") || bodies[key] != "" {
			t.Fatalf("invalid body row: %v", row)
		}
		if row[3] == "" || (row[1] == "68.0" && row[2] != "200") || (row[1] != "68.0" && row[2] != "404") {
			t.Fatalf("invalid body status: %v", row)
		}
		bodies[key] = row[3]
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		key := row[0] + "/" + row[1]
		if handlers[row[0]] == nil || row[2] != "tooling-rest" || seen[key] {
			t.Fatalf("invalid row %v", row)
		}
		seen[key] = true
		want, err := strconv.Atoi(row[3])
		if err != nil {
			t.Fatal(err)
		}
		t.Run(key, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/services/data/v"+row[1]+"/tooling/apexCompileResults", strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			handlers[row[0]].ServeHTTP(rec, req)
			if rec.Code != want {
				t.Fatalf("status %d, native %d: %s", rec.Code, want, rec.Body.String())
			}
			if body, ok := bodies[key]; ok {
				var got, native any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(body), &native); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, native) {
					t.Fatalf("body %s, native %s", rec.Body.String(), body)
				}
			}
		})
	}
	for family := range handlers {
		for _, api := range []string{"50.0", "67.0", "68.0"} {
			key := family + "/" + api
			if !seen[key] || bodies[key] == "" {
				t.Fatalf("missing native observation for %s", key)
			}
		}
	}
}

// These API 68 projects contain no Apex or schema metadata. The seed contains no
// project data, so each server can clone the seed for its own requests.
var emptyCompileResultsOrg struct {
	once sync.Once
	seed storage.OrgState
}

func newEmptyCompileResultsServer(t *testing.T) *Server {
	t.Helper()
	return newCompileResultsServer(t, t.TempDir())
}

func newCompileResultsServer(t *testing.T, root string) *Server {
	t.Helper()
	writeServerTestFile(t, root+"/sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	idx := typesys.Build(p, sch)
	emptyCompileResultsOrg.once.Do(func() {
		emptyCompileResultsOrg.seed = apextest.OrgFromIndex(idx)
	})
	org := emptyCompileResultsOrg.seed.Clone()
	org.InvalidateRuntimeGeneration()
	handler := NewWithSource(&org, source)
	handler.SetProjectIndex(idx)
	t.Cleanup(func() { handler.Close() })
	return handler
}

// These uncaptured request shapes and version retain the origin/main response.
func TestToolingCompileResultsUncapturedDifferential(t *testing.T) {
	cases := []struct{ method, path, body, contentType, message string }{
		{"POST", "/services/data/v68.0/tooling/apexCompileResults?other=1", `{}`, "application/json", "unknown tooling endpoint"},
		{"POST", "/services/data/v68.0/tooling/apexCompileResults?", `{}`, "application/json", "unknown tooling endpoint"},
		{"POST", "/services/data/v68.0/tooling/apexCompileResults/", `{}`, "application/json", "unknown tooling endpoint"},
		{"POST", "/services/data/v68.0//tooling/apexCompileResults", `{}`, "application/json", "unknown tooling endpoint"},
		{"POST", "/services/data/v68.0/tooling/apexCompile%52esults", `{}`, "application/json", "unknown tooling endpoint"},
		{"POST", "/services/data/v68.0/tooling/apexCompileResults", `{}`, "", "unknown tooling endpoint"},
		{"GET", "/services/data/v68.0/tooling/apexCompileResults", "", "application/json", "unknown tooling endpoint"},
		{"POST", "/services/data/v69.0/tooling/apexCompileResults", `{}`, "application/json", "The requested resource does not exist"},
	}
	handler := newEmptyCompileResultsServer(t)
	t.Run("invalid field", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/services/data/v68.0/tooling/apexCompileResults", strings.NewReader("{\"classes\":[]}"))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		var got []salesforceError
		want := []salesforceError{{ErrorCode: "INVALID_INPUT", Message: "Unrecognized field 'classes' found in request payload."}}
		if rec.Code != http.StatusBadRequest || json.Unmarshal(rec.Body.Bytes(), &got) != nil || !reflect.DeepEqual(got, want) || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("unrecognized compile request field: HTTP %d, %s", rec.Code, rec.Body)
		}
	})
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.contentType != "" {
			req.Header.Set("Content-Type", tc.contentType)
		}
		handler.ServeHTTP(rec, req)
		var errors []struct {
			Code    string `json:"errorCode"`
			Message string `json:"message"`
		}
		if rec.Code != http.StatusNotFound || json.Unmarshal(rec.Body.Bytes(), &errors) != nil || len(errors) != 1 || errors[0].Code != "NOT_FOUND" || errors[0].Message != tc.message || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
	recAccept := httptest.NewRecorder()
	reqAccept := httptest.NewRequest(http.MethodPost, "/services/data/v68.0/tooling/apexCompileResults", strings.NewReader("{}"))
	reqAccept.Header.Set("Content-Type", "application/json")
	reqAccept.Header.Set("Accept", "application/xml")
	handler.ServeHTTP(recAccept, reqAccept)
	var acceptErrors []struct {
		Code    string `json:"errorCode"`
		Message string `json:"message"`
	}
	if recAccept.Code != http.StatusNotFound || json.Unmarshal(recAccept.Body.Bytes(), &acceptErrors) != nil || len(acceptErrors) != 1 || acceptErrors[0].Code != "NOT_FOUND" || acceptErrors[0].Message != "unknown tooling endpoint" {
		t.Fatalf("uncaptured Accept: %d %s", recAccept.Code, recAccept.Body.String())
	}
	handler.Source.Project.LWCFiles = []string{"component.js"}
	req := httptest.NewRequest(http.MethodPost, "/services/data/v68.0/tooling/apexCompileResults", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var result any
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil || !reflect.DeepEqual(result, map[string]any{"status": "OK", "results": []any{}}) {
		t.Fatalf("non-Apex source: %d %s", rec.Code, rec.Body.String())
	}
	handler.Source.Project.LWCFiles = nil
	handler.Source.Components = []metadataComponent{{Type: "ApexClass", FullName: "Example"}}
	req = httptest.NewRequest(http.MethodPost, "/services/data/v68.0/tooling/apexCompileResults", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil || !reflect.DeepEqual(result, map[string]any{"status": "OK", "results": []any{}}) {
		t.Fatalf("populated project: %d %s", rec.Code, rec.Body.String())
	}
}

func TestEmptyCompileRequestWhitespace(t *testing.T) {
	h := newEmptyCompileResultsServer(t)
	for _, body := range []string{"{}\n", " \t{ \n }\r\n"} {
		rec := neighborHTTPRequest(h, http.MethodPost, "/services/data/v68.0/tooling/apexCompileResults", "application/json", body)
		var result struct {
			Status  string
			Results []any
		}
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil || result.Status != "OK" || result.Results == nil || len(result.Results) != 0 {
			t.Errorf("body %q: status %d", body, rec.Code)
		}
	}
}

func newLWCOnlyCompileResultsServer(t *testing.T) *Server {
	t.Helper()
	root := t.TempDir()
	writeServerTestFile(t, root+"/force-app/main/default/lwc/probe/probe.js", "import { LightningElement } from 'lwc'; export default class Probe extends LightningElement {}")
	h := newCompileResultsServer(t, root)
	if len(h.Source.Project.LWCFiles) == 0 {
		t.Fatal("expected an LWC in the project inventory")
	}
	return h
}
