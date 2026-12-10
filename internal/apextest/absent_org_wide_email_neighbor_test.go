package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const senderNeighborFixture = "testdata/conformance/absent_org_wide_email"

func senderNeighborRows(t *testing.T, prefix string, count int) [][]string {
	t.Helper()
	file, err := os.Open(filepath.Join(senderNeighborFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var matches [][]string
	for _, row := range rows[1:] {
		if strings.HasPrefix(row[0], prefix) {
			matches = append(matches, row)
		}
	}
	want := count * absentOrgWideEmailNeighborAPICount
	if len(matches) != want {
		t.Fatalf("found %d native rows for %s, want %d", len(matches), prefix, want)
	}
	return matches
}

func TestAbsentOrgWideEmailCopyRecipientsNativeConformance(t *testing.T) {
	for _, row := range senderNeighborRows(t, "neighbor_004_", 2) {
		id, api, want := row[0], row[1], row[5]
		t.Run(id+"/"+api, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(senderNeighborFixture, id+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, t.TempDir())
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			result, err := runner.newMachine().Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			outcome := strings.NewReplacer("success=", "", ";error=", ":").Replace(want)
			if len(result.Debug) != 1 || result.Debug[0] != "NEIGHBOR_RESULT="+outcome {
				t.Fatalf("debug = %q, want %s", result.Debug, outcome)
			}
		})
	}
}

func TestAbsentOrgWideEmailFutureNativeConformance(t *testing.T) {
	for _, row := range senderNeighborRows(t, "neighbor_005_future", 1) {
		api := row[1]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(senderNeighborFixture, "future-sender"))); err != nil {
				t.Fatal(err)
			}
			for _, rel := range []string{
				"sfdx-project.json",
				"force-app/main/default/classes/NeighborFuture.cls-meta.xml",
				"force-app/main/default/classes/NeighborFutureTest.cls-meta.xml",
			} {
				path := filepath.Join(root, rel)
				source, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, path, strings.ReplaceAll(string(source), "67.0", api))
			}
			index := loadTestIndex(t, root)
			report := Run(index, Options{SelectedClasses: []string{"NeighborFutureTest"}, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("expected one Apex test: %+v", report)
			}
			result := report.Suites[0].Cases[0]
			if result.Status != "pass" {
				t.Fatalf("Apex test status = %s (%+v), want %s with %s", result.Status, result.Problem, row[4], row[5])
			}
		})
	}
}
