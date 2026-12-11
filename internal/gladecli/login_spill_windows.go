package gladecli

import (
	"crypto/rand"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func openLoginSpill() (*os.File, error) {
	name := filepath.Join(os.TempDir(), "glade-login-"+rand.Text())
	return os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL|windows.FILE_FLAG_DELETE_ON_CLOSE, 0600)
}

// Both independent handles share delete access. The kernel removes the spool
// when the last handle closes, including on termination.
func openHelperFilePair() (*os.File, *os.File, error) {
	name := filepath.Join(os.TempDir(), "glade-login-"+rand.Text())
	path, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, nil, err
	}
	open := func(creation uint32) (*os.File, error) {
		handle, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE|windows.DELETE,
			windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
			creation, windows.FILE_ATTRIBUTE_TEMPORARY|windows.FILE_FLAG_DELETE_ON_CLOSE, 0)
		if err != nil {
			return nil, err
		}
		return os.NewFile(uintptr(handle), name), nil
	}
	a, err := open(windows.CREATE_NEW)
	if err != nil {
		return nil, nil, err
	}
	b, err := open(windows.OPEN_EXISTING)
	if err != nil {
		a.Close()
		return nil, nil, err
	}
	return a, b, nil
}
