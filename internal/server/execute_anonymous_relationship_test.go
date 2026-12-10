package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestExecuteAnonymousMultiHopCustomLookupNativeResponse(t *testing.T) {
	const fixture = "../../testdata/conformance/multi_hop_custom_lookup"
	table, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer table.Close()
	reader := csv.NewReader(table)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	replayed := map[string]bool{}
	for _, row := range rows[1:] {
		api, entry := row[0], row[1]
		if entry != "anonymous" {
			continue
		}
		if replayed[api] {
			t.Fatalf("duplicate anonymous row for API %s", api)
		}
		replayed[api] = true
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
				t.Fatal(err)
			}
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			index := typesys.Build(p, s)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			org, err := apextest.OrgFromIndexWithConfiguredPermissions(index)
			if err != nil {
				t.Fatal(err)
			}
			handler := New(&org)
			handler.SetProjectIndex(index)

			for _, query := range []struct {
				file string
				want string
			}{
				{"misspelled.apex", row[5]},
				{"missing-first-hop.apex", row[6]},
			} {
				t.Run(query.file, func(t *testing.T) {
					source, err := os.ReadFile(filepath.Join(fixture, query.file))
					if err != nil {
						t.Fatal(err)
					}
					t.Run("Tooling", func(t *testing.T) {
						params := url.Values{"anonymousBody": {string(source)}}
						request := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+params.Encode(), nil)
						response := httptest.NewRecorder()
						handler.ServeHTTP(response, request)
						var got toolingExecuteAnonymousSOAPResult
						if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
							t.Fatalf("Tooling HTTP %d: %v, body=%s", response.Code, err, response.Body)
						}
						if response.Code != http.StatusOK || !got.Compiled || got.Success || got.CompileProblem != nil || stringValue(got.ExceptionMessage) != query.want {
							t.Fatalf("Tooling HTTP %d, body=%s, want exceptionMessage %q", response.Code, response.Body, query.want)
						}
					})
					t.Run("SOAP", func(t *testing.T) {
						path := strings.Replace(soapApexTestPath, "65.0", api, 1)
						body := soapEnvelope(`<executeAnonymous xmlns="http://soap.sforce.com/2006/08/apex"><apexcode>` + html.EscapeString(string(source)) + `</apexcode></executeAnonymous>`)
						request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
						response := httptest.NewRecorder()
						handler.ServeHTTP(response, request)
						got := decodeSOAPResult(t, response.Body.String(), apexSOAPNamespace)
						if response.Code != http.StatusOK || got["compiled"] != "true" || got["success"] != "false" || got["compileProblem"] != "" || got["exceptionMessage"] != query.want {
							t.Fatalf("SOAP HTTP %d, result=%v, want exceptionMessage %q", response.Code, got, query.want)
						}
					})
				})
			}
		})
	}
	for major := 50; major <= 68; major++ {
		if api := fmt.Sprintf("%d.0", major); !replayed[api] {
			t.Errorf("missing native anonymous row for API %s", api)
		}
	}
}
