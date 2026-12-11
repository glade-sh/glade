//go:build !unix && !windows

package redact

import "os"

func redirectNativeStderr(*os.File) error { return os.ErrInvalid }
