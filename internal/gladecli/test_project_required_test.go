package gladecli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// A test run in a folder with no project manifest and no Apex selects nothing.
// It must fail, so that a wrong folder does not look like a passing run.
func TestTestCommandFailsOutsideProject(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "notes.txt"), "no Salesforce source here")
	for _, args := range [][]string{
		{"test", "--project", root, "--no-progress"},
		{"test", "--project", root, "--no-progress", "--daemon"},
		{"test", "--project", root, "--no-progress", "--watch-once"},
		{"test", "changed", "--project", root, "--no-progress"},
		{"dev", "test", "--project", root, "--no-progress", "--out", t.TempDir()},
	} {
		t.Run(strings.ReplaceAll(strings.Join(args[:2], " "), root, "")+" "+args[len(args)-1], func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Run(t.Context(), args, &stdout, &stderr); code != 1 {
				t.Fatalf("exit code = %d, want 1\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
			}
			for _, want := range []string{"no Salesforce project found in " + root, "sfdx-project.json", "--project"} {
				if !strings.Contains(stderr.String(), want) {
					t.Errorf("stderr missing %q:\n%s", want, stderr.String())
				}
			}
		})
	}
	t.Run("json", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if code := Run(t.Context(), []string{"test", "--project", root, "--no-progress", "--json"}, &stdout, &stderr); code != 1 {
			t.Fatalf("exit code = %d, want 1\nstdout: %s", code, stdout.String())
		}
		var document struct {
			Status      string `json:"status"`
			ExitCode    int    `json:"exitCode"`
			Diagnostics []struct {
				Message string `json:"message"`
			} `json:"diagnostics"`
		}
		if err := json.Unmarshal(stdout.Bytes(), &document); err != nil {
			t.Fatalf("stdout is not one JSON document: %v\n%s", err, stdout.String())
		}
		if document.Status != "failed" || document.ExitCode != 1 || len(document.Diagnostics) != 1 || !strings.Contains(document.Diagnostics[0].Message, "no Salesforce project found") {
			t.Fatalf("failure document = %+v", document)
		}
	})
}

// A manifest, a Glade configuration or Apex source each make a folder testable.
func TestTestCommandAcceptsProjectsWithoutTests(t *testing.T) {
	const manifest = `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`
	for _, tc := range []struct {
		name, folder string
		files        map[string]string
	}{
		{"manifest", ".", map[string]string{"sfdx-project.json": manifest, "force-app/README.md": "empty package"}},
		{"folder inside a project", "docs", map[string]string{"sfdx-project.json": manifest, "docs/README.md": "notes"}},
		{"Glade configuration", ".", map[string]string{"glade.yml": "project:\n  packageDirs: [src]\n", "src/README.md": "empty package"}},
		{"loose Apex", ".", map[string]string{"Loose.cls": "public class Loose {}"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for name, content := range tc.files {
				writeTestFile(t, filepath.Join(root, name), content)
			}
			var stdout, stderr bytes.Buffer
			if code := Run(t.Context(), []string{"test", "--project", filepath.Join(root, tc.folder), "--no-progress"}, &stdout, &stderr); code != 0 {
				t.Fatalf("exit code = %d, want 0\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
			}
			if !strings.Contains(stdout.String(), "0 selected") {
				t.Errorf("stdout missing the empty selection:\n%s", stdout.String())
			}
		})
	}
}
