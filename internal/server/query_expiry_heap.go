package server

import (
	"maps"
	"slices"
	"time"
)

// Entries are immutable. Composite children can share them while keeping
// their own heap order and position index.
type queryExpiry struct {
	locator  string
	deadline time.Time
}

// positions lets terminal-page deletion and completed FIFO eviction remove
// their deadlines immediately, even when the cursor is below the heap root.
type queryExpiryHeap struct {
	entries   []*queryExpiry
	positions map[string]int
}

func (h *queryExpiryHeap) Len() int { return len(h.entries) }
func (h *queryExpiryHeap) Less(i, j int) bool {
	return h.entries[i].deadline.Before(h.entries[j].deadline)
}
func (h *queryExpiryHeap) Swap(i, j int) {
	h.entries[i], h.entries[j] = h.entries[j], h.entries[i]
	h.positions[h.entries[i].locator] = i
	h.positions[h.entries[j].locator] = j
}

func (h *queryExpiryHeap) Push(value any) {
	entry := value.(*queryExpiry)
	if h.positions == nil {
		h.positions = make(map[string]int)
	}
	h.positions[entry.locator] = len(h.entries)
	h.entries = append(h.entries, entry)
}

func (h *queryExpiryHeap) Pop() any {
	i := len(h.entries) - 1
	entry := h.entries[i]
	delete(h.positions, entry.locator)
	h.entries[i] = nil
	h.entries = h.entries[:i]
	return entry
}

func (h *queryExpiryHeap) clone() queryExpiryHeap {
	return queryExpiryHeap{entries: slices.Clone(h.entries), positions: maps.Clone(h.positions)}
}
