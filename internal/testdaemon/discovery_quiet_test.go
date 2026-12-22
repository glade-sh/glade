//go:build darwin || linux

package testdaemon

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// quietDiscoveryFixture returns a group-writable project owned by this user, as
// a umask of 002 leaves it, a private user cache, and the captured warnings.
func quietDiscoveryFixture(t *testing.T) (project, cache string, warn *bytes.Buffer) {
	t.Helper()
	volume, err := os.MkdirTemp("/tmp", "quiet")
	if err != nil {
		t.Skip("no short temp directory")
	}
	t.Cleanup(func() { os.RemoveAll(volume) })
	project, cache = filepath.Join(volume, "p"), filepath.Join(volume, "h")
	for dir, mode := range map[string]os.FileMode{project: 0o775, cache: 0o700} {
		if err := os.Mkdir(dir, mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, mode); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", cache)
	t.Setenv("XDG_CACHE_HOME", cache)
	warn = &bytes.Buffer{}
	oldWriter := discoveryWarnWriter
	discoveryWarnWriter = warn
	discoveryWarnOnce = sync.Once{}
	t.Cleanup(func() { discoveryWarnWriter = oldWriter; discoveryWarnOnce = sync.Once{} })
	return project, cache, warn
}

func TestDiscoveryGroupWritableProjectUsesCacheQuietly(t *testing.T) {
	project, cache, warn := quietDiscoveryFixture(t)
	// Both before and after the local directory exists.
	for range 2 {
		socket := ServeSocketPath(project)
		if strings.HasPrefix(socket, project) || !strings.HasPrefix(socket, cache) {
			t.Fatalf("socket %s is not under the user cache", socket)
		}
		local := filepath.Join(project, serveDir)
		if err := os.MkdirAll(local, 0o775); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(local, 0o775); err != nil {
			t.Fatal(err)
		}
	}
	if warn.Len() != 0 {
		t.Fatalf("warning for owned group write: %q", warn.String())
	}
	// Staying quiet must not use up the one warning of the process.
	if err := os.Chmod(project, 0o777); err != nil {
		t.Fatal(err)
	}
	if socket := ServeSocketPath(project); strings.HasPrefix(socket, project) {
		t.Fatalf("socket %s stayed in a world-writable project", socket)
	}
	if strings.Count(warn.String(), "\n") != 1 {
		t.Fatalf("want one warning after a later world-writable project, got %q", warn.String())
	}
}

func TestDiscoverySymlinkedLocalDirectoryStillWarns(t *testing.T) {
	project, _, warn := quietDiscoveryFixture(t)
	target := t.TempDir()
	if err := os.Mkdir(filepath.Join(project, ".glade"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(project, serveDir)); err != nil {
		t.Fatal(err)
	}
	if socket := ServeSocketPath(project); strings.HasPrefix(socket, project) {
		t.Fatalf("socket %s used a symlinked directory", socket)
	}
	if strings.Count(warn.String(), "\n") != 1 {
		t.Fatalf("want one warning, got %q", warn.String())
	}
}
