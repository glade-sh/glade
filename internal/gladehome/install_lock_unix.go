//go:build unix

package gladehome

import (
	"os"
	"syscall"
)

const installLockNoFollow = syscall.O_NOFOLLOW

func installLockLinkCount(file *os.File) (uint64, error) {
	info, err := file.Stat()
	if err != nil {
		return 0, err
	}
	return uint64(info.Sys().(*syscall.Stat_t).Nlink), nil
}

func lockInstallFile(file *os.File, exclusive bool) error {
	lock := syscall.Flock_t{Type: syscall.F_RDLCK}
	if exclusive {
		lock.Type = syscall.F_WRLCK
	}
	for {
		err := syscall.FcntlFlock(file.Fd(), syscall.F_SETLKW, &lock)
		if err != syscall.EINTR {
			return err
		}
	}
}

func tryLockInstallFile(file *os.File, exclusive bool) error {
	lock := syscall.Flock_t{Type: syscall.F_RDLCK}
	if exclusive {
		lock.Type = syscall.F_WRLCK
	}
	return syscall.FcntlFlock(file.Fd(), syscall.F_SETLK, &lock)
}

func isInstallLockBusy(err error) bool {
	return err == syscall.EAGAIN || err == syscall.EACCES || err == syscall.EINTR
}
