package redact

import (
	"os"

	"golang.org/x/sys/windows"
)

func redirectNativeStderr(writer *os.File) error {
	process := windows.CurrentProcess()
	var handle windows.Handle
	if err := windows.DuplicateHandle(process, windows.Handle(writer.Fd()), process, &handle, 0, false, windows.DUPLICATE_SAME_ACCESS); err != nil {
		return err
	}
	if err := windows.SetStdHandle(windows.STD_ERROR_HANDLE, handle); err != nil {
		windows.CloseHandle(handle)
		return err
	}
	return nil
}
