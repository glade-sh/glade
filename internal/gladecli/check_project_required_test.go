package gladecli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A check of a folder with no project manifest and no Apex checks nothing. It
// must fail, so that a wrong folder does not look like clean source.
func TestCheckCommandFailsOutsideProject(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "notes.txt"), "no Salesforce source here")
	report := filepath.Join(t.TempDir(), "report.sarif")
	for _, extra := range [][]string{nil, {"--format", "sarif", "--output", report}, {"--format", "github"}, {"--no-cache"}} {
		var stdout, stderr bytes.Buffer
		args := append([]string{"check", "--project", root, "--no-progress"}, extra...)
		if code := Run(t.Context(), args, &stdout, &stderr); code != 1 || stdout.Len() != 0 {
			t.Fatalf("%v: exit code = %d\nstdout: %s\nstderr: %s", extra, code, stdout.String(), stderr.String())
		}
		for _, want := range []string{"no Salesforce project found in " + root, "sfdx-project.json", "--project"} {
			if !strings.Contains(stderr.String(), want) {
				t.Errorf("%v: stderr missing %q:\n%s", extra, want, stderr.String())
			}
		}
	}
	if _, err := os.Stat(report); !os.IsNotExist(err) {
		t.Errorf("report written for a folder that is not a project: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run(t.Context(), []string{"check", "--project", root, "--no-progress", "--json"}, &stdout, &stderr); code != 1 {
		t.Fatalf("json exit code = %d\nstdout: %s", code, stdout.String())
	}
	var document struct {
		Command     string `json:"command"`
		Status      string `json:"status"`
		ExitCode    int    `json:"exitCode"`
		Diagnostics []struct {
			Message string `json:"message"`
		} `json:"diagnostics"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &document); err != nil {
		t.Fatalf("stdout is not one JSON document: %v\n%s", err, stdout.String())
	}
	if document.Command != "check" || document.Status != "failed" || document.ExitCode != 1 || len(document.Diagnostics) != 1 || !strings.Contains(document.Diagnostics[0].Message, "no Salesforce project found") {
		t.Fatalf("failure document = %+v", document)
	}
}

// A manifest, a Glade configuration or Apex source each make a folder checkable.
func TestCheckCommandAcceptsProjectsAndLooseApex(t *testing.T) {
	const manifest = `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`
	for _, tc := range []struct {
		name, folder string
		files        map[string]string
	}{
		{"manifest", ".", map[string]string{"sfdx-project.json": manifest, "force-app/README.md": "empty package"}},
		{"folder inside a project", "docs", map[string]string{"sfdx-project.json": manifest, "docs/README.md": "notes"}},
		{"Glade configuration", ".", map[string]string{"glade.yml": "project:\n  packageDirs: [src]\n", "src/README.md": "empty package"}},
		{"loose class", ".", map[string]string{"Loose.cls": "public class Loose {}"}},
		{"loose trigger", ".", map[string]string{"Loose.trigger": "trigger Loose on Account (before insert) {}"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for name, content := range tc.files {
				writeTestFile(t, filepath.Join(root, name), content)
			}
			var stdout, stderr bytes.Buffer
			if code := Run(t.Context(), []string{"check", "--project", filepath.Join(root, tc.folder), "--no-cache", "--no-progress"}, &stdout, &stderr); code != 0 {
				t.Fatalf("exit code = %d, want 0\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
			}
		})
	}
}
