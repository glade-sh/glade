//go:build darwin || linux

package gladecli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// privateListenerDirectory prefers a directory under the home directory. When
// the home directory is unusable (unset, "/", not owned by the user, or under
// writable ancestors, as in containers, CI and systemd units), it falls back to
// a private directory under XDG_RUNTIME_DIR, then to a per-user 0700
// directory glade-listener-<euid> under the temp dir. The strict owner and mode
// checks apply to whichever directory is used.
func privateListenerDirectory(create bool) (string, error) {
	dir, err := homeListenerDirectory(create)
	if err == nil {
		return dir, nil
	}
	if !errors.Is(err, errHomeUnusable) {
		// The home directory is usable but its credentials directory or ACL
		// failed validation. Do not mask that by falling back.
		return "", err
	}
	if dir, ferr := fallbackListenerDirectory(create); ferr == nil {
		return dir, nil
	} else {
		// A missing fallback directory for a reader means "no listener".
		if errors.Is(ferr, os.ErrNotExist) {
			return "", ferr
		}
		return "", fmt.Errorf("%w (fallback: %v)", err, ferr)
	}
}

func checkOwnerOnlyDirectory(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || stat.Uid != uint32(os.Geteuid()) || info.Mode().Perm() != 0o700 {
		return fmt.Errorf("owner credentials directory %s must be owner-only", dir)
	}
	return validateListenerDirectoryACL(dir, true)
}

func fallbackListenerDirectory(create bool) (string, error) {
	if runtime := os.Getenv("XDG_RUNTIME_DIR"); filepath.IsAbs(runtime) {
		if err := checkOwnerOnlyDirectory(runtime); err == nil {
			dir := filepath.Join(runtime, "glade-listener-auth")
			if create {
				if err := os.Mkdir(dir, 0o700); err != nil && !os.IsExist(err) {
					return "", err
				}
			}
			if err := checkOwnerOnlyDirectory(dir); err == nil {
				return dir, nil
			} else if !errors.Is(err, os.ErrNotExist) {
				return "", err
			}
		}
	}
	// Deterministic per-user directory shared by separate processes, like
	// tmux and ssh-agent socket directories. An existing entry that is not a
	// real euid-owned 0700 directory is a hard failure (squatting defense).
	dir := filepath.Join(os.TempDir(), fmt.Sprintf("glade-listener-%d", os.Geteuid()))
	if create {
		if err := os.Mkdir(dir, 0o700); err != nil && !os.IsExist(err) {
			return "", err
		}
	}
	if err := checkOwnerOnlyDirectory(dir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		return "", fmt.Errorf("untrusted listener credentials directory: %w", err)
	}
	return dir, nil
}

var errHomeUnusable = errors.New("home directory cannot hold listener credentials")

func homeListenerDirectory(create bool) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("%w: %v", errHomeUnusable, err)
	}
	if !filepath.IsAbs(home) {
		return "", fmt.Errorf("%w: home directory must be absolute", errHomeUnusable)
	}
	home, err = filepath.EvalSymlinks(home)
	if err != nil {
		return "", fmt.Errorf("%w: %v", errHomeUnusable, err)
	}
	uid := uint32(os.Geteuid())
	for path := home; ; path = filepath.Dir(path) {
		info, err := os.Lstat(path)
		if err != nil {
			return "", fmt.Errorf("%w: %v", errHomeUnusable, err)
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || !info.IsDir() || (stat.Uid != 0 && stat.Uid != uid) || (path == home && stat.Uid != uid) ||
			(info.Mode().Perm()&0o022 != 0 && info.Mode()&os.ModeSticky == 0) {
			return "", fmt.Errorf("%w: untrusted home directory ancestor %s", errHomeUnusable, path)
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

// listenerReadDirectories returns every existing, validated directory a writer
// could have used, so a reader whose environment differs from the writer's
// (XDG_RUNTIME_DIR unset, different TMPDIR) still finds the record. Each
// candidate gets the same owner, 0700 and Lstat checks as the writer path. A
// candidate that exists but fails validation is a hard error (fail closed);
// one that does not exist is skipped.
func listenerReadDirectories() ([]string, error) {
	var dirs []string
	home, err := homeListenerDirectory(false)
	switch {
	case err == nil:
		dirs = append(dirs, home)
	case errors.Is(err, errHomeUnusable) || errors.Is(err, os.ErrNotExist):
	default:
		return nil, err
	}
	euid := os.Geteuid()
	var runtimes []string
	if runtime := os.Getenv("XDG_RUNTIME_DIR"); filepath.IsAbs(runtime) {
		runtimes = append(runtimes, runtime)
	}
	runtimes = append(runtimes, fmt.Sprintf("/run/user/%d", euid))
	for _, runtime := range runtimes {
		if checkOwnerOnlyDirectory(runtime) != nil {
			continue
		}
		dirs = append(dirs, filepath.Join(runtime, "glade-listener-auth"))
	}
	name := fmt.Sprintf("glade-listener-%d", euid)
	dirs = append(dirs, filepath.Join(os.TempDir(), name), filepath.Join("/tmp", name))
	seen := map[string]bool{}
	var found []string
	for _, dir := range dirs {
		if seen[dir] {
			continue
		}
		seen[dir] = true
		if err := checkOwnerOnlyDirectory(dir); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("untrusted listener credentials directory: %w", err)
		}
		found = append(found, dir)
	}
	if len(found) == 0 {
		return nil, os.ErrNotExist
	}
	return found, nil
}
