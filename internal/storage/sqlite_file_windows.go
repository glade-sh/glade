package storage

import (
	"database/sql"
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// SQLite opens the database without FILE_SHARE_DELETE on Windows.
func holdSQLiteFile(*sql.DB) (func(), error) { return nil, nil }

func guardSQLiteReset(path string, before os.FileInfo) (func(), error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	// Request delete access before clearing anything. The handle also
	// prevents an SQLite connection from opening during cleanup.
	const share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE
	h, err := windows.CreateFile(name, windows.DELETE, share, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return nil, errSQLiteInUse
	}
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(h), path)
	opened, err := f.Stat()
	if err != nil || !os.SameFile(before, opened) {
		f.Close()
		return nil, errors.New("database changed while locking")
	}
	return func() { f.Close() }, nil
}
