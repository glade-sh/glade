package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBulkChildSelectionNativeControls(t *testing.T) {
	const family = "testdata/conformance/bulk_child_selection"
	const class = "BulkChildSelectionTest"
	classes := tier2ProbeClasses(t, filepath.Join(family, "force-app/main/default/classes"))
	rows := readNativeTSV(t, filepath.Join(family, "org.tsv"))
	if len(rows) != 6 {
		t.Fatalf("expected six native control rows, got %d", len(rows))
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, method := range []string{"allEligible", "twoEligible"} {
			t.Run(api+"/"+method, func(t *testing.T) {
				index := slices.IndexFunc(rows, func(row map[string]string) bool {
					return row["api"] == api && row["method"] == method && row["route"] == "named @IsTest"
				})
				if index < 0 {
					t.Fatal("missing native control row")
				}
				row := rows[index]
				debug, problem := runTier2SavedProbe(t, api, classes, class, method)
				if problem != nil {
					t.Fatalf("named Apex control failed: %+v", problem)
				}
				var want []string
				for _, result := range strings.Split(row["dml_by_label"], ",") {
					want = append(want, "DML|"+result)
				}
				counts := []string{"COUNTS", row["candidates"], row["selected"], row["results"], row["successes"], row["failures"], row["persisted_by_parent"]}
				want = append(want, strings.Join(counts, "|"), "SELECTED|"+row["selected_labels"], "READBACK|"+row["persisted_labels"])
				if !slices.Equal(debug, want) {
					t.Fatalf("native %q\nGlade %q", want, debug)
				}
			})
		}
	}
}
