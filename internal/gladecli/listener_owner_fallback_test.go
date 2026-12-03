//go:build darwin || linux

package gladecli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func resetFallback(t *testing.T) {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())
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
	t.Setenv("HOME", "")
	t.Setenv("XDG_RUNTIME_DIR", "")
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
	runtime := t.TempDir()
	if err := os.Chmod(runtime, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", "/")
	t.Setenv("XDG_RUNTIME_DIR", runtime)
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

func fallbackEnv(t *testing.T) string {
	resetFallback(t)
	t.Setenv("HOME", "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	return filepath.Join(os.TempDir(), fmt.Sprintf("glade-listener-%d", os.Geteuid()))
}

func TestPrivateListenerDirectoryTempFallbackIsDeterministic(t *testing.T) {
	want := fallbackEnv(t)
	if _, err := privateListenerDirectory(false); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("reader before creation got %v", err)
	}
	writer, err := privateListenerDirectory(true)
	if err != nil || writer != want {
		t.Fatalf("writer got %s, %v; want %s", writer, err, want)
	}
	reader, err := privateListenerDirectory(false)
	if err != nil || reader != writer {
		t.Fatalf("reader got %s, %v", reader, err)
	}
	checkPrivate(t, writer)
}

func TestPrivateListenerDirectoryRejectsTamperedTempFallback(t *testing.T) {
	for _, create := range []bool{true, false} {
		dir := fallbackEnv(t)
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := privateListenerDirectory(create); err == nil {
			t.Fatalf("create=%v accepted a 0755 directory", create)
		}
		_ = os.Remove(dir)

		target := t.TempDir()
		if err := os.Symlink(target, dir); err != nil {
			t.Fatal(err)
		}
		if _, err := privateListenerDirectory(create); err == nil {
			t.Fatalf("create=%v accepted a symlink", create)
		}
		_ = os.Remove(dir)
	}
}
