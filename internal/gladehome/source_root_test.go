package gladehome

import (
	"os"
	"path/filepath"
	"testing"
)

func fakeSourceCheckout(t *testing.T, withRuntime bool) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if withRuntime {
		for _, rel := range []string{"lwcruntime/src/shell/app.mjs", "lwcruntime/src/shims/wire-adapter.mjs", "lwcruntime/src/slds/slds-loader.mjs"} {
			path := filepath.Join(root, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return root
}

func TestSourceRootCandidatesPicksFirstCompleteCheckout(t *testing.T) {
	partial := fakeSourceCheckout(t, false)
	complete := fakeSourceCheckout(t, true)
	noModule := t.TempDir()

	got, err := sourceRootCandidates([]string{"", noModule, partial, partial, complete})
	if err != nil || got != complete {
		t.Fatalf("got %q err %v, want %q", got, err, complete)
	}
	if _, err := sourceRootCandidates([]string{partial, noModule}); err == nil {
		t.Fatal("no complete checkout must fail")
	}
	if _, err := sourceRootCandidates(nil); err == nil {
		t.Fatal("no candidates must fail")
	}
}

func TestHasRuntimeSourceAndGoMod(t *testing.T) {
	if !hasRuntimeSource(fakeSourceCheckout(t, true)) || hasRuntimeSource(fakeSourceCheckout(t, false)) {
		t.Fatal("runtime source detection is wrong")
	}
	if !hasGoMod(fakeSourceCheckout(t, false)) || hasGoMod(t.TempDir()) {
		t.Fatal("go.mod detection is wrong")
	}
}

func TestCompilerSourceRootUsesOnlyExplicitRoots(t *testing.T) {
	checkout := fakeSourceCheckout(t, true)
	t.Setenv("GLADE_ALLOW_PROJECT_TOOLCHAIN", "")
	t.Setenv("GLADE_ROOT", "")
	t.Setenv("GLADE_HOME", checkout)
	got, err := CompilerSourceRoot()
	if err != nil || got != checkout {
		t.Fatalf("got %q err %v", got, err)
	}
	t.Setenv("GLADE_HOME", t.TempDir())
	if _, err := CompilerSourceRoot(); err == nil {
		t.Fatal("an explicit root without a checkout must fail")
	}
}

func TestExecutableCandidateRoots(t *testing.T) {
	t.Setenv("GLADE_ALLOW_PROJECT_TOOLCHAIN", "")
	t.Setenv("GLADE_HOME", " /one ")
	t.Setenv("GLADE_ROOT", "/two")
	roots := executableCandidateRoots(false)
	if len(roots) != 2 || roots[0] != "/one" || roots[1] != "/two" {
		t.Fatalf("roots = %q", roots)
	}
	if got := executableCandidateRoots(true); len(got) != 3 || got[2] != UserShareDir() {
		t.Fatalf("with user share = %q", got)
	}
	t.Setenv("GLADE_ALLOW_PROJECT_TOOLCHAIN", "1")
	if got := executableCandidateRoots(false); len(got) <= 2 {
		t.Fatalf("legacy search must include executable and cwd ancestors, got %q", got)
	}
}

func TestWalkAncestors(t *testing.T) {
	root := t.TempDir()
	start := filepath.Join(root, "a", "b")
	got := walkAncestors(start)
	if len(got) < 3 || got[0] != start || got[1] != filepath.Join(root, "a") || got[2] != root {
		t.Fatalf("ancestors = %q", got)
	}
	if last := got[len(got)-1]; filepath.Dir(last) != last {
		t.Fatalf("walk must end at the filesystem root, got %q", last)
	}
}
