package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE types_in_trigger_more/org.tsv istest, anonymous, tooling
func TestNativeConformanceTriggerScope(t *testing.T) {
	read := func(file string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("testdata/conformance/types_in_trigger_more", file))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	cases := strings.Split(strings.TrimSpace(read("cases.tsv")), "\n")[1:]
	rows := strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:]
	if len(cases) != 32 || len(rows) != len(cases) {
		t.Fatalf("%d cases, %d observations", len(cases), len(rows))
	}
	position := regexp.MustCompile(`^[0-9]+:[0-9]+ `)
	for _, api := range triggerMethodsAPIs {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			for _, file := range []string{"T.cls", "T.trigger", "Keep.cls", "HeldScope.trigger", "WriteScope.trigger", "ScopeTest.cls"} {
				writeTriggerMethodsSource(t, root, file, read(file), api)
			}
			index := loadTestIndex(t, root)
			want := map[string]string{}
			tools := map[string]bool{}
			for i, line := range rows {
				row := strings.Split(line, "\t")
				c := strings.Split(cases[i], "\t")
				if len(row) != 4 || len(c) != 4 || strings.Join(row[:3], "\t") != strings.Join(c[:3], "\t") {
					t.Fatal("case mismatch", i)
				}
				if row[1] != api {
					continue
				}
				id, route := row[0], row[2]
				if _, duplicate := want[id]; duplicate || tools[id] {
					t.Fatal("duplicate row", id)
				}
				if route == "tooling" {
					tools[id] = true
					got := triggerMethodsCompile(t, id+".trigger", strings.ReplaceAll(c[3], `\n`, "\n"), "", api)
					if position.ReplaceAllString(got, "") != row[3] {
						t.Errorf("%s: got %q, want %q", id, got, row[3])
					}
					continue
				}
				want[id] = strings.ReplaceAll(row[3], `\n`, "\n")
			}
			if len(tools) != 3 {
				t.Fatalf("expected three tooling controls, got %d", len(tools))
			}
			if len(want) != 5 {
				t.Fatalf("expected five runtime observations, got %d", len(want))
			}
			for _, bound := range []bool{false, true} {
				t.Run(fmt.Sprintf("bound=%t", bound), func(t *testing.T) {
					defer vm.SetBoundTier(bound)()
					seen := map[string]bool{}
					check := func(id, got string) {
						t.Helper()
						if seen[id] {
							t.Error("repeated observation", id)
						}
						seen[id] = true
						prefix := "Assertion Failed: "
						if id == "direct" {
							prefix = "System.AssertException: " + prefix
						}
						if want[id] == "" || got != prefix+want[id] {
							t.Errorf("%s: got %q, want %q", id, got, want[id])
						}
					}
					run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
					if run.Summary().Total != 4 || len(run.ExcludedClasses) != 0 || len(run.NotRun) != 0 {
						t.Errorf("%+v excluded %+v not run %+v %s", run.Summary(), run.ExcludedClasses, run.NotRun, firstRunProblem(run))
					}
					for _, suite := range run.Suites {
						for _, c := range suite.Cases {
							got := "passed"
							if c.Problem != nil {
								got = c.Problem.Message
							}
							check(c.MethodName, got)
						}
					}
					machine, err := NewProjectRuntimeForRequest(index)
					if err != nil {
						t.Fatal(err)
					}
					org := orgFromIndex(index)
					org.APIVersion = api
					machine.SetOrg(&org)
					program, err := vm.CompileAnonymousWithOptions(read("direct.apex"), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = machine.Execute(program)
					if err == nil {
						t.Fatal("missing anonymous observation")
					}
					check("direct", err.Error())
					for id := range want {
						if !seen[id] {
							t.Error("missing observation", id)
						}
					}
				})
			}
		})
	}
}
