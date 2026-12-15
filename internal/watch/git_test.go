package watch

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestGitChangesSinceReturnsWatchableChanges(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	root := t.TempDir()
	runGit(t, root, "init")
	runGit(t, root, "config", "user.email", "glade@example.test")
	runGit(t, root, "config", "user.name", "GLADE")
	classPath := filepath.Join(root, "force-app", "main", "default", "classes", "PassingTest.cls")
	if err := os.MkdirAll(filepath.Dir(classPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(classPath, []byte("@isTest private class PassingTest {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-m", "baseline")
	if err := os.WriteFile(classPath, []byte("@isTest private class PassingTest { @isTest static void runs() {} }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	changes, err := GitChangesSince(root, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 {
		t.Fatalf("changes = %#v, want one change", changes)
	}
	if changes[0].Kind != FileKindApexClass || changes[0].Name != "PassingTest" || changes[0].Op != ChangeModified {
		t.Fatalf("change = %#v", changes[0])
	}
}

func runGit(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestGitChangesSinceMetadataOnlyChanges(t *testing.T) {
	for _, tc := range []struct {
		name, path, before, after string
		selected                  bool
	}{
		{"scratch definition", "config/project-scratch-def.json", `{"edition":"Developer"}`, `{"edition":"Enterprise"}`, false},
		{"class API version", "force-app/main/default/classes/InvoiceService.cls-meta.xml", "<ApexClass><apiVersion>62.0</apiVersion></ApexClass>", "<ApexClass><apiVersion>67.0</apiVersion></ApexClass>", false},
		{"legacy object", "force-app/main/default/objects/Invoice__c.object", "<CustomObject><label>Invoice</label></CustomObject>", "<CustomObject><label>Updated invoice</label></CustomObject>", true},
		{"flow", "force-app/main/default/flows/Invoice.flow-meta.xml", "<Flow><status>Draft</status></Flow>", "<Flow><status>Active</status></Flow>", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			runGit(t, root, "init")
			runGit(t, root, "config", "user.email", "glade@example.test")
			runGit(t, root, "config", "user.name", "GLADE")
			path := filepath.Join(root, filepath.FromSlash(tc.path))
			writeWatchFile(t, path, tc.before)
			runGit(t, root, "add", ".")
			runGit(t, root, "commit", "-m", "baseline")
			writeWatchFile(t, path, tc.after)

			changes, err := GitChangesSince(root, "HEAD")
			if err != nil {
				t.Fatal(err)
			}
			selection := SelectAffectedTests(testIndex(root), changes)
			if !tc.selected {
				if len(changes) != 0 || selection.Mode != SelectionNone {
					t.Fatalf("changes = %#v, selection = %#v, want no selection", changes, selection)
				}
				return
			}
			if len(changes) != 1 || changes[0].Path != path || changes[0].Op != ChangeModified {
				t.Fatalf("changes = %#v, want one modification for %s", changes, tc.path)
			}
			if selection.Mode != SelectionAll || len(selection.TestClasses) != 2 {
				t.Fatalf("selection = %#v, want both tests", selection)
			}
		})
	}
}

func TestGitChangesAcrossProjectScopeBoundaries(t *testing.T) {
	repo := gitFixtureRoot(t)
	root := filepath.Join(repo, "app")
	metadata := filepath.Join(repo, "metadata")
	unrelated := filepath.Join(repo, "unrelated")
	writeWatchFile(t, filepath.Join(root, "glade.yml"), "project:\n  extraMetadataDirs: [../metadata]\n")
	writeWatchFile(t, filepath.Join(repo, "redirect", "glade.yml"), "project:\n  root: ../app\n")
	writeWatchFile(t, filepath.Join(repo, "consumer", "glade.yml"), "project:\n  managedPackageDependencies: [pkg:../app]\n")
	writeWatchFile(t, filepath.Join(repo, "shim", "glade.yml"), "project:\n  packageShims: [pkg:../app]\n")
	alias := filepath.Join(t.TempDir(), "workspace")
	if err := os.Symlink(repo, alias); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(metadata, "Moved.site")
	edited := filepath.Join(metadata, "Edited.site-meta.xml")
	writeWatchFile(t, moved, "<CustomSite/>")
	writeWatchFile(t, edited, "<CustomSite/>")
	writeWatchFile(t, filepath.Join(unrelated, "README"), "")
	renamed := filepath.Join(root, "New.cls")
	writeWatchFile(t, filepath.Join(root, "README"), "public class New {}")
	commitGitFixture(t, repo)

	runGit(t, repo, "mv", filepath.Join(root, "README"), renamed)
	runGit(t, repo, "mv", moved, filepath.Join(unrelated, "Moved.site"))
	writeWatchFile(t, edited, "<CustomSite/>\n")
	added := filepath.Join(metadata, "Added.site")
	writeWatchFile(t, added, "<CustomSite/>")
	writeWatchFile(t, filepath.Join(unrelated, "Other.site"), "<CustomSite/>")

	for _, dir := range []string{root, filepath.Join(repo, "redirect"), filepath.Join(repo, "consumer"), filepath.Join(repo, "shim"), filepath.Join(alias, "app")} {
		t.Run(filepath.Base(filepath.Dir(dir))+"/"+filepath.Base(dir), func(t *testing.T) {
			changes, err := GitChangesSince(dir, "HEAD")
			if err != nil {
				t.Fatal(err)
			}
			wantRenamed := renamed
			if dir == filepath.Join(alias, "app") {
				wantRenamed = filepath.Join(dir, "New.cls")
			}
			want := []struct {
				path string
				op   ChangeOp
				kind FileKind
			}{
				{wantRenamed, ChangeModified, FileKindApexClass},
				{edited, ChangeModified, FileKindSiteMeta},
				{moved, ChangeDeleted, FileKindSiteMeta},
				{added, ChangeAdded, FileKindSiteMeta},
			}
			if len(changes) != len(want) {
				t.Fatalf("changes = %#v, want renamed class, edited Site, moved-out Site, then untracked Site", changes)
			}
			for i, w := range want {
				if got := changes[i]; got.Path != w.path || got.Op != w.op || got.Kind != w.kind {
					t.Errorf("change %d = %#v, want %s %s (%s)", i, got, w.op, w.path, w.kind)
				}
			}
		})
	}
}

func gitFixtureRoot(t *testing.T) string {
	t.Helper()
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

func commitGitFixture(t *testing.T, repo string) {
	t.Helper()
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
}

func TestGitChangesInSiblingPackageDirectories(t *testing.T) {
	repo := gitFixtureRoot(t)
	root := filepath.Join(repo, "app")
	manifest := `{"packageDirectories":[{"path":"../source","default":true}]}`
	writeWatchFile(t, filepath.Join(root, "sfdx-project.json"), manifest)
	writeWatchFile(t, filepath.Join(repo, "consumer/glade.yml"), "project:\n  managedPackageDependencies: [pkg:../app]\n")
	writeWatchFile(t, filepath.Join(repo, "shim/glade.yml"), "project:\n  packageShims: [pkg:../app]\n")
	class := filepath.Join(repo, "source/Service.cls")
	writeWatchFile(t, class, "public class Service {}")
	commitGitFixture(t, repo)
	writeWatchFile(t, class, "public class Service {}\n")
	writeWatchFile(t, filepath.Join(repo, "other/Other.cls"), "public class Other {}")

	for _, dir := range []string{"app", "consumer", "shim"} {
		t.Run(dir, func(t *testing.T) {
			changes, err := GitChangesSince(filepath.Join(repo, dir), "HEAD")
			if err != nil {
				t.Fatal(err)
			}
			if len(changes) != 1 || changes[0].Path != class || changes[0].Kind != FileKindApexClass || changes[0].Op != ChangeModified {
				t.Fatalf("changes = %#v, want modified %s", changes, class)
			}
		})
	}

	t.Run("direct package inside a transitive source root", func(t *testing.T) {
		parent := filepath.Join(repo, "parent")
		writeWatchFile(t, filepath.Join(parent, "glade.yml"), "project:\n  managedPackageDependencies: [nested:../source]\n")
		writeWatchFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [parent:../parent]\n")
		runGit(t, repo, "add", "parent/glade.yml", "app/glade.yml")
		runGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", "load overlapping dependency")
		changes, err := GitChangesSince(root, "HEAD")
		if err != nil || len(changes) != 1 || changes[0].Path != class || changes[0].Op != ChangeModified {
			t.Fatalf("changes = %v, %v; want the directly loaded %s", changes, err, class)
		}
	})
}

func TestGitChangesPreservePathBytes(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "répertoire")
	tracked := filepath.Join(root, "A\tB.cls")
	added := filepath.Join(root, "A\nB.cls")
	writeWatchFile(t, tracked, "public class A {}")
	commitGitFixture(t, repo)
	writeWatchFile(t, tracked, "public class A {}\n")
	writeWatchFile(t, added, "public class B {}")
	changes, err := GitChangesSince(root, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 2 || changes[0].Path != tracked || changes[0].Op != ChangeModified || changes[1].Path != added || changes[1].Op != ChangeAdded {
		t.Fatalf("changes = %#v, want tracked %q then untracked %q", changes, tracked, added)
	}
}

func TestGitChangesDeletedDependencySymlink(t *testing.T) {
	repo := gitFixtureRoot(t)
	root := filepath.Join(repo, "app")
	writeWatchFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [pkg:../current/pkg]\n")
	writeWatchFile(t, filepath.Join(repo, "release/pkg/Service.cls"), "public class Service {}")
	link := filepath.Join(repo, "current")
	if err := os.Symlink("release", link); err != nil {
		t.Fatal(err)
	}
	commitGitFixture(t, repo)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.ManagedPackageDependencies) != 1 || p.ManagedPackageDependencies[0].Status != "loaded" {
		t.Fatalf("expected loaded dependency: %#v", p.DependencyDiagnostics)
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	reloaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, generation := range []project.Project{p, reloaded} {
		changes, err := GitChangesSinceInProject(root, "HEAD", generation)
		if err != nil {
			t.Fatal(err)
		}
		if len(changes) != 1 || changes[0].Path != link || changes[0].Kind != FileKindTopology || changes[0].Op != ChangeDeleted {
			t.Errorf("changes = %#v, want deleted dependency link %s", changes, link)
		}
	}
}
