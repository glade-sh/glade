package sema

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCacheableAuraScopeOrdinaryClassVersionMessage replays
// NATIVE internal/sema/testdata/conformance/aura-scope-ordinary-class/org.tsv:2-6 saved class deploy 50.0-54.0
// (the scope version message) and org.tsv:7-20 saved class deploy 55.0-68.0
// (compiled) for the captured SwpAuraScope.cls.
func TestCacheableAuraScopeOrdinaryClassVersionMessage(t *testing.T) {
	const dir = "testdata/conformance/aura-scope-ordinary-class"
	source, err := os.ReadFile(filepath.Join(dir, "SwpAuraScope.cls"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readNativeIntervalFixture(t, dir)
	if len(rows) != 19 {
		t.Fatalf("expected 19 native rows, got %d", len(rows))
	}
	for _, row := range rows {
		t.Run(row.API, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"SwpAuraScope.cls": string(source)}, row.API)
			if row.Outcome == "compiled" {
				if result.HasErrors() {
					t.Fatalf("org.tsv:%d: API %s rejected a valid scope: %#v", row.Line, row.API, result.Diagnostics)
				}
				return
			}
			if len(result.Diagnostics) != 1 || result.Diagnostics[0].Message != row.Outcome {
				t.Fatalf("org.tsv:%d: API %s diagnostics = %#v, want one %q", row.Line, row.API, result.Diagnostics, row.Outcome)
			}
		})
	}
}
