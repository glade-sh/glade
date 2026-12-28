//go:build unix && !darwin

package storage

import (
	"os"

	"golang.org/x/sys/unix"
)

func lockSQLiteDescriptor(f *os.File, exclusive, writable bool) error {
	if !exclusive {
		return lockSQLiteReader(f)
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return err
	}
	// A read-only descriptor can only query record locks. The exclusive
	// flock keeps new stores out while we check readers and transactions.
	cmd := unix.F_SETLK
	if !writable {
		cmd = unix.F_GETLK
	}
	all := unix.Flock_t{Type: unix.F_WRLCK}
	if err := unix.FcntlFlock(f.Fd(), cmd, &all); err != nil {
		return err
	}
	if !writable && all.Type != unix.F_UNLCK {
		return errSQLiteInUse
	}
	return nil
}
