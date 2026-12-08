//go:build unix

package compile

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func configureCompilerCancellation(cmd *exec.Cmd) {
	// A Node launcher can start a descendant that inherits the protocol
	// pipes. Cancel the compiler's process group so those pipes also close.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}
