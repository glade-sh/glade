package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Replay the captured metadata and named test, including the native action
// input shape and explicit system-mode DML.
func TestFlowFaultIndicesCapturedProject(t *testing.T) {
	const fixture = "testdata/conformance/flow_followups_fault_indices"
	f, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		if row[0] != row[1] {
			continue
		}
		api := row[1]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeRefireNativeProject(t, root, fixture, row[0], api)
			index := loadTestIndex(t, root)
			class := "FaultProbe" + strings.TrimSuffix(api, ".0")
			result := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe", RuntimeRESTAPIVersion: "67.0", NoDiskCache: true, Parallelism: 1})
			if result.Summary().Total != 1 || len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected selection: %+v; %s", result.Summary(), firstRunProblem(result))
			}
			problem := result.Suites[0].Cases[0].Problem
			if problem == nil {
				t.Fatal("missing capture assertion")
			}
			marker := "CAPTURE|FlowFault|"
			pos := strings.Index(problem.Message, marker)
			if pos < 0 {
				t.Fatalf("missing capture payload: %s: %s", problem.Type, problem.Message)
			}
			var got struct {
				Rows map[string]map[string]json.RawMessage `json:"rows"`
			}
			if err := json.NewDecoder(strings.NewReader(problem.Message[pos+len(marker):])).Decode(&got); err != nil {
				t.Fatal(err)
			}
			var want map[string]map[string]json.RawMessage
			if err := json.Unmarshal([]byte(row[2]), &want); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"single", "bulk", "clean"} {
				for _, key := range []string{"success", "count", "indices", "statuses", "messages"} {
					if string(got.Rows[name][key]) != string(want[name][key]) {
						t.Errorf("%s.%s: got %s want %s", name, key, got.Rows[name][key], want[name][key])
					}
				}
			}
		})
	}
}
