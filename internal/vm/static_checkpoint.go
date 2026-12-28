package vm

import (
	"maps"
	"reflect"
	"slices"
)

// staticCheckpoint takes the static variables back to an earlier moment. Apex
// code that runs around it can hold the same lists, maps and objects, so their
// content is put back in place, and every holder sees it again.
type staticCheckpoint struct {
	fields    map[string]map[string]Value
	shared    map[string]bool // Classes whose values still belong to a template.
	initState map[string]staticInitState
	failures  map[string]*staticFailure
	rerun     map[string]bool
	contents  map[*Coll]Coll
	// refs has the content behind each Ref, or nil for one that other VMs share
	// or that has none. A change that searches for the holders gives them another
	// content. later has those, which only the attempt has filled.
	refs  map[uint64]*Coll
	later map[uint64][]*Coll
	// shares are the maps whose entries other VMs have too.
	shares  []Value
	records map[uintptr]savedFields
	maps    []Value
}

type savedFields struct{ live, saved map[string]Value }

// checkpointStatics reports false for a value whose content it cannot copy, and
// for a collection that has two contents already: a restore could not tell which
// of them a holder had.
func (vm *VM) checkpointStatics() (*staticCheckpoint, bool) {
	s := &staticCheckpoint{
		fields: vm.staticFieldSnapshot(), shared: make(map[string]bool),
		initState: copyStaticInitStateMap(vm.staticInitState), failures: maps.Clone(vm.staticFailures), rerun: maps.Clone(vm.rerunFinalStatics),
		contents: make(map[*Coll]Coll), records: make(map[uintptr]savedFields),
		refs: make(map[uint64]*Coll), later: make(map[uint64][]*Coll),
	}
	for name, fields := range s.fields {
		if vm.sharedStaticClasses {
			if class, ok := vm.lookupClass(name); !ok || !vm.ownedStaticClasses[class.runtimeName()] {
				// A write copies this class first, so the values cannot change.
				s.shared[name] = true
				continue
			}
		}
		for _, value := range fields {
			if !s.save(value) {
				return nil, false
			}
		}
	}
	return s, true
}

// save keeps the content of each container once, in the way that its holders
// share it.
func (s *staticCheckpoint) save(value Value) bool {
	if value.jsonGeneratorBuffer != nil {
		return false
	}
	if value.mapKeySetSource != nil {
		// A key set is a view. It follows its map.
		return s.save(value.mapKeySetSource.value)
	}
	if value.Fields != nil && !value.fieldsShared {
		key := reflect.ValueOf(value.Fields).Pointer()
		if _, known := s.records[key]; !known {
			s.records[key] = savedFields{value.Fields, maps.Clone(value.Fields)}
			for _, child := range value.Fields {
				if !s.save(child) {
					return false
				}
			}
		}
	}
	c := value.Coll.root()
	if value.mapEntriesShared {
		c = nil // Never written in place. The change takes a copy first.
		s.shares = append(s.shares, value)
	}
	if value.Ref != 0 && mutableCollectionKind(value.Kind) {
		if other, known := s.refs[value.Ref]; known && other != c {
			return false
		}
		s.refs[value.Ref] = c
	}
	if c == nil {
		return true
	}
	if _, known := s.contents[c]; known {
		return true
	}
	s.contents[c] = c.contentCopy()
	if value.Kind == ValueMap {
		s.maps = append(s.maps, value)
	}
	for _, list := range [][]Value{c.List, c.Set} {
		for _, child := range list {
			if !s.save(child) {
				return false
			}
		}
	}
	for _, entries := range []map[string]Value{c.Map, c.MapKeys} {
		for _, child := range entries {
			if !s.save(child) {
				return false
			}
		}
	}
	return true
}

// noteCollection remembers a content that a search is about to give to the
// holders of a collection.
func (s *staticCheckpoint) noteCollection(v Value) {
	c := v.Coll.root()
	old, known := s.refs[v.Ref]
	if c == nil || !known || c == old.root() || slices.Contains(s.later[v.Ref], c) {
		return
	}
	s.later[v.Ref] = append(s.later[v.Ref], c)
}

// apartFromStatic makes the content for the other holders of a collection whose
// static variable gets back a value that must not be written: what it had, in a
// Coll of their own. The next change searches for all of them.
func (s *staticCheckpoint) apartFromStatic(ref uint64) *Coll {
	content := new(Coll)
	for _, value := range s.shares {
		if value.Ref == ref && value.Coll != nil {
			*content = value.Coll.root().contentCopy()
			content.owned, content.cached, content.counted, content.from, content.ref, content.apart = false, false, false, nil, 0, 0
			break
		}
	}
	return content
}

// restoreStatics leaves the checkpoint as it is. An enclosing attempt can have
// the same one.
func (vm *VM) restoreStatics(s *staticCheckpoint) {
	for _, record := range s.records {
		if maps.EqualFunc(record.live, record.saved, valueSameHeaderAndBacking) {
			continue // Nobody wrote to it, and a cache may share it with other VMs.
		}
		clear(record.live)
		maps.Copy(record.live, record.saved)
	}
	for c, saved := range s.contents {
		c.putContentBack(saved)
	}
	for ref, contents := range s.later {
		old := s.refs[ref]
		if old == nil {
			old = s.apartFromStatic(ref)
		}
		for _, c := range contents {
			c.mergeBack(old)
		}
	}
	clear(s.later)
	fields := maps.Clone(s.fields)
	for name := range s.shared {
		class, ok := vm.lookupClass(name)
		if !ok || !vm.ownedStaticClasses[class.runtimeName()] {
			delete(fields, name) // Nothing wrote to it.
			continue
		}
		fields[name] = cloneValues(fields[name])
	}
	for name, class := range vm.classEntriesNoLazy() {
		if _, known := s.fields[name]; known || len(class.StaticFields) == 0 {
			continue
		}
		// The class was first used since then.
		values := make(map[string]Value, len(class.StaticFields))
		for field, definition := range class.StaticFields {
			values[field] = defaultStaticCollectionFieldValue(name, field, definition)
		}
		fields[name] = values
	}
	vm.restoreStaticFieldSnapshot(fields)
	vm.staticInitState, vm.staticFailures, vm.rerunFinalStatics = copyStaticInitStateMap(s.initState), maps.Clone(s.failures), maps.Clone(s.rerun)
	for _, value := range s.maps {
		vm.updateMapKeySetBacking(value)
	}
	vm.dropHeapStaticSnapshot()
	vm.heapUntrack()
	vm.heapBoundInvalidate("statics")
}
