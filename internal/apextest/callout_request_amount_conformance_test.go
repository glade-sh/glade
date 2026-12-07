package apextest

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestCalloutRequestAmountNativeConformance(t *testing.T) {
	family := filepath.Join("testdata", "conformance", "callout_request_amount")
	rows := readNativeTSV(t, filepath.Join(family, "org.tsv"))
	if len(rows) != 9 {
		t.Fatalf("got %d native rows, want 3 methods at 3 APIs", len(rows))
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, filepath.Join(family, "project"), root, api)
			want := map[string][]string{}
			for _, row := range rows {
				if row["source_api"] == api {
					want[row["method"]] = []string{row["input_log"], row["result_log"]}
				}
			}
			got := map[string][]string{}
			report := Run(loadTestIndex(t, root), Options{
				SelectedClasses:       []string{"RequestAmountTest"},
				RuntimeRESTAPIVersion: "68.0",
				Parallelism:           1,
				NoDiskCache:           true,
				debugSink: func(_, method string, lines []string) {
					got[method] = slices.Clone(lines)
				},
			})
			if s := report.Summary(); s.Total != 3 || s.Passed != 3 {
				t.Fatalf("expected three passing request tests, got %+v", report.Suites)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("request observations differ\nGlade: %#v\nnative: %#v", got, want)
			}
		})
	}
}
