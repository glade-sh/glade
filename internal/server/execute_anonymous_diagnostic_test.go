package server

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestExecuteAnonymousNativeDiagnosticPositions(t *testing.T) {
	// The API 68.0 anonymous rows in each fixture directory's org.tsv
	// supply the expected compiler result for both local transports.
	const bindsDir = "query-with-binds-overload-diagnostic/anonymous-bind-map-positions"
	const iterableDir = "iterable-instanceof-diagnostic/anonymous-subtype-positions"
	const transientDir = "iterable-instanceof-diagnostic/anonymous-transient-subtype"
	const bindsProblem = "Method does not exist or incorrect signature: void queryWithBinds(String, Map<String,Object>) from the type Database"
	fixtures := filepath.Join("..", "sema", "testdata", "conformance")
	support, err := os.ReadFile(filepath.Join(fixtures, iterableDir, "NeighborTypes.cls"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	classPath := filepath.Join(root, "NeighborTypes.cls")
	writeServerTestFile(t, classPath, string(support))
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{classPath}}, schema.Schema{})
	if index.HasErrors() {
		t.Fatalf("index NeighborTypes: %v", index.Diagnostics)
	}
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(index)

	for _, tc := range []struct {
		fixture string
		problem string
		line    int
		column  int
	}{
		{bindsDir + "/048-pairs.apex", bindsProblem, 1, 31},
		{bindsDir + "/048-variable.apex", bindsProblem, 1, 49},
		{iterableDir + "/043-indirect.apex", "Operation instanceof is always true since an instance of List<NeighborTypes.Leaf> is always an instance of System.Iterable<NeighborTypes.Base>", 1, 84},
		{iterableDir + "/043-interface.apex", "Operation instanceof is always true since an instance of List<NeighborTypes.Impl> is always an instance of System.Iterable<NeighborTypes.Contract>", 1, 84},
		{transientDir + "/042.apex", "Operation instanceof is always true since an instance of List<ProbeChild> is always an instance of System.Iterable<ProbeBase>", 4, 18},
	} {
		t.Run(filepath.Base(tc.fixture), func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(fixtures, tc.fixture))
			if err != nil {
				t.Fatal(err)
			}
			query := url.Values{"anonymousBody": {string(source)}}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v68.0/tooling/executeAnonymous?"+query.Encode(), nil))
			var got struct {
				Compiled       bool   `json:"compiled"`
				Success        bool   `json:"success"`
				CompileProblem string `json:"compileProblem"`
				Line           int    `json:"line"`
				Column         int    `json:"column"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || got.Compiled || got.Success || got.CompileProblem != tc.problem || got.Line != tc.line || got.Column != tc.column {
				t.Errorf("Tooling: want compile failure at %d:%d, status=%d body=%s err=%v", tc.line, tc.column, rec.Code, rec.Body.String(), err)
			}

			body := soapEnvelope(`<apex:executeAnonymous><apex:String>` + html.EscapeString(string(source)) + `</apex:String></apex:executeAnonymous>`)
			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, strings.Replace(soapApexTestPath, "65.0", "68.0", 1), strings.NewReader(body)))
			soap := decodeSOAPResult(t, rec.Body.String())
			if rec.Code != http.StatusOK || soap["compiled"] != "false" || soap["success"] != "false" || soap["compileProblem"] != tc.problem || soap["line"] != strconv.Itoa(tc.line) || soap["column"] != strconv.Itoa(tc.column) {
				t.Errorf("SOAP: want compile failure at %d:%d, status=%d result=%v", tc.line, tc.column, rec.Code, soap)
			}
		})
	}
}
