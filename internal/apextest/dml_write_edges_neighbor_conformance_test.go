package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const contactLookupNeighborFixture = dmlWriteEdgesFixture + "/neighbor-g5-8"

func TestContactLookupWriteEdgesNeighborNativeConformance(t *testing.T) {
	rows := runDMLEdgesNeighborNativeConformance(t, contactLookupNeighborFixture, contactLookupNeighborFixture+"/project", func(_ *testing.T, observations []string) string {
		return maskDMLNeighborID(strings.Join(observations, "; "), "001000000000001AAA")
	})
	want := map[string]bool{}
	for _, api := range nativeAPIs50Through68() {
		for _, route := range []string{"anonymous", "istest"} {
			want[api+"/"+route] = true
		}
	}
	for _, row := range rows {
		key := row[1] + "/" + row[2]
		if row[0] != "G5-8" || !want[key] {
			t.Fatalf("unexpected or duplicate G5-8 observation: %v", row)
		}
		classAPI, success := "n/a", "true"
		if row[2] == "istest" {
			classAPI, success = row[1], "Failed" // The assertion carries the observations.
		}
		if row[3] != "true" || row[4] != success || row[6] != classAPI || row[7] != "n/a" || row[8] != "0" {
			t.Fatalf("invalid G5-8 native capture metadata: %v", row)
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Fatalf("missing G5-8 native observations: %v", want)
	}
}

func runDMLEdgesNeighborNativeConformance(t *testing.T, fixture, project string, normalize func(*testing.T, []string) string) [][]string {
	t.Helper()
	orgFile, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer orgFile.Close()
	reader := csv.NewReader(orgFile)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = 9
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 || rows[0][0] != "id" || rows[0][5] != "outcome" {
		t.Fatalf("read %s/org.tsv: rows=%d, err=%v", fixture, len(rows), err)
	}
	source, err := os.ReadFile(filepath.Join(fixture, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		api, route, want := row[1], row[2], row[5]
		t.Run(api+"/"+route, func(t *testing.T) {
			root := t.TempDir()
			if project != "" {
				if err := os.CopyFS(root, os.DirFS(project)); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.Mkdir(filepath.Join(root, "force-app"), 0755); err != nil {
					t.Fatal(err)
				}
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			if route == "istest" {
				meta := filepath.Join(root, "force-app/main/default/classes/JuniperProbeTest.cls-meta.xml")
				content, err := os.ReadFile(meta)
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, meta, strings.ReplaceAll(string(content), "63.0", api))
			}
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}

			var observations []string
			switch route {
			case "anonymous":
				org := capturedFixtureOrg(t, index, api)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := runner.execute(program)
				if err != nil {
					t.Fatal(err)
				}
				observations = result.Debug
			case "istest":
				run := Run(index, Options{SelectedClasses: []string{"JuniperProbeTest"}, SelectedMethod: "probe", NoDiskCache: true})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one saved test, found %v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || problem.Type != "System.AssertException" {
					t.Fatalf("expected terminal observation assertion, got %v", problem)
				}
				payload := strings.TrimPrefix(problem.Message, "Assertion Failed: Assertion failed: ")
				if err := json.Unmarshal([]byte(payload), &observations); err != nil {
					t.Fatalf("decode saved-test observations: %v (%q)", err, payload)
				}
			default:
				t.Fatalf("unknown native route %s", route)
			}
			for i, observation := range observations {
				var ok bool
				observations[i], ok = strings.CutPrefix(observation, "G5=")
				if !ok {
					t.Fatalf("missing observation marker: %q", observation)
				}
			}
			if got := normalize(t, observations); got != want {
				t.Fatalf("Glade %q, native %q", got, want)
			}
		})
	}
	return rows[1:]
}

func maskDMLNeighborID(message, id18 string) string {
	return strings.NewReplacer(id18, "[ID18]", id18[:15], "[ID15]").Replace(message)
}
