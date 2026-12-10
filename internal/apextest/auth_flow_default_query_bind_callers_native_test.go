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

func TestAuthFlowDefaultBoundQueryCallerNativeRoutes(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata/conformance/auth_flow_default_query_bind_callers", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	apis := conformanceAPIs50Through68()
	wantRows := 12 * len(apis)
	if len(rows) != 1+wantRows {
		t.Fatalf("native observations=%d, want %d", len(rows)-1, wantRows)
	}
	observed := make(map[string]string, len(rows)-1)
	for _, row := range rows[1:] {
		observed[row[0]+"/"+row[1]+"/"+row[2]] = row[3]
	}
	classify := func(observation string) string {
		switch {
		case observation == "ok":
			return "ok"
		case strings.HasPrefix(observation, "System.QueryException: No such column"):
			return "query"
		case strings.HasPrefix(observation, "System.SecurityException: Cannot use SYSTEM_MODE"):
			return "security"
		default:
			t.Fatalf("unexpected native observation %q", observation)
			return ""
		}
	}
	for _, api := range apis {
		for _, field := range []string{"FlowDefaultAccountId", "FlowDefaultProfileId"} {
			for _, route := range []string{"query", "locator", "count"} {
				key := field + "/" + route
				namedWant := classify(observed[api+"/istest/"+key])
				anonymousWant := classify(observed[api+"/anonymous/"+key])
				t.Run(api+"/"+key, func(t *testing.T) {
					root := t.TempDir()
					writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
					query := "SELECT " + field + " FROM AuthProvider LIMIT 1"
					method := "queryWithBinds"
					switch route {
					case "locator":
						method = "getQueryLocatorWithBinds"
					case "count":
						method = "countQueryWithBinds"
						query = "SELECT COUNT() FROM AuthProvider WHERE " + field + " = null"
					}
					body := func(want string) string {
						return `String outcome='ok'; try { Database.` + method + `('` + query + `',new Map<String,Object>(),AccessLevel.SYSTEM_MODE); } catch(QueryException e) { outcome='query'; } catch(SecurityException e) { outcome='security'; } System.assertEquals('` + want + `',outcome);`
					}
					namedPath := filepath.Join(root, "force-app/main/default/classes/SyntheticBoundNamed.cls")
					writeFile(t, namedPath, "public class SyntheticBoundNamed { public static void sample(){"+body(namedWant)+"} }")
					writeFile(t, namedPath+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
					path := filepath.Join(root, "force-app/main/default/classes/SyntheticBoundTest.cls")
					writeFile(t, path, "@IsTest private class SyntheticBoundTest { @IsTest static void sample(){ SyntheticBoundNamed.sample(); } }")
					writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
					index := loadTestIndex(t, root)
					analysis := sema.Analyze(index)
					anonymous := sema.AnalyzeAnonymous(index, body(anonymousWant), api)
					if index.HasErrors() || analysis.HasErrors() || anonymous.HasErrors() {
						t.Fatalf("compilation: %v %v %v", index.Diagnostics, analysis.Diagnostics, anonymous.Diagnostics)
					}
					org := orgFromIndex(index)
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
					program, err := vm.CompileAnonymousWithOptions(body(anonymousWant), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					named, err := vm.CompileAnonymousWithOptions("SyntheticBoundNamed.sample();", vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					for _, state := range []string{"cold", "warm"} {
						t.Run(state, func(t *testing.T) {
							if _, err := runner.execute(program); err != nil {
								t.Fatal(err)
							}
							if _, err := runner.execute(named); err != nil {
								t.Fatal(err)
							}
							run := Run(index, Options{SelectedClasses: []string{"SyntheticBoundTest"}, SelectedMethod: "sample", NoDiskCache: true, Parallelism: 1})
							if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
								t.Fatalf("project runner: %+v", run.Summary())
							}
						})
					}
				})
			}
		}
	}
}
