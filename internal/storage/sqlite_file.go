package storage

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var errSQLiteInUse = errors.New("database is in use; close it before resetting the playground")

// SQLiteMemoryVFS also applies to plain paths. The driver reads vfs before
// it strips their query string. The memory VFS can report a filename.
func SQLiteMemoryVFS(dsn string) bool {
	if strings.HasPrefix(dsn, "file:") {
		dsn, _, _ = strings.Cut(dsn, "#")
	}
	name, query, ok := strings.Cut(dsn, "?")
	if !ok || name == "" {
		return false
	}
	options, _ := url.ParseQuery(query)
	return slices.Contains(options["vfs"], "memdb")
}

// RemoveClosedSQLite passes the locked file to clear and removes the
// original directory entry only after cleanup succeeds.
func RemoveClosedSQLite(path string, clear func(locked os.FileInfo) error) error {
	return WithClosedSQLite(path, func(before, locked os.FileInfo) error {
		if err := clear(locked); err != nil || before == nil {
			return err
		}
		now, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if !os.SameFile(before, now) {
			return errors.New("database changed during reset")
		}
		return os.Remove(path)
	})
}

// WithClosedSQLite passes the original directory entry and the file
// locked for reset to use. A dangling link has no locked file.
func WithClosedSQLite(path string, use func(entry, locked os.FileInfo) error) error {
	if path == "" {
		return use(nil, nil)
	}
	before, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return use(nil, nil)
	}
	if err != nil {
		return err
	}
	// A link selects the same database for locking. Only the link itself
	// belongs to the reset, even when its target no longer exists.
	target, info := path, before
	if before.Mode()&os.ModeSymlink != 0 {
		target, err = filepath.EvalSymlinks(path)
		if err == nil {
			info, err = os.Lstat(target)
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err == nil && info.Mode().IsRegular() {
		release, err := guardSQLiteReset(target, info)
		if err != nil {
			return fmt.Errorf("reset %s: %w", path, err)
		}
		defer release()
		return use(before, info)
	}
	return use(before, nil)
}
