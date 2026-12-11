package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// load_defaults_values/org.tsv:2-211 records the original controls. Rows 212-631
// independently repeat all three profile/marketing combinations at APIs 50.0-68.0.
func TestLoadDefaultsValuesNative(t *testing.T) {
	const dir = "testdata/conformance/load_defaults_values"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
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
	fixture := filepath.Join(dir, "project")
	index := loadTestIndex(t, fixture)
	baseSource := readFixtureFile(t, filepath.Join(fixture, "force-app/main/default/classes/ValueV62.cls"))
	scratchDef := readFixtureFile(t, filepath.Join(fixture, "config/project-scratch-def.json"))
	analysis := sema.Analyze(index)
	if index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("native source diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	for _, api := range nativeAPIs50Through68() {
		selectedIndex, class := index, "ValueV"+api[:2]
		if api != "62.0" && api != "67.0" {
			class = "ValueV62"
			selectedIndex = nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{class: baseSource}, nil, nil, nativeBoundaryMetadata{scratchDefinition: scratchDef})
		}
		for _, method := range []string{"admin", "adminMarketing", "standard"} {
			t.Run(api+"/"+method, func(t *testing.T) {
				run := Run(selectedIndex, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("missing observation: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				profile, marketing := "admin", "false"
				switch method {
				case "adminMarketing":
					marketing = "true"
				case "standard":
					profile = "standard"
				}
				expected := 4
				if api == "50.0" || api == "51.0" {
					expected = 1
				}
				counts := map[string]int{"original": 0, "1": 0, "2": 0}
				seen := map[[2]string]bool{}
				for _, row := range rows[1:] {
					if row[0] != api || row[1] != profile || row[2] != marketing {
						continue
					}
					subject, observation := row[3], row[4]
					sample := row[5]
					if _, ok := counts[sample]; !ok {
						t.Fatalf("unknown native run %q", sample)
					}
					key := [2]string{sample, subject}
					if seen[key] {
						t.Fatalf("duplicate native observation for %s in run %s", subject, sample)
					}
					seen[key] = true
					counts[sample]++
					if exception, threw := strings.CutPrefix(observation, "throw="); threw {
						if got := problem.Type + ": " + problem.Message; got != exception {
							t.Errorf("native exception %s, got %s", exception, got)
						}
						continue
					}
					want := subject + "|" + observation
					if !strings.Contains(problem.Message, want+"\n") {
						t.Errorf("native observation missing: %s; got %s", want, problem.Message)
					}
				}
				for sample, count := range counts {
					if count != expected {
						t.Fatalf("native run %s has %d observations, want %d", sample, count, expected)
					}
				}
			})
		}
	}
}
