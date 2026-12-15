package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// Replay both routes from t2fix-setupdml's d7c557a0c capture.
func TestWorkPlanLineItemNativeConformance(t *testing.T) {
	runSavedApexNativeConformance(t, "nulls_order_workparent_lookup/tier2/workplan-line-item", "WorkPlanLineItemProbe", 34)
}

func TestWorkPlanOrderConflictNativeConformance(t *testing.T) {
	runSavedApexNativeConformance(t, "nulls_order_workparent_lookup/tier2/workplan-order-conflict", "WorkPlanConflictProbe", 4)
}

func TestEmailRecipientShortContactNativeConformance(t *testing.T) {
	runSavedApexObserverNativeConformance(t, filepath.Join("..", "dml", "testdata", "email_recipient_short_reference"), "RecipientShortIdProbe")
}

func TestWorkOrderShortReferenceNativeConformance(t *testing.T) {
	runSavedApexObserverNativeConformance(t, filepath.Join("..", "dml", "testdata", "work_order_short_reference"), "WorkOrderShortIdProbe")
}

func TestInsertIDChecksumNativeConformance(t *testing.T) {
	runSavedApexObserverNativeConformance(t, filepath.Join("testdata", "conformance", "insert_id_checksum"), "DmlMiscBlockingControl")
}

func runSavedApexObserverNativeConformance(t *testing.T, fixture, probe string) {
	t.Helper()
	anonymous := "System.assert(false, 'OBS|' + " + probe + ".observe());"
	classes := map[string]string{
		probe:          readSavedApexFixture(t, filepath.Join(fixture, probe+".cls")),
		probe + "Test": "@IsTest private class " + probe + "Test { @IsTest static void observe() { " + anonymous + " } }",
	}
	runSavedApexNativeMatrix(t, fixture, probe, 6, anonymous, classes)
}

func runSavedApexNativeConformance(t *testing.T, family, probe string, expectedRows int) {
	t.Helper()
	fixture := filepath.Join("testdata", "conformance", family)
	anonymous := readSavedApexFixture(t, filepath.Join(fixture, "anonymous.apex"))
	classes := make(map[string]string, 2)
	for _, name := range []string{probe, probe + "Test"} {
		classes[name] = readSavedApexFixture(t, filepath.Join(fixture, "classes", name+".cls"))
	}
	runSavedApexNativeMatrix(t, fixture, probe, expectedRows, anonymous, classes)
}

func readSavedApexFixture(t *testing.T, path string) string {
	t.Helper()
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

func runSavedApexNativeMatrix(t *testing.T, fixture, probe string, expectedRows int, anonymous string, classes map[string]string) {
	t.Helper()
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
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
	if len(rows) != expectedRows+1 || strings.Join(rows[0], "/") != "api/route/observation" {
		t.Fatalf("unexpected native matrix: %v", rows)
	}
	for i, row := range rows[1:] {
		api, route, want := row[0], row[1], row[2]
		t.Run(api+"/"+route, func(t *testing.T) {
			t.Logf("NATIVE %s %s/org.tsv:%d %s %s", probe, fixture, i+2, route, api)
			root := t.TempDir()
			if route == "deploy" {
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			for name, source := range classes {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			var message string
			switch route {
			case "deploy":
				var diagnostics []diagnostic.Diagnostic
				for _, item := range sema.Analyze(index).Diagnostics {
					if item.Severity == diagnostic.Error && filepath.Base(item.File) == probe+".cls" {
						diagnostics = append(diagnostics, item)
					}
				}
				var messages []string
				for _, problem := range compileGateProblems(diagnostics) {
					messages = append(messages, problem.Message)
				}
				message = "OBS|" + strings.Join(messages, "|")
			case "istest":
				run := Run(index, Options{SelectedClasses: []string{probe + "Test"}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one observation: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || problem.Type != "System.AssertException" {
					t.Fatalf("missing assertion observation: %+v", problem)
				}
				message = problem.Message
			case "anonymous":
				org := orgFromIndex(index)
				program, err := vm.CompileAnonymousWithOptions(anonymous, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				_, err = runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
				if err == nil {
					t.Fatal("missing assertion observation")
				}
				message = err.Error()
			default:
				t.Fatalf("unexpected route %q", route)
			}
			_, got, found := strings.Cut(message, "OBS|")
			matched := got == want
			if strings.HasPrefix(want, "{") {
				var gotJSON, wantJSON map[string]any
				matched = json.Unmarshal([]byte(got), &gotJSON) == nil &&
					json.Unmarshal([]byte(want), &wantJSON) == nil && reflect.DeepEqual(gotJSON, wantJSON)
			}
			if !found || !matched {
				t.Fatalf("Salesforce: %s\n     Glade: %s", want, message)
			}
		})
	}
}
