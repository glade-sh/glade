package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestSetCreatedDateEligibilityNativeConformance(t *testing.T) {
	family := filepath.Join("re_timestamps", "eligibility")
	fixture := filepath.Join("testdata", "conformance", family)
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "api,case,outcome")
	expected := make(map[string]string, len(rows))
	for _, row := range rows {
		expected[row[0]+"/"+row[1]] = row[2]
	}
	if len(expected) != 19*4 || len(rows) != len(expected) {
		t.Fatalf("expected four distinct observations per API, got %d rows", len(rows))
	}
	anonymous, err := os.ReadFile(filepath.Join(fixture, "existing_user.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			index := loadTestIndex(t, reProject(t, family, api))
			run := Run(index, Options{SelectedClasses: []string{"AuditEligibility"}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 3 {
				t.Fatalf("expected three named observations: %+v", run.Summary())
			}
			for _, c := range run.Suites[0].Cases {
				t.Run(c.MethodName, func(t *testing.T) {
					want := expected[api+"/"+c.MethodName]
					if c.Problem == nil || c.Problem.Type+": "+c.Problem.Message != want {
						t.Errorf("got %+v, want %q", c.Problem, want)
					}
				})
			}
			t.Run("outside_test", func(t *testing.T) {
				org := capturedFixtureOrg(t, index, api)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
				_, err := runAnonymousObservation(t, runner, index, string(anonymous), api)
				var ex *vm.RuntimeError
				want := expected[api+"/outside_test"]
				if !errors.As(err, &ex) {
					t.Fatalf("got %v, want %q", err, want)
				}
				if got := ex.Type + ": " + ex.ExceptionMessage(); got != want {
					t.Errorf("got %q, want %q", got, want)
				}
			})
		})
	}
}
