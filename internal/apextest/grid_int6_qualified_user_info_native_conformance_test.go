package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestGridInt6QualifiedUserInfoNativeConformance(t *testing.T) {
	// Grid int6 chunk 03, methodfixture-9e776bb5cfd4bb37b761e42f.
	// The saved API 50–59 test constructs System.UserInfo even with an
	// unknown namespace argument. Use the existing source for this API route.
	const helper = "ReflectConstructionProbe"
	const testClass = "ReflectConstructionProbeTest"
	const native = `{"created":true,"type":"System.UserInfo","missing":false}`
	fixture := "testdata/conformance/reflection_construction/project/force-app/main/default/classes"
	sources := map[string]string{
		helper:    readFixtureFile(t, filepath.Join(fixture, helper+".cls")),
		testClass: readFixtureFile(t, filepath.Join(fixture, testClass+".cls")),
	}
	for version := 50; version <= 59; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			for name, source := range sources {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{testClass}, SelectedMethod: "qualifiedMissingNamespace", NoDiskCache: true, Parallelism: 1,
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
