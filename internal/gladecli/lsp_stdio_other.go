//go:build !linux

package gladecli

import "os"

func reopenLSPPipe(*os.File, os.FileMode) *os.File { return nil }
