package refactorproof

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/enterprise"
)

func TestResultStatusRanksFailuresFirst(t *testing.T) {
	result := Result{Stages: []StageResult{
		{Name: StageAffectedTests, Status: StageStatusNotRun},
		{Name: StageSemanticCheck, Status: StageStatusPass},
		{Name: StageAPISurfaceDelta, Status: StageStatusFail},
	}}

	if got := result.Status(); got != StageStatusFail {
		t.Fatalf("status = %q, want %q", got, StageStatusFail)
	}
}

func TestResultStatusWarnsWhenTestsAreNotRun(t *testing.T) {
	result := Result{Stages: []StageResult{
		{Name: StageGitDiff, Status: StageStatusPass},
		{Name: StageAffectedTests, Status: StageStatusNotRun},
	}}

	if got := result.Status(); got != StageStatusWarn {
		t.Fatalf("status = %q, want %q", got, StageStatusWarn)
	}
}

func TestProofFindingsWarnWhenStageNotRun(t *testing.T) {
	findings := proofFindings([]StageResult{{
		Name:    StageAffectedTests,
		Status:  StageStatusNotRun,
		Message: "affected tests not run",
	}})
	if len(findings) != 1 {
		t.Fatalf("findings = %#v", findings)
	}
	if findings[0].Severity != enterprise.SeverityMedium {
		t.Fatalf("severity = %q, want %q", findings[0].Severity, enterprise.SeverityMedium)
	}
}

func TestProveReturnsEnterpriseReportWithSchemaVersion(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "local-tests", "enterprise-composed")

	result, err := Prove(context.Background(), Options{
		Root: root,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Report.SchemaVersion != enterprise.SchemaVersion {
		t.Fatalf("schema version = %q, want %q", result.Report.SchemaVersion, enterprise.SchemaVersion)
	}
	if len(result.Stages) == 0 {
		t.Fatal("expected proof stages")
	}
}

func TestProveChangedClassInNestedProject(t *testing.T) {
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(repo, "app")
	wrapper := filepath.Join(repo, "wrapper")
	writeProofFile(t, filepath.Join(wrapper, "glade.yml"), "project:\n  root: ../app\n")
	writeProofFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"src"}]}`)
	class := filepath.Join(root, "src", "Service.cls")
	writeProofFile(t, class, "public class Service {\n public void run() {}\n}\n")
	outside := filepath.Join(root, "other", "Unused.cls")
	writeProofFile(t, outside, "public class Unused {}\n")
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
	writeProofFile(t, class, "public class Service {\n}\n")
	writeProofFile(t, outside, "public class Unused { public void added() {} }\n")
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(repo, alias); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{root, filepath.Join(alias, "wrapper")} {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			result, err := Prove(context.Background(), Options{Root: dir, Since: "HEAD", FailOnAPIBreak: true})
			if err != nil {
				t.Fatal(err)
			}
			var gitDiff, apiDelta StageResult
			for _, stage := range result.Stages {
				switch stage.Name {
				case StageGitDiff:
					gitDiff = stage
				case StageAPISurfaceDelta:
					apiDelta = stage
				}
			}
			changes, _ := gitDiff.Details["changed_files"].([]ChangedFile)
			wantChanges := []ChangedFile{{Path: class, Kind: "apex_class", Operation: "modified", Symbol: "Service"}}
			if gitDiff.Status != StageStatusPass || !slices.Equal(changes, wantChanges) {
				t.Errorf("Git diff = %s %v, want pass %v", gitDiff.Status, changes, wantChanges)
			}
			removed, _ := apiDelta.Details["removed_or_changed"].([]string)
			wantRemoved := []string{"Service: public void run() {}"}
			if apiDelta.Status != StageStatusFail || !slices.Equal(removed, wantRemoved) {
				t.Errorf("API surface delta = %s %v, want fail %v", apiDelta.Status, removed, wantRemoved)
			}
		})
	}
}
