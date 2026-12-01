package gladecli

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestHomebrewRuntimeCLI(t *testing.T) {
	if os.Getenv("GLADE_TEST_HOMEBREW_CLI") == "1" {
		i := slices.Index(os.Args, "--")
		if i < 0 {
			t.Fatal("missing CLI arguments")
		}
		os.Exit(Run(context.Background(), os.Args[i+1:], os.Stdout, os.Stderr))
	}
	if runtime.GOOS == "windows" {
		t.Skip("Homebrew launcher uses a POSIX shell")
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	libexec := filepath.Join(base, "Cellar", "glade-cli", "1", "libexec")
	kegRoot := filepath.Join(libexec, "share", "glade")
	exe := filepath.Join(libexec, "bin", "glade")
	standalone := filepath.Join(base, "standalone", "bin", "glade")
	public := filepath.Join(base, "bin")
	launcher := filepath.Join(public, "glade")
	symlink := filepath.Join(public, "glade-link")
	home, xdg := filepath.Join(base, "old-home"), filepath.Join(base, "xdg")
	overrideRoot := filepath.Join(base, "override-root")
	vsixOverride := filepath.Join(base, "override.vsix")

	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	write := func(path string, body []byte, mode os.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, body, mode); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{exe, standalone} {
		write(path, binary, 0o755)
	}
	marker := filepath.Join(filepath.Dir(exe), "install-method")
	write(marker, []byte("homebrew\n"), 0o644)
	write(filepath.Join(filepath.Dir(standalone), "install-method"), []byte("homebrew\n"), 0o644)
	write(launcher, []byte("#!/bin/sh\n"+
		"if [ -z \"$GLADE_ROOT\" ]; then GLADE_ROOT="+shellQuote(kegRoot)+"; fi\n"+
		"if [ -z \"$GLADE_VSCODE_VSIX\" ]; then GLADE_VSCODE_VSIX=\"$GLADE_ROOT/editor/vscode-glade.vsix\"; fi\n"+
		"export GLADE_ROOT GLADE_VSCODE_VSIX\n"+
		"exec "+shellQuote(exe)+" \"$@\"\n"), 0o755)
	if err := os.Symlink(exe, symlink); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{kegRoot, home, filepath.Join(xdg, "glade"), overrideRoot} {
		write(filepath.Join(dir, "editor", "vscode-glade.vsix"), []byte(dir), 0o644)
	}
	write(vsixOverride, []byte("override"), 0o644)
	write(filepath.Join(public, "code"), []byte("#!/bin/sh\nexit 0\n"), 0o755)
	// No installer (or download) can run with this PATH. Homebrew updates
	// must succeed even when standalone shell execution is explicitly enabled.
	t.Setenv("PATH", public)
	t.Setenv("GLADE_TEST_HOMEBREW_CLI", "1")
	t.Setenv("GLADE_UPDATE_ALLOW_SHELL", "1")
	t.Setenv("GLADE_HOME", home)
	t.Setenv("GLADE_ROOT", "")
	t.Setenv("XDG_DATA_HOME", xdg)
	t.Setenv("GLADE_VSCODE_VSIX", "")

	run := func(path string, args ...string) (string, error) {
		t.Helper()
		cmd := exec.Command(path, append([]string{"-test.run=^TestHomebrewRuntimeCLI$", "--"}, args...)...)
		cmd.Dir = base
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	for _, tc := range []struct {
		name, path string
		args       []string
	}{
		{"direct", exe, []string{"update"}},
		{"symlink", symlink, []string{"update", "--dry-run"}},
		{"launcher with global flag", launcher, []string{"--sibling-dependencies", "update"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := run(tc.path, tc.args...)
			if err != nil || strings.TrimSpace(out) != "brew upgrade glade-cli" {
				t.Fatalf("update output = %q, error = %v", out, err)
			}
		})
	}
	t.Run("invalid options", func(t *testing.T) {
		if out, err := run(exe, "update", "--unknown"); err == nil || strings.Contains(out, "brew upgrade") {
			t.Fatalf("invalid update output = %q, error = %v", out, err)
		}
	})
	t.Run("standalone fallback", func(t *testing.T) {
		if out, err := run(standalone, "update", "--dry-run"); err != nil || !strings.Contains(out, "env GLADE_UPDATE_ALLOW_SHELL=1") || strings.Contains(out, "brew upgrade") {
			t.Fatalf("standalone update output = %q, error = %v", out, err)
		}
	})

	assertVSIX := func(t *testing.T, path, want string) {
		t.Helper()
		out, err := run(path, "editor", "doctor", "vscode", "--json")
		var report editorDoctorReport
		if err != nil {
			t.Fatalf("editor doctor: %v\n%s", err, out)
		}
		if err := json.Unmarshal([]byte(out), &report); err != nil {
			t.Fatal(err)
		}
		if !report.BundledVSIX.Exists || report.BundledVSIX.Path != want {
			t.Fatalf("bundled VSIX = %+v, want %q", report.BundledVSIX, want)
		}
	}
	t.Run("keg VSIX", func(t *testing.T) {
		assertVSIX(t, exe, filepath.Join(kegRoot, "editor", "vscode-glade.vsix"))
		assertVSIX(t, launcher, filepath.Join(kegRoot, "editor", "vscode-glade.vsix"))
	})
	t.Run("explicit root VSIX", func(t *testing.T) {
		t.Setenv("GLADE_ROOT", overrideRoot)
		assertVSIX(t, exe, filepath.Join(overrideRoot, "editor", "vscode-glade.vsix"))
		assertVSIX(t, launcher, filepath.Join(overrideRoot, "editor", "vscode-glade.vsix"))
	})
	t.Run("explicit VSIX", func(t *testing.T) {
		t.Setenv("GLADE_ROOT", overrideRoot)
		t.Setenv("GLADE_VSCODE_VSIX", vsixOverride)
		assertVSIX(t, exe, vsixOverride)
		assertVSIX(t, launcher, vsixOverride)
	})
	t.Run("marker must be one line", func(t *testing.T) {
		write(marker, []byte("homebrew\nextra\n"), 0o644)
		if out, err := run(exe, "update", "--dry-run"); err != nil || !strings.Contains(out, "env GLADE_UPDATE_ALLOW_SHELL=1") || strings.Contains(out, "brew upgrade") {
			t.Fatalf("update with malformed marker = %q, error = %v", out, err)
		}
	})
}
