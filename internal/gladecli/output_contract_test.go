package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestCLIOutputContractJSONProgressSplit(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/PassingTest.cls"), `@IsTest
private class PassingTest {
  @IsTest static void ok() {
    System.assertEquals(1, 1);
  }
}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/FailingTest.cls"), `@IsTest
private class FailingTest {
  @IsTest static void fails() {
    System.assertEquals(1, 2);
  }
}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Thing__c/Thing__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Thing</label></CustomObject>`)

	cases := []struct {
		name string
		args []string
		exit int
	}{
		{name: "check", args: []string{"check", "--project", root, "--json", "--progress-json"}},
		{name: "schema load", args: []string{"schema", "load", "--project", root, "--json", "--progress-json"}},
		{name: "test", args: []string{"test", "--project", root, "--class", "PassingTest", "--json", "--progress-json"}},
		{name: "failed test", args: []string{"test", "--project", root, "--class", "FailingTest", "--json", "--progress-json"}, exit: 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), tc.args, &stdout, &stderr)
			if code != tc.exit {
				t.Fatalf("exit code = %d, want %d; stderr=%q stdout=%q", code, tc.exit, stderr.String(), stdout.String())
			}
			if !json.Valid(stdout.Bytes()) {
				t.Fatalf("stdout is not JSON:\n%s", stdout.String())
			}
			assertNDJSONLines(t, stderr.String())
			if tc.exit != 0 {
				lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
				var event struct {
					Kind     string `json:"kind"`
					ExitCode int    `json:"exitCode"`
				}
				if err := json.Unmarshal([]byte(lines[len(lines)-1]), &event); err != nil || event.Kind != "done" || event.ExitCode != tc.exit {
					t.Fatalf("progress exit code = %d, want %d: %v", event.ExitCode, tc.exit, err)
				}
			}
		})
	}
}

func TestCLIOutputContractJUnitWriteFailureProgress(t *testing.T) {
	fixture := newDaemonEquivalenceFixture(t, daemonEquivalenceScenario{classes: map[string]string{
		"FailingTest": `@IsTest private class FailingTest {
			@IsTest static void fails() { System.assertEquals(1, 2); }
		}`,
	}})
	for _, mode := range []string{"--no-serve", "--daemon"} {
		t.Run(mode, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := []string{"test", "--project", fixture.projectRoot, mode, "--progress-json", "--json", "--junit", t.TempDir()}
			if code := Run(t.Context(), args, &stdout, &stderr); code != 1 {
				t.Fatalf("exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
			}
			result := requireCommandJSON(t, stdout.Bytes(), "test", 1)
			requireJSONDiagnostic(t, result, "directory")
			var terminal []setupProgressEvent
			for _, line := range strings.Split(stderr.String(), "\n") {
				if !strings.HasPrefix(line, "{") {
					continue
				}
				var event setupProgressEvent
				if err := json.Unmarshal([]byte(line), &event); err != nil {
					t.Fatalf("invalid progress event %q: %v", line, err)
				}
				if event.Kind == "done" {
					terminal = append(terminal, event)
				}
			}
			if len(terminal) != 1 || terminal[0].ExitCode != 1 || terminal[0].OK ||
				!strings.HasPrefix(terminal[0].Label, "0 passed, 1 failed, 0 errors") {
				t.Fatalf("expected one terminal command failure retaining the failed assertion count, got %+v", terminal)
			}
		})
	}
}

func TestCLIOutputContractJSONStdoutWriteFailureProgress(t *testing.T) {
	root := t.TempDir()
	writeServeTestProject(t, root)
	stdout := &jsonErrorWriter{}
	var stderr bytes.Buffer
	args := []string{"test", "--project", root, "--no-serve", "--no-cache", "--json", "--progress-json"}
	if code := Run(t.Context(), args, stdout, &stderr); code != 1 || stdout.writes != 1 {
		t.Fatalf("exit=%d stdout writes=%d stderr=%s", code, stdout.writes, &stderr)
	}
	var terminal []setupProgressEvent
	for _, line := range strings.Split(stderr.String(), "\n") {
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var event setupProgressEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatalf("invalid progress event %q: %v", line, err)
		}
		if event.Kind == "done" {
			terminal = append(terminal, event)
		}
	}
	if len(terminal) != 1 || terminal[0].ExitCode != 1 || terminal[0].OK ||
		!strings.HasPrefix(terminal[0].Label, "1 passed, 0 failed, 0 errors") {
		t.Fatalf("expected one terminal command failure retaining the passing test count, got %+v", terminal)
	}
}

func TestCLIOutputContractDBSeedJSONProgressSplit(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "glade.db")
	fixturePath := filepath.Join(root, "fixture.json")
	writeTestFile(t, fixturePath, `{
  "version":"glade.storage.v1",
  "objects":[{"name":"Account","records":[{"alias":"acme","fields":{"Name":{"kind":"string","string":"Acme"}}}]}]
}`)

	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"db", "seed", "--db", dbPath, "--project", root, "--json", "--progress-json", fixturePath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q stdout=%q", code, stderr.String(), stdout.String())
	}
	if !json.Valid(stdout.Bytes()) {
		t.Fatalf("stdout is not JSON:\n%s", stdout.String())
	}
	assertNDJSONLines(t, stderr.String())
}

func TestCLIOutputContractNoProgressSuppressesStderr(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Hello.cls"), "public class Hello {}")

	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"inspect", "symbols", "--project", root, "--no-progress"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q stdout=%q", code, stderr.String(), stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestCLIOutputContractDevLWCBoundsRoutesAndKeepsReadyFileComplete(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	for i := 0; i < 20; i++ {
		name := strings.ToLower("routeProbe"+string(rune('A'+(i%26)))) + strings.Repeat("x", i/26)
		writeTestFile(t, filepath.Join(root, "force-app/main/default/lwc", name, name+".js-meta.xml"), `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata"><isExposed>true</isExposed></LightningComponentBundle>`)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	printDevLWCStartupSummary(&out, "127.0.0.1:7357", p, devLWCSelection{})
	if !strings.Contains(out.String(), "Routes: 20 available") {
		t.Fatalf("summary did not show route count:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "... 12 routes omitted.") {
		t.Fatalf("summary did not cap routes:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "Open /lwc for home or /lwc/builder for the page builder") {
		t.Fatalf("summary did not point at home and builder:\n%s", out.String())
	}
	if strings.Contains(out.String(), "route picker") {
		t.Fatalf("summary still mentions the old route picker:\n%s", out.String())
	}
	if strings.Contains(out.String(), "/lwc/preview/component/c/routeprobei") {
		t.Fatalf("summary included routes beyond compact startup cap:\n%s", out.String())
	}
	readyPath := filepath.Join(t.TempDir(), "ready.json")
	if err := writeDevLWCReadyFile(readyPath, "127.0.0.1:7357", p, devLWCSelection{}, ""); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(readyPath)
	if err != nil {
		t.Fatal(err)
	}
	var ready struct {
		Routes []string `json:"routes"`
	}
	if err := json.Unmarshal(data, &ready); err != nil {
		t.Fatal(err)
	}
	if len(ready.Routes) != 20 {
		t.Fatalf("ready routes = %d, want 20", len(ready.Routes))
	}
}

func assertNDJSONLines(t *testing.T, raw string) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) == 0 || strings.TrimSpace(raw) == "" {
		t.Fatalf("stderr has no NDJSON events")
	}
	for _, line := range lines {
		if !json.Valid([]byte(line)) {
			t.Fatalf("stderr line is not JSON: %q\nall stderr:\n%s", line, raw)
		}
	}
}

func TestCLIOutputContractDevTestArtifactWriteFailureProgress(t *testing.T) {
	fixture := newDaemonEquivalenceFixture(t, daemonEquivalenceScenario{classes: map[string]string{
		"PassingTest": `@IsTest private class PassingTest {
			@IsTest static void passes() { System.assertEquals(1, 1); }
		}`,
	}})
	out := filepath.Join(t.TempDir(), "regular-file")
	writeTestFile(t, out, "existing file")

	var stdout, stderr bytes.Buffer
	args := []string{"dev", "test", "--project", fixture.projectRoot, "--json", "--progress-json", "--out", out}
	if code := Run(t.Context(), args, &stdout, &stderr); code != 1 {
		t.Fatalf("exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	requireCommandJSON(t, stdout.Bytes(), "dev", 1)
	requireDevTestFailureProgress(t, stderr.String())
}

func TestCLIOutputContractDevTestStdoutWriteFailureProgress(t *testing.T) {
	stdout, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Skipf("opening /dev/full: %v", err)
	}
	defer stdout.Close()
	root := t.TempDir()
	writeServeTestProject(t, root)

	var stderr bytes.Buffer
	args := []string{"dev", "test", "--project", root, "--json", "--progress-json", "--out", t.TempDir()}
	if code := Run(t.Context(), args, stdout, &stderr); code != 1 {
		t.Fatalf("exit=%d stderr=%s", code, &stderr)
	}
	requireDevTestFailureProgress(t, stderr.String())
}

func requireDevTestFailureProgress(t *testing.T, stderr string) {
	t.Helper()
	var terminal []setupProgressEvent
	for _, line := range strings.Split(stderr, "\n") {
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var event setupProgressEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatalf("invalid progress event %q: %v", line, err)
		}
		if event.Kind == "done" {
			terminal = append(terminal, event)
		}
	}
	if len(terminal) != 1 || terminal[0].ExitCode != 1 || terminal[0].OK ||
		!strings.HasPrefix(terminal[0].Label, "1 passed, 0 failed, 0 errors") {
		t.Fatalf("expected one terminal command failure retaining the passing test count, got %+v", terminal)
	}
}
