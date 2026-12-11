package gladecli

import (
	"os"
	"runtime"

	"github.com/charmbracelet/x/term"
	"golang.org/x/sys/windows"
)

var compareHelperHandles = windows.NewLazySystemDLL("kernelbase.dll").NewProc("CompareObjectHandles")

func sameOpenFileDescription(a, b *os.File) bool {
	if compareHelperHandles.Find() != nil {
		return sharesHelperFileOffset(a, b)
	}
	result, _, _ := compareHelperHandles.Call(a.Fd(), b.Fd())
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	return result != 0
}

func sameTerminal(a, b *os.File, left, right os.FileInfo) bool {
	if !term.IsTerminal(a.Fd()) || !term.IsTerminal(b.Fd()) {
		return false
	}
	if compareHelperHandles.Find() == nil {
		return os.SameFile(left, right) || sameOpenFileDescription(a, b)
	}
	// Both handles refer to a console attached to this process.
	return true
}
