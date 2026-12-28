//go:build unix && !linux && !darwin

package storage

import (
	"os"

	"golang.org/x/sys/unix"
)

func lockSQLiteReader(f *os.File) error {
	return unix.Flock(int(f.Fd()), unix.LOCK_SH|unix.LOCK_NB)
}
