package compile

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Node releases without registerHooks can still compile admitted old bundles.
// The shim models that limitation by rejecting the hook preload before running
// the installed Node executable. The output uses the supported 58 semantics.
func TestLegacyBundleUses58CompilerWithoutHook(t *testing.T) {
	repo, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GLADE_HOME", repo)
	requireLWCCompilerToolchain(t)
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	shimDir := t.TempDir()
	shim := "#!/bin/sh\nif [ \"$1\" = --import ]; then echo 'registerHooks unavailable' >&2; exit 1; fi\nexec " + fmt.Sprintf("%q", node) + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shimDir, "node"), []byte(shim), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shimDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, version := range []int{50, 55, 57, 58} {
		t.Run(fmt.Sprint(version), func(t *testing.T) {
			name, p := stageLWCSweepBundle(t, "bundle_compile_boundaries/bundles/gcb61/", version)
			cfg, err := buildCompileConfig(p, p.Root, filepath.Join(p.Root, "dist"), "c")
			if err != nil {
				t.Fatal(err)
			}
			if got := cfg.LWCAPIVersions["force-app/main/default/lwc/"+name]; got != 58 {
				t.Fatalf("compiler API = %d, want 58", got)
			}
			bundles, err := CompileBatch(p, Options{OutDir: filepath.Join(p.Root, "dist"), Namespace: "c"})
			if err != nil {
				t.Fatal(err)
			}
			result := bundles["force-app/main/default/lwc/"+name]
			if result.Err != nil {
				t.Fatal(result.Err)
			}
			body, err := os.ReadFile(result.Manifest.Modules["c:"+name].File)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), "apiVersion: 58") {
				t.Fatal("compiled component does not use API 58")
			}
		})
	}
}
