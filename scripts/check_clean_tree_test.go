package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestCleanTreeCheck(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Bash and a POSIX Git checkout")
	}
	script, err := filepath.Abs("check-clean-tree.sh")
	if err != nil {
		t.Fatal(err)
	}
	repo, tmp := t.TempDir(), filepath.Join(t.TempDir(), "jobs with spaces")
	if err := os.Mkdir(tmp, 0700); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v: %s", args[0], err, out)
		}
		return string(out)
	}
	git("init", "-q")
	write := func(name, value string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("tracked", "committed")
	git("add", "tracked")
	git("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "base")
	write("tracked", "dirty")
	write("untracked", "mine")
	before := git("worktree", "list", "--porcelain")
	for _, tc := range []struct {
		name     string
		worktree bool
		status   int
	}{
		{"export", false, 0}, {"export failure", false, 23},
		{"git", true, 0}, {"git failure", true, 23},
		{"export interrupted", false, 143}, {"git interrupted", true, 143},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{script}
			if tc.worktree {
				args = append(args, "--worktree")
			}
			kind := "export"
			if tc.worktree {
				kind = "git"
			}
			args = append(args, "HEAD", "--", "bash", "-ec", `
				[[ $(cat tracked) == committed && ! -e untracked ]]
				[[ $1 == "quoted argument" && "$TMPDIR" != "$PARENT_TMP" ]]
				if [[ $2 == git ]]; then git rev-parse --verify HEAD; else [[ ! -e .git ]]; fi
				touch "$TMPDIR/temporary"
				printf '%s' "$TMPDIR" > "$PARENT_TMP/../job-temp"
				if [[ $3 == 143 ]]; then kill -TERM "$PPID"; sleep 2; exit 99; fi
				exit "$3"`, "check", "quoted argument", kind, strconv.Itoa(tc.status))
			cmd := exec.Command("bash", args...)
			cmd.Dir = repo
			cmd.Env = append(os.Environ(), "TMPDIR="+tmp, "PARENT_TMP="+tmp)
			out, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil {
				t.Fatal(err)
			}
			if cmd.ProcessState.ExitCode() != tc.status {
				t.Fatalf("exit %d, want %d: %s", cmd.ProcessState.ExitCode(), tc.status, out)
			}
			jobTemp, err := os.ReadFile(filepath.Join(tmp, "..", "job-temp"))
			if err != nil {
				t.Fatal(err)
			}
			if runtime.GOOS == "darwin" && len(jobTemp) > 48 {
				t.Errorf("TMPDIR too long for Unix socket tests (%d bytes)", len(jobTemp))
			}
			if _, err := os.Stat(string(jobTemp)); !os.IsNotExist(err) {
				t.Errorf("job TMPDIR survived cleanup: %s (%v)", jobTemp, err)
			}
			if entries, err := os.ReadDir(tmp); err != nil || len(entries) != 0 {
				t.Errorf("scratch left behind: %v, %v", entries, err)
			}
			if got := git("worktree", "list", "--porcelain"); got != before {
				t.Errorf("worktree registry changed: %s", got)
			}
			if got := git("status", "--porcelain"); !strings.Contains(got, " M tracked") || !strings.Contains(got, "?? untracked") {
				t.Fatalf("caller files changed: %s", got)
			}
		})
	}

	t.Run("retains unexpected ignored work", func(t *testing.T) {
		write(".git/info/exclude", "do-not-discard\n")
		cmd := exec.Command("bash", script, "--worktree", "HEAD", "--", "touch", "do-not-discard")
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "TMPDIR="+tmp)
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), "needs attention") {
			t.Fatalf("expected cleanup refusal, got %v: %s", err, out)
		}
		paths, err := filepath.Glob(filepath.Join(tmp, "*", "tree", "do-not-discard"))
		if err != nil || len(paths) != 1 {
			t.Fatalf("ignored file was not retained: %v (%v)", paths, err)
		}
		if err := os.Remove(paths[0]); err != nil {
			t.Fatal(err)
		}
		git("worktree", "remove", filepath.Dir(paths[0]))
	})
}
