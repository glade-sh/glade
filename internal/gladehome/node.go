package gladehome

import (
	"errors"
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
		node, err := exec.LookPath("node")
		if errors.Is(err, exec.ErrNotFound) {
			return "", fmt.Errorf("Node.js not found: install Node.js 22 or 24, or set GLADE_NODE to the full path of the node program (%w)", err)
		}
		return node, err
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
