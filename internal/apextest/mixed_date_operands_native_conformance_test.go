package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestMixedDateOperandsNativeConformance(t *testing.T) {
	rows := readNativeTSV(t, "testdata/conformance/mixed_date_operands/org.tsv")
	const wantRows = 19 * 2 * 6
	if len(rows) != wantRows {
		t.Fatalf("native observations = %d, want %d", len(rows), wantRows)
	}

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	saved := make(map[string][]string)
	for _, row := range rows {
		if row["route"] == "istest" {
			api := row["api"]
			saved[api] = append(saved[api], "@IsTest static void "+row["case"]+"() { "+mixedDateProbe(row["operator_and_operands"])+" }")
		}
	}
	for api, methods := range saved {
		class := mixedDateSavedClass(api)
		path := filepath.Join(root, "force-app", "main", "default", "classes", class+".cls")
		writeFile(t, path, "@IsTest private class "+class+" {\n"+strings.Join(methods, "\n")+"\n}")
		writeFile(t, path+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
	}

	run := Run(loadTestIndex(t, root), Options{Parallelism: 1, NoDiskCache: true})
	savedResults := make(map[string]testreport.Case)
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			savedResults[result.ClassName+"."+result.MethodName] = result
		}
	}
	for _, row := range rows {
		id, api, route, expected := row["case"], row["api"], row["route"], row["observation"]
		t.Run(api+"/"+route+"/"+id, func(t *testing.T) {
			got := "success"
			switch route {
			case "istest":
				result, ok := savedResults[mixedDateSavedClass(api)+"."+id]
				if !ok {
					t.Fatalf("missing saved test result: %+v", run.Summary())
				}
				if result.Problem != nil {
					got = result.Problem.Type + ": " + result.Problem.Message
				}
			case "anonymous":
				source := mixedDateProbe(row["operator_and_operands"])
				index := typesys.Build(project.Project{Root: t.TempDir(), SourceAPIVersion: api}, gladeschema.Schema{})
				if analysis := sema.AnalyzeAnonymous(index, source, api); analysis.HasErrors() {
					t.Fatalf("anonymous semantics: %v", analysis.Diagnostics)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := runner.execute(program); err != nil {
					got = err.Error()
				}
			default:
				t.Fatalf("unknown native route %q", route)
			}
			if got != expected {
				t.Fatalf("observation = %q, want %q", got, expected)
			}
		})
	}
}

func mixedDateProbe(operand string) string {
	return "Date day = Date.today(); Database.query('SELECT LastName FROM Contact WHERE Birthdate " + operand + "');"
}

func mixedDateSavedClass(api string) string {
	return "MixedDates" + strings.TrimSuffix(api, ".0")
}
