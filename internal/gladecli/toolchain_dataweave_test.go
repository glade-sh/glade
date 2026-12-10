package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestDataWeaveToolchainCLIExplicitComponent(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GLADE_HOME", home)
	t.Setenv("GLADE_ROOT", "")
	var output bytes.Buffer
	err := runToolchain(context.Background(), []string{"status", "dataweave", "--json"}, &output)
	if err == nil {
		t.Fatal("missing runtime reported ready")
	}
	var status struct {
		OK            bool   `json:"ok"`
		Detail        string `json:"detail"`
		EngineVersion string `json:"engineVersion"`
	}
	if err := json.Unmarshal(output.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.OK || status.EngineVersion != dataweave.EngineVersion || !strings.Contains(status.Detail, "--engine-from") {
		t.Fatalf("status=%+v", status)
	}
	output.Reset()
	if err := runToolchain(context.Background(), []string{"install", "dataweave"}, &output); err == nil || !strings.Contains(err.Error(), "--engine-from") {
		t.Fatalf("missing release helper: %v", err)
	}
	output.Reset()
	for _, args := range [][]string{{"install", "dataweave", "--engine-from"}, {"install", "dataweave", "--engine-from", ""}} {
		if err := runToolchain(context.Background(), args, &output); err == nil || !strings.Contains(err.Error(), "--engine-from") {
			t.Fatalf("missing local engine path: %v", err)
		}
	}
	if err := runToolchain(context.Background(), []string{"install", "dataweave", "--help"}, &output); err != nil ||
		!strings.Contains(output.String(), "--engine-from <executable-or-directory>") {
		t.Fatalf("component help: %v %s", err, output.String())
	}
	output.Reset()
	if err := runToolchain(context.Background(), []string{"--help"}, &output); err != nil ||
		!strings.Contains(output.String(), "install dataweave") || !strings.Contains(output.String(), "status dataweave") {
		t.Fatalf("toolchain help: %v %s", err, output.String())
	}
	entries, err := os.ReadDir(home)
	if err != nil || len(entries) != 0 {
		t.Fatalf("commands modified toolchain root: entries=%v err=%v", entries, err)
	}
}

func TestDataWeaveToolchainCLIInstalledJSON(t *testing.T) {
	engine := filepath.Join(t.TempDir(), dataweave.ExecutableName())
	if output, err := exec.CommandContext(t.Context(), "go", "build", "-o", engine, "../../cmd/glade-dataweave").CombinedOutput(); err != nil {
		t.Fatalf("build DataWeave helper: %v\n%s", err, output)
	}
	if output, err := exec.CommandContext(t.Context(), engine, "--version").Output(); err != nil || string(output) != "glade-dataweave go-2\n" {
		t.Fatalf("helper version: %q, %v", output, err)
	}
	root := t.TempDir()
	t.Setenv("GLADE_HOME", root)
	t.Setenv("GLADE_ROOT", "")
	var output bytes.Buffer
	if err := runToolchain(context.Background(), []string{"install", "dataweave", "--engine-from", engine, "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	var installed gladehome.DataWeaveToolchainStatus
	if err := json.Unmarshal(output.Bytes(), &installed); err != nil {
		t.Fatal(err)
	}
	if !installed.OK || installed.EngineVersion != dataweave.EngineVersion || installed.EnginePath == engine ||
		filepath.Base(installed.EnginePath) != dataweave.ExecutableName() || len(installed.EngineSHA256) != 64 {
		t.Fatalf("installed=%+v", installed)
	}
	output.Reset()
	if err := runToolchain(context.Background(), []string{"status", "dataweave", "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	var status gladehome.DataWeaveToolchainStatus
	if err := json.Unmarshal(output.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status != installed {
		t.Fatalf("status=%+v differs from install=%+v", status, installed)
	}

	// Invoke the normal CLI test route with the installed engine and real scripts.
	project := t.TempDir()
	fixture := filepath.Join("..", "..", "testdata", "local-tests", "dataweave-typed")
	if err := copySelectionFixture(fixture, project); err != nil {
		t.Fatal(err)
	}
	if warnings := checkDataWeaveToolchainWarnings(t, project); len(warnings) != 0 {
		t.Fatalf("installed toolchain produced warnings: %+v", warnings)
	}
	output.Reset()
	var stderr bytes.Buffer
	args := []string{"test", "--project", project, "--class", "TypedCsvTransformTest", "--no-progress", "--no-cache", "--no-serve", "--json"}
	if code := Run(context.Background(), args, &output, &stderr); code != 0 {
		t.Fatalf("glade test exit=%d, stdout=%s stderr=%s", code, output.String(), stderr.String())
	}
	var report struct {
		Data struct {
			Summary testreport.Summary
		}
	}
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if summary := report.Data.Summary; summary.Total != 1 || summary.Passed != 1 {
		t.Fatalf("expected exactly one passing DataWeave Apex test: %s", output.String())
	}
}

func TestDataWeaveToolchainCLIOptionalForCheckTestAndExec(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GLADE_HOME", home)
	t.Setenv("GLADE_ROOT", "")
	project := t.TempDir()
	fixture := filepath.Join("..", "..", "testdata", "local-tests", "dataweave-typed")
	if err := copySelectionFixture(fixture, project); err != nil {
		t.Fatal(err)
	}
	const install = "glade toolchain install dataweave"
	if warnings := checkDataWeaveToolchainWarnings(t, project); len(warnings) != 1 ||
		warnings[0].Severity != diagnostic.Warning || !strings.Contains(warnings[0].Message, install) ||
		!strings.Contains(warnings[0].Message, "glade toolchain status dataweave") {
		t.Fatalf("unavailable toolchain warnings: %+v", warnings)
	}
	writeTestFile(t, filepath.Join(project, "force-app/main/default/classes/OrdinaryApexTest.cls"), `
@IsTest
private class OrdinaryApexTest {
    @IsTest static void comparesIntegers() {
        System.assertEquals(2, 1 + 1);
    }
}`)
	var stdout, stderr bytes.Buffer
	args := []string{"test", "--project", project, "--no-progress", "--no-cache", "--no-serve", "--json"}
	if code := Run(context.Background(), args, &stdout, &stderr); code != 1 {
		t.Fatalf("glade test exit=%d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	var report struct {
		Data struct {
			Summary testreport.Summary
		}
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if summary := report.Data.Summary; summary.Total != 2 || summary.Passed != 1 || summary.Unsupported != 1 {
		t.Fatalf("expected one ordinary success and one toolchain failure: %#v", summary)
	}
	if !strings.Contains(stdout.String(), install) {
		t.Fatalf("test failure lacks the install command: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	args = []string{"exec", "--project", project, "System.assertEquals(2, 1 + 1);"}
	if code := Run(context.Background(), args, &stdout, &stderr); code != 0 {
		t.Fatalf("ordinary glade exec exit=%d: %s", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	args = []string{"exec", "--project", project,
		`DataWeave.Script.createScript('incrementJsonNumber').execute(new Map<String,Object>{'payload' => '{"value":6}'});`}
	if code := Run(context.Background(), args, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), install) {
		t.Fatalf("DataWeave glade exec exit=%d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}

	workspace := t.TempDir()
	plainProject := filepath.Join(workspace, "consumer")
	writeTestFile(t, filepath.Join(plainProject, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeTestFile(t, filepath.Join(plainProject, "force-app/main/default/classes/Ordinary.cls"), "public class Ordinary {}")
	writeTestFile(t, filepath.Join(plainProject, ".forceignore"), "**/dw/**\n")
	writeTestFile(t, filepath.Join(plainProject, "force-app/main/default/dw/ignored.dwl"), "%dw 2.0\noutput text/plain\n---\n\"ignored\"\n")
	if warnings := checkDataWeaveToolchainWarnings(t, plainProject); len(warnings) != 0 {
		t.Fatalf("ignored scripts produced warnings: %+v", warnings)
	}
	dependency := filepath.Join(workspace, "dependency")
	writeTestFile(t, filepath.Join(dependency, "sfdx-project.json"), `{"namespace":"fixture","packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	script := filepath.Join(dependency, "force-app/main/default/dw/dependencyTransform.dwl")
	writeTestFile(t, script, "%dw 2.0\noutput text/plain\n---\n\"dependency\"\n")
	writeTestFile(t, script+"-meta.xml", "<DataWeaveResource><apiVersion>68.0</apiVersion><isGlobal>true</isGlobal></DataWeaveResource>")
	writeTestFile(t, filepath.Join(plainProject, "glade.yml"), "project:\n  managedPackageDependencies: [\"fixture:../dependency:1.0\"]\n")
	if warnings := checkDataWeaveToolchainWarnings(t, plainProject); len(warnings) != 1 || filepath.Base(warnings[0].File) != "dependencyTransform.dwl" {
		t.Fatalf("loaded dependency script warnings: %+v", warnings)
	}
	if _, err := os.Stat(gladehome.DataWeaveStatus().Path); !os.IsNotExist(err) {
		t.Fatalf("commands changed the optional installation directory: %v", err)
	}
}

func checkDataWeaveToolchainWarnings(t *testing.T, project string) []diagnostic.Diagnostic {
	t.Helper()
	var stdout, stderr bytes.Buffer
	args := []string{"check", "--project", project, "--no-progress", "--json"}
	if code := Run(context.Background(), args, &stdout, &stderr); code != 0 {
		t.Fatalf("glade check exit=%d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	var report struct {
		Diagnostics []diagnostic.Diagnostic `json:"diagnostics"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	var warnings []diagnostic.Diagnostic
	for _, d := range report.Diagnostics {
		if d.Code == "GLADEDATAWEAVE002" {
			warnings = append(warnings, d)
		}
	}
	return warnings
}
