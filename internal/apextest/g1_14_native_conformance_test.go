package apextest

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestListIndexMutationNativeConformance(t *testing.T) {
	runListNeighborNativeConformance(t, "increment_value_routes/neighbor_g1_14", "Juniper14DoublePostfixTest")
}

// runListNeighborNativeConformance replays each captured source with the API
// version and route that produced its native observation.
func runListNeighborNativeConformance(t *testing.T, fixture, testClass string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", fixture)
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true // Salesforce observations contain raw JSON in a TSV field.
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) < 2 {
		t.Fatal("missing native observations")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range records[1:] {
		api, route, outcome := row[1], row[2], row[5]
		t.Run(api+"/"+route, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			for _, entry := range entries {
				name := entry.Name()
				if !strings.HasSuffix(name, ".cls") || (route == "anonymous" && name == testClass+".cls") {
					continue
				}
				source, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "force-app", "main", "default", "classes", name)
				writeFile(t, path, string(source))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			var message string
			switch route {
			case "anonymous":
				source, err := os.ReadFile(filepath.Join(dir, "observe.apex"))
				if err != nil {
					t.Fatal(err)
				}
				if checked := sema.AnalyzeAnonymous(index, string(source), api); checked.HasErrors() {
					t.Fatal(checked.Diagnostics)
				}
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{
					APIVersion:               api,
					ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(index, string(source), api),
				})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				_, err = runner.execute(program)
				var fault *vm.RuntimeError
				if !errors.As(err, &fault) || !strings.HasSuffix(fault.Type, "AssertException") {
					t.Fatalf("expected observation assertion, got %v", err)
				}
				message = fault.Message
			case "istest":
				result := Run(index, Options{SelectedClasses: []string{testClass}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
				if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
					t.Fatalf("test runner: %+v", result.Summary())
				}
				problem := result.Suites[0].Cases[0].Problem
				if row[3] == "false" {
					if summary := result.Summary(); summary.CompileErrors != 1 || problem == nil ||
						!strings.Contains(problem.Message, strings.TrimPrefix(outcome, "compile: ")) {
						t.Fatalf("native %q; Glade %+v", outcome, problem)
					}
					return
				}
				if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
					t.Fatalf("expected observation assertion, got %+v", problem)
				}
				message = problem.Message
			default:
				t.Fatalf("unsupported route %q", route)
			}
			_, actual, found := strings.Cut(message, "JUNIPER_OBSERVE|")
			if !found || actual != strings.TrimPrefix(outcome, "observed: ") {
				t.Fatalf("native %q; Glade %q", outcome, message)
			}
		})
	}
}
