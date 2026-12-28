//go:build unix

package storage

import (
	"database/sql"
	"errors"
	"os"
	"sync"

	"golang.org/x/sys/unix"
)

// SQLite drops its transaction locks between requests. Keep a shared lock on
// the database itself so all names and mounts of the file see the same lock.
func holdSQLiteFile(db *sql.DB) (func(), error) {
	var seq int
	var schema, path string
	if err := db.QueryRow("pragma database_list").Scan(&seq, &schema, &path); err != nil || path == "" {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	return lockSQLiteFile(path, info, false)
}

type sqliteFileLock struct {
	file      *os.File
	info      os.FileInfo
	exclusive bool
	users     int
}

// Closing any descriptor drops the process's POSIX locks on that inode.
// Share one descriptor until the last local SQLite connection closes.
var sqliteLocks = struct {
	sync.Mutex
	files map[*sqliteFileLock]struct{}
}{files: make(map[*sqliteFileLock]struct{})}

func (l *sqliteFileLock) release() {
	sqliteLocks.Lock()
	defer sqliteLocks.Unlock()
	l.users--
	if l.users == 0 {
		delete(sqliteLocks.files, l)
		l.file.Close()
	}
}

func lockSQLiteFile(path string, info os.FileInfo, exclusive bool) (func(), error) {
	sqliteLocks.Lock()
	defer sqliteLocks.Unlock()
	for lock := range sqliteLocks.files {
		if os.SameFile(info, lock.info) {
			if exclusive || lock.exclusive {
				return nil, errSQLiteInUse
			}
			lock.users++
			return sync.OnceFunc(lock.release), nil
		}
	}

	flags := os.O_RDONLY
	if exclusive {
		flags = os.O_RDWR
	}
	f, err := os.OpenFile(path, flags|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if exclusive && (errors.Is(err, unix.EACCES) || errors.Is(err, unix.EROFS)) {
		// Removing a closed file requires write access to its directory.
		flags = os.O_RDONLY
		f, err = os.OpenFile(path, flags|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	}
	if err != nil {
		return nil, err
	}
	if err := lockSQLiteDescriptor(f, exclusive, flags == os.O_RDWR); err != nil {
		f.Close()
		if errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EACCES) {
			return nil, errSQLiteInUse
		}
		return nil, err
	}
	opened, err := f.Stat()
	now, statErr := os.Lstat(path)
	if err != nil || statErr != nil || !os.SameFile(info, opened) || !os.SameFile(opened, now) {
		f.Close()
		return nil, errors.New("database changed while locking")
	}
	lock := &sqliteFileLock{file: f, info: info, exclusive: exclusive, users: 1}
	sqliteLocks.files[lock] = struct{}{}
	return sync.OnceFunc(lock.release), nil
}

func guardSQLiteReset(path string, before os.FileInfo) (func(), error) {
	return lockSQLiteFile(path, before, true)
}
