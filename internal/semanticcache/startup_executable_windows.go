package semanticcache

import (
	"os"

	"golang.org/x/sys/windows"
)

// openStartupExecutable opens the running program so that it can still be
// renamed. os.Open does not share deletion, which on Windows also covers a
// rename, and an update moves the running glade.exe aside.
func openStartupExecutable(path string) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(handle), path), nil
}
