package apextest

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestActiveVersionSelectionNativeConformance(t *testing.T) {
	const fixture = "testdata/native-capture/active_version_selection"
	const class = "ProbeVersionSelectionTest"
	rows := readScopeRunnerTSV(t, filepath.Join(fixture, "org.tsv"), []string{"api", "route", "method", "run", "observation"})
	want := map[[4]string]string{}
	for _, row := range rows {
		key := [4]string{row[0], row[1], row[2], row[3]}
		if _, duplicate := want[key]; duplicate {
			t.Fatalf("duplicate native row %v", key)
		}
		want[key] = row[4]
	}

	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		root := t.TempDir()
		copyTree(t, filepath.Join(fixture, "project"), root, api)
		index := loadTestIndex(t, root)
		for _, method := range []string{"forwardRows", "reverseRows", "effectiveCutoff"} {
			t.Run(api+"/"+method, func(t *testing.T) {
				result := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true})
				if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
					t.Fatalf("expected one named Apex test, got %+v", result.Summary())
				}
				problem := result.Suites[0].Cases[0].Problem
				if problem == nil || !strings.HasSuffix(problem.Type, ".ObservationException") {
					t.Fatalf("expected the observation exception, got %+v", problem)
				}
				got := activeVersionObservation(t, problem.Message)
				if method == "effectiveCutoff" {
					checkActiveVersionObservation(t, want, [4]string{api, "istest", method, "1"}, got, false)
					return
				}
				for run := 1; run <= 3; run++ {
					checkActiveVersionObservation(t, want, [4]string{api, "istest", method, strconv.Itoa(run)}, got, true)
				}
			})
		}
		t.Run(api+"/anonymousCutoff", func(t *testing.T) {
			source := readFixtureFile(t, filepath.Join(fixture, "anonymous-cutoff.apex"))
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org, err := OrgFromIndexWithConfiguredPermissions(index)
			if err != nil {
				t.Fatal(err)
			}
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Debug) != 1 {
				t.Fatalf("expected one anonymous observation, got %q", result.Debug)
			}
			got := activeVersionObservation(t, result.Debug[0])
			checkActiveVersionObservation(t, want, [4]string{api, "anonymous", "effectiveCutoff", "1"}, got, false)
		})
	}
	if len(want) != 19*8 {
		t.Fatalf("expected %d native observations, got %d", 19*8, len(want))
	}
}

func activeVersionObservation(t *testing.T, message string) string {
	t.Helper()
	_, observation, ok := strings.Cut(message, "OBS=")
	if !ok || !strings.HasSuffix(observation, "=END") {
		t.Fatalf("incomplete observation %q", message)
	}
	return strings.TrimSuffix(observation, "=END")
}

func checkActiveVersionObservation(t *testing.T, want map[[4]string]string, key [4]string, got string, unorderedTie bool) {
	t.Helper()
	native, ok := want[key]
	if !ok {
		t.Fatalf("missing native row %v", key)
	}
	if unorderedTie {
		got, native = unorderedTiedListing(got), unorderedTiedListing(native)
	}
	if got != native {
		t.Errorf("native row %v: got %q, native %q", key, got, native)
	}
}

// Only the list before the first slash has equal sort keys. The selected
// reference, its bytes and the unfiltered control still compare exactly.
func unorderedTiedListing(stage string) string {
	listing, selection, _ := strings.Cut(stage, "/")
	sequences := strings.Split(listing, ",")
	slices.Sort(sequences)
	return strings.Join(sequences, ",") + "/" + selection
}
