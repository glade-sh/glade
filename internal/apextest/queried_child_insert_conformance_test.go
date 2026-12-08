package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestQueriedChildInsertNativeConformance(t *testing.T) {
	const family = "testdata/conformance/queried_child_insert"
	probe, err := os.ReadFile(filepath.Join(family, "DynamicChildProbe.cls"))
	if err != nil {
		t.Fatal(err)
	}
	cases := readNativeTSV(t, filepath.Join(family, "cases.tsv"))
	rows := readNativeTSV(t, filepath.Join(family, "org.tsv"))
	if len(cases) != 9 || len(rows) != 194 {
		t.Fatalf("incomplete capture: %d cases and %d observations", len(cases), len(rows))
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			classes := filepath.Join(root, "force-app/main/default/classes")
			writeClass := func(name, source string) {
				writeFile(t, filepath.Join(classes, name+".cls"), source)
				writeFile(t, filepath.Join(classes, name+".cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			writeClass("DynamicChildProbe", string(probe))
			var tests strings.Builder
			tests.WriteString("@IsTest private class DynamicChildProbeTest {\n")
			bodies := make(map[string]string)
			for _, c := range cases {
				if c["api"] != api {
					continue
				}
				var body strings.Builder
				fmt.Fprintf(&body, "DynamicChildProbe.%s;\n", c["call"])
				n := 0
				for _, row := range rows {
					if row["api"] == api && row["method"] == c["method"] {
						expected := row["operation"] + "|" + row["outcome"]
						fmt.Fprintf(&body, "System.assertEquals(%s,DynamicChildProbe.observed[%d]);\n", conformanceApexString(expected), n)
						n++
					}
				}
				if n == 0 || strconv.Itoa(n) != c["rows"] {
					t.Fatalf("%s: found %d rows, expected %s", c["method"], n, c["rows"])
				}
				fmt.Fprintf(&body, "System.assertEquals(%d,DynamicChildProbe.observed.size());\n", n)
				bodies[c["method"]] = body.String()
				fmt.Fprintf(&tests, "@IsTest static void %s() {\n%s}\n", c["method"], body.String())
			}
			writeClass("DynamicChildProbeTest", tests.String()+"}")
			index := loadTestIndex(t, root)
			t.Run("named", func(t *testing.T) {
				run := Run(index, Options{SelectedClasses: []string{"DynamicChildProbeTest"}, NoDiskCache: true, Parallelism: 1})
				if summary := run.Summary(); summary.Total != 3 || summary.Passed != 3 {
					t.Fatalf("%+v: %s", summary, firstRunProblem(run))
				}
			})
			org := capturedFixtureOrg(t, index, api)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
			for method, body := range bodies {
				t.Run("anonymous/"+method, func(t *testing.T) {
					program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					if _, err := runner.execute(program); err != nil {
						t.Fatal(err)
					}
				})
			}
		})
	}
}
