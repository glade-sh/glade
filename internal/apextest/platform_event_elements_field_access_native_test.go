package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestPlatformEventElementsUngrantedFieldNativeConformance(t *testing.T) {
	root := eventElementsProject(t, "67.0")
	// The grid example did not assign the deployed fixture permission set.
	if err := os.Remove(filepath.Join(root, "glade.yml")); err != nil {
		t.Fatal(err)
	}
	report := Run(loadTestIndex(t, root), Options{
		SelectedClasses: []string{"ElementProbeTest"},
		SelectedMethod:  "PE03_stop",
		NoDiskCache:     true,
		Parallelism:     1,
	})
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
		t.Fatalf("expected one event test, got %+v", report.Summary())
	}
	row := report.Suites[0].Cases[0]
	if row.Status != testreport.StatusFail || row.Problem == nil || row.Problem.Type != "System.QueryException" ||
		!strings.HasPrefix(row.Problem.Message, "No such column 'Phase__c' on entity 'ElementLog__c'.") {
		t.Fatalf("status %s, problem %+v", row.Status, row.Problem)
	}
}
