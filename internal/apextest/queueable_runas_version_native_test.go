package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// Grid chunks 04, 06 and 10 capture u2_06b_queue_stop_outside. The paired
// u2_06_queue_user control stops the test inside the submitting runAs block.
func TestQueueableRunAsVersionNativeConformance(t *testing.T) {
	const class = "SamProbe62"
	for _, api := range []string{"50.0", "58.0", "59.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyEventPrincipalProject(t, filepath.Join("testdata/conformance/sharing_access_modes/project"), root, api)
			index := loadTestIndex(t, root)
			outside := "qu same=false ;;"
			if api == "59.0" {
				outside = "qu same=true ;;"
			}
			for _, tc := range []struct{ method, observation string }{
				{"u2_06_queue_user", "qu same=true ;;"},
				{"u2_06b_queue_stop_outside", outside},
			} {
				t.Run(tc.method, func(t *testing.T) {
					run := Run(index, Options{
						SelectedClasses: []string{class}, SelectedMethod: tc.method, NoDiskCache: true, Parallelism: 1,
					})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("expected one observation: %+v", run.Summary())
					}
					problem := run.Suites[0].Cases[0].Problem
					want := "Assertion Failed: RESULT => " + tc.observation
					if problem == nil || problem.Type != "System.AssertException" || strings.TrimSpace(problem.Message) != want {
						t.Fatalf("Glade observation %+v, native %q", problem, want)
					}
				})
			}
		})
	}
}
