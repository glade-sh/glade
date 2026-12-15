package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestTemplateMailRequestNativeConformance(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "template_mail_request")
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	cases := readNativeTSV(t, filepath.Join(fixture, "cases.tsv"))
	apis := conformanceAPIs50Through68()
	if len(cases) != 9 || len(rows) != len(apis)*len(cases) {
		t.Fatalf("incomplete fixture: %d cases, %d native observations", len(cases), len(rows))
	}
	anonymous := readSavedApexFixture(t, filepath.Join(fixture, "anonymous.apex"))
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			want := make(map[string]string)
			for _, row := range rows {
				if row["api"] == api {
					want[row["route"]+"/"+row["case"]] = row["observation"]
				}
			}
			for _, c := range cases {
				if want[c["route"]+"/"+c["case"]] == "" {
					t.Fatalf("missing native row for %s/%s", c["route"], c["case"])
				}
			}

			root := copyNativeBehaviorProject(t, filepath.Join(fixture, "project"), api)
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{"TemplateMailProbe"}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 8 {
				t.Fatalf("expected eight named observations: %+v", run.Summary())
			}
			for _, c := range run.Suites[0].Cases {
				key := "isTest/" + c.MethodName
				expected, found := want[key]
				if !found || c.Problem == nil || c.Problem.Type != "System.AssertException" {
					t.Fatalf("unexpected test outcome for %s: %+v", key, c.Problem)
				}
				if c.Problem.Message != "Assertion Failed: OBS|"+expected {
					t.Errorf("%s: Salesforce %s, Glade %s", key, expected, c.Problem.Message)
				}
				delete(want, key)
			}

			program, err := vm.CompileAnonymousWithOptions(anonymous, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			result, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
			if err != nil {
				t.Fatal(err)
			}
			if len(want) != 1 || len(result.Debug) != 1 || result.Debug[0] != "OBS|"+want["anonymous/directBoth"] {
				t.Errorf("anonymous: Salesforce %v, Glade %v", want, result.Debug)
			}
		})
	}
}
