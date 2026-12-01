package gladehome

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestHomebrewRootLeasesReadOnlyKegAndLocksOverrides(t *testing.T) {
	if keg := os.Getenv("GLADE_TEST_HOMEBREW_ROOT"); keg != "" {
		assertRoot := func(want string) {
			t.Helper()
			for _, lease := range []func() (string, func(), error){LeaseRoot, LeaseEnsuredRoot} {
				root, release, err := lease()
				if err != nil {
					t.Fatal(err)
				}
				release()
				if !sameDirectory(root, want) {
					t.Fatalf("leased root = %q, want %q", root, want)
				}
			}
			if root, err := EnsureRoot(); err != nil || !sameDirectory(root, want) {
				t.Fatalf("ensured root = %q, %v, want %q", root, err, want)
			}
			if root, ok, detail := ToolchainStatusBounded(context.Background()); !ok || !sameDirectory(root, want) {
				t.Fatalf("toolchain status = %q, %t, %q, want root %q", root, ok, detail, want)
			}
			if dir, err := RuntimeAssetDir("shims"); err != nil || !sameDirectory(dir, filepath.Join(want, "lwcruntime", "src", "shims")) {
				t.Fatalf("runtime shims = %q, %v under %q", dir, err, want)
			}
		}
		assertRoot(keg)
		if root, err := CompilerSourceRoot(); err == nil {
			t.Fatalf("stale source root selected: %q", root)
		}
		t.Setenv("GLADE_ROOT", os.Getenv("GLADE_TEST_HOMEBREW_ALIAS"))
		assertRoot(keg)
		release, err := LeaseManagedRoot(os.Getenv("GLADE_ROOT"))
		if err != nil {
			t.Fatal(err)
		}
		release()
		for _, root := range []string{keg, os.Getenv("GLADE_HOME"), UserShareDir()} {
			if _, err := os.Stat(filepath.Join(root, ".install.lock")); !os.IsNotExist(err) {
				t.Fatalf("unexpected lock under %q: %v", root, err)
			}
		}

		override := os.Getenv("GLADE_TEST_HOMEBREW_OVERRIDE")
		t.Setenv("GLADE_ROOT", override)
		assertRoot(override)
		if _, err := os.Stat(filepath.Join(override, ".install.lock")); err != nil {
			t.Fatalf("external override lock: %v", err)
		}
		writeMinimalToolchainFile(t, override, "go.mod")
		t.Setenv("GLADE_ROOT", filepath.Base(override))
		assertRoot(override)
		if root, err := CompilerSourceRoot(); err != nil || !filepath.IsAbs(root) || !sameDirectory(root, override) {
			t.Fatalf("explicit compiler source root = %q, %v, want absolute path to %q", root, err, override)
		}
		t.Setenv("GLADE_ROOT", "")
		t.Setenv("GLADE_HOME", "")
		assertRoot(keg)
		t.Setenv("HOME", "")
		t.Setenv("XDG_DATA_HOME", "")
		assertRoot(keg)
		return
	}
	if runtime.GOOS == "windows" {
		t.Skip("Homebrew layouts and read-only directories require POSIX")
	}
	base := t.TempDir()
	libexec := filepath.Join(base, "Cellar", "glade-cli", "1", "libexec")
	keg := filepath.Join(libexec, "share", "glade")
	stale := filepath.Join(base, "stale")
	xdg := filepath.Join(base, "xdg")
	override := filepath.Join(base, "override")
	alias := filepath.Join(base, "alias")
	for _, root := range []string{keg, stale, filepath.Join(xdg, "glade"), override} {
		for _, rel := range []string{
			"third_party/lwc/compile.mjs", "third_party/lwc/node_modules/@lwc/compiler/package.json",
			"lwcruntime/src/shims/wire-adapter.mjs", "lwcruntime/src/shims/lds-cache.mjs",
			"lwcruntime/src/shell/app.mjs", "lwcruntime/src/slds/slds-loader.mjs",
			"lwcruntime/src/lightning/button.mjs",
		} {
			writeMinimalToolchainFile(t, root, rel)
		}
	}
	writeMinimalToolchainFile(t, stale, "go.mod")
	if err := os.Symlink(keg, alias); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(keg, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(keg, 0o755); err != nil {
			t.Error(err)
		}
	})
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(libexec, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "install-method"), []byte("homebrew\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(bin, "glade")
	if err := os.WriteFile(path, binary, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GLADE_HOME", stale)
	t.Setenv("GLADE_ROOT", "")
	t.Setenv("GLADE_ALLOW_PROJECT_TOOLCHAIN", "1")
	t.Setenv("XDG_DATA_HOME", xdg)
	t.Setenv("GLADE_TEST_HOMEBREW_ROOT", keg)
	t.Setenv("GLADE_TEST_HOMEBREW_OVERRIDE", override)
	t.Setenv("GLADE_TEST_HOMEBREW_ALIAS", alias)
	cmd := exec.Command(path, "-test.run=^TestHomebrewRootLeasesReadOnlyKegAndLocksOverrides$")
	cmd.Dir = base
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Homebrew root subprocess: %v\n%s", err, out)
	}
}
