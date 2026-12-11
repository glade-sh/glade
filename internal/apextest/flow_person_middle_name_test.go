package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestFlowPersonAccountMiddleName(t *testing.T) {
	const fixture = "testdata/conformance/flow_person_middle_name"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 323 {
		t.Fatalf("got %d native rows, want 323", len(rows))
	}
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		for _, setting := range []string{"enabled", "disabled"} {
			for _, flow := range []string{"assignment", "control"} {
				t.Run(api+"/"+setting+"/"+flow, func(t *testing.T) {
					root := t.TempDir()
					copyTree(t, filepath.Join(fixture, "project"), root, api)
					copyTree(t, filepath.Join(fixture, setting+".json"), filepath.Join(root, "config/project-scratch-def.json"), api)
					if flow == "control" {
						copyTree(t, filepath.Join(fixture, "control.flow-meta.xml"), filepath.Join(root, "force-app/main/default/flows/CasePersonProbe.flow-meta.xml"), api)
					}
					want := map[string]any{}
					for _, row := range rows {
						if row["api"] != api || row["setting"] != setting || row["flow"] != flow || row["route"] == "deploy" {
							continue
						}
						var value any
						if err := json.Unmarshal([]byte(row["observation"]), &value); err != nil {
							t.Fatal(err)
						}
						want[row["route"]] = value
					}
					idx := loadTestIndex(t, root)
					if setting == "disabled" && flow == "assignment" {
						source, err := os.ReadFile(filepath.Join(fixture, "anonymous.apex"))
						if err != nil {
							t.Fatal(err)
						}
						program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						org := orgFromIndex(idx)
						org.APIVersion = api
						runner := newConformanceRunner(t, idx, conformanceRunnerOptions{Org: &org, LinkProject: true})
						result, err := runner.execute(program)
						if err != nil {
							t.Errorf("anonymous Case update: %v", err)
						} else {
							comparePersonMiddleObservation(t, "anonymous", strings.Join(result.Debug, "\n"), want["anonymous"])
						}
						delete(want, "anonymous")
					}
					run := Run(idx, Options{SelectedClasses: []string{"PersonMiddleProbe"}, NoDiskCache: true, Parallelism: 1})
					if len(want) != 3 || len(run.Suites) != 1 || run.Summary().Total != 3 {
						t.Fatalf("native rows=%d, run=%+v", len(want), run.Summary())
					}
					for _, result := range run.Suites[0].Cases {
						if result.Problem == nil || result.Problem.Type != "System.AssertException" {
							t.Errorf("%s did not emit its observation: %+v", result.MethodName, result.Problem)
							continue
						}
						comparePersonMiddleObservation(t, result.MethodName, result.Problem.Message, want[result.MethodName])
					}
				})
			}
		}
	}
}

func comparePersonMiddleObservation(t *testing.T, route, text string, want any) {
	t.Helper()
	_, payload, ok := strings.Cut(text, "PERSON_MIDDLE_ROW ")
	var got any
	if !ok || want == nil || json.Unmarshal([]byte(payload), &got) != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%s: Glade %s; Salesforce %v", route, text, want)
	}
}
