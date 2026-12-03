//go:build darwin || linux

package gladecli

import (
	"os"
	"path/filepath"
	"testing"
)

func resetFallback(t *testing.T) {
	t.Helper()
	fallbackListenerMu.Lock()
	fallbackListenerDir = ""
	fallbackListenerMu.Unlock()
}

func checkPrivate(t *testing.T, dir string) {
	t.Helper()
	info, err := os.Stat(dir)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("directory %s not 0700: %v", dir, err)
	}
}

func TestPrivateListenerDirectoryFallsBackToXDGRuntime(t *testing.T) {
	resetFallback(t)
	runtime := t.TempDir()
	if err := os.Chmod(runtime, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", "/")
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	dir, err := privateListenerDirectory(true)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(dir) != runtime {
		t.Fatalf("got %s, want under %s", dir, runtime)
	}
	checkPrivate(t, dir)
	if again, err := privateListenerDirectory(false); err != nil || again != dir {
		t.Fatalf("reader got %s, %v", again, err)
	}
}

func TestPrivateListenerDirectoryFallsBackToTempDir(t *testing.T) {
	resetFallback(t)
	t.Cleanup(func() {
		if fallbackListenerDir != "" {
			_ = os.RemoveAll(fallbackListenerDir)
		}
		resetFallback(t)
	})
	t.Setenv("HOME", "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("TMPDIR", t.TempDir())
	if _, err := privateListenerDirectory(false); !os.IsNotExist(err) && err == nil {
		t.Fatalf("reader without a directory got %v", err)
	}
	dir, err := privateListenerDirectory(true)
	if err != nil {
		t.Fatal(err)
	}
	checkPrivate(t, dir)
	if again, err := privateListenerDirectory(true); err != nil || again != dir {
		t.Fatalf("second call got %s, %v", again, err)
	}
}

func TestPrivateListenerDirectoryRejectsLooseXDGRuntime(t *testing.T) {
	resetFallback(t)
	t.Cleanup(func() {
		if fallbackListenerDir != "" {
			_ = os.RemoveAll(fallbackListenerDir)
		}
		resetFallback(t)
	})
	runtime := t.TempDir()
	if err := os.Chmod(runtime, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", "/")
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	t.Setenv("TMPDIR", t.TempDir())
	dir, err := privateListenerDirectory(true)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(dir) == runtime {
		t.Fatal("used a group/world-accessible XDG_RUNTIME_DIR")
	}
	checkPrivate(t, dir)
}

func TestPrivateListenerDirectoryDoesNotMaskBadHomeCredentialDir(t *testing.T) {
	resetFallback(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.Mkdir(filepath.Join(home, ".glade-listener-auth"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := privateListenerDirectory(true); err == nil {
		t.Fatal("loose credentials directory in a usable home must fail, not fall back")
	}
}
