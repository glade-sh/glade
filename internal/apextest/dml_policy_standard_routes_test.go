package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestStandardPolicyAndRollbackRoutes(t *testing.T) {
	const policy = "testdata/conformance/dml_policies"
	const work = "testdata/conformance/callout_uncommitted_work"
	const capture = policy + "/standard_routes"
	const src = "force-app/main/default"
	t.Setenv("GLADE_STANDARD_DUPLICATE_RULES", "on")

	methodCases := make(map[string]string)
	for _, row := range readScopeRunnerTSV(t, capture+"/cases.tsv", []string{"case", "method", "route"}) {
		if row[0] == "" || methodCases[row[1]] != "" || row[2] != "istest" {
			t.Fatalf("invalid case definition: %v", row)
		}
		methodCases[row[1]] = row[0]
	}
	rows := readScopeRunnerTSV(t, capture+"/org.tsv", []string{"api", "case", "value"})
	if len(methodCases) != 17 || len(rows) != 19*17 {
		t.Fatal("incomplete native capture")
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			want := make(map[string]string)
			for _, row := range rows {
				if row[0] == api {
					if _, exists := want[row[1]]; exists {
						t.Fatalf("duplicate capture for %s", row[1])
					}
					want[row[1]] = row[2]
				}
			}
			if len(want) != 17 {
				t.Fatalf("got %d native observations, want 17", len(want))
			}
			root := t.TempDir()
			copyTree(t, policy+"/project/sfdx-project.json", filepath.Join(root, "sfdx-project.json"), api)
			dest := filepath.Join(root, src)
			for _, dir := range []string{"queues", "triggers", "remoteSiteSettings"} {
				copyTree(t, filepath.Join(policy, "project", src, dir), filepath.Join(dest, dir), api)
			}
			copyTree(t, filepath.Join(work, "project", src, "objects"), filepath.Join(dest, "objects"), api)
			classes := filepath.Join(dest, "classes")
			for _, helper := range []struct{ fixture, name string }{
				{policy, "DmlPolicyRouteProbe"}, {policy, "PendingCalloutProbe"}, {work, "PendingWorkProbe"},
			} {
				for _, ext := range []string{".cls", ".cls-meta.xml"} {
					name := helper.name + ext
					copyTree(t, filepath.Join(helper.fixture, "project", src, "classes", name), filepath.Join(classes, name), api)
				}
			}
			const name = "RouteObservationTest"
			copyTree(t, capture+"/"+name+".cls", filepath.Join(classes, name+".cls"), api)
			copyTree(t, filepath.Join(policy, "project", src, "classes", "DmlPolicyRouteObservationTest.cls-meta.xml"), filepath.Join(classes, name+".cls-meta.xml"), api)

			report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{name}, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != len(want) {
				t.Fatalf("unexpected test selection: %+v", report.Summary())
			}
			for _, result := range report.Suites[0].Cases {
				method := result.ClassName + "." + result.MethodName
				key := methodCases[method]
				value, captured := want[key]
				if !captured {
					t.Fatalf("unexpected or duplicate method %s", method)
				}
				message := "Assertion Failed: OBSERVED|" + key + "|" + value
				if result.Status != testreport.StatusFail || result.Problem == nil ||
					result.Problem.Type != "System.AssertException" || result.Problem.Message != message {
					t.Errorf("%s: got %s %+v, want System.AssertException %q", method, result.Status, result.Problem, message)
				}
				delete(want, key)
			}
		})
	}
}
