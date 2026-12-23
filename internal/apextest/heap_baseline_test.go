package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The text before the + is held while getHeapSize() runs, so 'seed=' adds five
// bytes to the reading.
//
// NATIVE heap_operand testdata/conformance/heap_sample_values/org.tsv:661-664 isTest 50.0-68.0
func TestNamedHeapBaselineWithQueryCapOverride(t *testing.T) {
	const source = `@IsTest private class HeapBaselineTest {
        @IsTest static void observe() {
            System.debug('seed='+Limits.getHeapSize());
            System.assert(true);
        }
    }`
	assertNamedHeapSeed(t, source, vm.LimitCaps{}, false, "seed=996")
	caps, _ := vm.LimitCapsForProfile("default")
	caps.Queries = 99
	assertNamedHeapSeed(t, source, caps, true, "seed=996")
	caps.HeapSize = 100
	assertNamedHeapSeed(t, source, caps, true, "seed=996")
}

func assertNamedHeapSeed(t *testing.T, source string, caps vm.LimitCaps, capsSet bool, want string) {
	t.Helper()
	index := nativeBoundaryIndex(t, "62.0", map[string]string{"HeapBaselineTest": source}, nil)
	writeFile(t, filepath.Join(index.Project.Root, "glade.yml"), "test:\n  heapBaselineBytes: 990\n")
	var debug []string
	report := Run(index, Options{
		SelectedClasses: []string{"HeapBaselineTest"}, SelectedMethod: "observe",
		LimitMode: vm.LimitModeStrict, LimitCaps: caps, LimitCapsSet: capsSet, NoDiskCache: true, Parallelism: 1,
		debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
	})
	if report.Summary().Passed != 1 || !slices.Equal(debug, []string{want}) {
		t.Fatalf("debug = %q, want %q with one passed test; summary = %+v", debug, want, report.Summary())
	}
}

func TestNamedHeapBaselineWithEmptyStatementTable(t *testing.T) {
	const source = `@IsTest private class HeapBaselineTest {
        @IsTest static void observe() {
            System.debug('seed='+Limits.getHeapSize());
        }
    }`
	assertNamedHeapSeed(t, source, vm.LimitCaps{}, false, "seed=995")
	withArgs := strings.Replace(source, "@IsTest static", "@IsTest(SeeAllData=true) static", 1)
	assertNamedHeapSeed(t, withArgs, vm.LimitCaps{}, false, "seed=995")
}

func TestNamedHeapCalibrationAfterLineNine(t *testing.T) {
	const source = "@IsTest private class HeapBaselineTest { @IsTest static void observe() { Integer h=Limits.getHeapSize(); System.debug('seed='+h); System.assert(true); } }"
	assertNamedHeapSeed(t, strings.Repeat("\n", 9)+source, vm.LimitCaps{}, false, "seed=992")
}
