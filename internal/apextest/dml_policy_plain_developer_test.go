package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestDMLPoliciesPlainDeveloperNativeRows(t *testing.T) {
	const fixture = "testdata/conformance/dml_policies"
	rows := readNativeTSV(t, filepath.Join(fixture, "plain_developer/org.tsv"))
	for v := 50; v <= 68; v++ {
		api := fmt.Sprintf("%d.0", v)
		t.Run(api, func(t *testing.T) {
			want := map[string]string{}
			for _, row := range rows {
				if row["api"] == api {
					method := row["method"]
					if method == "" || row["value"] == "" || want[method] != "" {
						t.Fatalf("invalid native row for %q", method)
					}
					want[method] = row["value"]
				}
			}
			if len(want) != 23 {
				t.Fatalf("got %d native rows, want 23", len(want))
			}
			root := t.TempDir()
			for _, part := range []string{"sfdx-project.json", "force-app/main/default/classes", "force-app/main/default/queues", "force-app/main/default/triggers"} {
				copyTree(t, filepath.Join(fixture, "project", part), filepath.Join(root, part), api)
			}
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","orgName":"DML policies"}`)
			opts := Options{SelectedClasses: []string{"DmlPolicyObservationTest", "DmlPolicyRouteObservationTest"}, Parallelism: 1, NoDiskCache: true}
			index := loadTestIndex(t, root)
			var selected []TestCase
			for _, test := range Discover(index, opts) {
				if _, ok := want[test.MethodName]; ok {
					if test.APIVersion != api {
						t.Fatalf("%s uses API %s, want %s", test.MethodName, test.APIVersion, api)
					}
					selected = append(selected, test)
				}
			}
			report := RunCasesContext(t.Context(), index, opts, selected)
			for _, suite := range report.Suites {
				for _, test := range suite.Cases {
					value, ok := want[test.MethodName]
					if !ok || test.Status != testreport.StatusFail || test.Problem == nil || test.Problem.Type != "System.AssertException" {
						t.Fatalf("unexpected result for %s: %+v", test.MethodName, test.Problem)
					}
					expected := "Assertion Failed: OBSERVED|" + test.MethodName + "|" + value
					if got := test.Problem.Message; got != expected {
						t.Errorf("%s: got %q, want %q", test.MethodName, got, expected)
					}
					delete(want, test.MethodName)
				}
			}
			if len(want) != 0 {
				t.Fatalf("missing method results: %v", want)
			}
		})
	}
}
