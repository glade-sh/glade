package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCICodeQLChangeScope(t *testing.T) {
	for _, tc := range []struct{ name, paths, want string }{
		{"docs", "docs/guide.md\x00README.md\x00", "false"},
		{"nested markdown", "internal/vm/README.md\x00", "false"},
		{"go source", "internal/vm/example.go\x00", "true"},
		{"docs source", "docs/example.go\x00", "true"},
		{"fixture", "testdata/README.md\x00", "true"},
		{"mixed", "README.md\x00go.mod\x00", "true"},
		{"empty", "", "true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("python3", "ci-codeql-scope.py")
			cmd.Stdin = strings.NewReader(tc.paths)
			out, err := cmd.CombinedOutput()
			if err != nil || strings.TrimSpace(string(out)) != tc.want {
				t.Fatalf("got %q, %v; want %s", out, err, tc.want)
			}
		})
	}
	jobs := workflowJobBlocks(t, readWorkflowFile(t, "security.yml"))
	if !strings.Contains(jobs["codeql-fast"], "needs.codeql-scope.outputs.run == 'true'") || !strings.Contains(jobs["codeql-scope"], "git diff --no-renames") {
		t.Error("fast scan must use the complete PR change scope")
	}
}

func TestCICodeQLMainPushScope(t *testing.T) {
	job := workflowJobBlocks(t, readWorkflowFile(t, "security.yml"))["codeql-scope"]
	script := workflowRunScriptText(workflowStepBlockText(job, "      - name: Select fast CodeQL scope"))
	for _, tc := range []struct{ name, paths, want string }{
		{"docs", "README.md\x00docs/guide.md\x00", "false"},
		{"embedded playground asset", "internal/playground/static/assets/help.md\x00", "true"},
		{"embedded database manager asset", "internal/dbmanager/web/help.md\x00", "true"},
		{"deleted embedded notice", "internal/dataweave/THIRD-PARTY-NOTICES.md\x00", "true"},
		{"source and docs", "internal/vm/source.go\x00README.md\x00", "true"},
		{"unavailable base", "", "true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			git := `#!/usr/bin/env bash
set -e
[[ "$*" == "diff --no-renames --name-only -z before after --" ]]
[[ -n "$FIXTURE_PATHS" ]]
printf '%b' "$FIXTURE_PATHS"
`
			if err := os.WriteFile(filepath.Join(dir, "git"), []byte(git), 0700); err != nil {
				t.Fatal(err)
			}
			outFile := filepath.Join(dir, "output")
			cmd := exec.Command("bash", "-e", "-c", script)
			cmd.Dir = ".."
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"),
				"EVENT_NAME=push", "BASE_SHA=before", "HEAD_SHA=after", "RUNNER_TEMP="+dir,
				"GITHUB_OUTPUT="+outFile, "FIXTURE_PATHS="+strings.ReplaceAll(tc.paths, "\x00", `\0`))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("scope failed: %v\n%s", err, out)
			}
			out, err := os.ReadFile(outFile)
			if err != nil || string(out) != "run="+tc.want+"\n" {
				t.Fatalf("scope output = %q, %v; want run=%s", out, err, tc.want)
			}
		})
	}
}
