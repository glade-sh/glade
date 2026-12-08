package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

const permissionGroupFixture = "testdata/permission_group_fixture"

func TestAbsentPermissionGroupFailsInSetup(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(permissionGroupFixture)); err != nil {
		t.Fatal(err)
	}
	group := filepath.Join(root, "force-app/main/default/permissionsetgroups/SamplePresentGroup.permissionsetgroup-meta.xml")
	if err := os.Remove(group); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}

	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	if summary := run.Summary(); summary.Total != 2 || summary.Failed != 2 {
		t.Fatalf("expected two setup failures, got %+v (%s)", summary, firstRunProblem(run))
	}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.Status != testreport.StatusFail || !c.EntryNotRun || c.Problem == nil || c.Problem.Type != "System.NullPointerException" || c.Problem.ResultMessage() != "Attempt to de-reference a null object" {
				t.Errorf("%s: status=%s entryNotRun=%t problem=%+v", c.MethodName, c.Status, c.EntryNotRun, c.Problem)
			}
		}
	}
}

func TestAssignedPermissionGroupInventory(t *testing.T) {
	run := Run(loadTestIndex(t, permissionGroupFixture), Options{NoDiskCache: true, Parallelism: 1})
	if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
		t.Fatalf("expected both fixture methods to pass, got %+v (%s)", summary, firstRunProblem(run))
	}
}
