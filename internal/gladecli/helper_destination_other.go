//go:build !windows && !linux && !darwin && !dragonfly && !freebsd && !netbsd && !openbsd && !solaris && !aix

package gladecli

import (
	"os"

	"github.com/charmbracelet/x/term"
)

func sameOpenFileDescription(a, b *os.File) bool { return sharesHelperFileOffset(a, b) }

func sameTerminal(a, b *os.File, left, right os.FileInfo) bool {
	return os.SameFile(left, right) && term.IsTerminal(a.Fd())
}
