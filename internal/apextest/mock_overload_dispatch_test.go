package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Keep these synthetic mock-library calls in the regular runner suite.
// The differential calls follow native rows in testdata/local-tests/overload-applicability:
// runtime R001/R002, thisDispatch R003, and overloadDispatch R001/R002.
func TestMockOverloadDispatch(t *testing.T) {
	index := loadTestIndex(t, "testdata/mock_overload_dispatch")
	if index.HasErrors() {
		t.Fatalf("fixture declarations: %v", index.Diagnostics)
	}
	run := Run(index, Options{NoDiskCache: true})
	if got := run.Summary(); !got.OK() || got.Total != 4 || got.Passed != 4 {
		for _, suite := range run.Suites {
			for _, test := range suite.Cases {
				if test.Status != testreport.StatusPass {
					t.Logf("%s.%s: %s %+v", test.ClassName, test.MethodName, test.Status, test.Problem)
				}
			}
		}
		t.Fatalf("want four passing Apex tests, got %+v; excluded classes: %+v", got, run.ExcludedClasses)
	}
}
