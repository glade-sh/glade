package apextest

import (
	"fmt"
	"maps"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

const (
	classHeapBoundaryOriginal = "testdata/conformance/g2p_heap_class_boundary"
	classHeapBoundaryRepeat   = "testdata/conformance/g2p_heap_boundary_repeat"
	historicalHeapRepeats     = 72
	// Each sweep runs both 18-method boundaries, two zero-payload samples and seven operand controls.
	classHeapSweepRows  = 19 * 2 * (18 + 18 + 2 + 7)
	classHeapRepeatRows = historicalHeapRepeats + len(savedHeapSweepBaselines)*classHeapSweepRows

	// The API 50 entry measured 233 or 1049 bytes across the scratch orgs.
	// The 816-byte difference raises the default startup heap from 174 to 990.
	largerSavedHeapBaseline = 990
)

var savedHeapSweepBaselines = [...]int{
	0,                       // g2p_heap_setup_stages/org.tsv:19
	largerSavedHeapBaseline, // g2p_heap_setup_stages/org.tsv:437
	largerSavedHeapBaseline, // g2p_heap_setup_stages/org.tsv:855
	largerSavedHeapBaseline, // g2p_heap_setup_stages/org.tsv:1273
}

func TestUnsampledClassHeapBoundaryNative(t *testing.T) {
	replayClassHeapBoundary(t, classHeapBoundaryOriginal, "One", 342)
}

func TestUnsampledClassHeapBoundaryRepeatNative(t *testing.T) {
	for _, variant := range []string{"One", "Ext"} {
		t.Run(variant, func(t *testing.T) {
			replayClassHeapBoundary(t, classHeapBoundaryRepeat, variant, classHeapRepeatRows)
		})
	}
}

func TestZeroPayloadHeapVersionDelta(t *testing.T) {
	const dir = "testdata/conformance/g2p_heap_class_boundary"
	source := readFixtureFile(t, filepath.Join(dir, "H060EOneAPI.cls.in"))
	marker := readFixtureFile(t, filepath.Join(dir, "H060COneAPI.cls.in"))
	// The diagnostic in g2p_heap_boundary_repeat/RUN-FACTS.txt samples after
	// Math.mod and the optional class read. Its absolute startup heap varies.
	source = strings.Replace(source, "    }\nMETHODS", `        System.assertEquals(-1, Limits.getHeapSize());
    }
    @IsTest static void n00() { exercise(0, false); }
    @IsTest static void c00() { exercise(0, true); }`, 1)
	var readings [len(savedHeapSweepBaselines)]map[string]int
	for sweep := range readings {
		readings[sweep] = make(map[string]int)
	}
	rows := readNativeTSV(t, filepath.Join(classHeapBoundaryRepeat, "org.tsv"))
	for major := 50; major <= 68; major++ {
		api := strconv.Itoa(major)
		name := "H060EOne" + api
		index := flowRefsIndex(t, api+".0", map[string]string{
			name:             strings.ReplaceAll(source, "API", api),
			"H060COne" + api: strings.ReplaceAll(marker, "API", api),
		}, nil)
		for sweep, baseline := range savedHeapSweepBaselines {
			actual := savedHeapCases(t, index, name, 2, baseline)
			checkHeapSampleRepeats(t, rows, sweep, "Zero", api+".0", actual)
			for _, method := range []string{"n00", "c00"} {
				c := actual[method]
				if c.Problem == nil {
					t.Fatalf("%s.%s: missing heap reading", name, method)
				}
				message := c.Problem.Type + ": " + c.Problem.Message
				raw := strings.TrimPrefix(message, "System.AssertException: Assertion Failed: Expected: -1, Actual: ")
				bytes, err := strconv.Atoi(raw)
				if err != nil {
					t.Fatalf("%s.%s: expected a heap reading, got %q", name, method, message)
				}
				readings[sweep][api+"."+method] = bytes
			}
		}
	}
	for sweep, byAPI := range readings {
		for key, delta := range map[string]int{"50.c00": 1, "67.n00": 10, "67.c00": 11} {
			if got := byAPI[key] - byAPI["50.n00"]; got != delta {
				t.Errorf("sweep %d: %s minus 50.n00 = %d bytes, want %d", sweep+1, key, got, delta)
			}
		}
	}
}

func TestSavedHeapSampleOperandsNative(t *testing.T) {
	const name = "HeapSampleOperands"
	source := readFixtureFile(t, filepath.Join(classHeapBoundaryRepeat, name+".cls"))
	rows := readNativeTSV(t, filepath.Join(classHeapBoundaryRepeat, "org.tsv"))
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			index := flowRefsIndex(t, api, map[string]string{name: source}, nil)
			for sweep, baseline := range savedHeapSweepBaselines {
				actual := savedHeapCases(t, index, name, 7, baseline)
				checkHeapSampleRepeats(t, rows, sweep, "Operands", api, actual)
			}
		})
	}
}

func checkHeapSampleRepeats(t *testing.T, rows []map[string]string, sweep int, variant, api string, actual map[string]testreport.Case) {
	t.Helper()
	if len(rows) != classHeapRepeatRows {
		t.Fatalf("expected %d observations, got %d", classHeapRepeatRows, len(rows))
	}
	counts := map[string]int{}
	first := historicalHeapRepeats + sweep*classHeapSweepRows
	for i := first; i < first+classHeapSweepRows; i++ {
		row := rows[i]
		if row["variant"] != variant || row["api"] != api {
			continue
		}
		method := row["method"]
		t.Logf("NATIVE %s %s internal/apextest/%s/org.tsv:%d %s %s", variant, method, classHeapBoundaryRepeat, i+2, row["route"], api)
		c, ok := actual[method]
		if !ok || row["route"] != "isTest" || !matchesClassHeapBoundary(c, row) {
			t.Errorf("line %d %s: want %s %q %q, got %s %+v", i+2, method, row["outcome"], row["exception_message"], row["stack_trace"], c.Status, c.Problem)
		}
		if variant == "Zero" && (row["payload"] != "0" || row["initialize"] != strconv.FormatBool(method == "c00")) {
			t.Errorf("line %d: incorrect zero-payload input", i+2)
		}
		counts[method]++
	}
	for method := range actual {
		if counts[method] != 2 {
			t.Errorf("%s %s %s: got %d observations, want two", api, variant, method, counts[method])
		}
	}
}

func savedHeapCases(t *testing.T, index typesys.Index, name string, count, baseline int) map[string]testreport.Case {
	t.Helper()
	writeFile(t, filepath.Join(index.Project.Root, "glade.yml"), fmt.Sprintf("test:\n  heapBaselineBytes: %d\n", baseline))
	report := Run(index, Options{SelectedClasses: []string{name}, NoDiskCache: true, Parallelism: 1})
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != count {
		t.Fatalf("%s: expected %d executed cases, got %+v", name, count, report.Summary())
	}
	actual := make(map[string]testreport.Case, count)
	for _, c := range report.Suites[0].Cases {
		if _, exists := actual[c.MethodName]; exists {
			t.Fatalf("duplicate test result for %s.%s", name, c.MethodName)
		}
		actual[c.MethodName] = c
	}
	return actual
}

func replayClassHeapBoundary(t *testing.T, dir, variant string, totalRows int) {
	t.Helper()
	testTemplate := readFixtureFile(t, filepath.Join(classHeapBoundaryOriginal, "H060EOneAPI.cls.in"))
	classTemplate := readFixtureFile(t, filepath.Join(classHeapBoundaryOriginal, "H060COneAPI.cls.in"))
	testTemplate = strings.ReplaceAll(testTemplate, "H060EOne", "H060E"+variant)
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != totalRows {
		t.Fatalf("expected %d unsampled boundary cases, found %d", totalRows, len(rows))
	}
	// The One variant reuses the same generated classes in both captures.
	// A repeat can therefore establish variation for an otherwise identical
	// invocation. Ext has different source and payloads.
	peers := map[[5]string]map[string]string{}
	if variant == "One" {
		otherDir := classHeapBoundaryOriginal
		if dir == classHeapBoundaryOriginal {
			otherDir = classHeapBoundaryRepeat
		}
		for i, row := range readNativeTSV(t, filepath.Join(otherDir, "org.tsv")) {
			if otherDir == classHeapBoundaryRepeat && i >= historicalHeapRepeats {
				break
			}
			if row["variant"] == "" || row["variant"] == "One" {
				peers[classHeapBoundaryInput(row)] = row
			}
		}
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			var lines []int
			for i, r := range rows {
				if r["api"] == api && (r["variant"] == variant || variant == "One" && r["variant"] == "") {
					lines = append(lines, i)
				}
			}
			passes := 1
			if dir == classHeapBoundaryRepeat {
				passes = 2 * len(savedHeapSweepBaselines)
				if major == 50 || major == 67 {
					passes++
				}
			}
			if len(lines) != passes*18 {
				t.Fatalf("expected %d boundary observations, found %d", passes*18, len(lines))
			}
			var methods strings.Builder
			for _, line := range lines[:18] {
				r := rows[line]
				fmt.Fprintf(&methods, "    @IsTest static void %s() { exercise(%s, %s); }\n", r["method"], r["payload"], r["initialize"])
			}
			suffix := strconv.Itoa(major)
			name := "H060E" + variant + suffix
			index := flowRefsIndex(t, api, map[string]string{
				name:                strings.ReplaceAll(strings.ReplaceAll(testTemplate, "API", suffix), "METHODS", strings.TrimSuffix(methods.String(), "\n")),
				"H060COne" + suffix: strings.ReplaceAll(classTemplate, "API", suffix),
			}, nil)
			baseline := 0
			if dir == classHeapBoundaryOriginal {
				baseline = largerSavedHeapBaseline
			}
			actual := savedHeapCases(t, index, name, 18, baseline)
			for pass := 0; pass < passes; pass++ {
				// Each pair of submissions uses its sweep's measured entry footprint.
				first := lines[pass*18]
				if dir == classHeapBoundaryRepeat && first >= historicalHeapRepeats {
					sweep := (first - historicalHeapRepeats) / classHeapSweepRows
					if next := savedHeapSweepBaselines[sweep]; next != baseline {
						baseline = next
						actual = savedHeapCases(t, index, name, 18, baseline)
					}
				}
				remaining := maps.Clone(actual)
				for j, line := range lines[pass*18 : (pass+1)*18] {
					r := rows[line]
					t.Logf("NATIVE unsampled class init=%s payload=%s internal/apextest/%s/org.tsv:%d %s %s", r["initialize"], r["payload"], dir, line+2, r["route"], api)
					input := classHeapBoundaryInput(r)
					if r["route"] != "isTest" || input != classHeapBoundaryInput(rows[lines[j]]) {
						t.Fatalf("line %d differs from the deployed input at line %d", line+2, lines[j]+2)
					}
					c, ok := remaining[r["method"]]
					// Only the two historical captures share alternative observations.
					historical := dir == classHeapBoundaryOriginal || line < historicalHeapRepeats
					if !ok || !(matchesClassHeapBoundary(c, r) || historical && matchesClassHeapBoundary(c, peers[input])) {
						t.Errorf("line %d %s: expected native %s %q %q, got %s %+v", line+2, r["method"], r["outcome"], r["exception_message"], r["stack_trace"], c.Status, c.Problem)
					}
					delete(remaining, r["method"])
				}
				if len(remaining) != 0 {
					t.Errorf("native rows missing for %v", remaining)
				}
			}
		})
	}
}

func classHeapBoundaryInput(row map[string]string) [5]string {
	return [5]string{row["api"], row["route"], row["method"], row["payload"], row["initialize"]}
}

func matchesClassHeapBoundary(c testreport.Case, row map[string]string) bool {
	switch row["outcome"] {
	case "Pass":
		return c.Status == testreport.StatusPass && c.Problem == nil && row["exception_message"] == "" && row["stack_trace"] == "<null>"
	case "Fail":
		return c.Status == testreport.StatusFail && c.Problem != nil &&
			c.Problem.Type+": "+c.Problem.Message == row["exception_message"] &&
			strings.ReplaceAll(c.Problem.ApexStackTrace, "\n", " | ") == row["stack_trace"]
	default:
		return false
	}
}
