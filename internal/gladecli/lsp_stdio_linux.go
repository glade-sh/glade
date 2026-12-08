package gladecli

import (
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// Opening the descriptor through procfs gives the pipe its own open file
// description. A dup would share O_NONBLOCK with the process that passed it in.
func reopenLSPPipe(file *os.File, mode os.FileMode) *os.File {
	if mode&os.ModeNamedPipe == 0 {
		return nil
	}
	raw, err := file.SyscallConn()
	if err != nil {
		return nil
	}
	var pipe *os.File
	if err := raw.Control(func(fd uintptr) {
		flags, err := unix.FcntlInt(fd, unix.F_GETFL, 0)
		if err == nil {
			pipe, _ = os.OpenFile(fmt.Sprintf("/proc/self/fd/%d", fd), flags&unix.O_ACCMODE|unix.O_NONBLOCK, 0)
		}
	}); err != nil || pipe == nil {
		return nil
	}
	if err := pipe.SetDeadline(time.Time{}); err != nil {
		_ = pipe.Close()
		return nil
	}
	return pipe
}
