package vm

import "os"

// HeapChecksPricedForTest reports how many strict heap checks this machine
// priced from its cached check.
func (vm *VM) HeapChecksPricedForTest() int { return vm.heapCheck.priced }

// HeapChecksWalkedForTest reports how many strict heap checks walked the heap.
func (vm *VM) HeapChecksWalkedForTest() int { return vm.heapCheck.walked }

// HeapMeasuredForTest reports how many times this machine visited everything
// its frame could reach to price the heap.
func (vm *VM) HeapMeasuredForTest() int { return vm.heapCheck.measured }

// HeapComparedForTest reports how many exact figures this machine offered for
// a comparison with a full walk.
func (vm *VM) HeapComparedForTest() int { return vm.heapVerified }

// SetHeapStatementPlansOffForTest makes every strict heap check walk in full
// until the returned restore runs.
func SetHeapStatementPlansOffForTest(off bool) (restore func()) {
	previous := heapStatementPlansOff
	heapStatementPlansOff = off
	return func() { heapStatementPlansOff = previous }
}

// SampleHeapVerificationForTest retains full walks through the initial
// verification budget and periodically checks the rest of a long scaling run.
func SampleHeapVerificationForTest() (restore func()) {
	previous := heapVerifySampled
	heapVerifySampled = os.Getenv("GLADE_VM_HEAP_VERIFY_ALL") != "1"
	return func() { heapVerifySampled = previous }
}
