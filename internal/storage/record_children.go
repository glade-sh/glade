package storage

import (
	"iter"
	"maps"
)

// ChildIndex belongs to one records map. Shared snapshots can build indexes
// concurrently. As with Records, a writer must first detach a shared table.
type ChildIndex struct {
	field    string
	next     *ChildIndex
	parents  map[ID]ID
	children map[ID]map[ID]struct{}
}

// LiveChildren returns nil for an untracked table and for one without a map. Reacquire the index
// after a write outside the caller's own sequence of puts and deletes.
func (o ObjectState) LiveChildren(field string) *ChildIndex {
	table := tableOf(o.recordsClock)
	if table == nil || o.Records == nil {
		return nil
	}
	indexes := &o.metadata().indexes
	table.version.Or(hasChildIndexes)
retry:
	for {
		head := indexes.Load()
		for index := head; index != nil; index = index.next {
			if index.field != field {
				continue
			}
			if index.matches(&o) {
				return index
			}
			// Readers can share a snapshot. Replace stale membership atomically.
			indexes.CompareAndSwap(head, head.without(index))
			continue retry
		}
		index := &ChildIndex{field: field, next: head, parents: make(map[ID]ID), children: make(map[ID]map[ID]struct{})}
		for id, row := range o.Records {
			index.put(id, &row)
		}
		if indexes.CompareAndSwap(head, index) {
			return index
		}
	}
}

// The other fields stay: a save may hold one of them. A copy shares its maps,
// so later writes still reach the held index.
func (index *ChildIndex) without(stale *ChildIndex) (rest *ChildIndex) {
	for ; index != nil; index = index.next {
		if index != stale {
			kept := *index
			kept.next, rest = rest, &kept
		}
	}
	return rest
}

// IDs yields the stored keys of live children, accepting either parent ID spelling.
func (index *ChildIndex) IDs(parent ID) iter.Seq[ID] {
	return maps.Keys(index.children[IDIdentityKey(parent)])
}

// Another table can share a field map without sharing the write clock.
// Check both directions, including rows newly linked to a parent.
func (index *ChildIndex) matches(o *ObjectState) bool {
	count := 0
	for id, row := range o.Records {
		parent := index.parent(&row)
		if index.parents[id] != parent {
			return false
		}
		if parent != "" {
			count++
		}
	}
	return count == len(index.parents)
}

func (index *ChildIndex) parent(row *Record) ID {
	if row != nil && !row.System.IsDeleted {
		value := row.Fields[index.field]
		switch value.Kind {
		case ValueID:
			return IDIdentityKey(value.ID)
		case ValueString:
			return IDIdentityKey(ID(value.String))
		}
	}
	return ""
}

func (index *ChildIndex) put(id ID, row *Record) {
	parent := index.parent(row)
	// The caller may already have edited the previous record's field map.
	old := index.parents[id]
	if old == parent {
		return
	}
	if old != "" {
		delete(index.parents, id)
		delete(index.children[old], id)
		if len(index.children[old]) == 0 {
			delete(index.children, old)
		}
	}
	if parent != "" {
		index.parents[id] = parent
		if index.children[parent] == nil {
			index.children[parent] = make(map[ID]struct{})
		}
		index.children[parent][id] = struct{}{}
	}
}

func (o *ObjectState) noteRecordWrite(id ID, row *Record) {
	if table := tableOf(o.recordsClock); table != nil && table.version.Add(1)&hasChildIndexes != 0 {
		for index := o.metadata().indexes.Load(); index != nil; index = index.next {
			index.put(id, row)
		}
	}
}
