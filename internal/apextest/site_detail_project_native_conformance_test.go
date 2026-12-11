package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestSiteDetailProjectNativeConformance(t *testing.T) {
	const fixture = "testdata/site_detail_org"
	native := filepath.Join(fixture, "native")
	reader := csv.NewReader(strings.NewReader(readTestFile(t, filepath.Join(native, "org.tsv"))))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 17 {
		t.Fatalf("expected 16 native rows, got %d", len(rows)-1)
	}
	if !slices.Equal(rows[0], []string{"probe", "api", "route", "observation"}) {
		t.Fatalf("unexpected native TSV header: %q", rows[0])
	}
	observations := make(map[[3]string]string, len(rows)-1)
	for _, row := range rows[1:] {
		key := [3]string{row[0], row[1], row[2]}
		if _, exists := observations[key]; exists {
			t.Fatalf("duplicate native observation for %v", key)
		}
		observations[key] = row[3]
	}
	for _, api := range []string{"62.0", "67.0"} {
		for _, group := range [][]string{{"root", "filter"}, {"keys", "prefixed"}} {
			t.Run(api+"/"+group[0], func(t *testing.T) {
				root := t.TempDir()
				if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "force-app"))); err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"main","default":true}]}`)
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), readTestFile(t, filepath.Join(fixture, "config/project-scratch-def.json")))
				src := filepath.Join(root, "main/default")
				if slices.Contains(group, "prefixed") {
					writeFile(t, filepath.Join(src, "sites/SyntheticPrefixed.site-meta.xml"), readTestFile(t, filepath.Join(native, "SyntheticPrefixed.site-meta.xml")))
				}
				const class = "SiteDetailNativeProbe"
				cls := filepath.Join(src, "classes", class+".cls")
				var body string
				for _, probe := range group {
					body += "{\n" + readTestFile(t, filepath.Join(native, probe+".apex")) + "\n}\n"
				}
				writeFile(t, cls, "@IsTest(SeeAllData=true) private class "+class+" { @IsTest static void capture() {\n"+body+"} }")
				writeFile(t, cls+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")

				index := loadTestIndex(t, root)
				org := projectConformanceOrg(t, index, api)
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				machine.SetOrg(&org)
				result, err := machine.Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				output := map[string][]string{"anonymous": result.Debug}
				run := RunContext(t.Context(), index, Options{
					SelectedClasses: []string{class},
					NoDiskCache:     true,
					Parallelism:     1,
					debugSink:       func(_, _ string, lines []string) { output["istest"] = lines },
				})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("expected one passing Apex test, got %+v", run.Suites)
				}
				for _, route := range []string{"anonymous", "istest"} {
					var want []string
					for _, probe := range group {
						key := [3]string{probe, api, route}
						marker, ok := observations[key]
						if !ok {
							t.Fatalf("missing native observation for %v", key)
						}
						want = append(want, marker)
					}
					if !slices.Equal(output[route], want) {
						t.Errorf("%s: got %q, want %q", route, output[route], want)
					}
				}
			})
		}
	}
}
