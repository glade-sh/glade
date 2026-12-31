package playground

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

type scratchEntry struct {
	root *os.Root
	name string
	info os.FileInfo
}

type scratchReset struct {
	entries  []scratchEntry
	database *scratchEntry
	parents  []scratchEntry
}

// ClearScratch clears a managed workspace and, at startup, the cache and
// database. Check both trees before removing anything, even with --no-db.
func ClearScratch(data, workspace *os.Root, db string) error {
	return clearScratch(data, workspace, db, false)
}

// checkScratch reports what would keep ClearScratch from clearing workspace.
func checkScratch(workspace *os.Root) error {
	return clearScratch(nil, workspace, "", true)
}

func clearScratch(data, workspace *os.Root, db string, checkOnly bool) error {
	var reset scratchReset
	var database, parent os.FileInfo
	if db != "" {
		var err error
		database, err = os.Lstat(db)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if database != nil {
			parent, err = os.Stat(filepath.Dir(db))
			if err != nil {
				return err
			}
		}
	}
	var walk func(*os.Root, string, os.FileInfo, []fs.DirEntry) error
	walk = func(root *os.Root, name string, dir os.FileInfo, siblings []fs.DirEntry) error {
		info, err := root.Lstat(name)
		if err != nil {
			return err
		}
		e := scratchEntry{root, name, info}
		if e.isDatabase(db, database, parent, dir, siblings) {
			reset.database = &e
			return nil
		}
		if info.IsDir() {
			before := reset.database
			entries, err := fs.ReadDir(root.FS(), filepath.ToSlash(name))
			if err != nil {
				return err
			}
			for _, entry := range entries {
				if err := walk(root, filepath.Join(name, entry.Name()), info, entries); err != nil {
					return err
				}
			}
			if name == "." {
				return nil
			}
			if reset.database != before {
				reset.parents = append(reset.parents, e)
				return nil
			}
		}
		if err := e.check(false, nil); err != nil {
			return err
		}
		reset.entries = append(reset.entries, e)
		return nil
	}
	if workspace != nil {
		if err := walk(workspace, ".", nil, nil); err != nil {
			return err
		}
	}
	if data != nil {
		if _, err := data.Lstat("cache"); err == nil {
			if err := walk(data, "cache", nil, nil); err != nil {
				return err
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if checkOnly {
		return nil
	}
	clear := func(locked os.FileInfo) error {
		if database != nil {
			now, err := os.Lstat(db)
			if err != nil || !os.SameFile(database, now) {
				return errors.New("database changed during reset")
			}
		}
		for _, e := range reset.entries {
			if err := e.check(true, locked); err != nil {
				return err
			}
		}
		return nil
	}
	if len(reset.parents) == 0 {
		return storage.RemoveClosedSQLite(db, clear)
	}
	return storage.WithClosedSQLite(db, func(before, locked os.FileInfo) error {
		if !os.SameFile(before, reset.database.info) {
			return errors.New("database changed during reset")
		}
		if err := clear(locked); err != nil {
			return err
		}
		return reset.removeNested()
	})
}

func (e scratchEntry) isDatabase(db string, database, parent, dir os.FileInfo, siblings []fs.DirEntry) bool {
	if database == nil || !os.SameFile(database, e.info) || !os.SameFile(parent, dir) {
		return false
	}
	want, name := filepath.Base(db), filepath.Base(e.name)
	if name == want {
		return true
	}
	if !strings.EqualFold(name, want) {
		return false
	}
	// Two hard links may differ only in case. Prefer the exact entry.
	for _, sibling := range siblings {
		if sibling.Name() == want {
			return false
		}
	}
	return true
}

// Lock one regular file at a time so large projects do not exhaust the
// descriptor limit. Reacquire the lock and verify the entry at removal.
func (e scratchEntry) check(remove bool, locked os.FileInfo) error {
	check := func(now os.FileInfo) error {
		if !os.SameFile(e.info, now) {
			return fmt.Errorf("playground file changed during reset: %s", e.name)
		}
		if remove {
			return e.root.Remove(e.name)
		}
		return nil
	}
	if e.info.Mode().IsRegular() && !os.SameFile(e.info, locked) {
		return storage.WithClosedSQLite(filepath.Join(e.root.Name(), e.name), func(now, _ os.FileInfo) error {
			return check(now)
		})
	}
	now, err := e.root.Lstat(e.name)
	if err != nil {
		return err
	}
	return check(now)
}

// Move the database out of the directories being removed. If a parent
// cannot be removed, put it back before releasing the database lock.
func (r *scratchReset) removeNested() error {
	db := r.database
	if err := db.unchanged(); err != nil {
		return err
	}
	stage := ".glade-reset-" + rand.Text()
	if err := db.root.Rename(db.name, stage); err != nil {
		return err
	}
	restore := func(cause error) error {
		err := db.root.MkdirAll(filepath.Dir(db.name), 0700)
		if err == nil {
			// Never replace a new file created at the original path.
			err = db.root.Link(stage, db.name)
		}
		if err != nil {
			return errors.Join(cause, fmt.Errorf("database kept at %s: %w", filepath.Join(db.root.Name(), stage), err))
		}
		return errors.Join(cause, db.root.Remove(stage))
	}
	for _, parent := range r.parents {
		if err := parent.check(true, nil); err != nil {
			return restore(err)
		}
	}
	saved := scratchEntry{db.root, stage, db.info}
	if err := saved.unchanged(); err != nil {
		return restore(err)
	}
	if err := db.root.Remove(stage); err != nil {
		return restore(err)
	}
	return nil
}

func (e scratchEntry) unchanged() error {
	info, err := e.root.Lstat(e.name)
	if err != nil {
		return err
	}
	if !os.SameFile(e.info, info) {
		return errors.New("database changed during reset")
	}
	return nil
}
