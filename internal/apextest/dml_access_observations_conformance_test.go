package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDMLAccessMessageNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "dml_access_observations", "RecordAccessOperationProbeTest", []string{"62.0", "67.0", "68.0"}, 5)
}

func TestLegacyUserModeUndeleteAccessMessageNativeConformance(t *testing.T) {
	// F5 bucket 54ef8e3391, native API 50.0 RecordAccessOperationProbeTest.userUndelete.
	const class = "RecordAccessOperationProbeTest"
	const method = "userUndelete"
	const wantMessage = "Undelete failed. First exception on row 0 with id RECORD; first error: INVALID_ID_FIELD, invalid record id: []"
	root := t.TempDir()
	fixture := "testdata/conformance/dml_access_observations/project"
	copyTree(t, fixture, root, "50.0")
	for _, name := range []string{class, "RecordAccessOperationProbe"} {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls-meta.xml")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, path, strings.ReplaceAll(string(body), "62.0", "50.0"))
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
		t.Fatalf("missing runner observation: %+v", run.Summary())
	}
	message := run.Suites[0].Cases[0].Problem.Message
	var got struct {
		ExceptionType string
		Message       string
		Success       bool
	}
	_, payload, ok := strings.Cut(message, "OBSERVED|userUndelete|")
	if !ok || json.Unmarshal([]byte(payload), &got) != nil {
		t.Fatalf("invalid runner observation: %s", message)
	}
	if got.Success || got.ExceptionType != "System.SecurityException" || got.Message != wantMessage {
		t.Fatalf("unexpected API 50 undelete observation: %s", payload)
	}
}
