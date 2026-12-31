package gladehome

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// A copy of the test executable plays the glade.exe of an unpacked archive.
func TestUnpackedArchiveUsesOnlyItsOwnToolchain(t *testing.T) {
	if want, ok := os.LookupEnv("GLADE_TEST_PACKAGED_WANT"); ok {
		PackagedPayloadSHA256 = os.Getenv("GLADE_TEST_PACKAGED_SHA")
		if want == "" {
			if root, err := Root(); err == nil {
				t.Fatalf("untrusted toolchain selected: %s", root)
			}
			if root, ok, detail := ToolchainStatusBounded(context.Background()); ok {
				t.Fatalf("untrusted toolchain ready: %s (%s)", root, detail)
			}
			return
		}
		for name, find := range map[string]func() (string, error){"Root": Root, "EnsureRoot": EnsureRoot} {
			if root, err := find(); err != nil || !sameDirectory(root, want) {
				t.Fatalf("%s = %q, %v, want %q", name, root, err, want)
			}
		}
		for _, lease := range []func() (string, func(), error){LeaseRoot, LeaseEnsuredRoot} {
			root, release, err := lease()
			if err != nil || !sameDirectory(root, want) {
				t.Fatalf("leased root = %q, %v, want %q", root, err, want)
			}
			release()
		}
		if root, ok, detail := ToolchainStatus(); !ok || !sameDirectory(root, want) {
			t.Fatalf("status = %q, %t, %q, want %q", root, ok, detail, want)
		}
		if os.Getenv("GLADE_HOME") == "" {
			release, err := LeaseManagedRoot(want)
			if err != nil {
				t.Fatal(err)
			}
			release()
			if _, err := os.Stat(filepath.Join(want, ".install.lock")); !os.IsNotExist(err) {
				t.Fatalf("a lock was written into the unpacked archive: %v", err)
			}
		}
		return
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	toolchain := func(root string) {
		for _, rel := range []string{
			"third_party/lwc/compile.mjs", "third_party/lwc/node_modules/@lwc/compiler/package.json",
			"lwcruntime/src/shims/wire-adapter.mjs", "lwcruntime/src/shims/lds-cache.mjs",
			"lwcruntime/src/shell/app.mjs", "lwcruntime/src/slds/slds-loader.mjs",
			"lwcruntime/src/lightning/button.mjs",
		} {
			writeMinimalToolchainFile(t, root, rel)
		}
		if err := writeLWCStamp(filepath.Join(root, "third_party", "lwc")); err != nil {
			t.Fatal(err)
		}
	}
	const list = "the file list of this archive\n"
	sum := sha256.Sum256([]byte(list))
	stamp := hex.EncodeToString(sum[:])
	for _, tc := range []struct {
		name, stamp, list string
		change            func(t *testing.T, packaged string)
		explicit, linked  bool
		trusted           bool
	}{
		{name: "archive of this build", stamp: stamp, list: list, trusted: true},
		{name: "started through a link", stamp: stamp, list: list, linked: true, trusted: true},
		{name: "GLADE_HOME comes first", stamp: stamp, list: list, explicit: true, trusted: true},
		{name: "build without a stamp", list: list},
		{name: "toolchain of another build", stamp: stamp, list: "another list\n"},
		{name: "no file list", stamp: stamp},
		{name: "changed compiler launcher", stamp: stamp, list: list, change: func(t *testing.T, packaged string) {
			if err := os.WriteFile(filepath.Join(packaged, "third_party", "lwc", "compile.mjs"), []byte("planted"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "missing runtime", stamp: stamp, list: list, change: func(t *testing.T, packaged string) {
			if err := os.RemoveAll(filepath.Join(packaged, "lwcruntime")); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := t.TempDir()
			dir := filepath.Join(base, "unpacked")
			packaged := filepath.Join(dir, "share", "glade")
			toolchain(packaged)
			if tc.list != "" {
				if err := os.WriteFile(filepath.Join(packaged, "PAYLOAD-SHA256SUMS.txt"), []byte(tc.list), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if tc.change != nil {
				tc.change(t, packaged)
			}
			program := filepath.Join(dir, "glade-packaged")
			if runtime.GOOS == "windows" {
				program += ".exe"
			}
			if err := os.WriteFile(program, binary, 0o755); err != nil {
				t.Fatal(err)
			}
			want, home := packaged, ""
			if tc.explicit {
				home = filepath.Join(base, "home")
				toolchain(home)
				want = home
			}
			if !tc.trusted {
				want = ""
			}
			if tc.linked {
				link := filepath.Join(base, "links", filepath.Base(program))
				if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(program, link); err != nil {
					t.Skip(err)
				}
				program = link
			}
			t.Setenv("GLADE_TEST_PACKAGED_WANT", want)
			t.Setenv("GLADE_TEST_PACKAGED_SHA", tc.stamp)
			t.Setenv("GLADE_HOME", home)
			t.Setenv("GLADE_ROOT", "")
			t.Setenv("GLADE_ALLOW_PROJECT_TOOLCHAIN", "")
			t.Setenv("XDG_DATA_HOME", filepath.Join(base, "xdg"))
			cmd := exec.Command(program, "-test.run=^TestUnpackedArchiveUsesOnlyItsOwnToolchain$")
			cmd.Dir = base
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("unpacked archive: %v\n%s", err, out)
			}
		})
	}
}
