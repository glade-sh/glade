package apextest

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Replay the retained administrator fixture with both classes saved at each
// captured source API.
func TestAdminStandardFieldGridNativeConformance(t *testing.T) {
	const casesPerAPI = 28
	const fixture = "testdata/conformance/admin_standard_field_grid/org.tsv"
	file, err := os.Open(fixture)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 6
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+19*casesPerAPI || strings.Join(rows[0], ",") != "bucket,probe,source_api,class,method,assertion" {
		t.Fatalf("invalid native rows: %v", err)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			observations := make(map[string][]string, casesPerAPI)
			for _, row := range rows[1:] {
				if row[2] != api {
					continue
				}
				key := row[3] + "." + row[4]
				if observations[key] != nil {
					t.Fatalf("duplicate native case: %v", row[:5])
				}
				observations[key] = row
			}
			if len(observations) != casesPerAPI {
				t.Fatalf("captured %d cases; want %d", len(observations), casesPerAPI)
			}
			runAdminStandardFieldGridVersion(t, api, observations)
		})
	}
}

func runAdminStandardFieldGridVersion(t *testing.T, api string, observations map[string][]string) {
	t.Helper()
	const project = "testdata/conformance/standard_custom_field_admin/project"
	root := t.TempDir()
	copyTree(t, project, root, api)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/FlsTest62.cls-meta.xml"), gapClassMeta(api))
	index := loadTestIndex(t, root)
	opts := Options{SelectedClasses: []string{"FlsTest62", "FlsTest67"}, NoDiskCache: true, Parallelism: 1}
	var cases []TestCase
	for _, candidate := range Discover(index, opts) {
		if observations[candidate.ClassName+"."+candidate.MethodName] != nil {
			cases = append(cases, candidate)
		}
	}
	if len(cases) != len(observations) {
		t.Fatalf("selected %d cases; captured %d", len(cases), len(observations))
	}
	run := RunCasesContext(context.Background(), index, opts, cases)
	if run.Summary().Total != len(observations) {
		t.Fatalf("unexpected suite result: %+v", run.Summary())
	}
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			row := observations[suite.Name+"."+result.MethodName]
			if row == nil {
				t.Fatalf("unexpected case %s.%s", suite.Name, result.MethodName)
			}
			t.Run(row[3]+"/"+row[4], func(t *testing.T) {
				if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
					t.Fatalf("missing captured assertion: %+v", result.Problem)
				}
				if got := result.Problem.Message; got != row[5] {
					t.Fatalf("bucket %s, probe %s: native=%q; Glade=%q", row[0], row[1], row[5], got)
				}
			})
		}
	}
}
