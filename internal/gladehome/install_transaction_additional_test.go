package gladehome

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testutil/toolchaininstall"
	lwcassets "github.com/glade-sh/glade/third_party/lwc"
)

func TestInstallFromPreservesExistingToolchainOnUnreadableAsset(t *testing.T) {
	src := t.TempDir()
	for _, rel := range []string{
		"third_party/lwc/compile.mjs", "third_party/lwc/node_modules/@lwc/compiler/index.js",
		"lwcruntime/src/experience/cmsDeliveryApi.mjs", "lwcruntime/src/shims/wire-adapter.mjs",
		"lwcruntime/src/shims/lds-cache.mjs", "lwcruntime/src/shell/app.mjs",
		"lwcruntime/src/slds/slds-loader.mjs", "lwcruntime/src/lightning/button.mjs",
		"lwcruntime/src/shims/unreadable.mjs",
	} {
		writeMinimalToolchainFile(t, src, rel)
	}
	unreadable := filepath.Join(src, "lwcruntime", "src", "shims", "unreadable.mjs")
	if err := os.Chmod(unreadable, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(unreadable, 0600) })
	if file, err := os.Open(unreadable); err == nil {
		file.Close()
		t.Skip("filesystem permits reading mode-000 files")
	}
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	old := filepath.Join(UserShareDir(), "third_party", "lwc", "old.js")
	if err := os.MkdirAll(filepath.Dir(old), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := InstallFrom(src); err == nil {
		t.Fatal("expected a copy failure")
	}
	got, err := os.ReadFile(old)
	if err != nil || string(got) != "old" {
		t.Fatalf("previous toolchain was damaged: %q, %v", got, err)
	}
}

func TestInstallFromReusesReadOnlyLWCDestination(t *testing.T) {
	installFromReadOnlyLWCDestination(t, false)
}

func TestInstallFromRepairsReadOnlyLWCDestination(t *testing.T) {
	installFromReadOnlyLWCDestination(t, true)
}

func installFromReadOnlyLWCDestination(t *testing.T, repair bool) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	share := UserShareDir()
	source := t.TempDir()
	for _, rel := range []string{
		"third_party/lwc/compile.mjs",
		"third_party/lwc/node_modules/@lwc/compiler/index.js",
	} {
		writeMinimalToolchainFile(t, share, rel)
	}
	for _, rel := range []string{
		"lwcruntime/src/shims/wire-adapter.mjs",
		"lwcruntime/src/shims/lds-cache.mjs",
		"lwcruntime/src/shell/app.mjs",
		"lwcruntime/src/slds/slds-loader.mjs",
		"lwcruntime/src/lightning/button.mjs",
		"lwcruntime/src/experience/cmsDeliveryApi.mjs",
	} {
		writeMinimalToolchainFile(t, source, rel)
	}
	toolchaininstall.WriteGraphQLDocumentFixture(t, source)
	lwc := filepath.Join(share, lwcRelativeDir)
	if err := os.Mkdir(filepath.Join(source, "third_party"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(lwc, filepath.Join(source, lwcRelativeDir)); err != nil {
		t.Fatal(err)
	}
	stamp := filepath.Join(lwc, lwcassets.StampName)
	var before os.FileInfo
	if repair {
		if err := os.Remove(stamp); err != nil {
			t.Fatal(err)
		}
	} else {
		var err error
		before, err = os.Stat(stamp)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(lwc, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(lwc, 0o755); err != nil {
			t.Error(err)
		}
	})

	if err := InstallFrom(source); err != nil {
		t.Fatal(err)
	}
	if repair {
		if got, err := os.ReadFile(stamp); err != nil || string(got) != pinnedLWCStamp {
			t.Fatalf("repaired LWC stamp = %q, %v; want build pins", got, err)
		}
		if err := verifyInstalledLWC(share); err != nil {
			t.Fatal(err)
		}
	} else if after, err := os.Stat(stamp); err != nil || !os.SameFile(before, after) {
		t.Fatalf("installed LWC integrity stamp was replaced: %v", err)
	}
	const asset = "lwcruntime/src/shell/app.mjs"
	if got, err := os.ReadFile(filepath.Join(share, asset)); err != nil || string(got) != asset {
		t.Fatalf("installed runtime asset = %q, %v", got, err)
	}
}

func TestInstallFromLinkedReadOnlyLWCSource(t *testing.T) {
	for _, abandoned := range []bool{false, true} {
		name := "clean"
		if abandoned {
			name = "retry"
		}
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			share := UserShareDir()
			source, dependencyRoot := t.TempDir(), t.TempDir()
			for _, rel := range []string{
				"lwcruntime/src/experience/cmsDeliveryApi.mjs",
				"lwcruntime/src/lightning/button.mjs",
				"lwcruntime/src/shell/app.mjs",
				"lwcruntime/src/shims/lds-cache.mjs",
				"lwcruntime/src/shims/wire-adapter.mjs",
				"lwcruntime/src/slds/slds-loader.mjs",
				"go.mod",
			} {
				writeMinimalToolchainFile(t, source, rel)
			}
			toolchaininstall.WriteGraphQLDocumentFixture(t, source)
			writeMinimalToolchainFile(t, dependencyRoot, lwcRelativeDir+"/compile.mjs")
			writeMinimalToolchainFile(t, dependencyRoot, lwcRelativeDir+"/node_modules/@lwc/compiler/index.js")
			dependencies := filepath.Join(dependencyRoot, lwcRelativeDir)
			stamp := filepath.Join(dependencies, lwcassets.StampName)
			if err := os.Remove(stamp); err != nil {
				t.Fatal(err)
			}
			readOnly := func(dir string) {
				t.Helper()
				if err := os.Chmod(dir, 0o555); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
			}
			if !abandoned {
				readOnly(filepath.Join(dependencies, "node_modules"))
				readOnly(dependencies)
				t.Cleanup(func() {
					_ = os.Chmod(filepath.Join(share, lwcRelativeDir, "node_modules"), 0o755)
				})
				probe := filepath.Join(dependencies, "write-probe")
				if err := os.WriteFile(probe, nil, 0o644); err == nil {
					_ = os.Remove(probe)
					t.Skip("filesystem does not enforce read-only directory permissions")
				} else if !os.IsPermission(err) {
					t.Fatal(err)
				}
			} else {
				// A failed older install left its copy behind. The original
				// source is writable again by the time the user retries.
				stage := filepath.Join(share, ".toolchain-stage-abandoned", "new")
				writeMinimalToolchainFile(t, stage, lwcRelativeDir+"/compile.mjs")
				readOnly(filepath.Join(stage, lwcRelativeDir))
			}
			if err := os.Mkdir(filepath.Join(source, "third_party"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(dependencies, filepath.Join(source, lwcRelativeDir)); err != nil {
				t.Fatal(err)
			}

			for i := 0; i < 2; i++ {
				if err := InstallFrom(source); err != nil {
					t.Fatalf("install %d: %v", i+1, err)
				}
			}
			installedStamp := filepath.Join(share, lwcRelativeDir, lwcassets.StampName)
			if got, err := os.ReadFile(installedStamp); err != nil || string(got) != pinnedLWCStamp {
				t.Fatalf("installed LWC stamp = %q, %v; want build pins", got, err)
			}
			if err := verifyInstalledLWC(share); err != nil {
				t.Fatal(err)
			}
			if stages, err := filepath.Glob(filepath.Join(share, ".toolchain-stage-*")); err != nil || len(stages) != 0 {
				t.Fatalf("staging directories = %v, %v", stages, err)
			}
			if _, err := os.Stat(stamp); !os.IsNotExist(err) {
				t.Fatalf("source stamp was created: %v", err)
			}
			if !abandoned {
				if info, err := os.Stat(dependencies); err != nil || info.Mode().Perm() != 0o555 {
					t.Fatalf("source directory permissions changed: %v, %v", info, err)
				}
			}
		})
	}
}
