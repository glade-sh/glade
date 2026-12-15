package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestWorkPlanPrefixNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_work_plan_prefix"
	const metadata = "force-app/main/default/"
	cases := readScopeRunnerTSV(t, filepath.Join(dir, "cases.tsv"), []string{"case", "api", "route", "source"})
	planned := map[[3]string]string{}
	for _, row := range cases {
		planned[[3]string{row[1], row[2], row[0]}] = row[3]
	}
	if len(planned) != 19*7 {
		t.Fatalf("incomplete case table: %d", len(planned))
	}
	projects := newConformanceProjectCache(t)
	for _, row := range readScopeRunnerTSV(t, filepath.Join(dir, "org.tsv"), []string{"api", "route", "case", "observation"}) {
		api, route, name, want := row[0], row[1], row[2], row[3]
		key := [3]string{api, route, name}
		if route == "deploy" {
			// A rejected saved class prevented both calls.
			key[1] = "anonymous"
			delete(planned, [3]string{api, "istest", name})
		}
		call := planned[key]
		if call == "" {
			t.Fatalf("unexpected native row %v", row)
		}
		delete(planned, key)
		t.Run(strings.Join(row[:3], "/"), func(t *testing.T) {
			body := "System.assert(false, 'OBS|' + " + call + ");"
			class, _, _ := strings.Cut(call, ".")
			files := map[string]string{
				"config/project-scratch-def.json": `{"edition":"Developer","features":["FieldService:1"]}`,
			}
			classes := map[string]string{"PrefixOrderPair": readSavedApexFixture(t, filepath.Join(dir, "PrefixOrderPair.cls"))}
			classes[class] = readSavedApexFixture(t, filepath.Join(dir, class+".cls"))
			if route == "istest" {
				classes["PrefixObserverTest"] = "@IsTest private class PrefixObserverTest { @IsTest static void observe() { " + body + " } }"
			}
			for cls, src := range classes {
				path := metadata + "classes/" + cls + ".cls"
				files[path] = src
				files[path+"-meta.xml"] = "<ApexClass><apiVersion>" + api + "</apiVersion></ApexClass>"
			}
			if name == "imported" {
				for _, res := range []string{"PrefixOrders", "PrefixPlans"} {
					path := metadata + "staticresources/" + res + ".resource"
					files[path] = readSavedApexFixture(t, filepath.Join(dir, res+".csv"))
					files[path+"-meta.xml"] = "<StaticResource><contentType>text/csv</contentType><cacheControl>Public</cacheControl></StaticResource>"
				}
			}
			index := projects.index(t, api, files)
			var message string
			switch route {
			case "deploy":
				diagnostic, ok := strings.CutPrefix(want, "COMPILE_ERROR ")
				if !ok {
					t.Fatal(want)
				}
				analysis := sema.Analyze(index)
				for _, d := range analysis.Diagnostics {
					if matchesCapturedCompileDiagnostic(d, diagnostic) {
						return
					}
				}
				t.Fatalf("native deployment: %s; Glade diagnostics: %v", diagnostic, analysis.Diagnostics)
			case "anonymous":
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				_, err = runner.execute(program, func(m *vm.VM) { m.SetToolingExecuteAnonymous(true) })
				message = anonymousAssertionMessage(t, err)
			case "istest":
				run := Run(index, Options{SelectedClasses: []string{"PrefixObserverTest"}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatal(run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || problem.Type != "System.AssertException" {
					t.Fatalf("missing observation: %+v", problem)
				}
				message = problem.Message
			default:
				t.Fatal("unknown route", route)
			}
			if _, got, ok := strings.Cut(message, "OBS|"); !ok || got != want {
				t.Errorf("Salesforce: %s\nGlade: %s", want, message)
			}
		})
	}
	if len(planned) != 0 {
		t.Fatalf("%d cases lack a native observation", len(planned))
	}
}
