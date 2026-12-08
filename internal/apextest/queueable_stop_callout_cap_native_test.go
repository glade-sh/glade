package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestQueueableStopTestCalloutCapNative(t *testing.T) {
	const dir = "testdata/conformance/g2p_callbacks"
	table := filepath.Join(dir, "org.tsv")
	rows, err := readTSV(table)
	if err != nil {
		t.Fatal(err)
	}
	// Append follow-up captures to preserve the original native line citations.
	versions := []int{50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 63, 64, 65, 66, 68, 62, 67}
	if len(rows) != 1+len(versions) {
		t.Fatalf("expected %d native cap observations, got %d", len(versions), len(rows)-1)
	}
	readSource := func(path string) string {
		t.Helper()
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	testSource := readSource(filepath.Join(dir, "LarchGovernorTest.cls"))
	queueSource := readSource("testdata/conformance/g10/committed_anonymous/r3g6/LarchQueue.cls")
	for i, version := range versions {
		api := fmt.Sprintf("%d.0", version)
		line := i + 2
		row := rows[line-1]
		if len(row) != 7 || row[0] != "R3G6-19" || row[1] != api || row[2] != "istest" || row[3] != "capAtStop" {
			t.Fatalf("%s:%d unexpected native row %q", table, line, row)
		}
		t.Run(api, func(t *testing.T) {
			t.Logf("NATIVE unmarked Queueable callout cap internal/apextest/%s:%d Test.stopTest %s", table, line, api)
			testClass := fmt.Sprintf("LarchGovernorTest%d", version)
			queueClass := fmt.Sprintf("LarchQueue%d", version)
			render := strings.NewReplacer("LarchGovernorTest", testClass, "LarchQueue", queueClass)
			classes := map[string]string{testClass: render.Replace(testSource), queueClass: render.Replace(queueSource)}
			index := flowRefsIndex(t, api, classes, nil)
			report := Run(index, Options{SelectedClasses: []string{testClass}, SelectedMethod: row[3], LimitMode: vm.LimitModeStrict, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("missing selected test: %+v", report.Summary())
			}
			result := report.Suites[0].Cases[0]
			want := "Assertion Failed: G6|" + row[4]
			if result.Status != testreport.StatusFail || result.Problem == nil || result.Problem.Type != "System.AssertException" || result.Problem.Message != want {
				t.Fatalf("expected native capture assertion %q; Glade status %s, problem %+v", want, result.Status, result.Problem)
			}
		})
	}
}
