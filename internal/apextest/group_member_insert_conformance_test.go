package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestGroupMemberInsertNativeConformance(t *testing.T) {
	const firstAPI, lastAPI = 50, 68
	dir := filepath.Join("testdata", "conformance", "group_member_insert")
	cases := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(cases) != 18 || len(rows) != (lastAPI-firstAPI+1)*len(cases) {
		t.Fatalf("incomplete group membership matrix: %d cases, %d native rows", len(cases), len(rows))
	}
	anonymous, err := os.ReadFile(filepath.Join(dir, "direct.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for version := firstAPI; version <= lastAPI; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := copyPermsetMutingProject(t, filepath.Join(dir, "project"), api)
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatalf("fixture diagnostics: %v", index.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{"ProbeMemberTest"}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(cases)-1 {
				t.Fatalf("named test selection: %+v", run.Summary())
			}
			actual := map[string]string{}
			for _, result := range run.Suites[0].Cases {
				if result.Problem == nil {
					t.Errorf("%s: missing test observation", result.MethodName)
					continue
				}
				if !strings.HasSuffix(result.Problem.Type, "AssertException") {
					actual[result.MethodName] = result.Problem.Type + ": " + result.Problem.Message
					continue
				}
				_, value, ok := strings.Cut(result.Problem.Message, "MEMBER_ROW|")
				if !ok {
					t.Errorf("%s: %s", result.MethodName, result.Problem.Message)
					continue
				}
				actual[result.MethodName] = value
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			program, err := vm.CompileAnonymousWithOptions(string(anonymous), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := runner.execute(program); err != nil {
				t.Fatalf("anonymous direct control: %v", err)
			}
			actual["anonymousDirect"] = "1,1" // Both count assertions passed.
			expected := map[string]string{}
			for _, row := range rows {
				if row["api"] == api {
					expected[row["route"]+"/"+row["id"]] = row["value"]
				}
			}
			for _, c := range cases {
				id := c["id"]
				want, captured := expected[c["route"]+"/"+id]
				got, ran := actual[id]
				if !captured || !ran || got != want {
					t.Errorf("%s: native=%q local=%q", id, want, got)
				}
			}
		})
	}
}
