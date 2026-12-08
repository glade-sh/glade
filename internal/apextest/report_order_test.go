package apextest

import (
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestRunReportOrderAcrossWorkerCounts(t *testing.T) {
	previous := runtime.GOMAXPROCS(0)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app", "AlphaOrderTest.cls"), `
@isTest private class AlphaOrderTest {
  @isTest static void only() {}
}
`)
	writeFile(t, filepath.Join(root, "force-app", "ZuluOrderTest.cls"), `
@isTest private class ZuluOrderTest {
  @isTest static void zFirst() {}
  @isTest static void aSecond() {}
}
`)
	index := loadTestIndex(t, root)
	wantSuites := []string{"AlphaOrderTest", "ZuluOrderTest"}
	wantCases := []string{"AlphaOrderTest.only", "ZuluOrderTest.zFirst", "ZuluOrderTest.aSecond"}
	for parallelism := 1; parallelism <= 5; parallelism++ {
		runtime.GOMAXPROCS(parallelism)
		run := Run(index, Options{
			NoDiskCache:     true,
			Parallelism:     parallelism,
			ParallelMethods: true,
			ClassDurationMS: map[string]int64{"AlphaOrderTest": 1, "ZuluOrderTest": 20},
			MethodDurationMS: map[string]int64{
				"ZuluOrderTest.zFirst": 1, "ZuluOrderTest.aSecond": 20,
			},
		})
		var gotSuites, gotCases []string
		for _, suite := range run.Suites {
			gotSuites = append(gotSuites, suite.Name)
			for _, method := range suite.Cases {
				if method.Status != testreport.StatusPass {
					t.Fatalf("workers=%d: case=%+v, want pass", parallelism, method)
				}
				gotCases = append(gotCases, method.ClassName+"."+method.MethodName)
			}
		}
		if !slices.Equal(gotSuites, wantSuites) || !slices.Equal(gotCases, wantCases) {
			t.Fatalf("workers=%d: suites=%v, cases=%v, want suites=%v, cases=%v",
				parallelism, gotSuites, gotCases, wantSuites, wantCases)
		}
	}
}
