//go:build darwin || windows

package gladehome

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverrideCaseAliasChecksManagedDependencyPins(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := InstallFrom(nodeViewSource(t)); err != nil {
		t.Fatal(err)
	}
	share := UserShareDir()
	alias := filepath.Join(share, "THIRD_PARTY", "LWC")
	if _, err := os.Stat(alias); err != nil {
		t.Fatal("expected a case-insensitive filesystem for the alias")
	}
	source := nodeViewSource(t)
	if err := os.WriteFile(filepath.Join(source, lwcRelativeDir, "package-lock.json"), []byte(`{"lockfileVersion":3}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(share, lwcRelativeDir), alias} {
		release, err := LeaseLWCCompilerOverride(source, dir)
		if err == nil {
			release()
			t.Fatalf("override %s accepted different dependency pins", dir)
		}
		if !strings.Contains(err.Error(), "dependency pins") {
			t.Fatalf("override %s: %v", dir, err)
		}
	}
}
