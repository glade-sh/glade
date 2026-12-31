//go:build !windows

package semanticcache

import "os"

func openStartupExecutable(path string) (*os.File, error) { return os.Open(path) }
