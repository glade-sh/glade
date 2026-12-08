package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func runNamedObservationNativeConformance(t *testing.T, family, class string, apiVersions ...string) {
	t.Helper()
	runObservationNativeConformance(t, family, class, []string{"isTest"}, apiVersions...)
}

func runObservationNativeConformance(t *testing.T, family, class string, routes []string, apiVersions ...string) {
	t.Helper()
	fixture := filepath.Join("testdata", "conformance", family)
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma, reader.LazyQuotes = '\t', true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != len(apiVersions)*len(routes)+1 || strings.Join(rows[0], ",") != "source_api,route,observation" {
		t.Fatal("incomplete native observation matrix")
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 3 || !slices.Contains(apiVersions, row[0]) || !slices.Contains(routes, row[1]) {
			t.Fatalf("invalid native cell: %v", row)
		}
		name := row[0]
		if len(routes) > 1 {
			name += "/" + row[1]
		}
		if seen[name] {
			t.Fatalf("duplicate native cell: %v", row)
		}
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			project := filepath.Join(fixture, "project")
			if err := filepath.WalkDir(project, func(path string, entry os.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				name, err := filepath.Rel(project, path)
				if err != nil {
					return err
				}
				writeFile(t, filepath.Join(root, name), strings.ReplaceAll(string(body), "62.0", row[0]))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source compiled; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			var observed string
			if row[1] == "anonymous" {
				source, err := os.ReadFile(filepath.Join(root, "anonymous.apex"))
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				machine := runner.newMachine()
				machine.SetToolingExecuteAnonymous(true)
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: row[0]})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(program)
				if err != nil || len(result.Debug) != 1 {
					t.Fatalf("anonymous observation: debug=%v, err=%v", result.Debug, err)
				}
				_, observed, _ = strings.Cut(result.Debug[0], "OBS|")
			} else {
				run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one observation: %+v", run.Summary())
				}
				result := run.Suites[0].Cases[0]
				if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
					t.Fatalf("missing assertion transport: %+v; problem: %+v", result, result.Problem)
				}
				_, observed, _ = strings.Cut(result.Problem.Message, "OBS|")
			}
			var got, want any
			if json.Unmarshal([]byte(observed), &got) != nil || json.Unmarshal([]byte(row[2]), &want) != nil {
				t.Fatalf("invalid observation: %q", observed)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native=%v; Glade=%v", want, got)
			}
		})
	}
}
