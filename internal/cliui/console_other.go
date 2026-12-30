//go:build !windows

package cliui

import "os"

func ansiReady(*os.File) bool { return true }
