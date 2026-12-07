package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestTestContextPermissionsNativeConformance(t *testing.T) {
	const fixtures = "testdata/conformance"
	rows := readNativeTSV(t, filepath.Join(fixtures, "test_context_permissions", "org.tsv"))
	seen := map[string]bool{}
	for _, row := range rows {
		project, api := row["project"], row["api"]
		key := project + "/" + api
		if seen[key] {
			t.Fatalf("duplicate native observation %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			root := t.TempDir()
			copyEventPrincipalProject(t, filepath.Join(fixtures, project, "project"), root, api)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","orgName":"Permission controls"}`)
			class, method, ok := strings.Cut(row["entry"], ".")
			if !ok {
				t.Fatal("missing test method")
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one observation, got %+v", run.Summary())
			}
			c := run.Suites[0].Cases[0]
			if c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != row["exception_type"] || c.Problem.Message != row["message"] {
				t.Fatalf("native %s: %s\nGlade %+v", row["exception_type"], row["message"], c.Problem)
			}
		})
	}
	for _, project := range []string{"automated_process_user_mode", "cdc_async_chain", "batch_event_async", "list_query_visibility"} {
		for api := 50; api <= 68; api++ {
			if !seen[fmt.Sprintf("%s/%d.0", project, api)] {
				t.Fatalf("missing %s native observation at %d.0", project, api)
			}
		}
	}
}
