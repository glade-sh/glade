package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestWorkOrderPrefixNativeConformance(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "g2p_work_order_prefix")
	cases := readNativeTSV(t, filepath.Join(fixture, "cases.tsv"))
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 7 || len(rows) != 1+19*len(cases) || strings.Join(rows[0], "/") != "api/id/route/observation" {
		t.Fatalf("incomplete capture: %d cases, %d rows", len(cases), len(rows))
	}
	rows = rows[1:]
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			project := t.TempDir()
			writeFile(t, filepath.Join(project, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			pkg := filepath.Join(project, "force-app", "main", "default")
			for _, probe := range []string{"WorkOrderPrefixImport", "WorkOrderPrefixMissing"} {
				classPath := filepath.Join(pkg, "classes", probe+".cls")
				writeFile(t, classPath, readSavedApexFixture(t, filepath.Join(fixture, probe+".cls")))
				writeFile(t, classPath+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			for _, name := range []string{"PrefixOrders", "PrefixShortPlan", "PrefixExactPlan", "PrefixNoParent"} {
				path := filepath.Join(pkg, "staticresources", name+".resource")
				writeFile(t, path, readSavedApexFixture(t, filepath.Join(fixture, name+".csv")))
				writeFile(t, path+"-meta.xml", "<StaticResource><contentType>text/csv</contentType><cacheControl>Private</cacheControl></StaticResource>")
			}
			index := loadTestIndex(t, project)
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			// The capture driver prepends five helper lines and removes each
			// rejected case before submitting the rest of the batch again.
			var batch string
			line := 6
			for i, c := range cases {
				row := rows[(major-50)*len(cases)+i]
				if len(row) != 4 || row[0] != api || row[1] != c["id"] || row[2] != c["route"] {
					t.Fatalf("unexpected native row %v", row)
				}
				if c["batch"] != batch {
					batch = c["batch"]
					line = 6
				}
				var got string
				switch row[2] {
				case "anonymous":
					body := readSavedApexFixture(t, filepath.Join(fixture, c["source"]))
					source := strings.Repeat("\n", line-1) + "Object r; " + strings.Join(strings.Split(strings.TrimSpace(body), "\n"), " ") + " System.assert(false,'OBS|'+r);"
					checked := sema.AnalyzeAnonymous(index, source, api)
					if checked.HasErrors() {
						got = apexMetadataCompileText(checked.Diagnostics)
					} else {
						program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						_, err = runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
						if err == nil {
							t.Fatal("missing observation")
						}
						got = prefixObservation(t, err.Error())
					}
					if !strings.HasPrefix(row[3], "COMPILE_ERROR\t") {
						line++
					}
				case "istest":
					probe := strings.TrimSuffix(c["source"], ".cls")
					result := Run(index, Options{SelectedClasses: []string{probe}, NoDiskCache: true, Parallelism: 1})
					if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
						t.Fatalf("missing test result: %+v", result.Summary())
					}
					problem := result.Suites[0].Cases[0].Problem
					if problem == nil || problem.Type != "System.AssertException" {
						t.Fatalf("missing test assertion: %+v", problem)
					}
					got = prefixObservation(t, problem.Message)
				default:
					t.Fatalf("unknown route %q", row[2])
				}
				if got != row[3] {
					t.Errorf("%s %s: got %q, native %q", row[2], row[1], got, row[3])
				}
			}
		})
	}
}

func prefixObservation(t *testing.T, message string) string {
	t.Helper()
	_, obs, ok := strings.Cut(message, "OBS|")
	if !ok {
		t.Fatalf("missing probe assertion: %s", message)
	}
	return obs
}
