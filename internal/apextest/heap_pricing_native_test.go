package apextest

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The probeCost rows compare consecutive assignments to initialized Integer
// slots at the saved test entry before any platform allocations.
const heapEntryOverwriteBody = `
		Integer first = 0, second = 0, third = 0;
		first = Limits.getHeapSize();
		second = Limits.getHeapSize();
		third = Limits.getHeapSize();
		System.assertEquals(0, second - first, 'first overwrite growth');
		System.assertEquals(0, third - second, 'second overwrite growth');
`

func addHeapEntryOverwriteMethod(source string) string {
	return strings.TrimSuffix(strings.TrimSpace(source), "}") +
		"\n\t@IsTest static void probeEntryHeapOverwrite() {" + heapEntryOverwriteBody + "\t}\n}\n"
}

// A transaction's absolute starting footprint varies by org. The synchronous
// probes return within-method deltas. The two Queueable jobs return their
// first sample, so compare those samples at the same API and org.
func TestHeapPricingNativeGrid(t *testing.T) {
	const fixture = "testdata/conformance/heap_pricing"
	source := readFixtureFile(t, filepath.Join(fixture, "HeapPricingTest.cls"))
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			class := fmt.Sprintf("HeapPricingTest%d", major)
			src := strings.Replace(source, "class HeapPricingTest {", "class "+class+" {", 1)
			index := flowRefsIndex(t, api, map[string]string{class: src}, nil)
			report := Run(index, Options{SelectedClasses: []string{class}, Parallelism: 1, NoDiskCache: true})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 7 {
				t.Fatalf("expected seven probes, got %+v", report.Summary())
			}
			native := map[string]string{}
			for _, row := range rows {
				if row["api"] == api && row["route"] == "isTest" {
					method := row["method"]
					if _, exists := native[method]; exists {
						t.Fatalf("duplicate native probe %s", method)
					}
					native[method] = row["message"]
				}
			}
			if len(native) != 7 {
				t.Fatalf("found %d native probes", len(native))
			}
			local := map[string]string{}
			for _, c := range report.Suites[0].Cases {
				if c.Problem == nil || c.Problem.Type != "System.AssertException" {
					t.Errorf("%s: expected observation assertion, got %+v", c.MethodName, c.Problem)
					continue
				}
				got := c.Problem.Type + ": " + c.Problem.Message
				local[c.MethodName] = got
				if c.MethodName != "directDelivery" && c.MethodName != "nestedDelivery" && got != native[c.MethodName] {
					t.Errorf("%s: got %q, native %q", c.MethodName, got, native[c.MethodName])
				}
			}
			delta := func(results map[string]string) int {
				read := func(method string) int {
					text, ok := strings.CutPrefix(results[method], "System.AssertException: Assertion Failed: HEAP|")
					n, err := strconv.Atoi(text)
					if !ok || err != nil {
						t.Fatalf("missing %s sample: %q", method, results[method])
					}
					return n
				}
				return read("nestedDelivery") - read("directDelivery")
			}
			if got, want := delta(local), delta(native); got != want {
				t.Errorf("extra caller changed Queueable heap by %d bytes, native %d", got, want)
			}
		})
	}
}
