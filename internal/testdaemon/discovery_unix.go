//go:build darwin || linux

package testdaemon

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func secureDiscoveryParentPath(path string) bool { return secureDiscoveryAncestry(path) }

func secureDiscoveryPath(path string) bool { return checkDiscoveryPath(path, false) }

// discoveryOnlyOwnGroupWrite reports whether dir, or the nearest existing
// ancestor when dir is absent, would pass if group write were allowed on the
// directories this user owns. It explains a refusal and never grants trust.
func discoveryOnlyOwnGroupWrite(dir string) bool {
	for candidate := dir; ; candidate = filepath.Dir(candidate) {
		if _, err := os.Lstat(candidate); err == nil {
			if candidate == dir {
				return checkDiscoveryPath(candidate, true)
			}
			return checkDiscoveryAncestry(candidate, true)
		}
		if filepath.Dir(candidate) == candidate {
			return false
		}
	}
}

// writableBits is the set of mode bits that make a directory untrusted.
func writableBits(uid uint32, allowOwnGroupWrite bool) os.FileMode {
	if allowOwnGroupWrite && uid == uint32(os.Geteuid()) {
		return 0002
	}
	return 0022
}

func checkDiscoveryPath(path string, allowOwnGroupWrite bool) bool {
	if socketHasDotDot(path) {
		return false
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	info, err := os.Lstat(absolute)
	if err != nil || !info.IsDir() {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Geteuid()) || info.Mode().Perm()&writableBits(stat.Uid, allowOwnGroupWrite) != 0 {
		return false
	}
	return checkDiscoveryAncestry(absolute, allowOwnGroupWrite)
}

// Walk every symlink target, including intermediate paths, before trusting it.
func secureDiscoveryAncestry(path string) bool { return checkDiscoveryAncestry(path, false) }

func checkDiscoveryAncestry(path string, allowOwnGroupWrite bool) bool {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	parts := strings.Split(absolute, string(filepath.Separator))
	current := string(filepath.Separator)
	root, err := os.Lstat(current)
	if err != nil || !root.IsDir() || (root.Mode().Perm()&0022 != 0 && root.Mode()&os.ModeSticky == 0) {
		return false
	}
	rootStat, ok := root.Sys().(*syscall.Stat_t)
	if !ok || (rootStat.Uid != 0 && rootStat.Uid != uint32(os.Geteuid())) {
		return false
	}
	hops := 0
	for len(parts) > 0 {
		part := parts[0]
		parts = parts[1:]
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			current = filepath.Dir(current)
			continue
		}
		candidate := filepath.Join(current, part)
		info, err := os.Lstat(candidate)
		if err != nil {
			return false
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || (stat.Uid != 0 && stat.Uid != uint32(os.Geteuid())) {
			return false
		}
		if info.Mode()&os.ModeSymlink != 0 {
			hops++
			if hops > 40 {
				return false
			}
			target, err := os.Readlink(candidate)
			if err != nil || target == "" {
				return false
			}
			if filepath.IsAbs(target) {
				current = string(filepath.Separator)
			}
			parts = append(strings.Split(target, string(filepath.Separator)), parts...)
			continue
		}
		if !info.IsDir() || (info.Mode().Perm()&writableBits(stat.Uid, allowOwnGroupWrite) != 0 && info.Mode()&os.ModeSticky == 0) {
			return false
		}
		current = candidate
	}
	return true
}

const discoveryOwnerChecks = true
