package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

// Darwin accounts for Go's address reservations in both RLIMIT_AS and
// RLIMIT_DATA. Subtract the startup heap arenas from the current mapping size
// so only non-heap mappings are exempt from the address-space ceiling.
func limitWorkerMemory() error {
	const (
		procInfoCallPIDInfo = 2
		procPIDTaskInfo     = 4
		heapArenaBytes      = 64 << 20 // Go's 64-bit Darwin heap arena
	)
	// proc_taskinfo begins with pti_virtual_size, followed by five other
	// 64-bit fields and twelve 32-bit fields (sys/proc_info.h).
	var taskInfo [12]uint64
	n, _, errno := syscall.Syscall6(syscall.SYS_PROC_INFO, procInfoCallPIDInfo, uintptr(syscall.Getpid()), procPIDTaskInfo, 0, uintptr(unsafe.Pointer(&taskInfo)), unsafe.Sizeof(taskInfo))
	if errno != 0 {
		return errno
	}
	if n != unsafe.Sizeof(taskInfo) {
		return syscall.EINVAL
	}
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	arenas := (stats.HeapSys + heapArenaBytes - 1) / heapArenaBytes * heapArenaBytes
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_AS, &limit); err != nil {
		return err
	}
	if arenas > workerHeapBytes || arenas > taskInfo[0] {
		return syscall.ENOMEM
	}
	limit.Cur = min(limit.Cur, taskInfo[0]-arenas+workerHeapBytes)
	limit.Max = limit.Cur
	return syscall.Setrlimit(syscall.RLIMIT_AS, &limit)
}
