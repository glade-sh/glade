package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestNamedHeapThrowMessages(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "heap_throw_point")
	want := map[string]map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "recapture", "org.tsv")) {
		api, method := row["api"], row["method"]
		if want[api] == nil {
			want[api] = map[string]map[string]string{}
		}
		if want[api][method] != nil {
			t.Fatalf("duplicate capture %s/%s", api, method)
		}
		want[api][method] = row
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		if len(want[api]) != 6 {
			t.Fatalf("want six native methods at API %s", api)
		}
		for _, profile := range []struct{ column, settings string }{
			{"native_grid", ""},
			{"native_recapture", "test:\n  heapBaselineBytes: 990\n"},
		} {
			t.Run(api+"/"+profile.column, func(t *testing.T) {
				project := t.TempDir()
				copyTree(t, filepath.Join(root, "project"), project, api)
				if profile.settings != "" {
					writeFile(t, filepath.Join(project, "glade.yml"), profile.settings)
				}
				index := loadTestIndex(t, project)
				for _, method := range []string{"listSync", "mapSync", "listFuture", "mapFuture", "listQueueable", "mapQueueable"} {
					report := Run(index, Options{LimitMode: vm.LimitModeStrict, SelectedClasses: []string{"HeapLimitThrowTest"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
					if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
						t.Fatalf("%s: expected one test case", method)
					}
					c := report.Suites[0].Cases[0]
					if c.Status != testreport.StatusFail || c.Problem == nil {
						t.Fatalf("%s: expected heap failure, got %s", method, c.Status)
					}
					if got, expected := c.Problem.Type+": "+c.Problem.Message, want[api][method][profile.column]; got != expected {
						t.Errorf("%s: got %s, want %s", method, got, expected)
					}
				}
			})
		}
	}
}

func TestNamedHeapStartupControls(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "heap_throw_point")
	captures := readNativeTSV(t, filepath.Join(root, "recapture", "seed", "org.tsv"))
	const gate = "@IsTest private class HeapSeedGateTest { @IsTest static void sample() { Integer h=Limits.getHeapSize(); System.assert(false,'seed='+h); } @IsTest static void accept() { HeapLimitProbe.grow('list',50000000); System.assertEquals(true,HeapLimitProbe.complete); System.assertEquals(499,HeapLimitProbe.count); } }"
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			project := t.TempDir()
			copyTree(t, filepath.Join(root, "project"), project, api)
			classes := filepath.Join(project, "force-app", "main", "default", "classes")
			for _, name := range []string{"HeapSeedTest", "HeapSeedWorker", "HeapSeedGateTest"} {
				copyTree(t, filepath.Join(classes, "HeapLimitProbe.cls-meta.xml"), filepath.Join(classes, name+".cls-meta.xml"), api)
				dst := filepath.Join(classes, name+".cls")
				if name == "HeapSeedGateTest" {
					writeFile(t, dst, gate)
				} else {
					copyTree(t, filepath.Join(root, "recapture", "controls", name+".cls"), dst, api)
				}
			}
			index := loadTestIndex(t, project)
			controls := 0
			for _, row := range captures {
				if row["api"] != api || row["class"] == "HeapLimitThrowTest" {
					continue
				}
				controls++
				report := Run(index, Options{LimitMode: vm.LimitModeStrict, SelectedClasses: []string{row["class"]}, SelectedMethod: row["method"], NoDiskCache: true, Parallelism: 1})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
					t.Fatalf("%s: expected one test case", row["method"])
				}
				c := report.Suites[0].Cases[0]
				got := "Pass"
				if c.Status != testreport.StatusPass {
					if c.Status != testreport.StatusFail || c.Problem == nil {
						t.Fatalf("%s: unexpected status %s", row["method"], c.Status)
					}
					got = c.Problem.Type + ": " + c.Problem.Message
				}
				if got != row["outcome"] {
					t.Errorf("%s: got %s, want %s", row["method"], got, row["outcome"])
				}
			}
			if controls != 8 {
				t.Fatalf("got %d control rows, want eight", controls)
			}
		})
	}
}

func TestNamedHeapThrowAfterStartupCacheRestore(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(ResetPerfCounters)

	root := filepath.Join("testdata", "conformance", "heap_throw_point")
	const api, method = "67.0", "mapQueueable"
	var want string
	for _, row := range readNativeTSV(t, filepath.Join(root, "recapture", "org.tsv")) {
		if row["api"] == api && row["method"] == method {
			want = row["native_grid"]
			break
		}
	}
	if want == "" {
		t.Fatal("missing native heap exception")
	}
	project := t.TempDir()
	copyTree(t, filepath.Join(root, "project"), project, api)
	index := loadTestIndex(t, project)
	opts := Options{LimitMode: vm.LimitModeStrict, SelectedClasses: []string{"HeapLimitThrowTest"}, SelectedMethod: method, Parallelism: 1, PerfCounters: true}
	for _, route := range []string{"cold", "warm"} {
		InvalidateRuntimeCaches()
		ResetPerfCounters()
		report := Run(index, opts)
		if hits := SnapshotPerfCounters().Phases.DiskCacheHits; (hits > 0) != (route == "warm") {
			t.Fatalf("%s run recorded %d disk cache hits", route, hits)
		}
		if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
			t.Fatalf("%s: expected one test case", route)
		}
		c := report.Suites[0].Cases[0]
		if c.Status != testreport.StatusFail || c.Problem == nil {
			t.Fatalf("%s: expected heap failure, got %s", route, c.Status)
		}
		if got := c.Problem.Type + ": " + c.Problem.Message; got != want {
			t.Errorf("%s: got %s, want %s", route, got, want)
		}
	}
}
