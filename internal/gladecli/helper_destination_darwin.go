package gladecli

import (
	"os"
	"syscall"

	"github.com/charmbracelet/x/term"
	"golang.org/x/sys/unix"
)

func sameOpenFileDescription(a, b *os.File) bool { return sharesHelperFileOffset(a, b) }

func sameTerminal(a, b *os.File, left, right os.FileInfo) bool {
	if !term.IsTerminal(a.Fd()) || !term.IsTerminal(b.Fd()) {
		return false
	}
	if os.SameFile(left, right) {
		return true
	}
	// /dev/tty refers to the session's controlling terminal. Its own device
	// number differs from that of the underlying tty.
	x, y := left.Sys().(*syscall.Stat_t).Rdev, right.Sys().(*syscall.Stat_t).Rdev
	var alias unix.Stat_t
	if unix.Stat("/dev/tty", &alias) != nil || (x != alias.Rdev && y != alias.Rdev) {
		return false
	}
	process, err := unix.SysctlKinfoProc("kern.proc.pid", os.Getpid())
	return err == nil && ((x == alias.Rdev && y == process.Eproc.Tdev) || (y == alias.Rdev && x == process.Eproc.Tdev))
}
