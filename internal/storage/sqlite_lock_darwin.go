package storage

import (
	"os"

	"golang.org/x/sys/unix"
)

func lockSQLiteDescriptor(f *os.File, exclusive, _ bool) error {
	// Darwin checks flock and record locks together. One exclusive flock
	// excludes both idle Glade stores and SQLite's transaction locks.
	if exclusive {
		return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	}
	// Keep only byte zero locked, outside SQLite's locking range.
	const ofdSetLK = 90 // F_OFD_SETLK in sys/fcntl.h
	return unix.FcntlFlock(f.Fd(), ofdSetLK, &unix.Flock_t{Type: unix.F_RDLCK, Len: 1})
}
