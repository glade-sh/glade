package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/vm"
)

// Salesforce rejects the Flow at deployment without the action class; Glade
// loads metadata offline, so the missing-source control is checked at execution.
func TestFlowActionDependencyNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/flow_action_dependency"
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	rows := read("org.tsv")
	api50Outcome := func(t *testing.T, id, route string) string {
		t.Helper()
		for _, row := range strings.Split(rows, "\n") {
			if outcome, ok := strings.CutPrefix(row, "50.0\t"+id+"\t"+route+"\t"); ok {
				return outcome
			}
		}
		t.Fatalf("missing API 50.0 native outcome for %s/%s", id, route)
		return ""
	}
	for _, api := range conformanceAPIs50Through68() {
		for _, loaded := range []bool{true, false} {
			name := "unloaded"
			if loaded {
				name = "loaded"
			}
			t.Run(api+"/"+name, func(t *testing.T) {
				root := t.TempDir()
				// Keep the API 50 deployment rejections and the original controls.
				// Use the successful metadata transport for the additional runtime routes.
				manifestAPI := "68.0"
				if api == "50.0" || api == "62.0" || api == "67.0" {
					manifestAPI = api
				}
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+manifestAPI+`"}`)
				base := filepath.Join(root, "force-app/main/default")
				flow := strings.Replace(read("DependencyProbe.flow-meta.xml"), "<apiVersion>67.0", "<apiVersion>"+api, 1)
				writeFile(t, filepath.Join(base, "flows/DependencyProbe.flow-meta.xml"), flow)
				testSource := read("DependencyProbeTest.cls")
				if loaded {
					writeFile(t, filepath.Join(base, "classes/DependencyAction.cls"), read("DependencyAction.cls"))
					writeFile(t, filepath.Join(base, "classes/DependencyAction.cls-meta.xml"), `<ApexClass><apiVersion>`+api+`</apiVersion></ApexClass>`)
				} else {
					testSource = `@IsTest private class DependencyProbeTest { @IsTest static void loaded() { Flow.Interview.createInterview('DependencyProbe', new Map<String,Object>()).start(); } }`
				}
				writeFile(t, filepath.Join(base, "classes/DependencyProbeTest.cls"), testSource)
				writeFile(t, filepath.Join(base, "classes/DependencyProbeTest.cls-meta.xml"), `<ApexClass><apiVersion>`+api+`</apiVersion></ApexClass>`)
				if api == "50.0" {
					p, err := project.Load(root)
					if err != nil {
						t.Fatal(err)
					}
					rejections := project.FlowVersionRejectionsFromShapes(p, project.FlowVersionShapes(p, nil))
					caseID := "missing"
					if loaded {
						caseID = "loaded"
					}
					if len(rejections) != 1 || rejections[0].Code != "GLADEFLOWPROPERTY001" ||
						"rejected: "+rejections[0].Message != api50Outcome(t, caseID, "metadata-deploy") {
						t.Fatalf("API 50.0 native deployment rejection differs: %+v", rejections)
					}
					// Salesforce rejected the Flow before either Apex route ran.
					if err := os.Remove(filepath.Join(base, "flows/DependencyProbe.flow-meta.xml")); err != nil {
						t.Fatal(err)
					}
				}
				index := loadTestIndex(t, root)
				run := Run(index, Options{SelectedClasses: []string{"DependencyProbeTest"}, SelectedMethod: "loaded", NoDiskCache: true, Parallelism: 1})
				if run.Summary().Total != 1 {
					t.Fatalf("selection: %+v", run.Summary())
				}
				if api == "50.0" {
					problem := run.Suites[0].Cases[0].Problem
					want := api50Outcome(t, "boundary", "istest")
					if problem == nil || run.Summary().Passed != 0 || "fail: "+problem.Type+": "+problem.Message != want {
						t.Fatalf("API 50.0 named result: %+v, native %q", problem, want)
					}
				} else if loaded {
					if !strings.Contains(rows, api+"\tboundary\tistest\tpass: calls=1") || run.Summary().Passed != 1 {
						t.Fatalf("native test route: %s", firstRunProblem(run))
					}
				} else if run.Summary().Passed != 0 || !strings.Contains(firstRunProblem(run), "no static @InvocableMethod found") {
					t.Fatalf("unloaded action did not report missing source: %s", firstRunProblem(run))
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				source := read("anonymous.apex")
				if !loaded {
					source = `Flow.Interview.createInterview('DependencyProbe', new Map<String,Object>()).start();`
				}
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				_, err = runner.newMachine().Execute(program)
				if api == "50.0" {
					var failure *vm.RuntimeError
					want := api50Outcome(t, "boundary", "anonymous")
					if !errors.As(err, &failure) || "fail: "+failure.Type+": "+failure.ExceptionMessage() != want {
						t.Fatalf("API 50.0 anonymous result: %v, native %q", err, want)
					}
				} else if loaded {
					if !strings.Contains(rows, api+"\tboundary\tanonymous\tpass: calls=1") || err != nil {
						t.Fatalf("native anonymous route: %v", err)
					}
				} else if err == nil || !strings.Contains(err.Error(), "no static @InvocableMethod found") {
					t.Fatalf("unloaded anonymous action: %v", err)
				}
			})
		}
	}
}
