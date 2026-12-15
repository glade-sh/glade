package apextest

import (
	"fmt"
	"maps"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestSavedHeapSetupNative(t *testing.T) {
	for _, tc := range []struct {
		dir, class, originalAPI, column, prefix string
		count, originalBaseline                 int
	}{
		// The older scratch org retained 816 additional startup bytes, measured
		// independently at the same API in the entry control of both captures.
		{"g2p_heap_setup_stages", "HeapSetupStages", "62.0", "bytes", "HEAP|", 11, largerSavedHeapBaseline},
		{"g2p_math_heap", "MathAllocation67", "67.0", "delta", "DELTA|", 8, 0},
	} {
		t.Run(tc.class, func(t *testing.T) {
			dir := filepath.Join("testdata/conformance", tc.dir)
			table := filepath.Join(dir, "org.tsv")
			rows := readNativeTSV(t, table)
			if want := (1 + len(savedHeapSweepBaselines)*2*19) * tc.count; len(rows) != want {
				t.Fatalf("expected %d observations, got %d", want, len(rows))
			}
			source := readFixtureFile(t, filepath.Join(dir, tc.class+".cls"))
			check := func(t *testing.T, api string, baseline, first, repeats int) {
				t.Helper()
				index := flowRefsIndex(t, api, map[string]string{tc.class: source}, nil)
				actual := savedHeapCases(t, index, tc.class, tc.count, baseline)
				for pass := 0; pass < repeats; pass++ {
					remaining := maps.Clone(actual)
					start := first + pass*tc.count
					for i, row := range rows[start : start+tc.count] {
						method := row["case"]
						t.Logf("NATIVE %s internal/apextest/%s:%d %s %s", method, table, start+i+2, row["route"], row["api"])
						c, ok := remaining[method]
						want := "Assertion Failed: " + tc.prefix + row[tc.column]
						if !ok || c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != "System.AssertException" || c.Problem.Message != want || row["api"] != api || row["route"] != "isTest" {
							t.Errorf("%s: want %q, got %s %+v", method, want, c.Status, c.Problem)
						}
						delete(remaining, method)
					}
					if len(remaining) != 0 {
						t.Errorf("native rows missing for %v", remaining)
					}
				}
			}
			t.Run("original", func(t *testing.T) { check(t, tc.originalAPI, tc.originalBaseline, 0, 1) })
			for major := 50; major <= 68; major++ {
				api := fmt.Sprintf("%d.0", major)
				t.Run(api, func(t *testing.T) {
					for sweep, baseline := range savedHeapSweepBaselines {
						first := (1 + 2*(sweep*19+major-50)) * tc.count
						check(t, api, baseline, first, 2)
					}
				})
			}
		})
	}
}
