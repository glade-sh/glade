package sema

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// semaOnAllProcessors calls visit for 0 to n-1, from one goroutine for each
// processor, and hands on the first panic.
func semaOnAllProcessors(n int, visit func(i int)) {
	workers := min(runtime.GOMAXPROCS(0), n)
	if workers <= 1 {
		for i := range n {
			visit(i)
		}
		return
	}
	var next atomic.Int64
	var group sync.WaitGroup
	var failure atomic.Pointer[semaWorkerPanic]
	for range workers {
		group.Go(func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					failure.CompareAndSwap(nil, semaCapturePanic(recovered))
				}
			}()
			for i := int(next.Add(1)) - 1; i < n && failure.Load() == nil; i = int(next.Add(1)) - 1 {
				visit(i)
			}
		})
	}
	group.Wait()
	if recovered := failure.Load(); recovered != nil {
		panic(recovered)
	}
}
