//go:build darwin || linux

package main

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
)

func TestWorkerRejectsMappingBeyondHeapLimit(t *testing.T) {
	if os.Getenv("GLADE_TEST_WORKER_LIMIT") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWorkerRejectsMappingBeyondHeapLimit$")
		cmd.Env = append(os.Environ(), "GLADE_TEST_WORKER_LIMIT=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("memory limit: %v\n%s", err, output)
		}
		return
	}
	if err := limitWorkerMemory(); err != nil {
		t.Fatal(err)
	}
	mapping, err := syscall.Mmap(-1, 0, workerHeapBytes+1, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err == nil {
		syscall.Munmap(mapping)
		t.Fatal("kernel accepted a private mapping larger than the worker heap limit")
	}
	if !errors.Is(err, syscall.ENOMEM) {
		t.Fatal(err)
	}
}
