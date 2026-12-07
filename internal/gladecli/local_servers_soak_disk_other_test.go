//go:build !darwin && !linux

package gladecli

import "testing"

func soakShutdownWaitingForDisk(t *testing.T) {
	t.Skip("blocking FIFO fixture requires Darwin or Linux")
}
