package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The full-grid capture stages both classes at the selected API.
func TestEmailRelationGridNativeConformance(t *testing.T) {
	runEmailRelationNamedNativeRows(t, "email_relation_runtime_boundaries", "grid-r3-org.tsv", 19)
}

func TestEmailRelationRuntimeNativeConformance(t *testing.T) {
	apis := conformanceAPIs50Through68()
	runSettingsJSONBoundaryRoutes(t, "email_relation_runtime_boundaries", "RuntimeMessageCases", "RuntimeMessageBoundaryProbe", apis, apis)
}

func TestEmailRelationVersionNativeConformance(t *testing.T) {
	runEmailRelationNamedNativeRows(t, "email_relation_version_boundaries", "org.tsv", 19)
}

func TestEmailRelationVersionRoutesNativeConformance(t *testing.T) {
	apis := conformanceAPIs50Through68()
	runSettingsJSONBoundaryRoutes(t, "email_relation_version_boundaries", "RuntimeMessageCases", "RuntimeMessageBoundaryProbe", apis, apis)
}

func TestEmailRelationUpsertNativeConformance(t *testing.T) {
	runSavedApexNativeConformance(t, "email_relation_upsert", "EmailRelationUpsertProbe", 38)
}

func runEmailRelationNamedNativeRows(t *testing.T, family, filename string, expectedRows int) {
	t.Helper()
	fixture := filepath.Join("testdata", "conformance", family)
	file, err := os.Open(filepath.Join(fixture, filename))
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
	if len(rows) == 0 || strings.Join(rows[0], "/") != "source_api/route/observation" {
		t.Fatal("invalid native observation table")
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		api := row[0]
		if row[1] == "anonymous" {
			continue
		}
		if row[1] != "isTest" || seen[api] {
			t.Fatalf("invalid native route or duplicate API: %v", row[:2])
		}
		seen[api] = true
		t.Run(api, func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(row[2]), &want); err != nil {
				t.Fatal(err)
			}
			root := copyNativeBehaviorProject(t, filepath.Join(fixture, "project"), api)
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"RuntimeMessageBoundaryProbe"},
				SelectedMethod:  "observe", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one project observation: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatalf("missing assertion observation: %+v", problem)
			}
			_, payload, found := strings.Cut(problem.Message, "OBS|")
			var got map[string]any
			if !found || json.Unmarshal([]byte(payload), &got) != nil {
				t.Fatalf("invalid assertion observation: %s", problem.Message)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("native=%s; Glade=%s", row[2], payload)
			}
		})
	}
	if len(seen) != expectedRows {
		t.Fatalf("expected %d named-test native rows, found %d", expectedRows, len(seen))
	}
}
