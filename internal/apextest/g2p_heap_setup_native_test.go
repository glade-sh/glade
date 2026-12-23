package apextest

import (
	"fmt"
	"maps"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// The first seven sweeps precede the all-version one-line startup control.
const allAPISeedSweeps = len(savedHeapSweepBaselines) - 7

func TestSavedHeapSetupNative(t *testing.T) {
	for _, tc := range []struct {
		dir, class, originalAPI, column, prefix string
		count, originalBaseline                 int
	}{
		// Both API 62 submissions reproduce all eleven original readings
		// (g2p_heap_setup_stages/org.tsv:3661–3682). The seed in that org
		// measured 991 bytes, including one for its executable line (rows 3839–3840).
		{"g2p_heap_setup_stages", "HeapSetupStages", "62.0", "bytes", "HEAP|", 11, largerSavedHeapBaseline},
		{"g2p_math_heap", "MathAllocation67", "67.0", "delta", "DELTA|", 8, 0},
	} {
		t.Run(tc.class, func(t *testing.T) {
			dir := filepath.Join("testdata/conformance", tc.dir)
			table := filepath.Join(dir, "org.tsv")
			rows := readNativeTSV(t, table)
			want := (1 + len(savedHeapSweepBaselines)*2*19) * tc.count
			var caseLines []int
			for line, row := range rows {
				if tc.class != "HeapSetupStages" || row["case"] != "sample" {
					caseLines = append(caseLines, line)
				}
			}
			seeds := 0
			if tc.class == "HeapSetupStages" {
				seeds = 2 + allAPISeedSweeps*2*19
			}
			if len(caseLines) != want || len(rows) != want+seeds {
				t.Fatalf("expected %d method and %d startup observations, got %d of %d rows", want, seeds, len(caseLines), len(rows))
			}
			source := readFixtureFile(t, filepath.Join(dir, tc.class+".cls"))
			check := func(t *testing.T, api string, baseline, first, repeats int) {
				t.Helper()
				index := flowRefsIndex(t, api, map[string]string{tc.class: source}, nil)
				actual := savedHeapCases(t, index, tc.class, tc.count, baseline)
				for pass := 0; pass < repeats; pass++ {
					remaining := maps.Clone(actual)
					start := first + pass*tc.count
					for _, line := range caseLines[start : start+tc.count] {
						row := rows[line]
						method := row["case"]
						t.Logf("NATIVE %s internal/apextest/%s:%d %s %s", method, table, line+2, row["route"], row["api"])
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

func TestSavedHeapSetupCalibrationNative(t *testing.T) {
	const table = "testdata/conformance/g2p_heap_setup_stages/org.tsv"
	const api = "62.0"
	const class = "HeapSeedGateTest"
	const source = "@IsTest private class HeapSeedGateTest { @IsTest static void sample() { Integer h=Limits.getHeapSize(); System.assert(false,'seed='+h); } }\n"
	rows := readNativeTSV(t, table)
	samples := make(map[string]map[int]testreport.Case)
	for major := 50; major <= 68; major++ {
		sourceAPI := fmt.Sprintf("%d.0", major)
		index := flowRefsIndex(t, sourceAPI, map[string]string{class: source}, nil)
		samples[sourceAPI] = map[int]testreport.Case{
			174:                     savedHeapCases(t, index, class, 1, 0)["sample"],
			largerSavedHeapBaseline: savedHeapCases(t, index, class, 1, largerSavedHeapBaseline)["sample"],
		}
	}
	seeds := make(map[string]int)
	var originalEntry, latestEntry int
	for i, row := range rows {
		sourceAPI := row["api"]
		if sourceAPI != api && row["case"] != "sample" {
			continue
		}
		reading, err := strconv.Atoi(row["bytes"])
		if err != nil {
			t.Fatal(err)
		}
		switch row["case"] {
		case "entry":
			if originalEntry == 0 {
				originalEntry = reading
			}
			latestEntry = reading
		case "sample":
			seeds[sourceAPI]++
			// The independent API 62 setup entry identifies this org's startup
			// before the one-line seed is compared at its own source API.
			baseline := largerSavedHeapBaseline + latestEntry - originalEntry
			sample, ok := samples[sourceAPI][baseline]
			t.Logf("NATIVE one-line startup sample internal/apextest/%s:%d isTest %s", table, i+2, sourceAPI)
			if !ok || row["route"] != "isTest" || sample.Status != testreport.StatusFail || sample.Problem == nil ||
				sample.Problem.Type != "System.AssertException" || sample.Problem.Message != "Assertion Failed: seed="+row["bytes"] ||
				sample.Problem.ApexStackTrace != "Class.HeapSeedGateTest.sample: line 1, column 1" {
				t.Errorf("line %d: expected seed=%d at the saved sample, got %+v", i+2, reading, sample.Problem)
			}
			// The seed's single executable line retains one byte. The entry
			// method has identical source and live operands in the two orgs.
			if startup := reading - 1 + originalEntry - latestEntry; sourceAPI == api && startup != largerSavedHeapBaseline {
				t.Errorf("historical startup = %d, want %d", startup, largerSavedHeapBaseline)
			}
		}
	}
	for sourceAPI := range samples {
		want := 2 * allAPISeedSweeps
		if sourceAPI == api {
			want += 2 // Two API 62 samples precede the all-version capture.
		}
		if seeds[sourceAPI] != want {
			t.Fatalf("%s: got %d independent startup samples, want %d", sourceAPI, seeds[sourceAPI], want)
		}
	}

	// Compare each replay directly with the historical API 62 rows. The
	// old 1000-byte estimate counted the assertion operands twice.
	const setup = "HeapSetupStages"
	body := readFixtureFile(t, filepath.Join(filepath.Dir(table), setup+".cls"))
	index := flowRefsIndex(t, api, map[string]string{setup: body}, nil)
	for _, tc := range []struct{ start, extra int }{{990, 0}, {1000, 10}} {
		actual := savedHeapCases(t, index, setup, 11, tc.start)
		for i, row := range rows[:11] {
			method := row["case"]
			n, err := strconv.Atoi(row["bytes"])
			if err != nil || row["api"] != api || row["route"] != "isTest" {
				t.Fatalf("%s:%d: invalid original reading %v", table, i+2, row)
			}
			want := "Assertion Failed: HEAP|" + strconv.Itoa(n+tc.extra)
			c, ok := actual[method]
			if !ok || c.Status != testreport.StatusFail || c.Problem == nil ||
				c.Problem.Type != "System.AssertException" || c.Problem.Message != want {
				t.Errorf("%s:%d: startup %d, %s: want %q, got %s %+v", table, i+2, tc.start, method, want, c.Status, c.Problem)
			}
			delete(actual, method)
		}
	}
}
