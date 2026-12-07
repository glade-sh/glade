package gladecli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/vm"
)

// The debugger runtime, built or restored from its startup cache, keeps the
// project's only page unknown while page validation rejects it.
func TestDAPStartupStateKeepsRejectedOnlyVisualforcePageUnknown(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../apextest/testdata/visualforce_page_source")); err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(root, "force-app/main/default/pages/ProbeScreen.page")
	if err := os.WriteFile(page, []byte(`<apex:page controller="NativeF21Controller">{!greeting}</apex:page>`), 0o644); err != nil {
		t.Fatal(err)
	}
	program, err := vm.CompileAnonymous(`PageReference ref = Page.ProbeScreen;`)
	if err != nil {
		t.Fatal(err)
	}
	cachePath := filepath.Join(root, ".glade", "dap", "startup.json")
	var builtAt string
	for _, load := range []string{"built", "restored"} {
		_, runtime, _, err := loadDAPStartupState(root)
		if err != nil {
			t.Fatalf("%s: %v", load, err)
		}
		entry := readDAPCacheEntry(t, cachePath)
		if load == "restored" && entry.BuiltAt != builtAt {
			t.Fatalf("second load rebuilt the cache instead of restoring it")
		}
		builtAt = entry.BuiltAt
		machine := vm.New(nil)
		if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
			t.Fatalf("%s: %v", load, err)
		}
		if _, err := machine.Execute(program); err == nil || !strings.Contains(err.Error(), "unknown Visualforce page Page.ProbeScreen") {
			t.Errorf("%s: Page.ProbeScreen error = %v, want an unknown page", load, err)
		}
	}
}
