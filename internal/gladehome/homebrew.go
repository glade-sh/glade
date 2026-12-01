package gladehome

import (
	"os"
	"path/filepath"
	"strings"
)

// HomebrewRoot returns the packaged asset root for a marked Homebrew executable.
func HomebrewRoot() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return ""
	}
	bin := filepath.Dir(exe)
	libexec := filepath.Dir(bin)
	if filepath.Base(exe) != "glade" || filepath.Base(bin) != "bin" || filepath.Base(libexec) != "libexec" {
		return ""
	}
	marker := filepath.Join(bin, "install-method")
	info, err := os.Stat(marker)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	data, err := os.ReadFile(marker)
	if err != nil || strings.TrimSuffix(string(data), "\n") != "homebrew" {
		return ""
	}
	return filepath.Join(libexec, "share", "glade")
}

func homebrewAssetRoot(keg string) string {
	if root := strings.TrimSpace(os.Getenv("GLADE_ROOT")); root != "" {
		return root
	}
	return keg
}
