package storage

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// Serialize with read-only reset only while taking the lifetime lock.
// Byte zero does not overlap SQLite's own transaction locks.
func lockSQLiteReader(f *os.File) error {
	if err := unix.Flock(int(f.Fd()), unix.LOCK_SH|unix.LOCK_NB); err != nil {
		return err
	}
	if err := unix.FcntlFlock(f.Fd(), unix.F_OFD_SETLK, &unix.Flock_t{Type: unix.F_RDLCK, Len: 1}); err != nil {
		// Older kernels can keep the shared flock instead.
		if errors.Is(err, unix.EINVAL) || errors.Is(err, unix.ENOTSUP) {
			return nil
		}
		return err
	}
	return unix.Flock(int(f.Fd()), unix.LOCK_UN)
}
