package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The semantic check covers all 228 deployments. Run every accepted class too.
// NATIVE inherited-static-names-type/org.tsv:2-229 saved 50.0, 62.0, 67.0, 68.0.
func TestInheritedStaticTypeRuntime(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "inherited-static-names-type")
	var cases []struct {
		ID, Source string
		Helper     bool
	}
	data, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	rows := readRouteRows(t, dir)
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			classes := map[string]string{}
			var methods strings.Builder
			count := 0
			for _, c := range cases {
				if c.Helper {
					classes[c.ID] = c.Source
					continue
				}
				row := routeRowFor(t, rows, c.ID, api)
				if row.fields["compiled"] == "false" {
					continue
				}
				name := "Fwn" + c.ID
				classes[name] = c.Source
				want := strings.ReplaceAll(row.fields["outcome"], "'", `\'`)
				methods.WriteString("@IsTest static void check" + c.ID + "() { System.assertEquals('" + want + "', " + name + ".out()); }\n")
				count++
			}
			if count != 43 {
				t.Fatalf("got %d accepted cases, want 43", count)
			}
			classes["ScopeTest"] = "@IsTest private class ScopeTest {\n" + methods.String() + "}"
			index := flowRefsIndex(t, api, classes, nil)
			inBothTiers(t, func(t *testing.T) {
				run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
				for _, suite := range run.Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
						}
					}
				}
				if s := run.Summary(); s.Total != count || s.Passed != count {
					t.Errorf("expected %d passed, got %+v: %s", count, s, firstRunProblem(run))
				}
			})
		})
	}
}
