package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSOQLDuplicateProjectionNativeConformance(t *testing.T) {
	rows := readReleaseGateTSV(t, filepath.Join("testdata", "conformance", "soql_duplicate_projection", "org.tsv"), "api,route,query,observation")
	if len(rows) != 48 {
		t.Fatalf("native SOQL observations: got %d rows, want 48", len(rows))
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			index := typesys.Build(project.Project{Root: root}, schema.Schema{})
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			const className = "DuplicateProjectionProbe"
			var saved strings.Builder
			saved.WriteString("@IsTest private class " + className + " {\n")
			var anonymousCount, savedCount int
			for i, row := range rows {
				if row[0] != api {
					continue
				}
				body := "String result = 'accepted';\n" +
					"try { Database.query(" + conformanceApexString(row[2]) + "); }\n" +
					"catch (QueryException e) { result = e.getMessage(); }\n" +
					"System.assertEquals(" + conformanceApexString(row[3]) + ", result);\n"
				switch row[1] {
				case "anonymous":
					anonymousCount++
					t.Run(row[2], func(t *testing.T) {
						program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						if _, err := runner.execute(program); err != nil {
							t.Fatal(err)
						}
					})
				case "isTest":
					fmt.Fprintf(&saved, "@IsTest static void observed%d() {\n%s}\n", i, body)
					savedCount++
				default:
					t.Fatalf("unknown native route %s", row[1])
				}
			}
			if anonymousCount != 8 || savedCount != 8 {
				t.Fatalf("native SOQL observations: %d anonymous and %d saved, want eight of each", anonymousCount, savedCount)
			}
			saved.WriteString("}\n")
			source := filepath.Join(root, className+".cls")
			writeFile(t, source, saved.String())
			writeFile(t, source+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			index = typesys.Build(project.Project{Root: root, ApexFiles: []string{source}}, schema.Schema{})
			run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			if summary := run.Summary(); summary.Total != savedCount || summary.Passed != savedCount {
				t.Fatalf("saved SOQL replay: %+v, expected %d passes: %s", summary, savedCount, firstRunProblem(run))
			}
		})
	}
}
