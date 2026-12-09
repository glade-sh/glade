package gladecli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestReadOnlyExternalJUnitWithProjectParentTraversal(t *testing.T) {
	parent := t.TempDir()
	root, external := filepath.Join(parent, "project"), filepath.Join(parent, "external")
	writeReadOnlyProbeProject(t, root)
	child := filepath.Join(external, "child")
	if err := os.MkdirAll(child, 0755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(child, link); err != nil {
		t.Fatal(err)
	}
	junit := filepath.Join(external, "junit.xml")
	exit, diagnostic := runArtifactProbe(t, link+string(filepath.Separator)+"..", "--read-only", "--junit", junit)
	if exit != 0 {
		t.Fatal(diagnostic)
	}
	assertArtifactContains(t, junit, "<testsuites")
}

func TestReadOnlyExternalReportsWithUnreadableSubdirectory(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "project")
	writeReadOnlyProbeProject(t, root)
	unreadable := filepath.Join(root, "unreadable")
	if err := os.Mkdir(unreadable, 0000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(unreadable, 0700); err != nil {
			t.Error(err)
		}
	})
	if _, err := os.ReadDir(unreadable); !os.IsPermission(err) {
		t.Skipf("fixture requires a directory the process cannot read: %v", err)
	}
	for _, fixture := range []struct{ flag, marker string }{
		{"--junit", "<testsuites"},
		{"--cpu-risk-json", `"syncLimitMs"`},
	} {
		t.Run(fixture.flag, func(t *testing.T) {
			path := filepath.Join(parent, fixture.flag+".report")
			alias := path + ".alias"
			writeTestFile(t, path, "original")
			if err := os.Link(path, alias); err != nil {
				t.Fatal(err)
			}
			exit, diagnostic := runArtifactProbe(t, root, "--read-only", fixture.flag, path)
			if exit != 0 {
				t.Fatal(diagnostic)
			}
			report := assertArtifactContains(t, path, fixture.marker)
			if other, err := os.ReadFile(alias); err != nil || !bytes.Equal(report, other) {
				t.Fatalf("hard link has %q, error %v; want the same report as %s", other, err, filepath.Base(path))
			}
		})
	}
}

func TestCPURiskDistinctOutputsInWriteAndSearchOnlyDirectory(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	writeReadOnlyProbeProject(t, root)
	probe := filepath.Join(dir, "CaseProbe")
	writeTestFile(t, probe, "probe")
	if _, err := os.Stat(filepath.Join(dir, "caseprobe")); !os.IsNotExist(err) {
		if err == nil {
			t.Skip("fixture requires a case-sensitive directory")
		}
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(dir, 0700); err != nil {
			t.Error(err)
		}
	})
	if _, err := os.ReadDir(dir); !os.IsPermission(err) {
		t.Skipf("fixture requires a directory the process cannot read: %v", err)
	}
	risk, junit := filepath.Join(dir, "Risk.json"), filepath.Join(dir, "risk.json")
	exit, diagnostic := runArtifactProbe(t, root, "--cpu-risk-json", risk, "--junit", junit)
	if exit != 0 {
		t.Fatal(diagnostic)
	}
	assertArtifactContains(t, risk, `"syncLimitMs"`)
	assertArtifactContains(t, junit, "<testsuites")
}

func TestInitMatchesLegacyPackageDirectoryBytes(t *testing.T) {
	for _, dir := range []string{`src\test`, "src\\archive\xff"} {
		root := t.TempDir()
		var out, errOut bytes.Buffer
		exit := Run(context.Background(), []string{"init", "--project", root, "--yes", "--package-dir", dir}, &out, &errOut)
		if exit != 0 {
			t.Fatalf("init exit %d: %s", exit, errOut.String())
		}
		path := filepath.Join(root, "glade.yml")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		want := "project:\n  root: .\n  packageDirs: [" + dir + "]\n" +
			"  dependencies: []\n  managedPackageDependencies: []\n  dependencyPaths: []\norg:\n  features: []\n"
		if string(data) != want {
			t.Errorf("glade.yml = %q; want exact legacy content %q", data, want)
		}
	}
}

func TestCPURiskLateJUnitAliasPreservesFirstReport(t *testing.T) {
	for _, alias := range []string{"dangling symlink", "symlink parent traversal", "Unicode case fold"} {
		t.Run(alias, func(t *testing.T) {
			dir, root := t.TempDir(), t.TempDir()
			writeReadOnlyProbeProject(t, root)
			risk := filepath.Join(dir, "report.json")
			junit := filepath.Join(dir, "junit.xml")
			switch alias {
			case "dangling symlink":
				if err := os.Symlink(filepath.Base(risk), junit); err != nil {
					t.Fatal(err)
				}
			case "symlink parent traversal":
				child := filepath.Join(dir, "child")
				if err := os.Mkdir(child, 0700); err != nil {
					t.Fatal(err)
				}
				link := filepath.Join(t.TempDir(), "link")
				if err := os.Symlink(child, link); err != nil {
					t.Fatal(err)
				}
				junit = link + string(filepath.Separator) + ".." + string(filepath.Separator) + filepath.Base(risk)
			case "Unicode case fold":
				probe := filepath.Join(dir, "Straße.probe")
				writeTestFile(t, probe, "probe")
				if _, err := os.Stat(filepath.Join(dir, "STRASSE.probe")); os.IsNotExist(err) {
					t.Skip("fixture filesystem distinguishes these Unicode spellings")
				} else if err != nil {
					t.Fatal(err)
				}
				risk, junit = filepath.Join(dir, "Straße.json"), filepath.Join(dir, "STRASSE.json")
			}
			exit, diagnostic := runArtifactProbe(t, root, "--cpu-risk-json", risk, "--junit", junit)
			if exit == 0 || !strings.Contains(diagnostic, "--cpu-risk-json and --junit must use different paths") {
				t.Fatal(diagnostic)
			}
			assertArtifactContains(t, risk, `"syncLimitMs"`)
		})
	}
}

func TestCPURiskLateFailedHistoryAliasPreservesFirstReport(t *testing.T) {
	root, external := t.TempDir(), t.TempDir()
	writeReadOnlyProbeProject(t, root)
	risk := filepath.Join(external, "risk.json")
	history := filepath.Join(root, ".glade/test/last-failed.json")
	if err := os.Remove(history); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(risk, history); err != nil {
		t.Fatal(err)
	}
	exit, diagnostic := runArtifactProbe(t, root, "--cpu-risk-json", risk)
	if exit == 0 || !strings.Contains(diagnostic, "--cpu-risk-json and automatic failed-test history must use different paths") {
		t.Fatal(diagnostic)
	}
	assertArtifactContains(t, risk, `"syncLimitMs"`)
}

func TestCPURiskParentCreationWouldOccupyJUnitDestination(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	writeReadOnlyProbeProject(t, root)
	child := filepath.Join(dir, "incoming", "child")
	if err := os.MkdirAll(child, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "incoming", "shared"), 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "outer", "link")
	if err := os.Mkdir(filepath.Dir(link), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(child, link); err != nil {
		t.Fatal(err)
	}
	sep := string(filepath.Separator)
	risk := link + sep + ".." + sep + "shared" + sep + "risk.json"
	junit := filepath.Join(dir, "outer", "shared")
	exit, diagnostic := runArtifactProbe(t, root, "--cpu-risk-json", risk, "--junit", junit)
	if exit == 0 || !strings.Contains(diagnostic, "--cpu-risk-json and --junit must use different paths") {
		t.Fatal(diagnostic)
	}
	if _, err := os.Lstat(junit); !os.IsNotExist(err) {
		t.Fatalf("JUnit path was occupied by CPU-risk parent creation: %v", err)
	}
}

func runArtifactProbe(t *testing.T, root string, flags ...string) (int, string) {
	t.Helper()
	args := append([]string{"test", "--project", root, "--no-progress", "--no-parallel-methods", "--parallelism", "1", "--filter", "ReadOnlyProbeTest.passes"}, flags...)
	var out, errOut bytes.Buffer
	exit := Run(context.Background(), args, &out, &errOut)
	return exit, "stderr=" + errOut.String() + " stdout=" + out.String()
}

func assertArtifactContains(t *testing.T, path, marker string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(data, []byte(marker)) {
		t.Fatalf("%s = %q, error %v; want %q", filepath.Base(path), data, err, marker)
	}
	return data
}

func TestCPURiskRechecksAfterCreatingParent(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	writeReadOnlyProbeProject(t, root)
	child := filepath.Join(dir, "incoming", "child")
	if err := os.MkdirAll(child, 0700); err != nil {
		t.Fatal(err)
	}
	outer := filepath.Join(dir, "outer")
	if err := os.Mkdir(outer, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(child, filepath.Join(outer, "link")); err != nil {
		t.Fatal(err)
	}
	impact := filepath.Join(dir, "incoming", "missing", "report.json")
	risk := outer + string(filepath.Separator) + strings.Join(
		[]string{"missing", "..", "link", "..", "missing", "report.json"}, string(filepath.Separator))
	exit, diagnostic := runArtifactProbe(t, root, "--cpu-risk-json", risk, "--impact-json", impact)
	if exit == 0 || !strings.Contains(diagnostic, "--cpu-risk-json and --impact-json must use different paths") {
		t.Fatal(diagnostic)
	}
	assertArtifactContains(t, impact, `"sharedInputs"`)
}

func TestReadOnlyJUnitRejectsHardLinkToProjectManifest(t *testing.T) {
	root := t.TempDir()
	writeReadOnlyProbeProject(t, root)
	manifest, junit := filepath.Join(root, "sfdx-project.json"), filepath.Join(t.TempDir(), "run.xml")
	before, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Link(manifest, junit); err != nil {
		t.Fatal(err)
	}
	exit, diagnostic := runArtifactProbe(t, root, "--read-only", "--junit", junit)
	if exit == 0 || !strings.Contains(diagnostic, "--junit output must be outside the project") {
		t.Fatal(diagnostic)
	}
	if after, err := os.ReadFile(manifest); err != nil || !bytes.Equal(before, after) {
		t.Fatalf("manifest changed: %q, error %v", after, err)
	}
}

func TestCPURiskPreservesExplicitDurationHistoryValidation(t *testing.T) {
	root := t.TempDir()
	writeReadOnlyProbeProject(t, root)
	dir := t.TempDir()
	history, risk := filepath.Join(dir, "durations.json"), filepath.Join(dir, "risk.json")
	const before = `{"classDurations":{"ReadOnlyProbeTest":1}}`
	writeTestFile(t, history, before)
	exit, diagnostic := runArtifactProbe(t, root,
		"--cpu-risk-json", risk, "--duration-history", history, "--trace", history)
	if exit == 0 || !strings.Contains(diagnostic, "--trace and --duration-history must use different paths") {
		t.Fatal(diagnostic)
	}
	if data, err := os.ReadFile(history); err != nil || string(data) != before {
		t.Fatalf("duration history = %q, error %v; want original bytes", data, err)
	}
	if _, err := os.Stat(risk); !os.IsNotExist(err) {
		t.Fatalf("CPU-risk report was created: %v", err)
	}
}

// Site-suffixed metadata outside the project root is protected only by the
// loader's file lists, whatever its XML root.
func TestReadOnlyJUnitRejectsExtraSiteMetadata(t *testing.T) {
	for _, fixture := range []struct{ name, metadata string }{
		{"custom site", `<CustomSite xmlns="http://soap.sforce.com/2006/04/metadata"/>`},
		{"experience bundle", `<?xml version="1.0" encoding="UTF-8"?>
<ExperienceBundle xmlns="http://soap.sforce.com/2006/04/metadata">
    <type>ChatterNetworkPicasso</type>
    <urlPathPrefix>demo1</urlPathPrefix>
</ExperienceBundle>`},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			parent := t.TempDir()
			root := filepath.Join(parent, "project")
			writeReadOnlyProbeProject(t, root)
			writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  extraMetadataDirs: [../shared]\n")
			metadata := filepath.Join(parent, "shared", "experiences", "Demo1.site-meta.xml")
			writeTestFile(t, metadata, fixture.metadata)
			exit, diagnostic := runArtifactProbe(t, root, "--read-only", "--junit", metadata)
			if exit == 0 || !strings.Contains(diagnostic, "--junit output must be outside the project") {
				t.Fatal(diagnostic)
			}
			if after, err := os.ReadFile(metadata); err != nil || string(after) != fixture.metadata {
				t.Fatalf("site metadata changed: %q, error %v", after, err)
			}
		})
	}
}

func TestReadOnlyReportProtectsSourceCompanionMetadata(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "project")
	writeReadOnlyProbeProject(t, root)
	writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  extraMetadataDirs: [../shared]\n")
	sources := []string{"classes/Example.cls", "triggers/Example.trigger", "components/Example.component", "pages/Example.page"}
	for _, file := range sources {
		source := filepath.Join(parent, "shared", file)
		writeTestFile(t, source, "")
		writeTestFile(t, source+"-meta.xml", "<metadata/>")
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range sources {
		t.Run(file, func(t *testing.T) {
			output := cliArtifactDestination{Name: "--junit", Path: filepath.Join(parent, "shared", file+"-meta.xml")}
			err := validateReadOnlyTestArtifactIdentities(root, &p, output)
			if err == nil || !strings.Contains(err.Error(), "--junit output must be outside the project") {
				t.Fatalf("source companion validation returned %v", err)
			}
		})
	}
}
