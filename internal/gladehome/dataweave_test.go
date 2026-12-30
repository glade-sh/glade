package gladehome

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestDataWeaveLocationAndMissingInstallation(t *testing.T) {
	base := t.TempDir()
	t.Setenv("GLADE_HOME", "")
	t.Setenv("GLADE_ROOT", "")
	t.Setenv("XDG_DATA_HOME", base)
	check := func(want string) {
		t.Helper()
		if got := dataWeaveDirectory(); got != filepath.Join(want, "toolchains", "dataweave", "go-2") {
			t.Fatalf("directory=%s want root=%s", got, want)
		}
	}
	check(UserShareDir())
	t.Setenv("GLADE_ROOT", filepath.Join(base, "root"))
	check(filepath.Join(base, "root"))
	t.Setenv("GLADE_HOME", filepath.Join(base, "home"))
	check(filepath.Join(base, "home"))
	status := DataWeaveStatus()
	if status.OK || status.EngineVersion != dataweave.EngineVersion || !strings.Contains(status.Detail, "glade toolchain install dataweave --engine-from") {
		t.Fatalf("status=%+v", status)
	}
	if _, err := DataWeaveRuntime(); !errors.Is(err, ErrDataWeaveToolchainMissing) {
		t.Fatalf("runtime error=%v", err)
	}
	if _, err := os.Stat(dataWeaveDirectory()); !os.IsNotExist(err) {
		t.Fatalf("read-only status/runtime created the installation root: %v", err)
	}
}

func TestDataWeaveInstallPinsSeparateCopy(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	source := buildDataWeaveFixture(t, "glade-dataweave go-2\n")
	sourceBytes, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(sourceBytes)
	wantSHA := hex.EncodeToString(digest[:])
	installed, err := InstallDataWeaveFrom(t.Context(), filepath.Dir(source))
	if err != nil {
		t.Fatal(err)
	}
	if !installed.OK || installed.EngineVersion != dataweave.EngineVersion ||
		installed.EngineSHA256 != wantSHA || installed.EnginePath == source ||
		filepath.Base(installed.EnginePath) != dataweave.ExecutableName() {
		t.Fatalf("install status=%+v", installed)
	}

	// The source is disposable after installation.
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	if status := DataWeaveStatus(); status != installed {
		t.Fatalf("status=%+v differs from install=%+v", status, installed)
	}
	rt, err := DataWeaveRuntime()
	if err != nil || rt.Executable != installed.EnginePath || rt.SHA256 != wantSHA {
		t.Fatalf("runtime=%+v err=%v", rt, err)
	}
	// Replace the helper as an installation does. Linux can refuse to open a
	// program for writing for a moment after the process that ran it has ended.
	if err := os.Remove(installed.EnginePath); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed.EnginePath, []byte("changed"), 0700); err != nil {
		t.Fatal(err)
	}
	if status := DataWeaveStatus(); status.OK {
		t.Fatalf("tampered helper accepted: %+v", status)
	}
	if _, err := DataWeaveRuntime(); err == nil {
		t.Fatal("tampered helper was returned to the runtime")
	}

	// Reinstall repairs a changed engine at the same content address.
	if err := os.WriteFile(source, sourceBytes, 0700); err != nil {
		t.Fatal(err)
	}
	if got, err := InstallDataWeaveFrom(t.Context(), source); err != nil || got != installed {
		t.Fatalf("reinstall=%+v err=%v", got, err)
	}
}

func TestDataWeaveManagedReleaseBinding(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	source := buildDataWeaveFixture(t, "glade-dataweave go-2\n")
	body, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(body)
	wantSHA := hex.EncodeToString(digest[:])
	if _, err := managedDataWeaveSource(filepath.Join(filepath.Dir(source), "glade"), ""); err == nil || !strings.Contains(err.Error(), "--engine-from") {
		t.Fatalf("unbound release source err=%v", err)
	}
	glade := filepath.Join(filepath.Dir(source), "glade")
	if err := os.WriteFile(glade, nil, 0700); err != nil {
		t.Fatal(err)
	}
	wantSource, err := filepath.EvalSymlinks(source)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := managedDataWeaveSource(glade, wantSHA); err != nil || got != wantSource {
		t.Fatalf("managed source=%s err=%v want=%s", got, err, wantSource)
	}
	installed, err := installDataWeave(t.Context(), source, wantSHA)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := installDataWeave(t.Context(), source, strings.Repeat("0", 64)); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("mismatched release checksum err=%v", err)
	}
	if status := DataWeaveStatus(); status != installed {
		t.Fatalf("failed install changed status from %+v to %+v", installed, status)
	}
}

func TestDataWeaveRejectsUnsafeFiles(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	source := buildDataWeaveFixture(t, "glade-dataweave go-2\n")
	t.Run("source symlinks", func(t *testing.T) {
		fileLink := filepath.Join(t.TempDir(), dataweave.ExecutableName())
		if err := os.Symlink(source, fileLink); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		dirLink := filepath.Join(t.TempDir(), "engine")
		if err := os.Symlink(filepath.Dir(source), dirLink); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{fileLink, dirLink, filepath.Join(dirLink, dataweave.ExecutableName())} {
			if _, err := InstallDataWeaveFrom(t.Context(), path); err == nil {
				t.Fatalf("accepted source symlink: %s", path)
			}
		}
	})
	t.Run("source permissions", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Windows files do not have Unix execute bits")
		}
		if err := os.Chmod(source, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := InstallDataWeaveFrom(t.Context(), source); err == nil || !strings.Contains(err.Error(), "executable") {
			t.Fatalf("accepted a nonexecutable source: %v", err)
		}
		if err := os.Chmod(source, 0700); err != nil {
			t.Fatal(err)
		}
	})
	installed, err := InstallDataWeaveFrom(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("engine symlink", func(t *testing.T) {
		link := filepath.Join(t.TempDir(), dataweave.ExecutableName())
		if err := os.Symlink(source, link); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		if err := os.Remove(installed.EnginePath); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(link, installed.EnginePath); err != nil {
			t.Fatal(err)
		}
		if status := DataWeaveStatus(); status.OK {
			t.Fatalf("accepted a symlink with matching bytes: %+v", status)
		}
		if _, err := InstallDataWeaveFrom(t.Context(), source); err == nil {
			t.Fatal("install accepted a symlink at the destination")
		}
	})
}

func TestDataWeaveRejectsWrongManifestGeneration(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	source := buildDataWeaveFixture(t, "glade-dataweave go-2\n")
	installed, err := InstallDataWeaveFrom(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}
	manifest := dataWeaveInstallation{Version: 1, EngineVersion: "go-0", EngineSHA256: installed.EngineSHA256}
	body, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(installed.Path, "installation.json"), body, 0600); err != nil {
		t.Fatal(err)
	}
	if status := DataWeaveStatus(); status.OK {
		t.Fatalf("accepted mismatched manifest generation: %+v", status)
	}
	if _, err := DataWeaveRuntime(); err == nil {
		t.Fatal("returned a runtime for the mismatched manifest")
	}
}
