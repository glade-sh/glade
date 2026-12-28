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
	records   map[uintptr]savedFields
	maps      []Value
}

type savedFields struct{ live, saved map[string]Value }

// checkpointStatics reports false for a value whose content it cannot copy.
func (vm *VM) checkpointStatics() (*staticCheckpoint, bool) {
	s := &staticCheckpoint{
		fields: vm.staticFieldSnapshot(), shared: make(map[string]bool),
		initState: copyStaticInitStateMap(vm.staticInitState), failures: maps.Clone(vm.staticFailures), rerun: maps.Clone(vm.rerunFinalStatics),
		contents: make(map[*Coll]Coll), records: make(map[uintptr]savedFields),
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
	if c == nil || c.cached || value.mapEntriesShared {
		return true
	}
	if _, known := s.contents[c]; known {
		return true
	}
	saved := *c
	saved.List, saved.Set, saved.MapOrder = slices.Clone(c.List), slices.Clone(c.Set), slices.Clone(c.MapOrder)
	saved.Map, saved.MapKeys = maps.Clone(c.Map), maps.Clone(c.MapKeys)
	saved.setInsertionHashes, saved.primitiveSetState = slices.Clone(c.setInsertionHashes), nil
	if state := c.mapKeySetHashes; state != nil {
		copied := *state
		copied.hashes, copied.heapKeys = slices.Clone(state.hashes), maps.Clone(state.heapKeys)
		saved.mapKeySetHashes = &copied
	}
	s.contents[c] = saved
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

func (vm *VM) restoreStatics(s *staticCheckpoint) {
	for _, record := range s.records {
		clear(record.live)
		maps.Copy(record.live, record.saved)
	}
	for c, saved := range s.contents {
		// Only the content goes back. The holders and their count stay. The
		// index of a primitive set is built again with its next use.
		c = c.root()
		c.List, c.Set, c.Map, c.MapKeys, c.MapOrder = saved.List, saved.Set, saved.Map, saved.MapKeys, saved.MapOrder
		c.setInsertionHashes, c.primitiveSetState, c.mapKeySetHashes, c.digested = saved.setInsertionHashes, nil, saved.mapKeySetHashes, saved.digested
	}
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
	vm.staticInitState, vm.staticFailures, vm.rerunFinalStatics = s.initState, s.failures, s.rerun
	for _, value := range s.maps {
		vm.updateMapKeySetBacking(value)
	}
	vm.dropHeapStaticSnapshot()
	vm.heapUntrack()
	vm.heapBoundInvalidate("statics")
}
