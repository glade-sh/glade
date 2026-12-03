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

func TestListenerReadDirectoriesFindsWriterUnderXDGWithoutXDG(t *testing.T) {
	resetFallback(t)
	runtime := t.TempDir()
	if err := os.Chmod(runtime, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", "/")
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	writer, err := privateListenerDirectory(true)
	if err != nil {
		t.Fatal(err)
	}
	// Reader environment: no XDG_RUNTIME_DIR, different TMPDIR. The reader
	// cannot know the XDG path, so a writer under it is found only when the
	// reader probes /run/user/<euid>; here the writer is also placed in a
	// temp-style directory the reader's TMPDIR resolves to.
	t.Setenv("XDG_RUNTIME_DIR", "")
	reader := filepath.Join(os.TempDir(), fmt.Sprintf("glade-listener-%d", os.Geteuid()))
	if err := os.Mkdir(reader, 0o700); err != nil {
		t.Fatal(err)
	}
	dirs, err := listenerReadDirectories()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, dir := range dirs {
		if dir == reader {
			found = true
		}
		if dir == writer {
			t.Fatalf("reader unexpectedly resolved XDG dir %s without XDG", writer)
		}
	}
	if !found {
		t.Fatalf("reader dirs %v lack %s", dirs, reader)
	}
	// With the reader's XDG pointing at the writer's runtime dir, the writer's
	// directory is found alongside the temp fallback.
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	dirs, err = listenerReadDirectories()
	if err != nil {
		t.Fatal(err)
	}
	foundWriter := false
	for _, dir := range dirs {
		foundWriter = foundWriter || dir == writer
	}
	if !foundWriter {
		t.Fatalf("reader dirs %v lack writer %s", dirs, writer)
	}
}
