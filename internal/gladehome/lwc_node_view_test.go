package gladehome

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/lwcruntime"
)

// The stamp must describe the files Node loads. Node resolves a module's
// relative imports beside its real path, so links decide which copies run.

func nodeViewSource(t *testing.T) string {
	t.Helper()
	source := unstampedCheckout(t)
	return source
}

func linkFile(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Remove(link); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func TestInstallFromAcceptsRuntimeParserLinkedIntoShims(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	source := nodeViewSource(t)
	document := filepath.Join(source, "lwcruntime", filepath.FromSlash(lwcruntime.GraphQLDocumentPath))
	data, err := os.ReadFile(document)
	if err != nil {
		t.Fatal(err)
	}
	parser := filepath.Join(source, "lwcruntime", "src", "shims", "graphql-parser.mjs")
	if err := os.WriteFile(parser, data, 0o644); err != nil {
		t.Fatal(err)
	}
	linkFile(t, filepath.Join("..", "shims", "graphql-parser.mjs"), document)
	if err := InstallFrom(source); err != nil {
		t.Fatalf("InstallFrom: %v", err)
	}
	if err := verifyLWCStamp(UserShareDir(), true); err != nil {
		t.Fatalf("installed toolchain rejected: %v", err)
	}
}

func TestLinkedLauncherVerifiesSiblingModulesNodeLoads(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := InstallFrom(nodeViewSource(t)); err != nil {
		t.Fatal(err)
	}
	share := UserShareDir()
	other := unstampedCheckout(t)
	if err := os.WriteFile(filepath.Join(other, lwcRelativeDir, "graphql-validation.mjs"), []byte("// stale validator"), 0o644); err != nil {
		t.Fatal(err)
	}
	linkFile(t, filepath.Join(other, lwcRelativeDir, "compile.mjs"), filepath.Join(share, lwcRelativeDir, "compile.mjs"))
	if err := verifyLWCStamp(share, true); err == nil {
		t.Fatal("linked launcher with a stale sibling validator passed verification")
	}
}

func TestInstallFromRejectsStaleParserBesideLinkedValidator(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := InstallFrom(nodeViewSource(t)); err != nil {
		t.Fatal(err)
	}
	share := UserShareDir()
	other := unstampedCheckout(t)
	if err := os.WriteFile(filepath.Join(other, "lwcruntime", filepath.FromSlash(lwcruntime.GraphQLDocumentPath)), []byte("export function parseDocument() {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	source := nodeViewSource(t)
	linkFile(t, filepath.Join(other, lwcRelativeDir, "graphql-validation.mjs"), filepath.Join(source, lwcRelativeDir, "graphql-validation.mjs"))
	if err := InstallFrom(source); err == nil {
		t.Fatal("InstallFrom published a toolchain whose validator loads a stale parser")
	}
	if _, err := Root(); err != nil {
		t.Fatalf("previous installation no longer verifies: %v", err)
	}
	if err := verifyLWCStamp(share, true); err != nil {
		t.Fatalf("previous installation changed: %v", err)
	}
}

func TestOverrideCaseAliasChecksManagedDependencyPins(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := InstallFrom(nodeViewSource(t)); err != nil {
		t.Fatal(err)
	}
	share := UserShareDir()
	alias := filepath.Join(share, "THIRD_PARTY", "LWC")
	if _, err := os.Stat(alias); err != nil {
		t.Skip("case-sensitive filesystem")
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
