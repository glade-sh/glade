package compile

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/testutil/toolchaininstall"
)

func TestCompilerHoldsToolchainLeaseUntilChildExits(t *testing.T)      { compilerLease(t, false, "") }
func TestCompilerBatchHoldsToolchainLeaseUntilChildExits(t *testing.T) { compilerLease(t, true, "") }

func TestCompilerHoldsDependencyOverrideLeaseUntilChildExits(t *testing.T) {
	compilerLease(t, false, "checkout")
}

func TestCompilerBatchHoldsDependencyOverrideLeaseUntilChildExits(t *testing.T) {
	compilerLease(t, true, "checkout")
}

func TestCompilerHoldsManagedLauncherAndDependencyLeases(t *testing.T) {
	compilerLease(t, false, "managed")
}

func TestCompilerHoldsLinkedManagedDependencyLeases(t *testing.T) {
	compilerLease(t, false, "linked-managed")
}

func TestCompilerHoldsLeaseWhileOverrideTraversesToolchain(t *testing.T) {
	compilerLease(t, false, "through-managed")
}

func TestCompilerHoldsLinkedLauncherLeaseWithOverride(t *testing.T) {
	compilerLease(t, false, "launcher-link")
}

func TestCompilerHoldsLinkedNodeModulesLeaseWithOverride(t *testing.T) {
	compilerLease(t, false, "modules-link")
}

func TestCompilerUsesReadOnlyReleaseOverrideWithoutLock(t *testing.T) {
	compilerLease(t, false, "read-only")
}

func TestCompileContextCancelsWhileOverrideInstallIsLocked(t *testing.T) {
	root := t.TempDir()
	writeCompilerLeaseToolchain(t, root)
	t.Setenv("GLADE_LWC_DEPS_DIR", filepath.Join(root, "third_party", "lwc"))
	expired := filepath.Join(root, "holder-expired")
	// POSIX record locks conflict only across processes. Keep the lock until
	// this test closes stdin, with a fallback to bound a blocked compile.
	const hold = `
import fcntl, pathlib, select, sys
with open(sys.argv[1], "r+") as lock:
    fcntl.lockf(lock, fcntl.LOCK_EX)
    print("locked", flush=True)
    if not select.select([sys.stdin], [], [], 5)[0]:
        pathlib.Path(sys.argv[2]).touch()
`
	holderCtx, stop := context.WithTimeout(t.Context(), 10*time.Second)
	defer stop()
	holder := exec.CommandContext(holderCtx, "python3", "-c", hold, filepath.Join(root, ".install.lock"), expired)
	unlock, err := holder.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	ready, err := holder.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = unlock.Close()
		if err := holder.Wait(); err != nil {
			t.Error(err)
		}
	}()
	if line, err := bufio.NewReader(ready).ReadString('\n'); err != nil || line != "locked\n" {
		t.Fatalf("lock holder did not start: %q (%v)", line, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	_, err = CompileContext(ctx, project.Project{Root: t.TempDir()}, Options{RepoRoot: root, OutDir: t.TempDir()})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("CompileContext error = %v, want deadline exceeded", err)
	}
	if _, err := os.Stat(expired); !os.IsNotExist(err) {
		t.Fatalf("CompileContext waited for the install lock holder to expire: %v", err)
	}
}

func compilerLease(t *testing.T, batch bool, override string) {
	t.Helper()
	if os.Getenv("GLADE_TEST_COMPILER_CHILD") == "1" {
		root := os.Getenv("GLADE_TEST_ROOT")
		p := project.Project{Root: root}
		var err error
		if batch {
			p.LWCMetaFiles = []string{filepath.Join(root, "probe", "probe.js-meta.xml")}
			_, err = CompileBatch(p, Options{OutDir: filepath.Join(root, "out")})
		} else {
			_, err = Compile(p, Options{OutDir: filepath.Join(root, "out")})
		}
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	root := t.TempDir()
	share := filepath.Join(root, "xdg", "glade")
	writeCompilerLeaseToolchain(t, share)
	lockedRoots := []string{share}
	var absentLock string
	if batch {
		meta := filepath.Join(root, "probe", "probe.js-meta.xml")
		if err := os.MkdirAll(filepath.Dir(meta), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(meta, []byte(`<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion></LightningComponentBundle>`), 0644); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	node := "#!/bin/sh\nif [ -n \"$GLADE_TEST_EXPECTED_LAUNCHER\" ]; then\n  [ \"$1\" = \"$GLADE_TEST_EXPECTED_LAUNCHER\" ] || exit 17\n  [ \"$GLADE_LWC_TOOLCHAIN_DIR\" = \"$GLADE_TEST_EXPECTED_DEPS\" ] || exit 18\nfi\nif [ \"$2\" = \"--two-phase\" ]; then IFS= read -r cfg; printf '[]\\n'; IFS= read -r metadata; else cat >/dev/null; fi\nif [ \"$2\" = \"--salesforce-import-references\" ]; then printf '[]'; exit 0; fi\ntouch \"$GLADE_TEST_STARTED\"\nwhile [ ! -e \"$GLADE_TEST_RELEASE\" ]; do sleep 0.1; done\nprintf '{\"modules\":{},\"bundles\":{\"probe\":{\"modules\":{}}}}'\n"
	if err := os.WriteFile(filepath.Join(bin, "node"), []byte(node), 0755); err != nil {
		t.Fatal(err)
	}
	started, release := filepath.Join(root, "started"), filepath.Join(root, "release")
	child := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	var childOutput bytes.Buffer
	child.Stdout = &childOutput
	child.Stderr = &childOutput
	child.Env = append(os.Environ(), "GLADE_TEST_COMPILER_CHILD=1", "GLADE_TEST_ROOT="+root, "GLADE_TEST_STARTED="+started, "GLADE_TEST_RELEASE="+release, "XDG_DATA_HOME="+filepath.Join(root, "xdg"), "GLADE_HOME=", "GLADE_ROOT=", "GLADE_ALLOW_PROJECT_TOOLCHAIN=", "GLADE_LWC_DEPS_DIR=", "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if override != "" {
		source := filepath.Join(root, "source")
		if override == "managed" {
			writeCompilerLeaseToolchain(t, source)
			lockedRoots = append(lockedRoots, source)
		} else {
			toolchaininstall.WriteLWCPinFixture(t, source)
			for _, rel := range []string{
				"go.mod", "lwcruntime/src/shell/app.mjs", "lwcruntime/src/shims/wire-adapter.mjs",
				"lwcruntime/src/slds/slds-loader.mjs",
			} {
				writeCompileFixtureFile(t, filepath.Join(source, rel), "")
			}
		}
		alias := filepath.Join(root, "deps")
		dataHome := filepath.Join(root, "unused-xdg")
		shareLWC := filepath.Join(share, "third_party/lwc")
		switch override {
		case "through-managed":
			standalone := filepath.Join(root, "standalone")
			if err := os.MkdirAll(filepath.Join(standalone, "deps"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(shareLWC, alias); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(standalone, filepath.Join(shareLWC, "external")); err != nil {
				t.Fatal(err)
			}
			alias = filepath.Join(alias, "external", "deps")
		case "launcher-link", "modules-link":
			dataHome = filepath.Join(root, "xdg")
			linked := filepath.Join(root, "external")
			writeCompilerLeaseToolchain(t, linked)
			lockedRoots = []string{linked}
			linkedLWC := filepath.Join(linked, "third_party/lwc")
			if err := os.Mkdir(alias, 0o755); err != nil {
				t.Fatal(err)
			}
			if override == "launcher-link" {
				launcher := filepath.Join(source, "third_party/lwc/compile.mjs")
				if err := os.Remove(launcher); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(linkedLWC, "compile.mjs"), launcher); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Symlink(filepath.Join(linkedLWC, "node_modules"), filepath.Join(alias, "node_modules")); err != nil {
				t.Fatal(err)
			}
		case "read-only":
			releaseRoot := filepath.Join(root, "read-only-release")
			writeCompilerLeaseToolchain(t, releaseRoot)
			absentLock = filepath.Join(releaseRoot, ".install.lock")
			if err := os.Remove(absentLock); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(releaseRoot, 0o555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(releaseRoot, 0o755) })
			if err := os.WriteFile(filepath.Join(releaseRoot, "write-probe"), nil, 0o644); err == nil {
				t.Skip("filesystem does not enforce read-only directory permissions")
			} else if !os.IsPermission(err) {
				t.Fatal(err)
			}
			alias = filepath.Join(releaseRoot, "third_party/lwc")
			lockedRoots = nil
		default:
			if override == "linked-managed" {
				linked := filepath.Join(root, "linked")
				writeCompilerLeaseToolchain(t, linked)
				lockedRoots = append(lockedRoots, linked)
				alias = filepath.Join(linked, "third_party/lwc")
				if err := os.RemoveAll(alias); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(shareLWC, alias); err != nil {
				t.Fatal(err)
			}
		}
		child.Env = append(child.Env, "GLADE_ROOT="+source, "GLADE_LWC_DEPS_DIR="+alias, "XDG_DATA_HOME="+dataHome,
			"GLADE_TEST_EXPECTED_LAUNCHER="+filepath.Join(source, "third_party/lwc/compile.mjs"),
			"GLADE_TEST_EXPECTED_DEPS="+alias)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- child.Wait()
	}()
	defer func() {
		_ = os.WriteFile(release, nil, 0644)
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("compiler child: %v: %s", err, childOutput.String())
			}
		case <-time.After(5 * time.Second):
			_ = child.Process.Kill()
			<-done
		}
	}()
	deadline := time.Now().Add(20 * time.Second)
	for {
		if _, err := os.Stat(started); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("compiler child did not start")
		}
		select {
		case err := <-done:
			done <- err
			t.Fatalf("compiler child exited before starting: %v: %s", err, childOutput.String())
		default:
		}
		time.Sleep(50 * time.Millisecond)
	}
	if absentLock != "" {
		if _, err := os.Lstat(absentLock); !os.IsNotExist(err) {
			t.Fatalf("read-only release lock must remain absent: %v", err)
		}
	}
	probe := `import fcntl,sys
f=open(sys.argv[1], 'r+')
try:
 fcntl.lockf(f, fcntl.LOCK_EX | fcntl.LOCK_NB)
 print('free')
except BlockingIOError:
 print('held')
`
	for _, root := range lockedRoots {
		out, err := exec.Command("python3", "-c", probe, filepath.Join(root, ".install.lock")).CombinedOutput()
		if err != nil {
			t.Fatalf("lock probe: %v: %s", err, out)
		}
		if strings.TrimSpace(string(out)) != "held" {
			t.Fatalf("toolchain writer lock for %s is %q while compiler is running", root, out)
		}
	}
}

func writeCompilerLeaseToolchain(t *testing.T, root string) {
	t.Helper()
	toolchaininstall.WriteLWCPinFixture(t, root)
	for _, rel := range []string{
		"third_party/lwc/node_modules/@lwc/compiler/index.js",
		"lwcruntime/src/shims/wire-adapter.mjs", "lwcruntime/src/shims/lds-cache.mjs",
		"lwcruntime/src/shell/app.mjs", "lwcruntime/src/slds/slds-loader.mjs",
		"lwcruntime/src/lightning/button.mjs", ".install.lock",
	} {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("// glade-compiler-protocol: two-phase-v1"), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCompilerChecksPinsBeforeMixingCheckoutAndInstalledDependencies(t *testing.T) {
	source, installed := t.TempDir(), t.TempDir()
	for _, rel := range []string{
		"go.mod",
		"lwcruntime/src/shell/app.mjs",
		"lwcruntime/src/shims/wire-adapter.mjs",
		"lwcruntime/src/slds/slds-loader.mjs",
	} {
		path := filepath.Join(source, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GLADE_HOME", source)
	t.Setenv("GLADE_ROOT", "")
	t.Setenv("GLADE_ALLOW_PROJECT_TOOLCHAIN", "")
	toolchaininstall.WriteLWCPinFixture(t, source)
	toolchaininstall.WriteLWCPinFixture(t, installed)
	writeCompileFixtureFile(t, filepath.Join(installed, "go.mod"), "module example.invalid/dependencies")
	for _, rel := range []string{
		"lwcruntime/src/shell/app.mjs", "lwcruntime/src/shims/wire-adapter.mjs", "lwcruntime/src/slds/slds-loader.mjs",
	} {
		writeCompileFixtureFile(t, filepath.Join(installed, rel), "")
	}

	writeCompileFixtureFile(t, filepath.Join(source, "third_party/lwc/compile.mjs"), "// checkout launcher under development")
	release, err := gladehome.LeaseLWCCompilerOverride(source, filepath.Join(installed, "third_party/lwc"))
	if err != nil {
		t.Fatalf("matching dependency override with an edited launcher: %v", err)
	}
	release()
	roots, err := compileToolchainRootsFor(installed)
	if err != nil || roots.ScriptRoot != source || roots.DependencyRoot != installed {
		t.Fatalf("matching compiler roots = %+v, %v", roots, err)
	}
	for _, tc := range []struct {
		name, patch string
		remove      bool
	}{
		{"changed preparation patch", "lwc-shared-9.4.3-api68.patch", false},
		{"missing style compiler patch", "lwc-style-compiler-9.4.3-selector-reuse.patch", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(installed, "third_party/lwc/patches", tc.patch)
			original, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { writeCompileFixtureFile(t, path, string(original)) })
			if tc.remove {
				err = os.Remove(path)
			} else {
				err = os.WriteFile(path, []byte("different preparation patch"), 0o644)
			}
			if err != nil {
				t.Fatal(err)
			}
			if roots, err := compileToolchainRootsFor(installed); err != nil || roots.ScriptRoot != source || roots.DependencyRoot != installed {
				t.Errorf("compiler roots with matching lockfiles = %+v, %v", roots, err)
			}
			release, err := gladehome.LeaseLWCCompilerOverride(source, filepath.Join(installed, "third_party/lwc"))
			if err != nil {
				t.Fatalf("dependency override with matching lockfiles: %v", err)
			}
			release()
		})
	}
	deps := filepath.Join(installed, "third_party", "lwc")
	modules := filepath.Join(deps, "node_modules")
	if err := os.MkdirAll(modules, 0o755); err != nil {
		t.Fatal(err)
	}
	linked := t.TempDir()
	if err := os.Symlink(modules, filepath.Join(linked, "node_modules")); err != nil {
		t.Fatal(err)
	}
	writeCompileFixtureFile(t, filepath.Join(deps, "package-lock.json"), "{}")
	if _, err := compileToolchainRootsFor(installed); err == nil || !strings.Contains(err.Error(), "glade toolchain install") {
		t.Fatalf("compiler roots with different pins: %v", err)
	}
	for _, tc := range []struct{ name, dir string }{
		{"direct", deps},
		{"linked node_modules", linked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GLADE_LWC_DEPS_DIR", tc.dir)
			p := project.Project{Root: t.TempDir()}
			meta := filepath.Join(p.Root, "probe", "probe.js-meta.xml")
			writeCompileFixtureFile(t, meta, `<LightningComponentBundle><apiVersion>67.0</apiVersion></LightningComponentBundle>`)
			p.LWCMetaFiles = []string{meta}
			opts := Options{OutDir: t.TempDir()}
			if _, err := Compile(p, opts); err == nil || !strings.Contains(err.Error(), "different dependency pins") {
				t.Errorf("Compile with mismatched lockfile: %v", err)
			}
			if _, err := CompileBatch(p, opts); err == nil || !strings.Contains(err.Error(), "different dependency pins") {
				t.Errorf("CompileBatch with mismatched lockfile: %v", err)
			}
		})
	}
}
