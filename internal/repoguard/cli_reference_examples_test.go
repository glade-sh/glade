package repoguard

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIReferenceExamples(t *testing.T) {
	const rel = "docs/CLI_REFERENCE.md"
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	bin := buildGladeForHelpContract(t, root)

	// These examples use literal arguments with double quotes around Apex or SOQL.
	run := func(t *testing.T, dir, line string) []byte {
		t.Helper()
		reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(line, "glade ")))
		reader.Comma = ' '
		args, err := reader.Read()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), bin, args...)
		cmd.Dir = dir
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v\n%s", line, err, stderr.String())
		}
		return out
	}
	example := func(t *testing.T, text, prefix string) string {
		t.Helper()
		for _, line := range strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == '`' }) {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, prefix) {
				return line
			}
		}
		t.Fatalf("missing reference example starting with %q", prefix)
		return ""
	}

	t.Run("occupied playground", func(t *testing.T) {
		dir := t.TempDir()
		intro, _, _ := strings.Cut(doc, "\n## ")
		sentinel := filepath.Join(dir, ".glade", "playground", "workspaces", "default", "keep.txt")
		if err := os.MkdirAll(filepath.Dir(sentinel), 0o755); err != nil {
			t.Fatal(err)
		}
		writeHelpContractFile(t, sentinel, "keep")
		out := run(t, dir, example(t, intro, "glade playground "))
		if !bytes.Contains(out, []byte("refinement-service loaded")) {
			t.Fatalf("example was not prepared: %s", out)
		}
		if data, err := os.ReadFile(sentinel); err != nil || string(data) != "keep" {
			t.Fatal("setup replaced the existing workspace")
		}
	})

	t.Run("bundled database", func(t *testing.T) {
		dir := t.TempDir()
		run(t, dir, "glade playground --example refinement-service --once")
		project := filepath.Join(dir, ".glade", "playground", "workspaces", "default")
		_, examples, _ := strings.Cut(markdownSection(t, rel, doc, "db"), "**Examples**")
		for _, prefix := range []string{"seed --wizard", "seed --project", "query ", "describe "} {
			t.Run(strings.TrimSpace(prefix), func(t *testing.T) {
				out := run(t, project, example(t, examples, "glade db "+prefix))
				if prefix == "seed --wizard" {
					run(t, project, example(t, string(out), "glade db seed "))
				}
			})
		}
	})

	t.Run("JSON with raw log", func(t *testing.T) {
		dir := t.TempDir()
		section := markdownSection(t, rel, doc, "exec")
		flags, examples, _ := strings.Cut(section, "**Examples**")
		if !strings.Contains(flags, "`--debug-log -`") {
			t.Error("exec reference must explain the stdout log destination with --json")
		}
		out := run(t, dir, example(t, examples, "glade exec --json "))
		var result struct {
			Artifacts []struct{ Kind, Path string }
		}
		if err := json.Unmarshal(out, &result); err != nil {
			t.Fatalf("exec stdout is not a JSON document: %v", err)
		}
		for _, artifact := range result.Artifacts {
			if artifact.Kind == "debugLog" {
				log, err := os.ReadFile(filepath.Join(dir, artifact.Path))
				if err != nil || !bytes.Contains(log, []byte("|USER_DEBUG|")) {
					t.Fatalf("missing raw debug log at %s", artifact.Path)
				}
				return
			}
		}
		t.Fatal("exec JSON has no separate debug log artifact")
	})
}
