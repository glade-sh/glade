package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE child semi-join matrix: testdata/conformance/child_semijoin_matrix/{a,b,c}/org.tsv,
// 62.0 and 67.0, anonymous and istest. Accepted cells: ID or reference field IN or NOT IN
// a single-field subquery in a child WHERE, with 0, 1, 2 or 5 sibling child queries, no
// LIMIT, LIMIT 1 or LIMIT 2, with or without scalar conjuncts, and two joins in one child
// WHERE, mixed IN and NOT IN pairs, three-term conjunctions, LIMIT 3 and 50, scalar
// operands (dotted field, text !=, boolean, bind) and a parent scalar WHERE. Rejected cells: a semi-join with OR, and inside a nested group.
func TestChildSemiJoinMatrixNativeConformance(t *testing.T) {
	testChildSemiJoinMatrixAtAPI(t, "62.0")
}

func TestChildSemiJoinMatrixNativeConformance67(t *testing.T) {
	testChildSemiJoinMatrixAtAPI(t, "67.0")
}

func testChildSemiJoinMatrixAtAPI(t *testing.T, sourceAPI string) {
	const base = "testdata/conformance/child_semijoin_matrix"
	classes := map[string]string{}
	cases, err := readTSV(filepath.Join(base, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases[1:] {
		classes[c[0]] = c[2]
	}
	seen := map[string]bool{}
	// Each anonymous project consists solely of this config. Keep its
	// frozen runner for the API. Each row still gets a private machine.
	owner := t
	var anonymousRunner *conformanceRunner
	writeProject := func(t *testing.T, root, api string) {
		t.Helper()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	}
	for _, part := range []string{"a", "b", "c"} {
		rows, err := readTSV(filepath.Join(base, part, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		for i, row := range rows[1:] {
			id, api, route := row[0], row[1], row[2]
			if strings.HasPrefix(row[8], "tainted:") {
				continue
			}
			key := id + "/" + api
			if seen[key] {
				t.Fatalf("duplicate clean native row %s", key)
			}
			seen[key] = true
			if api != "62.0" && api != "67.0" {
				t.Fatalf("unregistered native API %q", api)
			}
			if api != sourceAPI {
				continue
			}
			accepted := row[3] == "True" || row[3] == "true"
			name := fmt.Sprintf("%s/%s:%d NATIVE %s %s %s", part, id, i+2, route, api, map[bool]string{true: "accepted", false: "rejected"}[accepted])
			t.Run(name, func(t *testing.T) {
				if accepted {
					if (route == "anonymous" && (row[4] != "True" || row[5] != "R=pass")) || (route == "istest" && (row[4] != "Passed" || row[5] != "run=Pass")) {
						t.Fatalf("unexpected native row: %q", row)
					}
				}
				if route == "istest" {
					root := t.TempDir()
					writeProject(t, root, api)
					class := classes[id]
					b, err := os.ReadFile(filepath.Join(base, "force-app/main/default/classes", class+".cls"))
					if err != nil {
						t.Fatal(err)
					}
					writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls"), string(b))
					writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
					index := loadTestIndex(t, root)
					run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
					s := run.Summary()
					if accepted && (s.Total != 1 || s.Passed != 1) {
						t.Fatalf("result: %+v; %s", s, firstRunProblem(run))
					}
					if !accepted && s.Passed != 0 {
						t.Fatalf("native rejected this class, Glade passed: %+v", s)
					}
					return
				}
				body, err := os.ReadFile(filepath.Join(base, classes[id]))
				if err != nil {
					t.Fatal(err)
				}
				if anonymousRunner == nil {
					root := owner.TempDir()
					writeProject(t, root, api)
					index := loadTestIndex(t, root)
					org := orgFromIndex(index)
					org.APIVersion = api
					anonymousRunner = newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				}
				program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
				if err == nil {
					_, err = anonymousRunner.newMachine().Execute(program)
				}
				if accepted && err != nil {
					t.Fatal(err)
				}
				if !accepted && err == nil {
					t.Fatal("native rejected this source, Glade accepted it")
				}
			})
		}
	}
	if len(seen) != 148 {
		t.Fatalf("clean native cells: %d, want 148 (37 cases on two routes and two APIs)", len(seen))
	}
}

func readTSV(path string) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	return r.ReadAll()
}
