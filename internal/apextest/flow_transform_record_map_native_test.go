package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestFlowTransformRecordMapNative(t *testing.T) {
	const root = "testdata/native-capture/flow_transform_record_map"
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			path := filepath.Join(root, "api"+strings.TrimSuffix(api, ".0"), "TransformProbe.flow-meta.xml")
			metadata, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			files := map[string]string{"force-app/main/default/flows/TransformProbe.flow-meta.xml": string(metadata)}
			methods := map[string]string{"mapAndNull": `
                Flow.Interview f = Flow.Interview.createInterview('TransformProbe', new Map<String,Object>{'InputText' => 'Map sample'});
                f.start();
                Contact c = (Contact)f.getVariableValue('OutputRecord');
                System.assertEquals('Map sample', c.LastName);
                System.assertEquals(null, c.Title);
                System.assertEquals(true, c.getPopulatedFieldsAsMap().containsKey('Title'));
            `}
			runFlowPreservationProjectRoutes(t, api, files, methods)
		})
	}
}

// Replay the two execution routes with the source versions used in the capture.
func TestFlowTransformRecordMapCapturedRoutes(t *testing.T) {
	const root = "testdata/native-capture/flow_transform_record_map"
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	probe := read("api62/TransformProbe.flow-meta.xml")
	testSource := read("sources/TransformProbe62Test.cls")
	anonymous := strings.Replace(read("sources/anonymous.apex"), "System.debug('OBS|' + JSON.serialize(", "String observed = JSON.serialize(", 1)
	anonymous = strings.Replace(anonymous, "}));", "});", 1)
	const path = "force-app/main/default/flows/TransformProbe.flow-meta.xml"
	for _, row := range readReleaseGateTSV(t, filepath.Join(root, "org.tsv"), "api,route,case,result") {
		api, route, name, want := row[0], row[1], row[2], row[3]
		switch route {
		case "isTest":
			t.Run(api+"/"+route+"/"+name, func(t *testing.T) {
				index := flowCoreIndex(t, api, map[string]string{"TransformProbe62Test": testSource}, map[string]string{path: probe})
				run := Run(index, Options{SelectedClasses: []string{"TransformProbe62Test"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one test observation: %+v", run.Summary())
				}
				if result := run.Suites[0].Cases[0]; string(result.Status) != want {
					t.Fatalf("native %s, Glade %s: %+v", want, result.Status, result.Problem)
				}
			})
		case "anonymous":
			t.Run(api+"/"+route+"/"+name, func(t *testing.T) {
				metadata := strings.Replace(probe, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>", 1)
				index := flowCoreIndex(t, api, nil, map[string]string{path: metadata})
				org := orgFromIndex(index)
				org.APIVersion = api
				machine := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).newMachine()
				program, err := vm.CompileAnonymousWithOptions(anonymous, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
				var native, glade map[string]any
				if err := json.Unmarshal([]byte(want), &native); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(machine.Globals["observed"].Text), &glade); err != nil {
					t.Fatal(err)
				}
				if differences := observationDiffs("", glade, native); len(differences) != 0 {
					t.Fatal(differences)
				}
			})
		case "metadata_deploy":
			// Replayed by TestFlowTransformTargetValidationNative.
		default:
			t.Fatalf("unknown native route %q", route)
		}
	}
}
