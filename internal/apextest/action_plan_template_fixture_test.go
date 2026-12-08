package apextest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestActionPlanTemplateFixture(t *testing.T) {
	root := filepath.Join("testdata", "action_plan_template_fixture")
	index := loadTestIndex(t, root)
	opts := Options{SelectedClasses: []string{"ActionPlanTemplateFixtureTest"}, SelectedMethod: "requiresPublishedTemplate", NoDiskCache: true, Parallelism: 1}
	cases := Discover(index, opts)
	if len(cases) != 1 || !cases[0].SeeAllData {
		t.Fatal("expected one SeeAllData fixture test")
	}
	tc := cases[0]
	key := testCaseKey(tc)
	methods, methodErrors := compileTestMethodsForIndex(&index, cases)
	programs, programErrors := compileTestInvokePrograms(cases)
	runtimeMethods := indexTestRuntimeMethods(methods)[testMethodSourceKey(tc.ClassName, tc.File)]

	file, err := os.Open(filepath.Join(root, "published.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	fixture, err := storage.ReadFixture(file)
	if err != nil {
		t.Fatal(err)
	}

	org, err := orgFromIndexWithError(index)
	if err != nil {
		t.Fatal(err)
	}
	initializeTestOrg(&org)
	runProbe := func(t *testing.T, seed storage.OrgState) testreport.Case {
		t.Helper()
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &seed, LinkProject: true})
		runner.base.SetTestPrivateRecordBaseline(&seed)
		return runCase(t.Context(), tc, methods[key], runtimeMethods, methodErrors[key], programs[key], programErrors[key],
			runner.base, nil, nil, nil, runner.newOrg(), 0, opts, false, nil, newRunPerfCounters(false))
	}
	t.Run("empty", func(t *testing.T) {
		result := runProbe(t, org)
		const want = "Assertion Failed: This test requires a seeded template"
		if result.Status != testreport.StatusFail || result.Problem == nil || result.Problem.Type != "System.AssertException" || result.Problem.Message != want {
			t.Fatalf("expected the missing-template assertion, got %s: %+v", result.Status, result.Problem)
		}
	})
	t.Run("published", func(t *testing.T) {
		if err := storage.ApplyFixture(&org, fixture); err != nil {
			t.Fatal(err)
		}
		result := runProbe(t, org)
		if result.Status != testreport.StatusPass {
			t.Fatalf("published template control: %s: %+v", result.Status, result.Problem)
		}
	})
}
