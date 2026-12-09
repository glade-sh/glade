package testdaemon

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/watch"
)

func TestDaemonOptionsUsePublishedProjectSnapshot(t *testing.T) {
	published := project.Project{Root: "published", SourceAPIVersion: "67.0"}
	caller := project.Project{Root: "caller"}
	got := (&Daemon{}).optionsForGeneration(apextest.Options{ProjectSnapshot: &caller}, daemonGeneration{project: published})
	if got.ProjectSnapshot == nil || !reflect.DeepEqual(*got.ProjectSnapshot, published) {
		t.Fatalf("runner project = %#v, want published project %#v", got.ProjectSnapshot, published)
	}
}

func TestDaemonProjectSnapshotRoutes(t *testing.T) {
	opts := apextest.Options{NoDiskCache: true, Parallelism: 1}
	routes := []struct {
		name string
		run  func(*Daemon) (testreport.Run, error)
	}{
		{"filter", func(d *Daemon) (testreport.Run, error) { return d.RunFilter("SnapshotTest"), nil }},
		{"options", func(d *Daemon) (testreport.Run, error) { return d.RunOptions(opts), nil }},
		{"selection", func(d *Daemon) (testreport.Run, error) {
			return d.RunSelectionContext(context.Background(), opts, watch.TestSelection{Mode: watch.SelectionDirect, TestClasses: []string{"SnapshotTest"}}), nil
		}},
		{"changed_since", func(d *Daemon) (testreport.Run, error) {
			run, _, err := d.RunChangedSince("HEAD")
			return run, err
		}},
		{"changed_since_options", func(d *Daemon) (testreport.Run, error) {
			run, _, err := d.RunChangedSinceOptions("HEAD", opts)
			return run, err
		}},
		{"request", func(d *Daemon) (testreport.Run, error) {
			run, _, _, err := d.RunRequestV1(context.Background(), NewRunRequestV1(opts, "", 0, 0, false), nil, nil)
			return run, err
		}},
		{"request_changed_since", func(d *Daemon) (testreport.Run, error) {
			run, _, _, err := d.RunRequestV1(context.Background(), NewRunRequestV1(opts, "HEAD", 0, 0, false), nil, nil)
			return run, err
		}},
		{"request_shard", func(d *Daemon) (testreport.Run, error) {
			run, _, _, err := d.RunRequestV1(context.Background(), NewRunRequestV1(opts, "", 1, 0, false), nil, nil)
			return run, err
		}},
		{"request_selected_method", func(d *Daemon) (testreport.Run, error) {
			selected := opts
			selected.SelectedClasses = []string{"SnapshotTest"}
			selected.SelectedMethod = "passes"
			run, _, _, err := d.RunRequestV1(context.Background(), NewRunRequestV1(selected, "", 0, 0, false), nil, nil)
			return run, err
		}},
	}
	for _, api := range []string{"62.0", "67.0"} {
		for _, route := range routes {
			t.Run(api+"/"+route.name, func(t *testing.T) {
				t.Cleanup(apextest.InvalidateRuntimeCaches)
				root := t.TempDir()
				manifest := filepath.Join(root, "sfdx-project.json")
				writeFile(t, manifest, fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
				classPath := filepath.Join(root, "force-app/main/default/classes/SnapshotTest.cls")
				source := `@IsTest private class SnapshotTest { @IsTest static void passes() { System.assertEquals(2, 1 + 1); } }`
				writeFile(t, classPath, source)
				writeFile(t, classPath+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
				// Only the changed-since routes inspect Git history.
				switch route.name {
				case "changed_since", "changed_since_options", "request_changed_since":
					protocolWiringGit(t, root, "init", "-q")
					protocolWiringGit(t, root, "add", ".")
					protocolWiringGit(t, root, "-c", "user.name=Glade Tests", "-c", "user.email=tests@glade.local", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
					writeFile(t, classPath, source+"\n")
				}
				d, err := New(root)
				if err != nil {
					t.Fatal(err)
				}
				// The runner must use the generation published before this disk edit.
				writeFile(t, manifest, "{\n")
				run, err := route.run(d)
				if err != nil {
					t.Fatal(err)
				}
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("captured project run summary = %#v; suites=%#v", summary, run.Suites)
				}
			})
		}
	}
}

func TestGitSelectionUsesPublishedProjectScope(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "consumer")
	config := filepath.Join(root, "glade.yml")
	writeFile(t, config, "project:\n  extraMetadataDirs: [../supplemental]\n")
	writeFile(t, filepath.Join(repo, "supplemental/README"), "")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"src","default":true}]}`)
	writeFile(t, filepath.Join(root, "src/classes/ScopeTest.cls"), "@IsTest private class ScopeTest { @IsTest static void runs() {} }")
	d, err := New(root)
	if err != nil {
		t.Fatal(err)
	}

	// Commit a different configuration after the daemon has published its index.
	// Only the new file in the previously loaded metadata directory is dirty.
	writeFile(t, config, "project:\n  extraMetadataDirs: []\n")
	protocolWiringGit(t, repo, "init", "-q")
	protocolWiringGit(t, repo, "add", ".")
	protocolWiringGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
	writeFile(t, filepath.Join(repo, "supplemental/sites/Synthetic.site"), "<CustomSite/>")

	for _, route := range []string{"direct", "request"} {
		t.Run(route, func(t *testing.T) {
			checkGitSelectionRunsOneTest(t, d, route)
		})
	}
}

func TestGitSelectionAfterDependencyLinkDeletion(t *testing.T) {
	for _, route := range []string{"direct", "request"} {
		t.Run(route, func(t *testing.T) {
			t.Cleanup(apextest.InvalidateRuntimeCaches)
			root, _ := editSnapshotProject(t)
			target := t.TempDir()
			writeFile(t, filepath.Join(target, "sfdx-project.json"), `{"namespace":"pkg","packageDirectories":[{"path":"src"}]}`)
			writeFile(t, filepath.Join(target, "src/classes/Service.cls"), "global class Service {}")
			link := filepath.Join(root, "dependency")
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [pkg:dependency]\n")
			protocolWiringGit(t, root, "init", "-q")
			protocolWiringGit(t, root, "add", ".")
			protocolWiringGit(t, root, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
			d, err := New(root)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(link); err != nil {
				t.Fatal(err)
			}
			// The project test does not reference the missing dependency.
			checkGitSelectionRunsOneTest(t, d, route)
		})
	}
}

func checkGitSelectionRunsOneTest(t *testing.T, d *Daemon, route string) {
	t.Helper()
	opts := apextest.Options{NoDiskCache: true, Parallelism: 1}
	var run testreport.Run
	var selection watch.TestSelection
	var err error
	if route == "request" {
		run, selection, _, err = d.RunRequestV1(context.Background(), NewRunRequestV1(opts, "HEAD", 0, 0, false), nil, nil)
	} else {
		run, selection, err = d.RunChangedSinceOptions("HEAD", opts)
	}
	if err != nil {
		t.Fatal(err)
	}
	if summary := run.Summary(); selection.Mode != watch.SelectionAll || summary.Total != 1 || summary.Passed != 1 {
		t.Fatalf("selection = %v, summary = %#v, problems = %s; want all and one passing test", selection.Mode, summary, runProblems(run))
	}
}
