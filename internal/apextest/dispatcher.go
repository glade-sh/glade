package apextest

import (
	"container/heap"
	"os"
	"sort"
	"sync"

	"github.com/glade-sh/glade/internal/typesys"
)

// classDispatcher orders test classes by an evolving cost score so that
// expensive classes are dispatched first and inexpensive ones flow into the
// long tail. The dispatcher is strictly in-memory; nothing is written to
// disk and no project-specific information leaves the process.
//
// Initial scores come from a generic, history-free signal — currently the
// class source file size (testCaseCostHint). As each class completes, the
// observed duration replaces its score so that subsequent retrieval order
// for the remaining queue reflects the actual cost we just measured.
//
// classDispatcher is concurrency-safe. Callers should:
//  1. push all classNames with their cost hints,
//  2. call next() from each worker goroutine,
//  3. call recordObserved(class, durationMS) when the class finishes.
type classDispatcher struct {
	mu        sync.Mutex
	cond      *sync.Cond
	heap      classScoreHeap
	closed    bool
	remaining int
	// workers counts the method workers of all running classes, one of them for
	// each class. changed is closed when one of them stops or the queue empties.
	workers int
	changed chan struct{}
}

func newClassDispatcher(classOrder []string, costHints, durationHints map[string]int64) *classDispatcher {
	d := &classDispatcher{}
	d.cond = sync.NewCond(&d.mu)
	d.heap = make(classScoreHeap, 0, len(classOrder))
	for i, name := range classOrder {
		score := int64(0)
		if v, ok := durationHints[name]; ok && v > 0 {
			score = v
		} else if v, ok := costHints[name]; ok && v > 0 {
			score = v
		}
		d.heap = append(d.heap, &classScore{
			name:  name,
			score: score,
			seq:   i, // stable tiebreak preserves discovery order
		})
	}
	heap.Init(&d.heap)
	d.remaining = len(d.heap)
	return d
}

type classScheduleInput struct {
	ClassName  string
	Methods    int
	DurationMS int64
}

func classScheduleInputs(classOrder []string, classIndexes map[string][]int, classDurationMS map[string]int64) []classScheduleInput {
	if len(classOrder) == 0 || len(classDurationMS) == 0 {
		return nil
	}
	out := make([]classScheduleInput, 0, len(classOrder))
	for _, className := range classOrder {
		durationMS := classDurationMS[className]
		if durationMS <= 0 {
			continue
		}
		out = append(out, classScheduleInput{
			ClassName:  className,
			Methods:    len(classIndexes[className]),
			DurationMS: durationMS,
		})
	}
	return out
}

func adaptiveClassMethodBudget(totalParallelism int, classes []classScheduleInput) map[string]int {
	out := map[string]int{}
	if totalParallelism <= 1 || len(classes) == 0 {
		return out
	}
	sort.SliceStable(classes, func(i, j int) bool {
		return classes[i].DurationMS > classes[j].DurationMS
	})
	top := classes[0]
	if top.Methods <= 1 || top.DurationMS <= 0 {
		return out
	}
	var rest int64
	for _, item := range classes[1:] {
		rest += item.DurationMS
	}
	if rest == 0 || top.DurationMS < rest/2 {
		return out
	}
	reserve := totalParallelism / 2
	if reserve < 2 {
		reserve = 2
	}
	if reserve > top.Methods {
		reserve = top.Methods
	}
	out[top.ClassName] = reserve
	return out
}

// next blocks until a class is available, or returns ("", false) when the
// queue is drained.
func (d *classDispatcher) next() (string, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for d.heap.Len() == 0 && !d.closed {
		d.cond.Wait()
	}
	if d.heap.Len() == 0 {
		return "", false
	}
	top := heap.Pop(&d.heap).(*classScore)
	d.workers++
	if d.heap.Len() == 0 {
		d.notifyLocked()
	}
	return top.name, true
}

// takeWorker lets a class start one more method worker of its own share when
// fewer than capacity are at work. Another class may have taken that share
// while this one was in its setup.
func (d *classDispatcher) takeWorker(capacity int) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.workers >= capacity {
		return false
	}
	d.workers++
	return true
}

// takeIdleWorker lets a running class start one more method worker when fewer
// than capacity are at work and no class is waiting for one.
func (d *classDispatcher) takeIdleWorker(capacity int) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.heap.Len() != 0 || d.workers >= capacity {
		return false
	}
	d.workers++
	return true
}

func (d *classDispatcher) releaseWorker() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.workers--
	d.notifyLocked()
}

// workerChange returns a channel that closes when takeIdleWorker may answer
// differently. Get it before asking.
func (d *classDispatcher) workerChange() <-chan struct{} {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.changed == nil {
		d.changed = make(chan struct{})
	}
	return d.changed
}

func (d *classDispatcher) notifyLocked() {
	if d.changed != nil {
		close(d.changed)
		d.changed = nil
	}
}

// recordObserved is informational; the class has already been dispatched.
// We use it only to mark progress; remaining items keep their initial
// cost-hint score. If the dispatcher is ever extended to re-queue retries,
// this signal can drive a fresh heap.Init.
func (d *classDispatcher) recordObserved(name string, durationMS int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.remaining--
	d.workers--
	d.notifyLocked()
	if d.remaining <= 0 {
		d.closed = true
		d.cond.Broadcast()
	}
}

// unfinishedClassCount returns classes still queued or running.
func (d *classDispatcher) unfinishedClassCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.remaining
}

// close wakes any waiting workers so they observe an empty queue and exit.
func (d *classDispatcher) close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true
	d.cond.Broadcast()
}

type classScore struct {
	name  string
	score int64
	seq   int
}

type classScoreHeap []*classScore

func (h classScoreHeap) Len() int { return len(h) }
func (h classScoreHeap) Less(i, j int) bool {
	if h[i].score != h[j].score {
		return h[i].score > h[j].score // largest cost first
	}
	return h[i].seq < h[j].seq // stable
}
func (h classScoreHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *classScoreHeap) Push(x any) { *h = append(*h, x.(*classScore)) }
func (h *classScoreHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// testCaseCostHintForType returns the coarse cost signal for a test class
// without rereading the file when the parsed declaration extent is known.
// The top-level declaration spans essentially the whole source file, so its
// end offset carries the same size signal as the on-disk length with no
// syscall per discovered test method.
func testCaseCostHintForType(typ typesys.TypeSymbol) int64 {
	if end := int64(typ.Range.End.Offset); end > 0 && typ.HasSourceSnapshot() {
		return end
	}
	return testCaseCostHint(typ.File)
}

// testCaseCostHint returns a coarse, history-free cost signal for a test
// class derived from the source file size on disk. Larger files tend to
// have more methods and more dependencies; this gives the dispatcher a
// usable starting score before any test has run. The signal is project
// agnostic — no learned data, no per-project file, no profile-driven hints.
func testCaseCostHint(file string) int64 {
	if file == "" {
		return 0
	}
	info, err := os.Stat(file)
	if err != nil {
		return 0
	}
	return info.Size()
}
