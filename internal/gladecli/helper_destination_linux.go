package gladecli

import (
	"os"
	"runtime"

	"golang.org/x/sys/unix"
)

// Duplicated descriptors share the open file description, including its
// current offset. Opening the same regular file twice does not.
func sameOpenFileDescription(a, b *os.File) bool {
	left, errA := a.SyscallConn()
	right, errB := b.SyscallConn()
	if errA != nil || errB != nil {
		return false
	}
	var same, checked bool
	_ = left.Control(func(fd uintptr) {
		_ = right.Control(func(other uintptr) {
			result, err := unix.FcntlInt(fd, unix.F_DUPFD_QUERY, int(other))
			checked = err == nil
			same = result == 1
		})
	})
	return same || !checked && sharesHelperFileOffset(a, b)
}

// TIOCGDEV resolves /dev/tty to the controlling terminal's device number.
// A pseudoterminal master reports its slave's number but writes to the other end.
func sameTerminal(a, b *os.File, _, _ os.FileInfo) bool {
	fdA, fdB := int(a.Fd()), int(b.Fd())
	devA, errA := unix.IoctlGetInt(fdA, unix.TIOCGDEV)
	devB, errB := unix.IoctlGetInt(fdB, unix.TIOCGDEV)
	_, masterA := unix.IoctlGetInt(fdA, unix.TIOCGPTN)
	_, masterB := unix.IoctlGetInt(fdB, unix.TIOCGPTN)
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	return errA == nil && errB == nil && devA == devB && (masterA == nil) == (masterB == nil)
}
