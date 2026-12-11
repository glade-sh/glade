package main

import "syscall"

func limitWorkerMemory() error {
	// Linux charges writable private anonymous mappings (including the Go
	// heap) to RLIMIT_DATA. Leave its large uncommitted reservations alone.
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_DATA, &limit); err != nil {
		return err
	}
	limit.Cur = min(limit.Cur, workerHeapBytes)
	limit.Max = limit.Cur
	return syscall.Setrlimit(syscall.RLIMIT_DATA, &limit)
}
