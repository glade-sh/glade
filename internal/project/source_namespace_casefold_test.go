package project

import (
	"path/filepath"
	"testing"
)

func TestSourceNamespaceResolverCaseFoldedPrecedence(t *testing.T) {
	root := t.TempDir()
	t.Run("colliding roots", func(t *testing.T) {
		// Clean the path before comparing lengths. The uncleaned ASCII
		// spelling is longer, but its cleaned path is shorter in bytes.
		asciiRoot := root + string(filepath.Separator) + "././K"
		p := Project{SourceNamespaceRoots: map[string]string{
			asciiRoot:                "ascii",
			filepath.Join(root, "K"): "kelvin",
		}}

		// Build several indexes to exercise different map iteration orders.
		for range 64 {
			resolve := p.sourceNamespaceResolver(true)
			for _, dir := range []string{"K", "k", "K"} {
				path := filepath.Join(root, dir, "classes", "A.cls")
				if got := resolve(path, "fallback"); got != "kelvin" {
					t.Fatalf("source under %q resolved to %q, want kelvin", dir, got)
				}
			}
		}
	})
	t.Run("ancestor roots", func(t *testing.T) {
		// The shallower root can have a longer cleaned spelling in bytes
		// when matching uses Unicode case folding.
		p := Project{SourceNamespaceRoots: map[string]string{
			filepath.Join(root, "KK"):      "kelvin",
			filepath.Join(root, "KK", "X"): "child",
		}}

		path := filepath.Join(root, "KK", "X", "A.cls")
		if got := p.sourceNamespaceResolver(true)(path, "fallback"); got != "kelvin" {
			t.Fatalf("source under KK/X resolved to %q, want kelvin", got)
		}
	})
}
