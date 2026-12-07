//go:build darwin || linux

package gladecli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	fallback := fallbackEnv(t)
	if dir, err := privateListenerDirectory(true); err != nil || dir != fallback {
		t.Fatalf("expected usable temp fallback %s, got %s, %v", fallback, dir, err)
	}
	home := t.TempDir()
	if err := os.Chmod(home, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".glade-listener-auth")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := privateListenerDirectory(true); err == nil || !strings.Contains(err.Error(), dir+" must be owner-only") {
		t.Fatalf("expected owner-only directory error for %s, got %v", dir, err)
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
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := privateListenerDirectory(create); err == nil || !strings.Contains(err.Error(), dir+" must be owner-only") {
			t.Fatalf("create=%v with a 0755 directory: expected owner-only directory error for %s, got %v", create, dir, err)
		}
		_ = os.Remove(dir)

		target := t.TempDir()
		if err := os.Symlink(target, dir); err != nil {
			t.Fatal(err)
		}
		if _, err := privateListenerDirectory(create); err == nil || !strings.Contains(err.Error(), dir+" must be owner-only") {
			t.Fatalf("create=%v with a symlink: expected owner-only directory error for %s, got %v", create, dir, err)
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
	// Without the custom XDG path, the reader can still find the temp directory.
	t.Setenv("XDG_RUNTIME_DIR", "")
	reader := filepath.Join(os.TempDir(), fmt.Sprintf("glade-listener-%d", os.Geteuid()))
	if err := os.Mkdir(reader, 0o700); err != nil {
		t.Fatal(err)
	}
	dirs, err := listenerReadDirectories()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(dirs, reader) || slices.Contains(dirs, writer) {
		t.Fatalf("without XDG, got %v; want %s present and %s absent", dirs, reader, writer)
	}
	// With the reader's XDG pointing at the writer's runtime dir, the writer's
	// directory is found alongside the temp fallback.
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	dirs, err = listenerReadDirectories()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(dirs, writer) || !slices.Contains(dirs, reader) {
		t.Fatalf("with XDG, got %v; want both %s and %s", dirs, writer, reader)
	}
}
