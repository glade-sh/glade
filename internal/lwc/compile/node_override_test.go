package compile

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestLWCCompilerNodeOverride(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture uses a POSIX shell")
	}
	root := resolvedTempDir(t)
	toolchain := filepath.Join(root, "third_party", "lwc")
	if err := os.MkdirAll(toolchain, 0o755); err != nil {
		t.Fatal(err)
	}
	node := filepath.Join(root, "pinned node")
	fakeNode := `#!/bin/sh
printf '%s\n' "$2" >> "$NODE_TRACE"
case "$2" in
  --two-phase) IFS= read -r cfg; printf '[]\n'; IFS= read -r metadata; printf '{"modules":{}}';;
  --salesforce-import-references) printf '[]';;
  *) printf '{"modules":{}}';;
esac
`
	if err := os.WriteFile(node, []byte(fakeNode), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "node"), []byte("#!/bin/sh\nexit 99\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root)
	t.Setenv("GLADE_NODE", node)
	t.Setenv("GLADE_LWC_DEPS_DIR", "")
	roots := compileRoots{ScriptRoot: root, DependencyRoot: root}
	p := project.Project{Root: root}
	for _, tc := range []struct{ name, source, trace string }{
		{"legacy", "// legacy", "--salesforce-import-references\n\n"},
		{"two-phase", "// glade-compiler-protocol: two-phase-v1", "--two-phase\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(toolchain, "compile.mjs"), []byte(tc.source), 0o644); err != nil {
				t.Fatal(err)
			}
			trace := filepath.Join(t.TempDir(), "trace")
			t.Setenv("NODE_TRACE", trace)
			if _, err := runCompiler(p, compileConfig{}, roots); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(trace)
			if err != nil || string(got) != tc.trace {
				t.Fatalf("Node trace = %q, %v, want %q", got, err, tc.trace)
			}
		})
	}
	t.Run("relative override", func(t *testing.T) {
		t.Setenv("GLADE_NODE", "node")
		if _, err := runCompiler(p, compileConfig{}, roots); err == nil || !strings.Contains(err.Error(), "GLADE_NODE") {
			t.Fatalf("relative GLADE_NODE error = %v", err)
		}
	})
}
