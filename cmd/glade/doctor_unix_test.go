//go:build darwin || linux

package main

import (
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestDoctorOutsideProjectDoesNotScanSources(t *testing.T) {
	root := t.TempDir()
	// Reading this as Apex source would block until a writer opened the FIFO.
	if err := unix.Mkfifo(filepath.Join(root, "Unread.cls"), 0o600); err != nil {
		t.Fatal(err)
	}
	checkDoctorOutsideProject(t, root)
}
