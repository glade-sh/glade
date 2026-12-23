package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The whole fixture folder was deployed for every row. Each class and the
// trigger compiled at the row API except WispStatusPut, which stayed at 68.0.
//
// NATIVE helper-insert internal/apextest/testdata/conformance/apex_test_queue_route_matrix/org.tsv:2-4 istest 62,67,68
// NATIVE runAs-admin internal/apextest/testdata/conformance/apex_test_queue_route_matrix/org.tsv:5-7 istest 62,67,68
// NATIVE runAs-locale internal/apextest/testdata/conformance/apex_test_queue_route_matrix/org.tsv:8-10 istest 62,67,68
// NATIVE status-put-saved-from-anonymous internal/apextest/testdata/conformance/apex_test_queue_route_matrix/org.tsv:11-13 anonymous 62,67,68
// NATIVE status-put-typed internal/apextest/testdata/conformance/apex_test_queue_route_matrix/org.tsv:14-16 istest 62,67,68
// NATIVE status-put-seealldata internal/apextest/testdata/conformance/apex_test_queue_route_matrix/org.tsv:17-19 istest 62,67,68
// NATIVE status-put-mid-api internal/apextest/testdata/conformance/apex_test_queue_route_matrix/org.tsv:20-23 istest 63,64,65,66
// NATIVE status-put-null internal/apextest/testdata/conformance/apex_test_queue_route_matrix/org.tsv:24-26 istest 62,67,68
// NATIVE status-put-trigger internal/apextest/testdata/conformance/apex_test_queue_route_matrix/org.tsv:27-29 istest 62,67,68
func TestApexTestQueueRouteMatrixNative(t *testing.T) {
	const fixture = "testdata/conformance/apex_test_queue_route_matrix"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 28 {
		t.Fatalf("native rows = %d, want 28", len(rows))
	}
	entries, err := filepath.Glob(filepath.Join(fixture, "classes", "*.cls"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("fixture classes: %v", err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, strings.TrimSuffix(filepath.Base(entry), ".cls"))
	}
	trigger, err := os.ReadFile(filepath.Join(fixture, "triggers", "WispAccountPut.trigger"))
	if err != nil {
		t.Fatal(err)
	}
	anonymous, err := os.ReadFile(filepath.Join(fixture, "WispStatusAnon.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
			if row["class_api"] != row["api"] || row["trigger_api"] != row["api"] {
				t.Fatalf("unsupported native row: %v", row)
			}
			classes := readVersionOracleClasses(t, filepath.Join(fixture, "classes"), names...)
			index := nativeBoundaryIndexWithClassAPIs(t, row["api"], classes, nil, map[string]string{"WispStatusPut": "68.0"},
				nativeBoundaryMetadata{
					scratchDefinition: `{"edition":"Developer"}`,
					triggers:          map[string]string{"WispAccountPut": string(trigger)},
				})
			switch row["route"] {
			case "istest":
				if row["success"] != "Passed" {
					t.Fatalf("unsupported native istest row: %v", row)
				}
				run := Run(index, Options{SelectedClasses: []string{row["id"]}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one result: %+v", run.Summary())
				}
				if problem := run.Suites[0].Cases[0].Problem; problem != nil {
					t.Fatalf("native passed; Glade=%s: %s", problem.Type, problem.Message)
				}
			case "anonymous":
				got := strings.TrimPrefix(runAnonymousRouteProbe(t, index, row["api"], string(anonymous)), "Assertion Failed: ")
				if got != row["outcome"] {
					t.Fatalf("Glade=%q\nnative=%q", got, row["outcome"])
				}
			default:
				t.Fatalf("unknown native route %q", row["route"])
			}
		})
	}
}
