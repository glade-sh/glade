//go:build windows

package scripts

import "os"

// The wrapper tests need bash and Unix signals. This only lets the package
// compile for Windows.
func processAlive(pid int) bool {
	_, err := os.FindProcess(pid)
	return err == nil
}
