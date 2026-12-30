package cliui

import (
	"os"

	"golang.org/x/sys/windows"
)

func ansiReady(file *os.File) bool {
	handle := windows.Handle(file.Fd())
	return virtualTerminal(func() (uint32, error) {
		var mode uint32
		err := windows.GetConsoleMode(handle, &mode)
		return mode, err
	}, func(mode uint32) error {
		return windows.SetConsoleMode(handle, mode)
	})
}
