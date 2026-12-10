package apextest

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func heapCheckpointClasses(t *testing.T, root string) map[string]string {
	t.Helper()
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
	return classes
}

func TestSyncHeapGrowthFromCheckpointToThrow(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "heap_throw_point")
	classes := heapCheckpointClasses(t, root)
	native := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "org.tsv")) {
		native[strings.Join([]string{row["api"], row["route"], row["allocation"], row["phase"]}, "/")] = row["message"]
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		index := flowRefsIndex(t, api, classes, nil)
		for _, kind := range []string{"list", "map", "blob"} {
			key := api + "/sync/" + kind
			t.Run(key, func(t *testing.T) {
				method := kind + "Sync"
				run := func(class string) string {
					t.Helper()
					report := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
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

func TestSavedHeapEntryCaptures(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "heap_throw_point")
	type caseKey struct{ api, class, method string }
	saved := map[caseKey]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "saved_tests", "org.tsv")) {
		if row["invocation"] == "sync-class" {
			saved[caseKey{row["api"], row["class"], row["method"]}] = row["message"]
		}
	}

	// These runs used the same fixture sources and APIs. Compare all seven byte
	// fields and the rest of each message while preserving both absolute readings.
	suffix := map[string]string{"sync": "Sync", "future": "Future", "queueable": "Queueable"}
	checkpoints := 0
	for _, row := range readNativeTSV(t, filepath.Join(root, "org.tsv")) {
		if row["phase"] != "checkpoint50m" {
			continue
		}
		checkpoints++
		method := row["allocation"] + suffix[row["route"]]
		low := saved[caseKey{row["api"], "HeapLimitCheckpointTest", method}]
		high := row["message"]
		t.Run(row["api"]+"/"+method, func(t *testing.T) {
			for _, field := range []string{"start", "heap10", "heap20", "heap30", "heap40", "heap50", "last"} {
				bytes := heapCheckpointBytes(t, low, field)
				highBytes := heapCheckpointBytes(t, high, field)
				if highBytes-bytes != 816 {
					t.Errorf("%s = %d / %d bytes, want a difference of 816", field, bytes, highBytes)
				}
				high = strings.Replace(high, fmt.Sprintf("|%s=%d|", field, highBytes), fmt.Sprintf("|%s=%d|", field, bytes), 1)
			}
			if high != low {
				t.Errorf("checkpoint after accounting for entry difference = %q, want %q", high, low)
			}
		})
	}
	if checkpoints != 171 {
		t.Errorf("compared %d native checkpoints, want 171", checkpoints)
	}

	throws := readNativeTSV(t, filepath.Join(root, "recapture", "org.tsv"))
	for _, row := range throws {
		key := caseKey{row["api"], "HeapLimitThrowTest", row["method"]}
		if got, want := saved[key], row["native_grid"]; got != want {
			t.Errorf("%s/%s saved exception = %q, want %q", key.api, key.method, got, want)
		}
	}
	if len(throws) != 114 {
		t.Errorf("compared %d native exceptions, want 114", len(throws))
	}
}

func TestSavedHeapCheckpointReadings(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "heap_throw_point")
	classes := heapCheckpointClasses(t, root)
	rows := readNativeTSV(t, filepath.Join(root, "saved_tests", "org.tsv"))
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			want := map[string]string{}
			for _, row := range rows {
				if row["api"] == api && row["invocation"] == "sync-class" &&
					(row["class"] == "HeapLimitCheckpointTest" || row["class"] == "HeapLimitThrowTest") {
					if row["outcome"] != "Fail" {
						t.Fatalf("unexpected native outcome %v", row)
					}
					want[row["class"]+"."+row["method"]] = row["message"]
				}
			}
			if len(want) != 18 {
				t.Fatalf("got %d native results, want 18", len(want))
			}
			index := flowRefsIndex(t, api, classes, nil)
			report := Run(index, Options{SelectedClasses: []string{"HeapLimitCheckpointTest", "HeapLimitThrowTest"}, NoDiskCache: true, Parallelism: 1})
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					key := c.ClassName + "." + c.MethodName
					message, ok := want[key]
					if !ok || c.Status != testreport.StatusFail || c.Problem == nil {
						t.Fatalf("unexpected result for %s: %+v", key, c)
					}
					if got := c.Problem.Type + ": " + c.Problem.Message; got != message {
						t.Errorf("%s: got %q, want %q", key, got, message)
					}
					delete(want, key)
				}
			}
			if len(want) != 0 {
				t.Errorf("missing %d native results", len(want))
			}
		})
	}
}

func TestSavedHeapControlReadings(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "heap_throw_point")
	facts, err := os.ReadFile(filepath.Join(root, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	full, _, ok := strings.Cut(string(facts), "\nSingle-version exploratory sources\n")
	if !ok {
		t.Fatal("missing source group")
	}
	classes := map[string]string{}
	var tests []string
	for _, block := range strings.Split(full, "\nBEGIN ")[1:] {
		name, body, ok := strings.Cut(block, ".cls\n")
		source, _, end := strings.Cut(body, "\nEND\n")
		if !ok || !end {
			t.Fatalf("malformed source block for %s", name)
		}
		classes[name] = source + "\n"
		if strings.HasSuffix(name, "Test") {
			tests = append(tests, name)
		}
	}
	if len(classes) != 29 || len(tests) != 8 {
		t.Fatalf("found %d classes and %d tests", len(classes), len(tests))
	}
	rows := readNativeTSV(t, filepath.Join(root, "saved_tests", "org.tsv"))
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			want := map[string]string{}
			for _, r := range rows {
				if _, ok := classes[r["class"]]; !ok || r["api"] != api || (r["invocation"] != "validate" && r["invocation"] != "sync-class") {
					continue
				}
				key := r["class"] + "." + r["method"]
				result := r["outcome"] + " " + r["message"]
				if prev, ok := want[key]; ok && prev != result {
					t.Fatalf("conflicting native routes for %s", key)
				}
				want[key] = result
			}
			if len(want) != 49 {
				t.Fatalf("got %d native controls", len(want))
			}
			report := Run(flowRefsIndex(t, api, classes, nil), Options{SelectedClasses: tests, NoDiskCache: true, Parallelism: 1})
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					key := c.ClassName + "." + c.MethodName
					var result string
					switch {
					case c.Status == testreport.StatusPass && c.Problem == nil:
						result = "Pass "
					case c.Status == testreport.StatusFail && c.Problem != nil:
						result = "Fail " + c.Problem.Type + ": " + c.Problem.Message
					default:
						t.Fatalf("unexpected result for %s: %+v", key, c)
					}
					if expected, ok := want[key]; !ok || result != expected {
						t.Errorf("%s: got %q, want %q", key, result, expected)
					}
					delete(want, key)
				}
			}
			if len(want) != 0 {
				t.Fatalf("missing native controls: %v", want)
			}
		})
	}
}

func TestSavedHeapCheckpointDiskCache(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(ResetPerfCounters)
	const api, class, method = "62.0", "HeapLimitCheckpointTest", "blobQueueable"
	root := filepath.Join("testdata", "conformance", "heap_throw_point")
	var want string
	for _, row := range readNativeTSV(t, filepath.Join(root, "saved_tests", "org.tsv")) {
		if row["api"] == api && row["class"] == class && row["method"] == method && row["invocation"] == "sync-class" {
			want = row["message"]
		}
	}
	if want == "" {
		t.Fatal("missing native queueable checkpoint")
	}
	index := flowRefsIndex(t, api, heapCheckpointClasses(t, root), nil)
	for _, hits := range []uint64{0, 1} {
		InvalidateRuntimeCaches()
		ResetPerfCounters()
		run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, Parallelism: 1, PerfCounters: true})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			t.Fatalf("expected one checkpoint, got %+v", run.Summary())
		}
		c := run.Suites[0].Cases[0]
		if c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type+": "+c.Problem.Message != want {
			t.Fatalf("checkpoint with %d cache hits = %+v, want %q", hits, c.Problem, want)
		}
		if got := SnapshotPerfCounters().Phases.DiskCacheHits; got != hits {
			t.Fatalf("disk cache hits = %d, want %d", got, hits)
		}
	}
}

// grid/org.tsv holds the original saved-test results selected by
// native_outcome_sha256 in advisor/oracle/fold11-heap/u1-heap-baseline/comparison.tsv.
// The absolute starting footprint varies by org. Check every sample's growth,
// along with the count, payload and completion status of the native loop.
func TestHeapCheckpointGrowthNativeGrid(t *testing.T) {
	const class = "HeapLimitCheckpointTest"
	root := filepath.Join("testdata", "conformance", "heap_throw_point")
	classes := heapCheckpointClasses(t, root)
	classes[class] = addHeapEntryOverwriteMethod(classes[class])
	native := make(map[string]string)
	for _, row := range readNativeTSV(t, filepath.Join(root, "grid", "org.tsv")) {
		key := row["api"] + "/" + row["method"]
		if _, exists := native[key]; exists {
			t.Fatalf("duplicate heap checkpoint row %s", key)
		}
		native[key] = row["message"]
	}
	for major := 50; major <= 68; major++ {
		api := strconv.Itoa(major) + ".0"
		t.Run(api, func(t *testing.T) {
			index := flowRefsIndex(t, api, classes, nil)
			opts := Options{SelectedClasses: []string{class}, Parallelism: 1, NoDiskCache: true}
			var cases []TestCase
			for _, method := range []string{"listSync", "mapSync", "blobSync", "listFuture", "listQueueable", "probeEntryHeapOverwrite"} {
				opts.SelectedMethod = method
				selected := Discover(index, opts)
				if len(selected) != 1 {
					t.Fatalf("expected one %s test, found %d", method, len(selected))
				}
				cases = append(cases, selected[0])
			}
			opts.SelectedMethod = ""
			report := RunCasesContext(context.Background(), index, opts, cases)
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != len(cases) {
				t.Fatalf("expected %d checkpoints, got %+v", len(cases), report.Summary())
			}
			for _, result := range report.Suites[0].Cases {
				t.Run(result.MethodName, func(t *testing.T) {
					if result.MethodName == "probeEntryHeapOverwrite" {
						if result.Status != testreport.StatusPass {
							t.Fatalf("saved entry heap sample: %+v", result.Problem)
						}
						return
					}
					want, ok := native[api+"/"+result.MethodName]
					if !ok {
						t.Fatalf("missing native row %s/%s", api, result.MethodName)
					}
					if result.Status != testreport.StatusFail || result.Problem == nil || result.Problem.Type != "System.AssertException" {
						t.Fatalf("missing native checkpoint assertion: %+v", result)
					}
					if got := relativeHeapCheckpoint(t, result.Problem.Message); got != relativeHeapCheckpoint(t, want) {
						t.Errorf("checkpoint growth differs: got %s, native %s", result.Problem.Message, want)
					}
				})
			}
		})
	}
}

func relativeHeapCheckpoint(t *testing.T, message string) string {
	t.Helper()
	prefix, samples, ok := strings.Cut(message, "|start=")
	parts := strings.Split(samples, "|")
	start, err := strconv.Atoi(parts[0])
	if !ok || err != nil || len(parts) != 9 {
		t.Fatalf("invalid heap checkpoint %q", message)
	}
	parts[0] = "start=0"
	for i, field := range []string{"heap10", "heap20", "heap30", "heap40", "heap50", "last"} {
		text, ok := strings.CutPrefix(parts[i+1], field+"=")
		value, err := strconv.Atoi(text)
		if !ok || err != nil {
			t.Fatalf("invalid %s in %q", field, message)
		}
		parts[i+1] = field + "=" + strconv.Itoa(value-start)
	}
	return prefix + "|" + strings.Join(parts, "|")
}
