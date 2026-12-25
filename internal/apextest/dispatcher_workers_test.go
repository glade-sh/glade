package apextest

import "testing"

func TestIdleWorkersStayWithinCapacity(t *testing.T) {
	d := newClassDispatcher([]string{"A", "B", "C"}, nil, nil)
	d.next()
	d.next()
	if d.takeIdleWorker(4) {
		t.Fatal("took a worker while a class waits for one")
	}
	changed := d.workerChange()
	d.next()
	select {
	case <-changed:
	default:
		t.Fatal("the empty queue was not announced")
	}
	if !d.takeIdleWorker(4) || d.takeIdleWorker(4) {
		t.Fatal("three classes and one more worker fill a capacity of four")
	}
	changed = d.workerChange()
	d.recordObserved("A", 1)
	select {
	case <-changed:
	default:
		t.Fatal("a finished class was not announced")
	}
	if !d.takeIdleWorker(4) || d.takeIdleWorker(4) {
		t.Fatal("the worker of the finished class was not free exactly once")
	}
	d.releaseWorker()
	if !d.takeIdleWorker(4) {
		t.Fatal("a released worker was not free")
	}
}

// Two classes run and the queue is empty. The one that is ready first borrows
// what is free; the other, late from its setup, may not add its share on top.
func TestWorkersOfALateClassStayWithinCapacity(t *testing.T) {
	const capacity = 8
	d := newClassDispatcher([]string{"Late", "Ready"}, nil, nil)
	d.next()
	d.next()
	for range capacity/2 - 1 {
		if !d.takeWorker(capacity) {
			t.Fatal("the ready class did not get its share")
		}
	}
	borrowed := 0
	for d.takeIdleWorker(capacity) {
		borrowed++
	}
	if borrowed != 3 || d.workers != capacity {
		t.Fatalf("borrowed %d workers, %d at work", borrowed, d.workers)
	}
	if d.takeWorker(capacity) {
		t.Fatal("the late class started a worker beyond the capacity")
	}
	d.releaseWorker()
	if !d.takeWorker(capacity) || d.takeWorker(capacity) {
		t.Fatal("a released worker was not free exactly once")
	}
}
