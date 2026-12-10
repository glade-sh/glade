package gladecli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

func TestAbstractOverrideExceptionTransportNativeConformance(t *testing.T) {
	const dir = "../apextest/testdata/conformance/abstract-override-redeclaration-version"
	rows := readSemaNativeTSV(t, dir, "exception-transport.tsv")
	if len(rows) != 39 || strings.Join(rows[0], "\t") != "cluster\tapi\tfixture\tnative_exceptionMessage\tglade_exec_diagnostic\tglade_fatal_log_payload\tsf_stdout_sha256" {
		t.Fatal("expected a native exception transport table with 38 observations")
	}
	type key struct{ api, fixture string }
	type observation struct{ exception, rawFatal string }
	native := map[key]observation{}
	for _, row := range rows[1:] {
		k := key{row[1], row[2]}
		if _, exists := native[k]; exists || row[3] == "" || row[4] != row[3] || row[5] == "" {
			t.Fatalf("invalid capture for %+v", k)
		}
		native[k] = observation{row[3], row[5]}
	}
	cases := readSemaNativeTSV(t, dir, "cases.tsv")
	if len(cases) != 3 || cases[1][0] == cases[2][0] {
		t.Fatal("expected two abstract override probes")
	}
	org := storage.NewOrgState()
	handler := server.New(&org)
	t.Cleanup(func() { handler.Close() })
	for _, probe := range cases[1:] {
		body, err := os.ReadFile(filepath.Join(dir, probe[2]))
		if err != nil {
			t.Fatal(err)
		}
		for version := 50; version <= 68; version++ {
			api := fmt.Sprintf("%d.0", version)
			t.Run(probe[0]+"/"+api, func(t *testing.T) {
				want, ok := native[key{api, probe[0]}]
				if !ok {
					t.Fatal("missing native capture")
				}
				t.Run("tooling-get", func(t *testing.T) {
					query := url.Values{"anonymousBody": {string(body)}}
					path := "/services/data/v" + api + "/tooling/executeAnonymous?" + query.Encode()
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
					if rec.Code != http.StatusOK {
						t.Fatalf("HTTP status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
					}
					var result struct {
						Compiled         bool
						Success          bool
						CompileProblem   *string
						ExceptionMessage string
					}
					if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
						t.Fatal(err)
					}
					if !result.Compiled || result.Success || result.CompileProblem != nil || result.ExceptionMessage != want.exception {
						t.Errorf("Tooling response = %s, want compiled failure with exception %q", rec.Body, want.exception)
					}
				})
				root := t.TempDir()
				writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
				path := filepath.Join(root, "anonymous.log")
				var stdout, stderr bytes.Buffer
				if code := Run(t.Context(), []string{"exec", "--project", root, "--json", "--debug-log", path, string(body)}, &stdout, &stderr); code != 1 {
					t.Fatalf("exec exit %d, want 1: %s", code, &stderr)
				}
				result := requireCommandJSON(t, stdout.Bytes(), "exec", 1)
				if result.Status != "failed" || len(result.Diagnostics) != 1 || result.Diagnostics[0].Message != want.exception {
					t.Errorf("diagnostics = %+v, want %q", result.Diagnostics, want.exception)
				}
				log, err := parseDebugLogFile(path)
				if err != nil {
					t.Fatal(err)
				}
				var fatalCount int
				for _, entry := range log.Entries {
					if entry.Kind != apexlog.EntryFatalError {
						continue
					}
					fatalCount++
					if entry.Payload != want.rawFatal {
						t.Errorf("raw fatal payload = %q, want %q", entry.Payload, want.rawFatal)
					}
					if got := entry.Data.ExceptionType + ": " + entry.Data.ExceptionText; got != want.exception {
						t.Errorf("decoded exception = %q, want %q", got, want.exception)
					}
				}
				if fatalCount != 1 {
					t.Errorf("got %d fatal errors, want 1", fatalCount)
				}
			})
		}
	}
}
