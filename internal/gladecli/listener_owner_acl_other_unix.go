//go:build linux || (darwin && !cgo)

package gladecli

import (
	"errors"
	"runtime"
)

func validateListenerDirectoryACL(string, bool) error {
	if runtime.GOOS == "darwin" {
		return errors.New("listener credentials require macOS ACL checks from a CGO-enabled build")
	}
	// On Linux, the mode's group bits reflect the POSIX ACL mask and
	// therefore bound permissions granted by ACL entries.
	return nil
}
