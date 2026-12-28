package apextest

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// docs/CODE_COVERAGE.md: a property counts only when read or written.
func TestPropertyCoverageFollowsConditionalEvaluation(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	classes := filepath.Join(root, "force-app", "classes")
	writeFile(t, filepath.Join(classes, "Probe.cls"), `public class Probe {
    public static Integer skipped { get; set; }
    public static Long fallback { get; set; }
    public Integer other { get; set; }
    public static Integer written { get; set; }
    public Integer selected { get; set; }
}`)
	writeFile(t, filepath.Join(classes, "ProbeTest.cls"), `@IsTest private class ProbeTest {
    @IsTest static void check() {
        Boolean yes = true;
        Probe item = new Probe();
        Integer n = yes ? 1 : Probe.skipped;
        Object m = n ?? Probe.fallback;
        Probe.written = !yes ? item.other : n;
        Integer read = yes ? item.selected : 2;
        System.assertEquals(1, n);
        System.assertEquals(null, read);
    }
}`)
	report := testreport.NativePerTestRows(Run(loadTestIndex(t, root), Options{
		NoDiskCache: true, Parallelism: 1, CodeCoverage: true, CoverageSynchronous: true,
	}))
	if report.Summary().Passed != 1 {
		t.Fatalf("test did not pass: %s", firstRunProblem(report))
	}
	rows := report.Suites[0].Cases[0].Coverage
	if len(rows) != 1 || rows[0].Name != "Probe" {
		t.Fatalf("coverage rows = %v, want Probe", rowNames(rows))
	}
	if got := rows[0].CoveredLines; !slices.Equal(got, []int{5, 6}) {
		t.Fatalf("want only the write and selected read on lines 5 and 6, got %v", got)
	}
}
