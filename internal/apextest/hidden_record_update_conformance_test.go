package apextest

import (
	"context"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func runHiddenRecordUpdateNamed(t *testing.T, index typesys.Index, c gapCase) []testreport.Case {
	t.Helper()

	org, err := orgFromIndexWithError(index)
	if err != nil {
		t.Fatal(err)
	}
	initializeTestOrg(&org)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
	seeder := runner.newMachine()
	seeder.EnableTestContext()
	setup, err := vm.CompileAnonymousWithOptions("HidSetup.run();", vm.CompileOptions{APIVersion: c.api})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := seeder.Execute(setup); err != nil {
		t.Fatalf("seed the captured user's records before running the test: %v", err)
	}

	// The case table names the old in-test stand-ins. Replay the captured
	// SeeAllData classes now that the org contains their prerequisites.
	class, ok := strings.CutSuffix(c.file, "Local")
	if !ok {
		t.Fatalf("unexpected stand-in class %q", c.file)
	}
	opts := Options{SelectedClasses: []string{class + "Test"}, NoDiskCache: true, Parallelism: 1}
	cases := Discover(index, opts)
	if len(cases) == 0 {
		t.Fatal("missing captured test methods")
	}
	methods, methodErrs := compileTestMethodsForIndex(&index, cases)
	programs, programErrs := compileTestInvokePrograms(cases)
	runtimeMethods := indexTestRuntimeMethods(methods)
	runner.base.SetTestPrivateRecordBaseline(seeder.Org)
	counters := newRunPerfCounters(false)
	results := make([]testreport.Case, 0, len(cases))
	for _, testCase := range cases {
		if !testCase.SeeAllData {
			t.Fatal("captured test must use SeeAllData")
		}
		key := testCaseKey(testCase)
		result := runCase(context.Background(), testCase, methods[key], runtimeMethods[testMethodSourceKey(testCase.ClassName, testCase.File)], methodErrs[key], programs[key], programErrs[key], runner.base, nil, nil, nil, *seeder.Org, 0, opts, true, nil, counters)
		results = append(results, result)
	}
	return results
}
