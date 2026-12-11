//go:build unix

package redact

import (
	"os"

	"golang.org/x/sys/unix"
)

func redirectNativeStderr(writer *os.File) error {
	return unix.Dup2(int(writer.Fd()), 2)
}
