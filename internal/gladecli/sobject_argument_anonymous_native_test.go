package gladecli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSObjectArgumentAnonymousNativeConformance(t *testing.T) {
	const family = "internal/apextest/testdata/conformance/g2p_dependent_sobject_argument"
	dir := filepath.Join("../..", family)
	lines := func(file string) []string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	}
	sources := map[string]string{}
	for _, line := range lines("cases.tsv")[1:] {
		row := strings.Split(line, "\t")
		if row[0] == "2141" {
			var source string
			if err := json.Unmarshal([]byte(row[7]), &source); err != nil {
				t.Fatal(err)
			}
			sources[row[1]] = source
		}
	}
	if len(sources) != 4 {
		t.Fatalf("anonymous case definitions = %d, want 4", len(sources))
	}
	org := storage.NewOrgState()
	handler := server.New(&org)
	seen := map[string]bool{}
	for i, line := range lines("org.tsv")[1:] {
		row := strings.Split(line, "\t")
		if row[0] != "2141" {
			continue
		}
		api, route, id := row[1], row[2], row[3]
		source, ok := sources[id]
		if !ok || seen[api+"/"+id] {
			t.Fatalf("unexpected or duplicate case %s/%s", api, id)
		}
		seen[api+"/"+id] = true
		t.Run(api+"/"+id, func(t *testing.T) {
			t.Logf("NATIVE transient class argument %s/org.tsv:%d %s %s", family, i+2, route, api)
			compiled, err := strconv.ParseBool(row[4])
			if err != nil {
				t.Fatal(err)
			}
			var diagnostics [][]json.RawMessage
			if err := json.Unmarshal([]byte(row[5]), &diagnostics); err != nil {
				t.Fatal(err)
			}
			var wantLine, wantColumn int
			var wantMessage string
			if compiled {
				if len(diagnostics) != 0 {
					t.Fatal("diagnostics for successful execution")
				}
			} else {
				if len(diagnostics) != 1 || len(diagnostics[0]) != 3 {
					t.Fatalf("unexpected diagnostics %s", row[5])
				}
				for j, dest := range []any{&wantLine, &wantColumn, &wantMessage} {
					if err := json.Unmarshal(diagnostics[0][j], dest); err != nil {
						t.Fatal(err)
					}
				}
			}
			switch route {
			case "cli-anonymous":
				root := t.TempDir()
				writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
					`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
				err := runExec(context.Background(), []string{"--project", root, source}, io.Discard)
				if compiled {
					if err != nil {
						t.Fatal(err)
					}
				} else {
					want := fmt.Sprintf("%d:%d %s", wantLine, wantColumn, wantMessage)
					if err == nil || !strings.HasSuffix(err.Error(), ": "+want) {
						t.Fatalf("exec error = %v, want %q", err, want)
					}
				}
			case "tooling-anonymous":
				path := "/services/data/v" + api + "/tooling/executeAnonymous/?anonymousBody=" + url.QueryEscape(source)
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
				var result struct {
					Compiled, Success bool
					Line, Column      int
					CompileProblem    *string
				}
				if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil {
					t.Fatalf("Tooling HTTP %d: %s", rec.Code, rec.Body.String())
				}
				if result.Compiled != compiled || result.Success != compiled {
					t.Fatalf("Tooling result %s", rec.Body.String())
				}
				if compiled {
					if result.CompileProblem != nil {
						t.Fatalf("unexpected compile problem %q", *result.CompileProblem)
					}
				} else if result.CompileProblem == nil || *result.CompileProblem != wantMessage || result.Line != wantLine || result.Column != wantColumn {
					t.Fatalf("Tooling diagnostic %s, want %s", rec.Body.String(), row[5])
				}
			default:
				t.Fatalf("unknown anonymous route %q", route)
			}
		})
	}
	for api := 50; api <= 68; api++ {
		for id := range sources {
			if !seen[fmt.Sprintf("%d.0/%s", api, id)] {
				t.Errorf("missing %d.0/%s", api, id)
			}
		}
	}
}
