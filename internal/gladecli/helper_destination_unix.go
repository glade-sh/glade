//go:build dragonfly || freebsd || netbsd || openbsd || solaris || aix

package gladecli

import (
	"os"

	"golang.org/x/sys/unix"
)

func sameOpenFileDescription(a, b *os.File) bool { return sharesHelperFileOffset(a, b) }

func sameTerminal(a, b *os.File, left, right os.FileInfo) bool {
	if os.SameFile(left, right) {
		return true
	}
	// /dev/tty and the controlling terminal have different device numbers.
	// A foreground process group belongs to exactly one terminal session.
	p, e := unix.IoctlGetInt(int(a.Fd()), unix.TIOCGPGRP)
	q, f := unix.IoctlGetInt(int(b.Fd()), unix.TIOCGPGRP)
	return e == nil && f == nil && p > 0 && p == q
}
