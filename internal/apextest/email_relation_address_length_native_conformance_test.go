package apextest

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestEmailRelationAddressLengthNativeConformance(t *testing.T) {
	const family = "email_relation_address_length"
	const count = 38

	dir := filepath.Join("testdata", "conformance", family)
	cases := readPlatformVersionTSV(t, dir, "cases.tsv")
	rows := readPlatformVersionTSV(t, dir, "org.tsv")
	if len(cases) != count+1 || len(rows) != count+1 ||
		strings.Join(cases[0], "/") != "source_api/route/source" ||
		strings.Join(rows[0], "/") != "source_api/route/observation" {
		t.Fatal("incomplete native cases or observations")
	}
	sources := make(map[[2]string]string, count)
	for _, row := range cases[1:] {
		key := [2]string{row[0], row[1]}
		if _, exists := sources[key]; exists {
			t.Fatalf("duplicate case %v", key)
		}
		sources[key] = readTestFile(t, filepath.Join(dir, row[2]))
	}
	for _, row := range rows[1:] {
		api, route := row[0], row[1]
		key := [2]string{api, route}
		body, ok := sources[key]
		if !ok {
			t.Fatalf("unlisted or duplicate observation %v", key)
		}
		delete(sources, key)
		t.Run(api+"/"+route, func(t *testing.T) {
			const marker = "GLADEOBS|"
			root := copyNativeBehaviorProject(t, filepath.Join(dir, "project"), api)
			var messages []string
			switch route {
			case "isTest":
				path := filepath.Join(root, "force-app/main/default/classes/StatementObservationTest.cls")
				writeFile(t, path, "@IsTest private class StatementObservationTest {\n@IsTest static void observe() {\n"+
					body+"System.assert(false,'"+marker+"' + JSON.serialize(observed));\n}\n}\n")
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				run := Run(loadTestIndex(t, root), Options{
					SelectedClasses: []string{"StatementObservationTest"}, SelectedMethod: "observe",
					NoDiskCache: true, Parallelism: 1,
				})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one saved test observation: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
					t.Fatalf("expected an assertion observation: %+v", problem)
				}
				messages = []string{problem.Message}
			case "anonymous":
				index := loadTestIndex(t, root)
				source := body + "System.debug('" + marker + "' + JSON.serialize(observed));"
				if analysis := sema.AnalyzeAnonymous(index, source, api); analysis.HasErrors() {
					t.Fatal(analysis.Diagnostics)
				}
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
				result, err := runner.execute(program)
				if err != nil {
					t.Fatal(err)
				}
				messages = result.Debug
			default:
				t.Fatalf("unknown native route %q", route)
			}
			var want, got map[string]any
			if err := json.Unmarshal([]byte(row[2]), &want); err != nil {
				t.Fatal(err)
			}
			for _, message := range messages {
				if _, payload, found := strings.Cut(strings.ReplaceAll(message, "&#124;", "|"), marker); found {
					if err := json.Unmarshal([]byte(payload), &got); err != nil {
						t.Fatal(err)
					}
				}
			}
			if len(got) != len(want) {
				t.Fatalf("observation keys = %d, want %d: %v", len(got), len(want), messages)
			}
			for name, expected := range want {
				if actual, found := got[name]; !found || !reflect.DeepEqual(actual, expected) {
					t.Errorf("%s: Glade = %v, native = %v", name, actual, expected)
				}
			}
		})
	}
}
