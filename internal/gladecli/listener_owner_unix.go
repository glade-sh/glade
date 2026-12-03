//go:build darwin || linux

package gladecli

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func privateListenerDirectory(create bool) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(home) {
		return "", fmt.Errorf("home directory must be absolute")
	}
	home, err = filepath.EvalSymlinks(home)
	if err != nil {
		return "", err
	}
	uid := uint32(os.Geteuid())
	for path := home; ; path = filepath.Dir(path) {
		info, err := os.Lstat(path)
		if err != nil {
			return "", err
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || !info.IsDir() || (stat.Uid != 0 && stat.Uid != uid) || (path == home && stat.Uid != uid) ||
			(info.Mode().Perm()&0o022 != 0 && info.Mode()&os.ModeSticky == 0) {
			return "", fmt.Errorf("untrusted home directory ancestor %s", path)
		}
		if err := validateListenerDirectoryACL(path, false); err != nil {
			return "", err
		}
		if filepath.Dir(path) == path {
			break
		}
	}
	dir := filepath.Join(home, ".glade-listener-auth")
	if create {
		if err := os.Mkdir(dir, 0o700); err != nil && !os.IsExist(err) {
			return "", err
		}
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || stat.Uid != uid || info.Mode().Perm() != 0o700 {
		return "", fmt.Errorf("owner credentials directory %s must be owner-only", dir)
	}
	if err := validateListenerDirectoryACL(dir, true); err != nil {
		return "", err
	}
	return dir, nil
}
