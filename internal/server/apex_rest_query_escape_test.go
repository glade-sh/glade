package server

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestApexRestWildcardQueryEscapesNativeConformance(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "g2p_rest_wildcard")
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if lines[0] != "case\tapi\tverb\tpath\tstatus\trequestURI\tresourcePath\tparams\tcount\tpersisted" {
		t.Fatal("unexpected native capture header")
	}
	for major := 50; major <= 68; major++ {
		version := fmt.Sprintf("%d.0", major)
		t.Run(version, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			t.Cleanup(func() { handler.Close() })
			handler.SetProjectIndex(loadApexRestUpdateCountProject(t, filepath.Join(fixture, "project"), version))
			seen := map[string]bool{}
			for i, line := range lines[1:] {
				row := strings.Split(line, "\t")
				if len(row) != 10 {
					t.Fatalf("invalid native row at line %d", i+2)
				}
				if row[1] != version || (row[0] != "malformed" && row[0] != "encoded") {
					continue
				}
				if seen[row[0]] {
					t.Fatalf("duplicate native %s row", row[0])
				}
				seen[row[0]] = true
				t.Run(row[0], func(t *testing.T) {
					t.Logf("NATIVE internal/apextest/testdata/conformance/g2p_rest_wildcard/org.tsv:%d", i+2)
					rec := httptest.NewRecorder()
					req := httptest.NewRequest(row[2], "/services/apexrest"+row[3], nil)
					req.Header.Set("Content-Type", "application/json")
					handler.ServeHTTP(rec, req)
					if strconv.Itoa(rec.Code) != row[4] {
						t.Fatalf("HTTP %d, want %s: %s", rec.Code, row[4], rec.Body)
					}
					if row[0] == "encoded" {
						var got struct {
							RequestURI, ResourcePath string
							Params                   map[string]string
						}
						var want map[string]string
						if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
							t.Fatal(err)
						}
						if err := json.Unmarshal([]byte(row[7]), &want); err != nil {
							t.Fatal(err)
						}
						if got.RequestURI != row[5] || got.ResourcePath != row[6] || !maps.Equal(got.Params, want) {
							t.Errorf("decoded response = %+v, want %s, %s, %v", got, row[5], row[6], want)
						}
					}
				})
			}
			if !seen["malformed"] || !seen["encoded"] {
				t.Fatalf("incomplete native query escape observations: %v", seen)
			}
		})
	}
}

func TestApexRestExactMappingPreservesValidQueryParameters(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	handler.SetProjectIndex(writeApexRestProject(t, map[string]string{
		"Exact.cls": `@RestResource(urlMapping='/exact') global class Exact {
			@HttpGet global static String read() { return RestContext.request.params.get('ok'); }
		}`,
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/apexrest/exact?ok=yes&bad=%ZZ", nil))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `"yes"` {
		t.Fatalf("exact mapping returned HTTP %d: %s", rec.Code, rec.Body)
	}
}
