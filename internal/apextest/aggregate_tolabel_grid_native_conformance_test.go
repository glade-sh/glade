package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestAggregateToLabelGridNativeConformance replays the saved Apex observation
// for fixture-6dadf5652c139dd93e5f. Capture lines refer to
// ledger/native-s16-17-18-19of20.part-000008.jsonl at C1 8cd4ff1680aa.
// At APIs 67 and 68 the same ungranted fixture fails during DML setup.
func TestAggregateToLabelGridNativeConformance(t *testing.T) {
	const conformance = "testdata/conformance"
	const class = "VersionProbe03ae9821be8a"
	dir := filepath.Join(conformance, "aggregate_tolabel_grid")
	source, err := os.ReadFile(filepath.Join(dir, class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 18 || !slices.Equal(rows[0], []string{"source_api", "capture_line", "message"}) {
		t.Fatalf("invalid native observations: %v", err)
	}
	for i, row := range rows[1:] {
		api, captureLine, want := row[0], row[1], row[2]
		if api != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("unexpected native source API %q", api)
		}
		t.Run(api, func(t *testing.T) {
			project := filepath.Join(conformance, "flow_tolabel_residuals", "project")
			root := copyNativeBehaviorProject(t, project, api)
			// The grid deployed the permission metadata without assigning it.
			if err := os.Remove(filepath.Join(root, "glade.yml")); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "probe", Parallelism: 1, NoDiskCache: true,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected test selection: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatalf("saved Apex test did not reach the observation: %+v", problem)
			}
			if problem.Message != want {
				t.Fatalf("capture line %s:\nnative=%s\nGlade=%s", captureLine, want, problem.Message)
			}
		})
	}
}
