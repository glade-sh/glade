package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// A static SOQL for-loop whose query binds an Apex variable in WHERE and runs
// in user mode reports a root custom field the user cannot read as the
// generated bind error, with no inaccessible-field map. The same query
// assigned to a list, without a bind, or through Database.query keeps the
// missing-column QueryException. See docs/soql-for-loop-bind-field-denial.md.
//
// NATIVE soql-for-loop-bind-denial testdata/conformance/soql_for_loop_bind_denial/org.tsv:2 istest 50.0
// NATIVE soql-for-loop-bind-denial testdata/conformance/soql_for_loop_bind_denial/org.tsv:3 istest 66.0
// NATIVE soql-for-loop-bind-denial testdata/conformance/soql_for_loop_bind_denial/org.tsv:4 istest 67.0
// NATIVE soql-for-loop-bind-denial testdata/conformance/soql_for_loop_bind_denial/org.tsv:5 istest 68.0
// NATIVE soql-for-loop-bind-denial testdata/conformance/soql_for_loop_bind_denial/org.tsv:10 anonymous 50.0
// NATIVE soql-for-loop-bind-denial testdata/conformance/soql_for_loop_bind_denial/org.tsv:11 anonymous 66.0
// NATIVE soql-for-loop-bind-denial testdata/conformance/soql_for_loop_bind_denial/org.tsv:12 anonymous 67.0
// NATIVE soql-for-loop-bind-denial testdata/conformance/soql_for_loop_bind_denial/org.tsv:13 anonymous 68.0

const (
	soqlForLoopBindFixture = "testdata/conformance/soql_for_loop_bind_denial"
	soqlForLoopBindHeader  = "id,api,route,compiled,success,outcome,class_api,trigger_api,residue"
)

var soqlForLoopBindMethod = regexp.MustCompile(`(?:^|; )([A-Za-z]+)=(Pass|Fail)`)

// soqlForLoopBindOutcomes splits one istest outcome into "Pass" or
// "<type>: <message>" per method.
func soqlForLoopBindOutcomes(t *testing.T, outcome string) map[string]string {
	t.Helper()
	outcome = nativeOutcome(outcome)
	marks := soqlForLoopBindMethod.FindAllStringSubmatchIndex(outcome, -1)
	out := map[string]string{}
	for i, mark := range marks {
		end := len(outcome)
		if i+1 < len(marks) {
			end = marks[i+1][0]
		}
		method, status := outcome[mark[2]:mark[3]], outcome[mark[4]:mark[5]]
		if _, dup := out[method]; dup {
			t.Fatalf("duplicate native method %s", method)
		}
		if status == "Pass" {
			out[method] = "Pass"
			continue
		}
		if mark[1] >= end {
			t.Fatalf("empty native failure for %s", method)
		}
		out[method] = outcome[mark[1]+1 : end]
	}
	return out
}

func TestSOQLForLoopBindFieldDenialNativeConformance(t *testing.T) {
	rows := readReleaseGateTSV(t, filepath.Join(soqlForLoopBindFixture, "org.tsv"), soqlForLoopBindHeader)
	seen := map[string]bool{}
	for _, row := range rows {
		if row[0] != "loop_probe" {
			continue
		}
		api := row[1]
		if row[2] != "istest" || row[3] != "true" || row[6] != api || seen[api] {
			t.Fatalf("unexpected native istest row: %v", row)
		}
		seen[api] = true
		want := soqlForLoopBindOutcomes(t, row[5])
		if len(want) != 17 {
			t.Fatalf("%s: expected 17 native methods, found %d", api, len(want))
		}
		t.Run(api, func(t *testing.T) {
			root := flowObserverProject(t, filepath.Join(soqlForLoopBindFixture, "project"), api)
			report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"TvLoopProbeTest"}, NoDiskCache: true, Parallelism: 1})
			got := map[string]string{}
			for _, suite := range report.Suites {
				for _, result := range suite.Cases {
					if result.Problem == nil {
						got[result.MethodName] = "Pass"
						continue
					}
					got[result.MethodName] = result.Problem.Type + ": " + result.Problem.Message
				}
			}
			for method, expected := range want {
				t.Run(method, func(t *testing.T) {
					if got[method] != expected {
						t.Fatalf("native=%q\nGlade =%q", expected, got[method])
					}
				})
			}
			if len(got) != len(want) {
				t.Fatalf("Glade ran %d methods for %d native observations", len(got), len(want))
			}
		})
	}
	for _, api := range []string{"50.0", "66.0", "67.0", "68.0"} {
		if !seen[api] {
			t.Fatalf("missing native istest row at %s", api)
		}
	}
}

// The anonymous caller does not change the rule: the loop runs in the saved
// helper class at that class's API version.
func TestSOQLForLoopBindFieldDenialAnonymousHelperNativeConformance(t *testing.T) {
	rows := readReleaseGateTSV(t, filepath.Join(soqlForLoopBindFixture, "org.tsv"), soqlForLoopBindHeader)
	source, err := os.ReadFile(filepath.Join(soqlForLoopBindFixture, "anon_helper_loop_bind.apex"))
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, row := range rows {
		if row[0] != "anon_helper_loop_bind" {
			continue
		}
		api := row[1]
		if row[2] != "anonymous" || row[3] != "True" || row[4] != "True" {
			t.Fatalf("unexpected native anonymous row: %v", row)
		}
		seen++
		t.Run(api, func(t *testing.T) {
			root := flowObserverProject(t, filepath.Join(soqlForLoopBindFixture, "project"), api)
			got := runAnonymousRouteProbe(t, loadTestIndex(t, root), api, string(source))
			if want := "Assertion Failed: " + nativeOutcome(row[5]); got != want {
				t.Fatalf("native=%q\nGlade =%q", want, got)
			}
		})
	}
	if seen != 4 {
		t.Fatalf("expected 4 native anonymous helper rows, found %d", seen)
	}
}
