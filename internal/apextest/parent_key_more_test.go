package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE parent_key_more/org.tsv:2-433 anonymous and istest 50.0, 62.0, 67.0, 68.0
func TestParentKeyMore(t *testing.T) {
	const dir = "testdata/conformance/parent_key_more"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue,run")
	if len(rows) != 432 {
		t.Fatalf("got %d native rows", len(rows))
	}
	cases := readReleaseGateTSV(t, filepath.Join(dir, "cases.tsv"), "id,route,file,api")
	if len(cases) != 28 {
		t.Fatalf("got %d cases", len(cases))
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		for _, bound := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bound=%v", api, bound), func(t *testing.T) {
				defer vm.SetBoundTier(bound)()
				f := newRouteRowsFixture(t, dir, api)
				answers := map[string]string{}
				for _, suite := range Run(f.index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
					for _, c := range suite.Cases {
						id := c.ClassName + "." + c.MethodName
						if _, seen := answers[id]; seen || c.Problem == nil {
							t.Fatalf("missing or duplicate observation for %s", id)
						}
						answers[id] = c.Problem.Type + ": " + c.Problem.ResultMessage()
					}
				}
				if len(answers) != 27 {
					t.Fatalf("got %d saved methods", len(answers))
				}
				for _, c := range cases {
					if c[1] != "anonymous" {
						continue
					}
					compiled, answer := f.anonymous(c[2])
					if !compiled {
						answer = "compile: " + answer
					}
					answers[c[0]] = answer
				}
				seen := map[[2]string]bool{}
				for _, row := range rows {
					if row[1] != api {
						continue
					}
					id, run := row[0], row[9]
					got, ok := answers[id]
					pair := [2]string{id, run}
					if !ok || seen[pair] || (run != "one" && run != "two") || row[7] != api {
						t.Fatalf("invalid capture %v", row)
					}
					seen[pair] = true
					want := row[5]
					if strings.HasPrefix(id, "ParentKeyMore.") {
						if row[2] != "istest" || row[3] != "true" || row[4] != "Fail" || row[6] != api || row[8] != "n/a" {
							t.Fatalf("invalid saved observation %v", row)
						}
					} else {
						if row[2] != "anonymous" || (row[3] != "True" && row[3] != "False") || row[4] != "False" || (row[6] != api && row[6] != "n/a") || row[8] != "0" {
							t.Fatalf("invalid anonymous observation %v", row)
						}
						if row[3] == "False" {
							want = "compile: " + want
						}
					}
					if got != want {
						t.Errorf("DIFFERS\t%s\t%s\t%s\t%v\t%s\t%s", id, api, run, bound, want, got)
					}
				}
				if len(answers) != 54 || len(seen) != 108 {
					t.Fatalf("%d answers, %d observations", len(answers), len(seen))
				}
			})
		}
	}
}
