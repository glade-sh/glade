package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestRestIntakeKeyedOutputNative(t *testing.T) {
	const fixture = "testdata/conformance/rest_intake_keyed_output"
	cases := readNativeTSV(t, filepath.Join(fixture, "cases.tsv"))
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, assignment := range []string{"assigned", "unassigned"} {
			t.Run(api+"/"+assignment, func(t *testing.T) {
				root := accountCaptureProject(t, fixture, api)
				if assignment == "assigned" {
					writeCapturedAssignments(t, root, "SampleIntakeAccess")
				}
				observed := map[string][]string{}
				run := Run(loadTestIndex(t, root), Options{
					SelectedClasses: []string{"SampleIntakeProbeTest"},
					NoDiskCache:     true,
					Parallelism:     1,
					debugSink: func(_, method string, lines []string) {
						for _, line := range lines {
							if observation, ok := strings.CutPrefix(line, "SAMPLE|"); ok {
								observed[method] = append(observed[method], observation)
							}
						}
					},
				})
				if len(run.Suites) != 1 || run.Summary().Total != 4 {
					t.Fatalf("expected four named tests: %+v", run.Suites)
				}
				for _, c := range run.Suites[0].Cases {
					var want []string
					for _, row := range rows {
						if row["api"] == api && row["assignment"] == assignment && row["method"] == c.MethodName {
							want = append(want, row["observation"])
						}
					}
					if len(want) == 0 || !slices.Equal(observed[c.MethodName], want) {
						t.Errorf("%s\nGlade: %q\nSalesforce: %q", c.MethodName, observed[c.MethodName], want)
					}
					outcome := string(c.Status)
					if c.Status == testreport.StatusFail && c.Problem != nil {
						outcome = c.Problem.Type + ": " + c.Problem.Message
					}
					matched := slices.ContainsFunc(cases, func(row map[string]string) bool {
						return row["api"] == api && row["assignment"] == assignment &&
							row["method"] == c.MethodName && row["outcome"] == outcome
					})
					if !matched {
						t.Errorf("%s: no native case matches outcome %q", c.MethodName, outcome)
					}
				}
			})
		}
	}
}
