package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectPDFCommandCannotSelectExecutable(t *testing.T) {
	if _, err := parseYAMLSubset("pdf:\n  command: ''\n"); err != nil {
		t.Fatalf("empty legacy setting should remain inert: %v", err)
	}
	for _, command := range []string{filepath.Join(t.TempDir(), "render-pdf"), "relative-renderer"} {
		_, err := parseYAMLSubset("pdf:\n  command: '" + command + "'\n")
		if err == nil || !strings.Contains(err.Error(), "set GLADE_PDF_COMMAND in the user environment") {
			t.Fatalf("command %q error = %v, want trusted configuration guidance", command, err)
		}
	}
}
