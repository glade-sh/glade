package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Replay the named test methods with the same rule metadata as the capture.
// The Developer scratch org has the standard Contact duplicate rule enabled.
func TestDMLPolicyRuleContextsNative(t *testing.T) {
	const fixture = "testdata/conformance/dml_policies"
	rows := readScopeRunnerTSV(t, filepath.Join(fixture, "rule_contexts", "org.tsv"), []string{"rules", "api", "class", "method", "observation"})
	for _, rules := range []string{"default", "fixture"} {
		for version := 50; version <= 68; version++ {
			api := fmt.Sprintf("%d.0", version)
			t.Run(rules+"/"+api, func(t *testing.T) {
				want := map[string]string{}
				for _, row := range rows {
					if row[0] == rules && row[1] == api {
						key := row[2] + "." + row[3]
						if _, duplicate := want[key]; duplicate {
							t.Fatalf("duplicate native row for %s", key)
						}
						marker := row[3]
						if row[2] == "PendingWorkObservationTest" {
							marker = strings.ToUpper(marker)
						}
						want[key] = "Assertion Failed: OBSERVED|" + marker + "|" + row[4]
					}
				}
				root := t.TempDir()
				copyTree(t, filepath.Join(fixture, "project"), root, api)
				writeFile(t, filepath.Join(root, "glade.yml"), "duplicateRules:\n  standard: on\n")
				classes := []string{"DmlPolicyRouteObservationTest"}
				expected := 9
				if rules == "default" {
					metadata := filepath.Join(root, "force-app/main/default")
					for _, dir := range []string{"assignmentRules", "matchingRules", "duplicateRules"} {
						if err := os.RemoveAll(filepath.Join(metadata, dir)); err != nil {
							t.Fatal(err)
						}
					}
					for _, dir := range []string{"classes", "objects"} {
						copyTree(t, filepath.Join("testdata/conformance/callout_uncommitted_work/project/force-app/main/default", dir), filepath.Join(metadata, dir), api)
					}
					classes = append(classes, "PendingCalloutObservationTest", "PendingWorkObservationTest")
					expected = 16
				}
				if len(want) != expected {
					t.Fatalf("got %d native rows, want %d", len(want), expected)
				}
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1})
				for _, suite := range run.Suites {
					for _, c := range suite.Cases {
						key := c.ClassName + "." + c.MethodName
						message, captured := want[key]
						if !captured {
							continue
						}
						if c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != "System.AssertException" || c.Problem.Message != message {
							t.Errorf("%s: got %s %+v, want a failed assertion with %q", key, c.Status, c.Problem, message)
						}
						delete(want, key)
					}
				}
				if len(want) != 0 {
					t.Errorf("missing test results for %v", want)
				}
			})
		}
	}
}
