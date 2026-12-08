//go:build darwin || linux

package gladecli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRunUpdateRespectsHomebrewInstallMarker(t *testing.T) {
	if os.Getenv("GLADE_TEST_KEG_UPDATE") == "1" {
		args := os.Args[slices.Index(os.Args, "--")+1:]
		os.Exit(Run(context.Background(), args, os.Stdout, os.Stderr))
	}
	root := t.TempDir()
	marked := filepath.Join(root, "libexec", "bin", "glade")
	standalone := filepath.Join(root, "bin", "glade")
	for _, exe := range []string{marked, standalone} {
		if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("cp", self, marked).Run(); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(marked, standalone); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "glade-link")
	if err := os.Symlink(marked, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GLADE_TEST_KEG_UPDATE", "1")
	t.Setenv("GLADE_UPDATE_ALLOW_SHELL", "1")
	t.Setenv("PATH", t.TempDir()) // A mistaken attempt to start the shell must fail locally.
	for _, tc := range []struct {
		name, exe, marker string
		dryRun, useBrew   bool
	}{
		{"marked update", marked, "homebrew\n", false, true},
		{"linked dry run", link, "homebrew", true, true},
		{"extra marker line", marked, "homebrew\nextra\n", true, false},
		{"standalone with marker", standalone, "homebrew\n", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target, err := filepath.EvalSymlinks(tc.exe)
			if err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(filepath.Dir(target), "install-method"), tc.marker)
			args := []string{"-test.run=^TestRunUpdateRespectsHomebrewInstallMarker$", "--", "update"}
			if tc.dryRun {
				args = append(args, "--dry-run")
			}
			out, err := exec.Command(tc.exe, args...).CombinedOutput()
			if err != nil {
				t.Fatalf("update failed: %v", err)
			}
			if tc.useBrew {
				if strings.TrimSpace(string(out)) != "brew upgrade glade-cli" {
					t.Error("marked install did not direct the update to Homebrew")
				}
			} else if !strings.Contains(string(out), "env GLADE_UPDATE_ALLOW_SHELL=1 ") {
				t.Error("standalone install lost its guarded update command")
			}
		})
	}
}
