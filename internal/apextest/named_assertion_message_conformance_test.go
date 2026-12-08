package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestFlowEmailActivityNamedMessages(t *testing.T) {
	checkNativeNamedMessages(t, "email_activity_routes", "EmailActivityRoutesTest", "flowDirectTrue", "flowTriggerSubflowTrue")
}

func TestPackageLicenseNamedMessages(t *testing.T) {
	checkNativeNamedMessages(t, "setup_query_prerequisites", "SetupQueryPrerequisitesTest", "packageLicenses")
}

// The assertion text includes the serialized Apex map in its original order.
func checkNativeNamedMessages(t *testing.T, family, class string, methods ...string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	rows := readNativeTSV(t, filepath.Join(dir, "named_test_messages", "org.tsv"))
	if len(rows) != 19*len(methods) {
		t.Fatalf("got %d native rows, want %d", len(rows), 19*len(methods))
	}
	type key struct{ api, method string }
	observations := make(map[key]map[string]string)
	for _, row := range rows {
		observations[key{row["source_api"], row["method"]}] = row
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := copyNativeBehaviorProject(t, filepath.Join(dir, "project"), api)
			index := loadTestIndex(t, root)
			for _, method := range methods {
				t.Run(method, func(t *testing.T) {
					want, ok := observations[key{api, method}]
					if !ok {
						t.Fatal("missing native row")
					}
					run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("selection: %+v", run.Summary())
					}
					got := run.Suites[0].Cases[0]
					if got.MethodName != method || string(got.Status) != want["status"] || got.Problem == nil || got.Problem.Type != want["exception_type"] || got.Problem.Message != want["message"] {
						t.Fatalf("native %s %s: %s; Glade %s: %+v", want["status"], want["exception_type"], want["message"], got.Status, got.Problem)
					}
				})
			}
		})
	}
}
