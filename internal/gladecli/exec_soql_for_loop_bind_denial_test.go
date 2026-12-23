package gladecli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Execute Anonymous replays of the SOQL for-loop bind denial capture. The
// top-level loop is rejected before it runs, at every captured API. The call
// into the saved helper reaches the loop at the helper's API version.
//
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv:6 anonymous 50.0
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv:7 anonymous 66.0
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv:8 anonymous 67.0
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv:9 anonymous 68.0
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv:10 anonymous 50.0
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv:11 anonymous 66.0
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv:12 anonymous 67.0
// NATIVE soql-for-loop-bind-denial ../apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv:13 anonymous 68.0
func TestExecSOQLForLoopBindFieldDenialNativeRows(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "soql_for_loop_bind_denial")
	raw, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 9 || row[2] != "anonymous" {
			continue
		}
		id, api, compiled, outcome := row[0], row[1], row[3], strings.ReplaceAll(row[5], "&#124;", "|")
		seen++
		t.Run(id+"/"+api, func(t *testing.T) {
			root := copyLocalDependencyFixture(t, filepath.Join(fixture, "project"))
			if err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
				if err != nil || entry.IsDir() || !(strings.HasSuffix(path, ".cls-meta.xml") || filepath.Base(path) == "sfdx-project.json") {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				return os.WriteFile(path, []byte(strings.ReplaceAll(string(body), "62.0", api)), 0o644)
			}); err != nil {
				t.Fatal(err)
			}
			source, err := os.ReadFile(filepath.Join(fixture, id+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"exec", "--project", root, string(source)}, &stdout, &stderr)
			if compiled == "False" {
				if code != 1 || strings.Contains(stdout.String(), "Anonymous Apex executed") || !strings.Contains(stderr.String(), strings.ReplaceAll(outcome, `\n`, "\n")) {
					t.Fatalf("exit %d, stdout %q, stderr %q, want the compile error %q", code, &stdout, &stderr, outcome)
				}
				return
			}
			if code != 0 || !strings.Contains(stdout.String(), outcome) {
				t.Fatalf("exit %d, stdout %q, stderr %q, want %q", code, &stdout, &stderr, outcome)
			}
		})
	}
	if seen != 8 {
		t.Fatalf("expected 8 native anonymous rows, found %d", seen)
	}
}
