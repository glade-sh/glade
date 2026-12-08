//go:build darwin || windows

package gladecli

import (
	"os"
	"path/filepath"
	"testing"
)

// These fixtures need a case-insensitive filesystem, so they run only on the
// platforms whose default filesystems fold case.

func TestCPURiskReadOnlyRejectsProjectCaseAlias(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "Project")
	source := writeReadOnlyProbeProject(t, root)
	alias := filepath.Join(parent, "project")
	if _, err := os.Stat(alias); os.IsNotExist(err) {
		t.Fatal("expected a case-insensitive filesystem for the case alias")
	} else if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(alias, "force-app/main/default/classes/ReadOnlyProbeTest.cls")
	assertCPURiskReadOnlyRejectsAlias(t, root, source, path)
}
