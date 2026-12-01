package gladehome

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// NodeExecutable resolves the executable used for LWC compilation and preparation.
func NodeExecutable() (string, error) {
	override := strings.TrimSpace(os.Getenv("GLADE_NODE"))
	if override == "" {
		return exec.LookPath("node")
	}
	if !filepath.IsAbs(override) {
		return "", fmt.Errorf("GLADE_NODE must name an absolute executable path: %q", override)
	}
	node, err := exec.LookPath(override)
	if err != nil {
		return "", fmt.Errorf("GLADE_NODE: %w", err)
	}
	return node, nil
}
