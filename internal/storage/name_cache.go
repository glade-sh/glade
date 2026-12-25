package storage

import (
	"maps"
	"sync"
	"sync/atomic"
)

// verifyNameCaches computes every kept answer about a name again when it is
// read. The tests of this package turn it on.
var verifyNameCaches bool

// nameCache keeps answers about names for every test of a run, safe for
// parallel workers. An answer must follow from its key alone: nothing removes
// one. Nearly every lookup reads an immutable map, without a lock and without
// boxing its key. A lookup that misses that map takes the lock, and when such
// lookups have cost as much as a copy, the map is copied again.
type nameCache[K comparable, V any] struct {
	read atomic.Pointer[map[K]V]

	mu    sync.Mutex
	kept  map[K]V
	seed  map[K]V // answers known from the start, in every published map
	count int     // len(kept)
	slow  int     // lookups answered from kept since the last publication
}

func (c *nameCache[K, V]) load(key K) (V, bool) {
	if read := c.read.Load(); read != nil {
		if value, ok := (*read)[key]; ok {
			return value, true
		}
	}
	return c.loadKept(key)
}

func (c *nameCache[K, V]) loadKept(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.kept[key]
	if ok {
		// A copy of n entries costs about as much as n/8 locked lookups.
		if c.slow++; c.slow*8 >= len(c.seed)+len(c.kept) {
			c.publishLocked()
		}
	}
	return value, ok
}

// store keeps an answer while fewer than limit are kept, and tells whether it
// is kept. The key must not share memory with a larger string.
func (c *nameCache[K, V]) store(key K, value V, limit int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.kept[key]; ok {
		return true
	}
	if c.count >= limit {
		return false
	}
	if c.kept == nil {
		c.kept = make(map[K]V)
	}
	c.kept[key] = value
	c.count++
	return true
}

func (c *nameCache[K, V]) publishLocked() {
	out := make(map[K]V, len(c.seed)+len(c.kept))
	maps.Copy(out, c.kept)
	maps.Copy(out, c.seed)
	c.read.Store(&out)
	c.slow = 0
}

// clear forgets the kept answers; the seed stays.
func (c *nameCache[K, V]) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.kept, c.count, c.slow = nil, 0, 0
	c.publishLocked()
}

// setSeed adds answers that are known from the start.
func (c *nameCache[K, V]) setSeed(seed map[K]V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seed = seed
	c.publishLocked()
}
