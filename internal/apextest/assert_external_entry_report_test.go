package apextest

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// NATIVE testdata/trigger_assert_wrap/org.tsv:7-9 (isTest, 62.0) records the
// Assert.isTrue stack text as "External entry point" above the Apex frame.
// The named report keeps that frame for A30 T060 at APIs 62.0 and 67.0.
func TestNamedAssertIsTrueReportKeepsExternalEntry(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	source := "@isTest\nprivate class A30NativeOracle {\n    @isTest static void t060() {\n        String r;\n        Assert.isTrue(false, 'native message'); r = 'returned';\n    }\n}\n"
	want := "External entry point\nClass.A30NativeOracle.t060: line 5, column 1"
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndex(t, api, map[string]string{"A30NativeOracle": source}, nil)
			if index.HasErrors() {
				t.Fatalf("index: %v", index.Diagnostics)
			}
			InvalidateRuntimeCaches()
			run := Run(index, Options{SelectedClasses: []string{"A30NativeOracle"}, Parallelism: 1})
			var report bytes.Buffer
			if err := testreport.WriteJSON(&report, run); err != nil {
				t.Fatal(err)
			}
			var decoded testreport.Run
			if err := json.Unmarshal(report.Bytes(), &decoded); err != nil {
				t.Fatal(err)
			}
			if len(decoded.Suites) != 1 || len(decoded.Suites[0].Cases) != 1 || decoded.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing serialized failure: %s", report.String())
			}
			problem := decoded.Suites[0].Cases[0].Problem
			if got := problem.Type + ": " + problem.Message; got != "System.AssertException: Assertion Failed: native message" {
				t.Errorf("message = %q", got)
			}
			if problem.ApexStackTrace != want {
				t.Errorf("JSON Apex stack = %q, want %q", problem.ApexStackTrace, want)
			}
		})
	}
}
