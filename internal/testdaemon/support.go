package testdaemon

import (
	"fmt"
	"runtime"
)

// PersistentServerSupport is nil where a test server can prove that its socket
// and its peer belong to the same user. Windows has no such check yet, so a
// server is refused there before it creates anything. Test runs in the calling
// process, also with --daemon and --watch, need no server.
func PersistentServerSupport() error {
	if discoveryOwnerChecks {
		return nil
	}
	return UnsupportedServerError(runtime.GOOS)
}

// UnsupportedServerError names the commands that need a persistent server.
func UnsupportedServerError(goos string) error {
	system := goos
	if goos == "windows" {
		system = "Windows"
	}
	return fmt.Errorf("the persistent test server (glade test serve, glade test daemon stop and glade test --connect) is not available on %s; glade test runs the tests in its own process, and glade test --daemon --watch keeps one running", system)
}
