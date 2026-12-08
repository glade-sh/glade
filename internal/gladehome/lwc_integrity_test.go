package gladehome

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/lwcruntime"
	lwcassets "github.com/glade-sh/glade/third_party/lwc"
)

func TestInstalledLWCToolchainIntegrity(t *testing.T) {
	t.Setenv("GLADE_HOME", "")
	t.Setenv("GLADE_ROOT", "")
	t.Setenv("GLADE_ALLOW_PROJECT_TOOLCHAIN", "")
	for _, name := range []string{"match", "missing stamp", "old stamp", "changed launcher", "changed lockfile", "changed salesforce imports", "changed graphql validation", "missing graphql document", "changed graphql document", "changed linked graphql document", "changed object metadata adapters", "changed patch", "added patch", "missing stamp with changed launcher"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			share := UserShareDir()
			source := t.TempDir()
			writeMinimalToolchainFile(t, source, "go.mod")
			for _, rel := range []string{
				"third_party/lwc/compile.mjs",
				"third_party/lwc/node_modules/@lwc/compiler/index.js",
				"lwcruntime/src/shims/wire-adapter.mjs",
				"lwcruntime/src/shims/lds-cache.mjs",
				"lwcruntime/src/shell/app.mjs",
				"lwcruntime/src/slds/slds-loader.mjs",
				"lwcruntime/src/lightning/button.mjs",
				"lwcruntime/src/experience/cmsDeliveryApi.mjs",
			} {
				writeMinimalToolchainFile(t, source, rel)
			}
			const document = "lwcruntime/" + lwcruntime.GraphQLDocumentPath
			if err := os.Remove(filepath.Join(source, lwcRelativeDir, lwcassets.StampName)); err != nil {
				t.Fatal(err)
			}
			if err := InstallFrom(source); err != nil {
				t.Fatal(err)
			}
			lwc := filepath.Join(share, lwcRelativeDir)
			stamp := filepath.Join(lwc, lwcassets.StampName)
			write := func(path, content string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(lwc, path), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			wantOK := name == "match" || name == "missing stamp"
			switch name {
			case "missing stamp", "missing stamp with changed launcher":
				if err := os.Remove(stamp); err != nil {
					t.Fatal(err)
				}
				if name == "missing stamp with changed launcher" {
					write("compile.mjs", "// older launcher")
				}
			case "old stamp":
				write("compile.mjs", "// older launcher")
				oldStamp, err := lwcassets.Stamp(os.DirFS(lwc), os.DirFS(filepath.Join(share, "lwcruntime")))
				if err != nil {
					t.Fatal(err)
				}
				write(lwcassets.StampName, oldStamp)
			case "changed launcher":
				write("compile.mjs", "// older launcher")
			case "changed lockfile":
				write("package-lock.json", "{}")
			case "changed salesforce imports":
				write("salesforce-imports.mjs", "// older module")
			case "changed graphql validation":
				write("graphql-validation.mjs", "// older module")
			case "missing graphql document":
				if err := os.Remove(filepath.Join(share, document)); err != nil {
					t.Fatal(err)
				}
			case "changed graphql document":
				if err := os.WriteFile(filepath.Join(share, document), []byte("export function parseDocument() {}"), 0o644); err != nil {
					t.Fatal(err)
				}
			case "changed linked graphql document":
				if err := os.RemoveAll(lwc); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(source, lwcRelativeDir), lwc); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(source, document), []byte("export function parseDocument() {}"), 0o644); err != nil {
					t.Fatal(err)
				}
			case "changed object metadata adapters":
				write("object-metadata-adapters.mjs", "// older module")
			case "changed patch":
				write("patches/lwc-shared-9.4.3-api68.patch", "older patch")
			case "added patch":
				write("patches/additional.patch", "additional patch")
			}
			for _, route := range []struct {
				name string
				run  func() (string, error)
			}{
				{"Root", Root},
				{"EnsureRoot", EnsureRoot},
				{"DependencyOverride", func() (string, error) {
					release, err := LeaseLWCCompilerOverride(source, lwc)
					if err == nil {
						release()
					}
					return share, err
				}},
				{"LeaseEnsuredRoot", func() (string, error) {
					root, release, err := LeaseEnsuredRoot()
					if err == nil {
						release()
					}
					return root, err
				}},
			} {
				t.Run(route.name, func(t *testing.T) {
					root, err := route.run()
					if wantOK {
						if err != nil || root != share {
							t.Fatalf("resolved = %q, %v; want %q", root, err, share)
						}
					} else if err == nil || !strings.Contains(err.Error(), "glade toolchain install") {
						t.Fatalf("resolved = %q, %v; want installation instructions", root, err)
					}
				})
			}
			for _, status := range []func() (string, bool, string){
				ToolchainStatus,
				func() (string, bool, string) { return ToolchainStatusBounded(context.Background()) },
			} {
				path, ok, detail := status()
				if path != share || ok != wantOK || !ok && !strings.Contains(detail, "glade toolchain install") {
					t.Errorf("status = %q, %v, %q", path, ok, detail)
				}
			}
		})
	}
}

func TestLWCOverrideChecksPinsThroughNodeModulesLink(t *testing.T) {
	t.Setenv("GLADE_HOME", "")
	t.Setenv("GLADE_ROOT", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	source := t.TempDir()
	writeMinimalToolchainFile(t, source, "go.mod")
	writeMinimalToolchainFile(t, source, "third_party/lwc/compile.mjs")

	managed := UserShareDir()
	for _, rel := range []string{
		"third_party/lwc/compile.mjs",
		"third_party/lwc/node_modules/@lwc/compiler/index.js",
		"lwcruntime/src/shims/wire-adapter.mjs",
		"lwcruntime/src/shims/lds-cache.mjs",
		"lwcruntime/src/shell/app.mjs",
		"lwcruntime/src/slds/slds-loader.mjs",
		"lwcruntime/src/lightning/button.mjs",
	} {
		writeMinimalToolchainFile(t, managed, rel)
	}
	managedLWC := filepath.Join(managed, lwcRelativeDir)
	standalone := t.TempDir()
	if err := os.Symlink(filepath.Join(managedLWC, "node_modules"), filepath.Join(standalone, "node_modules")); err != nil {
		t.Fatal(err)
	}
	probe := func(dir string) error {
		release, err := LeaseLWCCompilerOverride(source, dir)
		if err == nil {
			release()
		}
		return err
	}
	if err := probe(standalone); err != nil {
		t.Fatalf("linked dependencies with matching pins: %v", err)
	}

	lock := filepath.Join(source, lwcRelativeDir, "package-lock.json")
	if err := os.WriteFile(lock, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, route := range []struct{ name, dir string }{
		{"direct", managedLWC},
		{"node_modules symlink", standalone},
	} {
		t.Run(route.name, func(t *testing.T) {
			if err := probe(route.dir); err == nil || !strings.Contains(err.Error(), "different dependency pins") {
				t.Fatalf("override with different dependency pins: %v", err)
			}
		})
	}
}

const lwcV2StampFooter = "# glade-lwc-stamp-v2\n"

func TestLWCIntegrityRejectsUnversionedStamp(t *testing.T) {
	root := unstampedCheckout(t)
	// Keep every checksum current. Only the manifest version is stale.
	oldStamp := strings.TrimSuffix(pinnedLWCStamp, lwcV2StampFooter)
	path := filepath.Join(root, lwcRelativeDir, lwcassets.StampName)
	if err := os.WriteFile(path, []byte(oldStamp), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verifyLWCStamp(root, true); err == nil || !strings.Contains(err.Error(), "different LWC pins") {
		t.Fatalf("verify unversioned stamp = %v, want stale pins error", err)
	}
}

func TestLWCStampCoversCompilerImportGraph(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("Node is required")
	}
	// Discover imports from the checkout. A new module might be missing
	// from both the embedded files and the manifest.
	cmd := exec.Command("node", "--experimental-vm-modules", "testdata/compiler-imports.mjs")
	cmd.Stderr = t.Output()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("discover compiler imports: %v", err)
	}
	var modules []string
	if err := json.Unmarshal(out, &modules); err != nil {
		t.Fatal(err)
	}
	if len(modules) == 0 {
		t.Fatal("empty compiler import graph")
	}
	t.Run("versioned manifest", func(t *testing.T) {
		dir := filepath.Join(unstampedCheckout(t), lwcRelativeDir)
		if err := writeLWCStamp(dir); err != nil {
			t.Fatal(err)
		}
		stamp, err := os.ReadFile(filepath.Join(dir, lwcassets.StampName))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(string(stamp), lwcV2StampFooter) {
			t.Fatal("written compiler manifest is missing its v2 footer")
		}
	})
	for _, module := range modules {
		t.Run(filepath.ToSlash(module), func(t *testing.T) {
			if !filepath.IsLocal(module) {
				t.Fatalf("compiler import outside toolchain root: %s", module)
			}
			root := unstampedCheckout(t)
			dir := filepath.Join(root, lwcRelativeDir)
			if err := writeLWCStamp(dir); err != nil {
				t.Fatal(err)
			}
			if err := verifyLWCStamp(root, true); err != nil {
				t.Fatalf("verify installed stamp: %v", err)
			}
			file := filepath.Join(root, module)
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, append(data, []byte("\n// stamp probe\n")...), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := verifyLWCStamp(root, true); err == nil || !strings.Contains(err.Error(), "LWC inputs that differ") {
				t.Fatalf("verify installed stamp after editing %s = %v, want mismatched inputs error", module, err)
			}
		})
	}
}
