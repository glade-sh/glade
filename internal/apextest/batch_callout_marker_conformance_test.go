package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestBatchCalloutMarkerIdentityNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/batch_callout_marker"
	raw, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(strings.NewReader(string(raw)))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 3 || rows[1][1] != "isTest" || rows[2][1] != "anonymous" {
		t.Fatalf("invalid native rows: %v %v", rows, err)
	}
	index := loadTestIndex(t, filepath.Join(dir, "project"))
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("native accepted project: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	for _, row := range rows[1:] {
		api, route, want := row[0], row[1], row[2]
		t.Run(api+"/"+route, func(t *testing.T) {
			var got string
			switch route {
			case "isTest":
				run := Run(index, Options{
					SelectedClasses: []string{"ReviewMarkerTest"}, SelectedMethod: "customMarker",
					NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict,
				})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("missing marker test: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || problem.Type != "System.AssertException" {
					t.Fatalf("missing capture assertion: %+v", problem)
				}
				_, got, _ = strings.Cut(problem.Message, "MARKER_CAPS|")
			case "anonymous":
				source, err := os.ReadFile(filepath.Join(dir, "anonymous.apex"))
				if err != nil {
					t.Fatal(err)
				}
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				machine := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).newMachine()
				machine.SetLimitMode(vm.LimitModeStrict)
				result, err := machine.Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				if err := machine.DrainAsync(&result); err != nil {
					t.Fatal(err)
				}
				for _, account := range machine.Org.Objects["Account"].Records {
					name, _ := account.GetField("Name")
					if name.String == "Review marker anonymous" {
						description, _ := account.GetField("Description")
						got = description.String
						break
					}
				}
			}
			if got != want {
				t.Fatalf("start, execute, finish callout caps: native=%q Glade=%q", want, got)
			}
		})
	}
}
