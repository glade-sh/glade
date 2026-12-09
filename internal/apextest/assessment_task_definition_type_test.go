package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestAssessmentTaskDefinitionTypeNative(t *testing.T) {
	const fixture = "testdata/conformance/assessment_task_definition_type"
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := copyNativeBehaviorProject(t, filepath.Join(fixture, "project"), api)
			index := loadTestIndex(t, root)
			org := capturedFixtureOrg(t, index, api)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
			program, err := vm.CompileAnonymousWithOptions("TaskLinkProbe.run();", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			var got, want []string
			for _, line := range result.Debug {
				if _, row, ok := strings.Cut(line, "ROW|"); ok {
					got = append(got, row)
				}
			}
			var testOutcomes []string
			for _, row := range rows[1:] {
				if len(row) != 4 {
					t.Fatalf("invalid native row %q", row)
				}
				if row[0] != api {
					continue
				}
				switch row[1] {
				case "named":
					want = append(want, row[2]+"|"+row[3])
				case "test-runner":
					testOutcomes = append(testOutcomes, row[2]+"|"+row[3])
				default:
					t.Fatalf("unknown native route %q", row[1])
				}
			}
			if len(want) != 42 || len(got) != len(want) {
				t.Fatalf("named probe row count: native %d, Glade %d", len(want), len(got))
			}
			for i, expected := range want {
				if got[i] != expected {
					t.Errorf("row %d: native %q, Glade %q", i+1, expected, got[i])
				}
			}
			if len(testOutcomes) != 1 || testOutcomes[0] != "savedTypes|Pass" {
				t.Fatalf("native shared setup test: %v", testOutcomes)
			}

			run := Run(index, Options{SelectedClasses: []string{"TaskLinkProbeTest"}, SelectedMethod: "savedTypes", NoDiskCache: true, Parallelism: 1})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("shared setup and savedTypes: %+v: %s", summary, firstRunProblem(run))
			}
		})
	}
}
