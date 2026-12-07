package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestFlowLookupFaultLabelGridNativeConformance checks the complete native
// relationship lookup observation across captured Apex and Flow API versions.
// Flow API 62.0 capture files refer to C0 d16571936ed2, and Flow API 67.0
// capture files refer to C1 8cd4ff1680aa.
func TestFlowLookupFaultLabelGridNativeConformance(t *testing.T) {
	const conformance = "testdata/conformance"
	const class = "WillowLookupProbeTest"
	const method = "observeLookup"
	file, err := os.Open(filepath.Join(conformance, "flow_lookup_fault_label_grid", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 39 || !slices.Equal(rows[0], []string{"source_api", "flow_api", "probe", "capture_file", "capture_line", "assertion"}) {
		t.Fatalf("invalid native observations: %v", err)
	}
	flowAPIs := []string{"62.0", "67.0"}
	for i, row := range rows[1:] {
		sourceAPI, flowAPI, probe, captureFile, captureLine, want := row[0], row[1], row[2], row[3], row[4], row[5]
		if sourceAPI != fmt.Sprintf("%d.0", 50+i/len(flowAPIs)) || flowAPI != flowAPIs[i%len(flowAPIs)] {
			t.Fatalf("unexpected native cell %s/%s", sourceAPI, flowAPI)
		}
		t.Run(sourceAPI+"/"+flowAPI, func(t *testing.T) {
			fixture := filepath.Join(conformance, "flow_subflow_record_lookup", "api"+strings.TrimSuffix(flowAPI, ".0"))
			root := copyNativeBehaviorProject(t, fixture, sourceAPI)
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: method, Parallelism: 1, NoDiskCache: true,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected test selection: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatalf("saved Apex test did not reach the observation: %+v", problem)
			}
			if problem.Message != want {
				t.Fatalf("%s at %s:%s:\nnative=%s\nGlade=%s", probe, captureFile, captureLine, want, problem.Message)
			}
		})
	}
}
