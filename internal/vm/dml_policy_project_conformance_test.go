package vm_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// The two native runs use the same Apex, observers and queue. The second run
// also deploys the project's matching, duplicate and assignment rules.
func TestDMLPolicyProjectRuleConfigurations(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/dml_policies"
	rows := executionCaptureTable(t, fixture, "rule_configurations/org.tsv", "api|method|standard|configured")
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for col, rules := range []string{"standard", "configured"} {
			t.Run(api+"/"+rules, func(t *testing.T) {
				t.Cleanup(apextest.InvalidateRuntimeCaches)
				want := make(map[string]string)
				for _, row := range rows {
					if row[0] == api {
						if _, exists := want[row[1]]; exists {
							t.Fatalf("duplicate native method %s", row[1])
						}
						want[row[1]] = row[2+col]
					}
				}
				if len(want) != 23 {
					t.Fatalf("missing native methods at API %s: got %d", api, len(want))
				}
				root := t.TempDir()
				if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
					t.Fatal(err)
				}
				metadata := filepath.Join(root, "force-app/main/default")
				if rules == "standard" {
					for _, dir := range []string{"matchingRules", "duplicateRules", "assignmentRules"} {
						if err := os.RemoveAll(filepath.Join(metadata, dir)); err != nil {
							t.Fatal(err)
						}
					}
				}
				components, err := filepath.Glob(filepath.Join(metadata, "*", "*-meta.xml"))
				if err != nil {
					t.Fatal(err)
				}
				for _, path := range append(components, filepath.Join(root, "sfdx-project.json")) {
					body, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if bytes.Contains(body, []byte("67.0")) {
						if err := os.WriteFile(path, bytes.ReplaceAll(body, []byte("67.0"), []byte(api)), 0644); err != nil {
							t.Fatal(err)
						}
					}
				}
				p := mustLoadProject(t, root)
				s, err := schema.LoadProject(p)
				if err != nil {
					t.Fatal(err)
				}
				index := typesys.Build(p, s)
				opts := apextest.Options{
					SelectedClasses: []string{"DmlPolicyObservationTest", "DmlPolicyRouteObservationTest"},
					NoDiskCache:     true, Parallelism: 1,
				}
				tests := slices.DeleteFunc(apextest.Discover(index, opts), func(test apextest.TestCase) bool {
					_, captured := want[test.MethodName]
					return !captured
				})
				for _, test := range tests {
					if test.APIVersion != api {
						t.Fatalf("%s compiled at API %s", test.MethodName, test.APIVersion)
					}
				}
				report := apextest.RunCasesContext(t.Context(), index, opts, tests)
				for _, suite := range report.Suites {
					for _, test := range suite.Cases {
						name := test.MethodName
						observation, ok := want[name]
						if !ok || test.Problem == nil || !strings.HasSuffix(test.Problem.Type, "AssertException") {
							t.Fatalf("%s: expected an observation assertion, got %+v", name, test.Problem)
						}
						expected := "Assertion Failed: OBSERVED|" + name + "|" + observation
						if test.Problem.Message != expected {
							t.Errorf("%s: got %q, want %q", name, test.Problem.Message, expected)
						}
						delete(want, name)
					}
				}
				if len(want) != 0 {
					t.Fatalf("missing observations: %v", want)
				}
			})
		}
	}
}
