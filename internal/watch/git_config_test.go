package watch

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestGitChangesLoadedConfiguration(t *testing.T) {
	repo := gitFixtureRoot(t)
	start := filepath.Join(repo, "start")
	middle := filepath.Join(repo, "middle", "glade.yml")
	root := filepath.Join(repo, "consumer")
	manifest := filepath.Join(root, "src", "module", "sfdx-project.json")
	ignore := filepath.Join(repo, ".forceignore")
	writeWatchFile(t, filepath.Join(start, "glade.yml"), "project:\n  root: ../middle\n")
	writeWatchFile(t, middle, "project:\n  root: ../consumer\n")
	writeWatchFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"src"}]}`)
	writeWatchFile(t, manifest, `{"namespace":"initial"}`)
	writeWatchFile(t, filepath.Join(filepath.Dir(manifest), "Service.cls"), "public class Service {}")
	writeWatchFile(t, ignore, "Unrelated.cls\n")
	commitGitFixture(t, repo)

	load := func() project.Project {
		t.Helper()
		p, err := project.Load(start)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	loaded := load()
	if loaded.Root != root || loaded.SourceNamespaceRoots[filepath.Dir(manifest)] != "initial" || !slices.Contains(loaded.ForceIgnoreConfigs, ignore) {
		t.Fatal("expected both redirects, the nested namespace, and the governing ignore file to load")
	}

	type wantChange struct {
		path string
		op   ChangeOp
	}
	check := func(p project.Project, want []wantChange) {
		t.Helper()
		changes, err := GitChangesSinceInProject(start, "HEAD", p)
		if err != nil {
			t.Fatal(err)
		}
		var got []wantChange
		for _, change := range changes {
			if change.Kind != FileKindIgnored {
				t.Errorf("kind for %s = %s, want configuration change", change.Path, change.Kind)
			}
			got = append(got, wantChange{change.Path, change.Op})
		}
		if !slices.Equal(got, want) {
			t.Errorf("changes = %v, want %v", got, want)
		}
	}
	writeWatchFile(t, middle, "project:\n  root: ../consumer\n# updated\n")
	writeWatchFile(t, ignore, "Service.cls\n")
	writeWatchFile(t, manifest, `{"namespace":"updated"}`)
	check(loaded, []wantChange{{ignore, ChangeModified}, {manifest, ChangeModified}, {middle, ChangeModified}})

	for _, path := range []string{manifest, ignore} {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	newManifest := filepath.Join(root, "src", "new", "sfdx-project.json")
	writeWatchFile(t, newManifest, `{"namespace":"newmodule"}`)
	for _, dir := range []string{"node_modules", ".hidden", "__tests__"} {
		writeWatchFile(t, filepath.Join(root, "src", dir, "sfdx-project.json"), `{"namespace":"outside"}`)
	}
	want := []wantChange{{ignore, ChangeDeleted}, {manifest, ChangeDeleted}, {middle, ChangeModified}, {newManifest, ChangeAdded}}
	check(loaded, want)
	check(load(), want)
}

func TestGitChangesUseLoadedForceIgnoreRules(t *testing.T) {
	repo := gitFixtureRoot(t)
	ignore := filepath.Join(repo, ".forceignore")
	writeWatchFile(t, ignore, "MetaOnly.cls-meta.xml\n")
	writeWatchFile(t, filepath.Join(repo, "src", "Seed.cls"), "public class Seed {}")
	commitGitFixture(t, repo)
	loaded, err := project.Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	writeWatchFile(t, ignore, "Visible.cls-meta.xml\n")
	commitGitFixture(t, repo)
	metaOnly := filepath.Join(repo, "src", "MetaOnly.cls")
	visible := filepath.Join(repo, "src", "Visible.cls")
	writeWatchFile(t, metaOnly, "public class MetaOnly {}")
	writeWatchFile(t, visible, "public class Visible {}")
	reloaded, err := project.Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		p    project.Project
		want string
	}{{loaded, visible}, {reloaded, metaOnly}} {
		changes, err := GitChangesSinceInProject(repo, "HEAD", tc.p)
		if err != nil || len(changes) != 1 || changes[0].Path != tc.want || changes[0].Op != ChangeAdded {
			t.Fatalf("changes = %v, %v; want added %s", changes, err, tc.want)
		}
	}
}
