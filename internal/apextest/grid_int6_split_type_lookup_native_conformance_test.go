package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestGridInt6SplitTypeLookupNativeConformance(t *testing.T) {
	// Grid int6 chunk 04, methodfixture-20db2c2b3ca3701b3c30ae55 (splitNested).
	// The saved API 50–59 tests found the public nested class and constructed
	// it. The reflection_construction native matrix covers API 62 and 67.
	const helper = "ReflectConstructionProbe"
	const testClass = "ReflectConstructionProbeTest"
	const native = `{"value":7,"created":true,"type":"ReflectConstructionProbe.Plain","missing":false}`
	root := "testdata/conformance/reflection_construction/project/force-app/main/default/classes"
	classes := map[string]string{
		helper:    readFixtureFile(t, filepath.Join(root, helper+".cls")),
		testClass: readFixtureFile(t, filepath.Join(root, testClass+".cls")),
	}
	for version := 50; version <= 59; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			index := listSObjectCastIndex(t, api, classes)
			run := Run(index, Options{
				SelectedClasses: []string{testClass}, SelectedMethod: "splitNested", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one selected probe, got %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatalf("missing assertion observation, got %+v", problem)
			}
			compareMethodObservation(t, native, problem.ResultMessage())
		})
	}
}
