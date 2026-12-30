package gladehome

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An installer that stopped before it moved anything leaves the old toolchain
// whole, also in a GLADE_HOME of the user's choice.
func TestInterruptedInstallKeepsAnUntouchedCustomToolchain(t *testing.T) {
	for _, started := range []bool{false, true} {
		root := t.TempDir()
		t.Setenv("GLADE_HOME", root)
		t.Setenv("GLADE_ROOT", "")
		t.Setenv("XDG_DATA_HOME", t.TempDir())
		for _, rel := range []string{
			"third_party/lwc/compile.mjs", "third_party/lwc/node_modules/@lwc/compiler/package.json",
			"lwcruntime/src/shims/wire-adapter.mjs", "lwcruntime/src/shims/lds-cache.mjs",
			"lwcruntime/src/shell/app.mjs", "lwcruntime/src/slds/slds-loader.mjs",
			"lwcruntime/src/lightning/button.mjs", ".install-txn.fixture/stage/third_party/new",
		} {
			writeMinimalToolchainFile(t, root, rel)
		}
		if started {
			if err := os.WriteFile(filepath.Join(root, ".install-txn.fixture", "started"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		_, ok, detail := ToolchainStatus()
		if ok == started {
			t.Errorf("started = %t: toolchain ready = %t (%s)", started, ok, detail)
		}
		if started && !strings.Contains(detail, "interrupted installer transaction; rerun the installer") {
			t.Errorf("status does not name the interruption: %s", detail)
		}
	}
}
