package apextest

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Compare the same saved Apex observation to both Salesforce measurements.
// Only the elapsed milliseconds and the two pairs of adjacent-read counts vary.
func TestSavedClockDebugNativeRuns(t *testing.T) {
	const dir = "testdata/conformance/system_now_back_to_back"
	const class = "ClockCapture"
	classes := map[string]string{
		"NowPairProbe": readTestFile(t, dir+"/project/force-app/main/default/classes/NowPairProbe.cls"),
		class:          "@IsTest private class ClockCapture { @IsTest static void probe() { System.debug('OBS|' + JSON.serialize(NowPairProbe.observe())); } }",
	}
	rows := strings.Split(strings.TrimSpace(readTestFile(t, dir+"/saved-debug.tsv")), "\n")[1:]
	if len(rows) != 38 {
		t.Fatalf("got %d clock measurements", len(rows))
	}
	volatile := regexp.MustCompile(`("(?:rawElapsedMs20000|datetimeNowPlusOne|datetimeNowSame|plusOne|sameInSameStatementPairs)":)[0-9]+\b`)
	for i := 0; i < 19; i++ {
		api := fmt.Sprintf("%d.0", 50+i)
		t.Run(api, func(t *testing.T) {
			got, problem := runTier2SavedProbe(t, api, classes, class, "probe")
			if problem != nil || len(got) != 1 {
				t.Fatalf("expected one passing clock observation, got %d lines, problem %v", len(got), problem)
			}
			measurements := []string{strings.ReplaceAll(got[0], "|", "&#124;")}
			for j, run := range []string{"archive", "repeat"} {
				row := strings.SplitN(rows[2*i+j], "\t", 3)
				var debug []string
				if len(row) != 3 || row[0] != api || row[1] != run || json.Unmarshal([]byte(row[2]), &debug) != nil || len(debug) != 1 {
					t.Fatalf("invalid %s measurement", run)
				}
				measurements = append(measurements, debug[0])
			}
			for _, line := range measurements {
				if volatile.ReplaceAllString(line, "${1}N") != volatile.ReplaceAllString(measurements[1], "${1}N") {
					t.Fatal("stable fields or debug serialization differ")
				}
				raw, found := strings.CutPrefix(line, "OBS&#124;")
				var fields map[string]json.RawMessage
				if !found || json.Unmarshal([]byte(raw), &fields) != nil || len(fields) != 10 {
					t.Fatal("invalid observation")
				}
				number := func(key string) int {
					n, err := strconv.Atoi(string(fields[key]))
					if err != nil || n < 0 {
						t.Fatalf("invalid %s measurement", key)
					}
					return n
				}
				ms := number("rawElapsedMs20000")
				if ms == 0 || 20000/ms < 100 {
					t.Fatal("elapsed time disagrees with the observed ge100 rate bucket")
				}
				for _, pair := range [][2]string{{"sameInSameStatementPairs", "plusOne"}, {"datetimeNowSame", "datetimeNowPlusOne"}} {
					same, next := number(pair[0]), number(pair[1])
					if same+next != 300 || next > 2 {
						t.Fatalf("adjacent read counts %d and %d outside native observations", same, next)
					}
				}
			}
		})
	}
}
