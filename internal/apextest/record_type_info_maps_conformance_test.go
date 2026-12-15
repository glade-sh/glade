package apextest

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

var recordTypeInfoMapsPhases = map[string][]string{
	"plain":   nil,
	"profile": {"profile"},
	"std":     {"profile", "std"},
}

// Native observations: testdata/conformance/record_type_info_maps (ORG-RUN.txt).
// The describe record type maps list every record type, with isAvailable
// reporting profile visibility, for the administrator and a Standard User.
func TestRecordTypeInfoMapsNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "record_type_info_maps")
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	apis := []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 1+9*len(apis) || lines[0] != "source_api\tphase\troute\tuser\tobservation" {
		t.Fatal("incomplete native record type info map observations")
	}
	seen := map[string]bool{}
	for _, line := range lines[1:] {
		row := strings.SplitN(line, "\t", 5)
		if len(row) != 5 || !slices.Contains(apis, row[0]) {
			t.Fatalf("invalid row %q", line)
		}
		api, phase, route, user := row[0], row[1], row[2], row[3]
		overlays, ok := recordTypeInfoMapsPhases[phase]
		if !ok {
			t.Fatalf("unknown phase %s", phase)
		}
		key := api + "/" + phase + "/" + route + "/" + user
		if seen[key] || (route != "anonymous" && route != "isTest") ||
			(user != "admin" && (route != "isTest" || user != "standard")) {
			t.Fatalf("invalid or duplicate native route %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(row[4]), &want); err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			sources := []string{filepath.Join(dir, "project")}
			for _, overlay := range overlays {
				sources = append(sources, filepath.Join(dir, "phases", overlay))
			}
			for _, source := range sources {
				err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
					if err != nil || entry.IsDir() {
						return err
					}
					body, err := os.ReadFile(path)
					if err != nil {
						return err
					}
					name, err := filepath.Rel(source, path)
					if err != nil {
						return err
					}
					text := string(body)
					if api != "62.0" && api != "67.0" {
						renderedName := "RtMapProbe" + strings.TrimSuffix(api, ".0")
						if strings.HasPrefix(filepath.Base(name), "RtMapProbe62") {
							name = strings.ReplaceAll(name, "RtMapProbe62", renderedName)
							text = strings.ReplaceAll(text, "RtMapProbe62", renderedName)
							text = strings.ReplaceAll(text, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>")
						} else if name == "sfdx-project.json" {
							text = strings.ReplaceAll(text, `"62.0"`, `"`+api+`"`)
						}
					}
					writeFile(t, filepath.Join(root, name), text)
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			index := loadTestIndex(t, root)
			var got map[string]any
			observe := func(message string) {
				t.Helper()
				_, observed, ok := strings.Cut(message, "OBS|"+user+"|")
				if !ok {
					return
				}
				got = map[string]any{}
				if err := json.Unmarshal([]byte(observed), &got); err != nil {
					t.Fatalf("invalid observation %q", observed)
				}
			}
			if route == "isTest" {
				class := "RtMapProbe" + strings.TrimSuffix(api, ".0") + "Test"
				run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 2 {
					t.Fatalf("expected two observations: %+v", run.Summary())
				}
				for _, testCase := range run.Suites[0].Cases {
					if testCase.Problem == nil {
						t.Fatalf("%s passed; expected an observation", testCase.Name)
					}
					observe(testCase.Problem.Message)
				}
			} else {
				source := readTestFile(t, filepath.Join(dir, "anon", "maps.apex"))
				if analysis := sema.AnalyzeAnonymous(index, source, api); analysis.HasErrors() {
					t.Fatal(analysis.Diagnostics)
				}
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				result, err := runner.execute(program)
				if err != nil {
					t.Fatal(err)
				}
				for _, message := range result.Debug {
					observe(message)
				}
			}
			if got == nil {
				t.Fatalf("no %s observation", user)
			}
			keys := make([]string, 0, len(want))
			for key := range want {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				if !reflect.DeepEqual(got[key], want[key]) {
					t.Errorf("%s: native=%v; Glade=%v", key, want[key], got[key])
				}
			}
			if len(got) != len(want) {
				t.Errorf("observation keys: native %d; Glade %d", len(want), len(got))
			}
		})
	}
}
