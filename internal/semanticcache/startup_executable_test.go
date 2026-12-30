package semanticcache

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// An update renames the running program. The file that each process keeps open
// for its build identity must allow that, and must still be the old program.
func TestRunningProgramCanBeRenamed(t *testing.T) {
	if os.Getenv("GLADE_TEST_RENAMED_PROGRAM") == "1" {
		_, _ = os.Stdout.WriteString("running\n")
		_, _ = io.ReadAll(os.Stdin)
		_, _ = os.Stdout.WriteString(buildFingerprint() + "\n")
		os.Exit(0)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	program := filepath.Join(dir, "program.exe")
	if err := os.WriteFile(program, binary, 0o755); err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	cmd := exec.Command(program, "-test.run=^TestRunningProgramCanBeRenamed$")
	cmd.Env = append(os.Environ(), "GLADE_TEST_RENAMED_PROGRAM=1", "HOME="+cache, "XDG_CACHE_HOME="+cache, "LOCALAPPDATA="+cache)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	lines := bufio.NewReader(stdout)
	if line, err := lines.ReadString('\n'); line != "running\n" {
		t.Fatalf("program said %q, %v", line, err)
	}
	if err := os.Rename(program, filepath.Join(dir, "program.exe.old")); err != nil {
		t.Fatalf("rename the running program: %v", err)
	}
	if err := os.WriteFile(program, []byte("the next version"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := stdin.Close(); err != nil {
		t.Fatal(err)
	}
	line, err := lines.ReadString('\n')
	if want := buildFingerprint() + "\n"; line != want {
		t.Fatalf("identity after the rename = %q, %v, want that of the program that runs %q", line, err, want)
	}
}
