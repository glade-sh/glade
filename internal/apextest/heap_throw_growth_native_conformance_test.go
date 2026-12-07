package apextest

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSyncHeapGrowthFromCheckpointToThrow(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "heap_throw_point")
	files, err := filepath.Glob(filepath.Join(root, "project", "force-app", "main", "default", "classes", "*.cls"))
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]string{}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		classes[strings.TrimSuffix(filepath.Base(path), ".cls")] = string(data)
	}
	native := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "org.tsv")) {
		native[strings.Join([]string{row["api"], row["route"], row["allocation"], row["phase"]}, "/")] = row["message"]
	}
	for _, api := range []string{"62.0", "67.0"} {
		index := flowRefsIndex(t, api, classes, nil)
		for _, kind := range []string{"list", "map", "blob"} {
			key := api + "/sync/" + kind
			t.Run(key, func(t *testing.T) {
				method := kind + "Sync"
				run := func(class string) string {
					t.Helper()
					report := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict})
					if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
						t.Fatalf("expected one case, got %+v", report.Summary())
					}
					result := report.Suites[0].Cases[0]
					if result.Status != testreport.StatusFail || result.Problem == nil {
						t.Fatalf("expected a native failure, got %+v", result)
					}
					return result.Problem.Type + ": " + result.Problem.Message
				}
				expected := native[key+"/checkpoint50m"]
				observed := run("HeapLimitCheckpointTest")
				count := "499"
				if kind == "blob" {
					count = "500"
				}
				const prefix = "System.AssertException: Assertion Failed: P|HEAP5|kind="
				for _, checkpoint := range []string{expected, observed} {
					if !strings.HasPrefix(checkpoint, prefix+kind+"|route=sync|stage=checkpoint|count="+count+"|") ||
						!strings.HasSuffix(checkpoint, "|payload=100001|complete=true") {
						t.Fatalf("unexpected checkpoint %q", checkpoint)
					}
				}
				// The native starting heap includes an org-specific baseline.
				// Each later sample measures growth within that same execution.
				start := heapCheckpointBytes(t, observed, "start")
				nativeStart := heapCheckpointBytes(t, expected, "start")
				for _, field := range []string{"heap10", "heap20", "heap30", "heap40", "heap50", "last"} {
					got := heapCheckpointBytes(t, observed, field) - start
					want := heapCheckpointBytes(t, expected, field) - nativeStart
					if got != want {
						t.Errorf("%s - start = %d bytes, native %d", field, got, want)
					}
				}
				if kind == "blob" {
					// The native Blob list completes even at the 60 MB payload target.
					return
				}
				growth := func(checkpoint, thrown string) int {
					t.Helper()
					end, ok := strings.CutPrefix(thrown, "System.LimitException: Apex heap size too large: ")
					atThrow, err := strconv.Atoi(end)
					if !ok || err != nil {
						t.Fatalf("unexpected throw %q", thrown)
					}
					return atThrow - heapCheckpointBytes(t, checkpoint, "last")
				}
				want := growth(expected, native[key+"/continue60m"])
				got := growth(observed, run("HeapLimitThrowTest"))
				if got != want {
					t.Errorf("heap growth from final checkpoint to throw = %d bytes, native %d", got, want)
				}
			})
		}
	}
}

func heapCheckpointBytes(t *testing.T, message, field string) int {
	t.Helper()
	_, tail, found := strings.Cut(message, "|"+field+"=")
	value, _, _ := strings.Cut(tail, "|")
	bytes, err := strconv.Atoi(value)
	if !found || err != nil {
		t.Fatalf("invalid %s in heap checkpoint %q", field, message)
	}
	return bytes
}
