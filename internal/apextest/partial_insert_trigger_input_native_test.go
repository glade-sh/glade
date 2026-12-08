package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The API 67 scratch-org probes used the same body in both routes. Saved
// Apex specified SYSTEM_MODE and Execute Anonymous used its default mode.
func runPartialInsertTriggerInputCapture(t *testing.T, fixture, method string, extraProjects ...string) {
	t.Helper()
	const project = "testdata/conformance/partial_insert_trigger_input"
	dir := filepath.Join(project, fixture)
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != 3 || rows[0] != "id\tapi\troute\tobservation" {
		t.Fatal("expected two native routes in org.tsv")
	}
	probe, err := os.ReadFile(filepath.Join(dir, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(project, "project"))); err != nil {
		t.Fatal(err)
	}
	for _, extra := range extraProjects {
		if err := os.CopyFS(root, os.DirFS(filepath.Join(dir, extra))); err != nil {
			t.Fatal(err)
		}
	}
	saved := strings.Replace(string(probe), "Database.insert(rows,false)", "Database.insert(rows,false,AccessLevel.SYSTEM_MODE)", 1)
	if saved == string(probe) {
		t.Fatal("missing insert call in captured probe")
	}
	path := filepath.Join(root, "force-app/main/default/classes/ReviewDmlTest.cls")
	writeFile(t, path, "@IsTest private class ReviewDmlTest { @IsTest static void "+method+"() {"+saved+"} }")
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>")
	index := loadTestIndex(t, root)
	cases, err := os.ReadFile(filepath.Join(dir, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	caseRows := strings.Split(strings.TrimSpace(string(cases)), "\n")
	if len(caseRows) != len(rows) || caseRows[0] != "id\tapi\troute\tsource" {
		t.Fatal("expected two cases in cases.tsv")
	}
	for i, route := range []string{"istest", "anonymous"} {
		row := strings.Split(rows[i+1], "\t")
		if len(row) != 4 || row[0] != fixture || row[1] != "67.0" || row[2] != route || caseRows[i+1] != strings.Join(row[:3], "\t")+"\tprobe.apex" {
			t.Fatalf("invalid capture row %d", i+2)
		}
		t.Run(route, func(t *testing.T) {
			var message string
			if route == "istest" {
				result := Run(index, Options{SelectedClasses: []string{"ReviewDmlTest"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
					t.Fatalf("missing test observation: %+v", result.Summary())
				}
				problem := result.Suites[0].Cases[0].Problem
				if problem == nil || problem.Type != "System.AssertException" {
					t.Fatalf("missing assertion: %+v", problem)
				}
				message = problem.Message
			} else {
				program, err := vm.CompileAnonymousWithOptions(string(probe), vm.CompileOptions{APIVersion: row[1]})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = row[1]
				runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
				if err != nil {
					t.Fatal(err)
				}
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, RequestRuntime: &runtime})
				_, err = runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
				var failure *vm.RuntimeError
				if !errors.As(err, &failure) || failure.Type != "System.AssertException" {
					t.Fatalf("missing assertion: %v", err)
				}
				message = failure.ExceptionMessage()
			}
			if _, got, ok := strings.Cut(message, "OBS|"); !ok || got != row[3] {
				t.Fatalf("native: %s\nGlade: %s", row[3], message)
			}
		})
	}
}
