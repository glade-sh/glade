package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAggregateCounterReuseNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/aggregate_counter_reuse"
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "source_api,context,case,observation")
	want := make(map[[3]string]string)
	for _, row := range rows {
		key := [3]string{row[0], row[1], row[2]}
		if want[key] != "" || row[3] == "" {
			t.Fatalf("invalid native row: %v", row)
		}
		want[key] = row[3]
	}
	if len(want) != 12 {
		t.Fatalf("native observations = %d, want 12", len(want))
	}

	read := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	classes := map[string]string{
		"AggregateCounterReuse":   read("AggregateCounterReuse.cls"),
		"AggregateCounterControl": read("AggregateCounterControl.cls"),
	}
	anonymous := read("anonymous.apex")
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := genericInterfaceCastIndex(t, api, classes)
			check := func(route, name, got string) {
				t.Helper()
				native := want[[3]string{api, route, name}]
				if native == "" || got != native {
					t.Errorf("%s %s: Glade %q, native %q", route, name, got, native)
				}
			}

			// Exercise the normal runner so both methods reuse one setup result.
			result := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			if summary := result.Summary(); summary.Total != 3 {
				t.Fatalf("expected both setup methods and the no-setup control, got %+v", summary)
			}
			for _, suite := range result.Suites {
				for _, method := range suite.Cases {
					name := method.ClassName + "." + method.MethodName
					if method.Problem == nil || !strings.HasSuffix(method.Problem.Type, "AssertException") {
						t.Errorf("%s did not report its observation: %+v", name, method)
						continue
					}
					check("istest", name, strings.TrimPrefix(method.Problem.Message, "Assertion Failed: "))
				}
			}
			check("anonymous", "repeatedQueries", strings.TrimPrefix(
				runAnonymousRouteProbe(t, index, api, anonymous), "Assertion Failed: "))
		})
	}
}
