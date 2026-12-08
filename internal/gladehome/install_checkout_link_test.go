package gladehome

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	lwcassets "github.com/glade-sh/glade/third_party/lwc"
)

var checkoutLinkRuntimeFiles = []string{
	"lwcruntime/src/experience/cmsDeliveryApi.mjs",
	"lwcruntime/src/lightning/button.mjs",
	"lwcruntime/src/shell/app.mjs",
	"lwcruntime/src/shims/lds-cache.mjs",
	"lwcruntime/src/shims/wire-adapter.mjs",
	"lwcruntime/src/slds/slds-loader.mjs",
}

// unstampedCheckout builds a source checkout whose LWC inputs match the build
// pins and which, like a real checkout, carries no install stamp.
func unstampedCheckout(t *testing.T) string {
	t.Helper()
	checkout, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writePinnedRelease(t, checkout)
	writeMinimalToolchainFile(t, checkout, "go.mod")
	if err := os.Remove(filepath.Join(checkout, lwcRelativeDir, lwcassets.StampName)); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return checkout
}

func writePinnedRelease(t *testing.T, root string) {
	t.Helper()
	writeMinimalToolchainFile(t, root, lwcRelativeDir+"/compile.mjs")
	writeMinimalToolchainFile(t, root, lwcRelativeDir+"/node_modules/@lwc/compiler/index.js")
	for _, rel := range checkoutLinkRuntimeFiles {
		writeMinimalToolchainFile(t, root, rel)
	}
}

// linkShareThirdParty makes the managed share's third_party a link to the
// checkout's third_party, so share/third_party/lwc is the checkout's own tree.
func linkShareThirdParty(t *testing.T, checkout string) string {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	share := UserShareDir()
	if err := os.MkdirAll(share, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(checkout, "third_party"), filepath.Join(share, "third_party")); err != nil {
		t.Fatal(err)
	}
	return share
}

func assertCheckoutLWCUntouched(t *testing.T, checkout string, before os.FileInfo) {
	t.Helper()
	lwc := filepath.Join(checkout, lwcRelativeDir)
	after, err := os.Lstat(lwc)
	if err != nil {
		t.Fatalf("checkout LWC directory is missing: %v", err)
	}
	if !os.SameFile(before, after) {
		t.Fatal("installer replaced the checkout's own LWC directory through the share link")
	}
	if _, err := os.Lstat(filepath.Join(lwc, lwcassets.StampName)); !os.IsNotExist(err) {
		t.Fatalf("installer wrote an install stamp into the checkout: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(checkout, "third_party"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "lwc" {
		t.Fatalf("checkout third_party entries changed: %v", entries)
	}
}

func TestInstallFromVerifiesCheckoutBackedShareInPlace(t *testing.T) {
	checkout := unstampedCheckout(t)
	share := linkShareThirdParty(t, checkout)
	before, err := os.Lstat(filepath.Join(checkout, lwcRelativeDir))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := InstallFrom(checkout); err != nil {
			t.Fatalf("install %d: %v", i+1, err)
		}
		assertCheckoutLWCUntouched(t, checkout, before)
	}
	if info, err := os.Lstat(filepath.Join(share, "third_party")); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("share third_party link changed: %v, %v", info, err)
	}
	// The unstamped link target matches the pins, so the share stays usable.
	if err := verifyInstalledLWC(share); err != nil {
		t.Fatal(err)
	}
	const asset = "lwcruntime/src/shell/app.mjs"
	if got, err := os.ReadFile(filepath.Join(share, asset)); err != nil || string(got) != asset {
		t.Fatalf("installed runtime asset = %q, %v", got, err)
	}
	if stages, err := filepath.Glob(filepath.Join(share, ".toolchain-stage-*")); err != nil || len(stages) != 0 {
		t.Fatalf("staging directories = %v, %v", stages, err)
	}
}

func TestInstallFromRejectsStaleCheckoutBackedShare(t *testing.T) {
	checkout := unstampedCheckout(t)
	share := linkShareThirdParty(t, checkout)
	lock := filepath.Join(checkout, lwcRelativeDir, "package-lock.json")
	if err := os.WriteFile(lock, []byte(`{"name":"other-pins"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(filepath.Join(checkout, lwcRelativeDir))
	if err != nil {
		t.Fatal(err)
	}
	err = InstallFrom(checkout)
	if err == nil || !strings.Contains(err.Error(), "will not be replaced") {
		t.Fatalf("install error = %v; want a refusal to replace the linked checkout", err)
	}
	assertCheckoutLWCUntouched(t, checkout, before)
	if got, err := os.ReadFile(lock); err != nil || string(got) != `{"name":"other-pins"}` {
		t.Fatalf("checkout lockfile = %q, %v", got, err)
	}
	if _, err := os.Lstat(filepath.Join(share, "lwcruntime")); !os.IsNotExist(err) {
		t.Fatalf("a rejected install changed the share: %v", err)
	}
}

func TestInstallFromOtherSourceLeavesLinkedCheckoutAlone(t *testing.T) {
	linked := unstampedCheckout(t)
	share := linkShareThirdParty(t, linked)
	before, err := os.Lstat(filepath.Join(linked, lwcRelativeDir))
	if err != nil {
		t.Fatal(err)
	}
	err = InstallFrom(unstampedCheckout(t))
	if err == nil || !strings.Contains(err.Error(), "linked outside the managed toolchain") {
		t.Fatalf("install error = %v; want a refusal to write through the share link", err)
	}
	assertCheckoutLWCUntouched(t, linked, before)
	if _, err := os.Lstat(filepath.Join(share, "lwcruntime")); !os.IsNotExist(err) {
		t.Fatalf("a rejected install changed the share: %v", err)
	}
}

func TestInstallPreservesCheckoutAtShareRoot(t *testing.T) {
	checkout := unstampedCheckout(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := os.Symlink(checkout, UserShareDir()); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(filepath.Join(checkout, lwcRelativeDir))
	if err != nil {
		t.Fatal(err)
	}
	if err := InstallFrom(unstampedCheckout(t)); err == nil {
		t.Error("install accepted a checkout as its managed destination")
	}
	if _, err := os.Lstat(filepath.Join(checkout, ".install.lock")); !os.IsNotExist(err) {
		t.Errorf("installer created a lock in the checkout: %v", err)
	}
	assertCheckoutLWCUntouched(t, checkout, before)
}

func TestInstallPreservesExternalLockTarget(t *testing.T) {
	for _, tc := range []struct {
		name string
		link func(string, string) error
	}{
		{"symlink", os.Symlink},
		{"hardlink", os.Link},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkout := unstampedCheckout(t)
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			if err := os.Mkdir(UserShareDir(), 0o755); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(checkout, "go.mod")
			if err := tc.link(target, filepath.Join(UserShareDir(), ".install.lock")); err != nil {
				t.Fatal(err)
			}
			if err := InstallFrom(checkout); err == nil {
				t.Error("install accepted a lock linked to a checkout file")
			}
			if got, err := os.ReadFile(target); err != nil || string(got) != "go.mod" {
				t.Errorf("checkout file after install = %q, %v", got, err)
			}
		})
	}
}

func TestInstallPreservesLockSymlinkTargetInsideShare(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	share := UserShareDir()
	writeMinimalToolchainFile(t, share, "notes.txt")
	target := filepath.Join(share, "notes.txt")
	if err := os.Symlink("notes.txt", filepath.Join(share, ".install.lock")); err != nil {
		t.Fatal(err)
	}
	if err := InstallFrom(unstampedCheckout(t)); err == nil {
		t.Error("install accepted a symlink as its writable lock")
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "notes.txt" {
		t.Errorf("notes after install = %q, %v", got, err)
	}
}

func TestShareBelowLinkedCheckoutLeavesCheckoutUnchanged(t *testing.T) {
	for _, route := range []string{"Root", "InstallFrom"} {
		t.Run(route, func(t *testing.T) {
			checkout := unstampedCheckout(t)
			alias := filepath.Join(t.TempDir(), "data")
			if err := os.Symlink(checkout, alias); err != nil {
				t.Fatal(err)
			}
			t.Setenv("XDG_DATA_HOME", alias)
			t.Setenv("GLADE_HOME", "")
			t.Setenv("GLADE_ROOT", "")
			share := filepath.Join(checkout, "glade")
			if err := os.Mkdir(share, 0o755); err != nil {
				t.Fatal(err)
			}
			if route == "Root" {
				_, _ = Root()
			} else if err := InstallFrom(unstampedCheckout(t)); err == nil {
				t.Error("install accepted a managed share reached through a link into a checkout")
			}
			entries, err := os.ReadDir(share)
			if err != nil || len(entries) != 0 {
				t.Errorf("checkout subdirectory entries after %s = %v, %v", route, entries, err)
			}
		})
	}
}

func TestReaderLeavesLinkedCheckoutLockUncreated(t *testing.T) {
	for _, link := range []string{"share", "lock"} {
		t.Run(link, func(t *testing.T) {
			checkout := unstampedCheckout(t)
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			t.Setenv("GLADE_HOME", "")
			t.Setenv("GLADE_ROOT", "")
			target := filepath.Join(checkout, ".install.lock")
			share := UserShareDir()
			if link == "share" {
				if err := os.Symlink(checkout, share); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.Mkdir(share, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, filepath.Join(share, ".install.lock")); err != nil {
					t.Fatal(err)
				}
			}
			root, err := Root()
			if link == "share" {
				if err != nil || !sameDirectory(root, checkout) {
					t.Fatalf("Root did not select the linked checkout: %q, %v", root, err)
				}
				// A consumer may already have resolved the share symlink.
				release, err := LeaseManagedRoot(checkout)
				if err != nil {
					t.Fatalf("lease resolved checkout: %v", err)
				}
				release()
			} else if err == nil {
				t.Error("Root accepted a dangling lock link")
			}
			if _, err := os.Lstat(target); !os.IsNotExist(err) {
				t.Fatalf("reader created a checkout lock through the %s link: %v", link, err)
			}
		})
	}
}

func TestRootCreatesLockInLinkedReleaseBelowCheckout(t *testing.T) {
	checkout := t.TempDir()
	writeMinimalToolchainFile(t, checkout, "go.mod")
	release := filepath.Join(checkout, "release")
	writePinnedRelease(t, release)
	alias := filepath.Join(t.TempDir(), "active")
	if err := os.Symlink(release, alias); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GLADE_HOME", alias)
	t.Setenv("GLADE_ROOT", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	root, err := Root()
	if err != nil || !sameDirectory(root, release) {
		t.Fatalf("Root() = %q, %v; want the selected release", root, err)
	}
	if _, err := os.Stat(filepath.Join(release, ".install.lock")); err != nil {
		t.Fatalf("release lock: %v", err)
	}
}

func TestCheckoutUnderLinkedDataHomeStaysLockFree(t *testing.T) {
	for _, reader := range []string{"Root", "LeaseManagedRoot"} {
		t.Run(reader, func(t *testing.T) {
			data := t.TempDir()
			checkout := filepath.Join(data, "glade")
			if err := os.Rename(unstampedCheckout(t), checkout); err != nil {
				t.Fatal(err)
			}
			alias := filepath.Join(t.TempDir(), "data")
			if err := os.Symlink(data, alias); err != nil {
				t.Fatal(err)
			}
			t.Setenv("XDG_DATA_HOME", alias)
			t.Setenv("GLADE_HOME", "")
			t.Setenv("GLADE_ROOT", "")
			if reader == "Root" {
				root, err := Root()
				if err != nil || !sameDirectory(root, checkout) {
					t.Fatalf("Root() = %q, %v; want the checkout", root, err)
				}
			} else {
				release, err := LeaseManagedRoot(checkout)
				if err != nil {
					t.Fatal(err)
				}
				defer release()
			}
			if _, err := os.Lstat(filepath.Join(checkout, ".install.lock")); !os.IsNotExist(err) {
				t.Fatalf("reader created a lock in the checkout: %v", err)
			}
		})
	}
}

func TestRootLeavesLinkedCheckoutSubdirectoryUnchanged(t *testing.T) {
	checkout := unstampedCheckout(t)
	target := filepath.Join(checkout, "third_party")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("GLADE_HOME", "")
	t.Setenv("GLADE_ROOT", "")
	if err := os.Symlink(target, UserShareDir()); err != nil {
		t.Fatal(err)
	}
	_, _ = Root()
	if _, err := os.Lstat(filepath.Join(target, ".install.lock")); !os.IsNotExist(err) {
		t.Fatalf("reader created a lock in a checkout subdirectory: %v", err)
	}
}

func TestRecoveryPreservesCheckoutAndPendingBackup(t *testing.T) {
	for _, route := range []string{"install", "reader"} {
		t.Run(route, func(t *testing.T) {
			checkout := unstampedCheckout(t)
			share := linkShareThirdParty(t, checkout)
			t.Setenv("GLADE_HOME", "")
			t.Setenv("GLADE_ROOT", "")
			stage := filepath.Join(share, ".toolchain-stage-fixture")
			backupFile := "old/third_party/lwc/previous"
			writeMinimalToolchainFile(t, stage, backupFile)
			writeMinimalToolchainFile(t, stage, "started")
			if err := os.WriteFile(filepath.Join(stage, "journal.json"), []byte(`[{"rel":"third_party/lwc","hadOld":true}]`), 0o600); err != nil {
				t.Fatal(err)
			}
			lock := filepath.Join(share, ".install.lock")
			if err := os.WriteFile(lock, []byte("P"), 0o600); err != nil {
				t.Fatal(err)
			}
			before, err := os.Stat(filepath.Join(checkout, lwcRelativeDir))
			if err != nil {
				t.Fatal(err)
			}
			if route == "install" {
				err = InstallFrom(unstampedCheckout(t))
			} else {
				_, err = Root()
			}
			if err == nil {
				t.Error("recovery accepted a destination in a checkout")
			}
			if marker, err := os.ReadFile(lock); err != nil || string(marker) != "P" {
				t.Errorf("pending recovery marker = %q, %v", marker, err)
			}
			if _, err := os.Stat(filepath.Join(stage, backupFile)); err != nil {
				t.Errorf("recovery discarded the pending backup: %v", err)
			}
			assertCheckoutLWCUntouched(t, checkout, before)
			// Restore the intended parent and retry the pending transaction.
			parent := filepath.Join(share, "third_party")
			if err := os.Remove(parent); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(parent, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := InstallFrom(checkout); err != nil {
				t.Fatalf("retry after restoring the share: %v", err)
			}
			if marker, err := os.ReadFile(lock); err != nil || len(marker) != 0 {
				t.Errorf("recovery marker after retry = %q, %v", marker, err)
			}
			if _, err := os.Stat(stage); !os.IsNotExist(err) {
				t.Errorf("recovery stage after retry: %v", err)
			}
		})
	}
}

// A link at third_party/lwc itself belongs to the share: the installer may
// replace that link with a managed copy, which leaves the checkout alone.
func TestInstallFromReplacesShareOwnedLWCLink(t *testing.T) {
	checkout := unstampedCheckout(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	share := UserShareDir()
	if err := os.MkdirAll(filepath.Join(share, "third_party"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(checkout, lwcRelativeDir), filepath.Join(share, lwcRelativeDir)); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(filepath.Join(checkout, lwcRelativeDir))
	if err != nil {
		t.Fatal(err)
	}
	if err := InstallFrom(checkout); err != nil {
		t.Fatal(err)
	}
	assertCheckoutLWCUntouched(t, checkout, before)
	if info, err := os.Lstat(filepath.Join(share, lwcRelativeDir)); err != nil || !info.IsDir() {
		t.Fatalf("share LWC is not a managed directory: %v, %v", info, err)
	}
	if got, err := os.ReadFile(filepath.Join(share, lwcRelativeDir, lwcassets.StampName)); err != nil || string(got) != pinnedLWCStamp {
		t.Fatalf("installed LWC stamp = %q, %v; want build pins", got, err)
	}
}
