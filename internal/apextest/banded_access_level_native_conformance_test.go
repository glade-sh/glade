package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestBandedAccessLevelClauseConflictNativeConformance(t *testing.T) {
	// The API 50.0 grid example (c00d486db9) and native scratch captures
	// at 50.0, 59.0, and 61.0 observed the same assertion.
	const class = "SamFollow62"
	const want = "Assertion Failed: RESULT => EX System.SecurityException: Cannot use the WITH AccessLevel clause in dynamic queries that also specify an access level."

	for _, api := range []string{"50.0", "59.0", "61.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTreePlain(t, filepath.Join("testdata", "conformance", "sharing_access_follow", "project"), root)
			writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			index := loadTestIndex(t, root)

			for _, method := range []string{
				"f_u3_02u_open_userclause_userarg",
				"f_u3_03d_count_plain",
				"f_u3_03o_binds_open_sysclause_userarg",
			} {
				t.Run(method, func(t *testing.T) {
					run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("expected one test result, got %+v", run.Summary())
					}
					got := run.Suites[0].Cases[0]
					if got.Status != testreport.StatusFail || got.Problem == nil || got.Problem.Type != "System.AssertException" || got.Problem.Message != want {
						t.Fatalf("native assertion %q, Glade status %s and problem %+v", want, got.Status, got.Problem)
					}
				})
			}
		})
	}
}
