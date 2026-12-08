package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestPostStopEventPublishNativeConformance(t *testing.T) {
	dir := "testdata/conformance/post_stop_event_publish"
	raw, err := os.ReadFile(filepath.Join(dir, "files.json"))
	if err != nil {
		t.Fatal(err)
	}
	var files map[string]string
	if err := json.Unmarshal(raw, &files); err != nil {
		t.Fatal(err)
	}
	rows, err := readTSV(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	cases, err := readTSV(filepath.Join(dir, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 7 || len(cases) != len(rows) {
		t.Fatalf("want six native cases and observations, got %d case rows and %d observation rows including headers", len(cases), len(rows))
	}
	for i, row := range rows[1:] {
		declared := cases[i+1]
		if len(row) != 3 || len(declared) != 4 || !slices.Equal(row[:2], declared[:2]) {
			t.Fatalf("native observation %q does not match case %q", row, declared)
		}
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			expected := make(map[string]string)
			for _, row := range rows[1:] {
				if row[0] == api {
					expected[row[1]] = row[2]
				}
			}
			if expected["immediate"] == "" || expected["afterCommit"] == "" {
				t.Fatal("missing native observations for both publish behaviors")
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			for path, body := range files {
				writeFile(t, filepath.Join(root, "force-app/main/default", path), strings.ReplaceAll(body, "{{API}}", api))
			}
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					want, ok := expected[result.MethodName]
					if !ok {
						t.Errorf("unexpected test result: %+v", result)
						continue
					}
					delete(expected, result.MethodName)
					if result.Status != testreport.StatusFail || result.Problem == nil {
						t.Errorf("%s: missing observation assertion: %+v", result.MethodName, result)
						continue
					}
					_, got, ok := strings.Cut(result.Problem.Message, "POST_STOP|")
					if !ok || got != want {
						t.Errorf("%s: native %q; Glade %q", result.MethodName, want, result.Problem.Message)
					}
				}
			}
			if len(expected) != 0 {
				t.Fatalf("missing test results for %v", expected)
			}
		})
	}
}
