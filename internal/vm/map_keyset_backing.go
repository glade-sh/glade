package vm

import (
	"strings"
	"weak"
)

// Key-set values own their backing. The VM's weak index lets map writes find
// surviving views without retaining temporary maps after those views disappear.
type mapKeySetBacking struct {
	value          Value
	version        uint64
	members        []Value
	membersVersion uint64
	// Keep only deployment order for a later read after the org is detached.
	describeOrdinals map[string]int
	// entries is the map's size at the last write a view was told of.
	entries int
	// frozen is set only on field-map holder descriptors (see
	// describe_field_map_holder.go); key-set backings leave it nil.
	frozen map[string]Value
	// pending is set only on the placeholder of a field map nobody has asked
	// for (see describe_field_map_plan.go).
	pending *pendingFieldMap
}

type mapKeySetSourceRef = weak.Pointer[mapKeySetBacking]

// A live Set view caches its insertion hashes. A Map tracks the raw keys
// present at materialization and a List tracks the copied texts. Neither
// snapshot keeps the other collection alive.
type mapKeySetState struct {
	version  uint64
	hashes   []setInsertionHash
	heapKeys map[string]bool
}

func (vm *VM) bindMapKeySet(source Value, keys *Value) {
	if source.Ref == 0 {
		return
	}
	if vm.mapKeySetBackings == nil {
		vm.mapKeySetBackings = make(map[uint64]mapKeySetSourceRef)
	}
	// Weak entries do not retain payloads; periodically discard their dead IDs.
	if vm.mapKeySetBinds%64 == 0 {
		for ref, entry := range vm.mapKeySetBackings {
			if entry.Value() == nil {
				delete(vm.mapKeySetBackings, ref)
			}
		}
	}
	vm.mapKeySetBinds++
	backing := vm.mapKeySetBackings[source.Ref].Value()
	if backing == nil {
		backing = &mapKeySetBacking{value: source, members: keys.Coll.GetSet(), entries: len(source.Coll.GetMap())}
		vm.mapKeySetBackings[source.Ref] = weak.Make(backing)
	}
	keys.mapKeySetSource = backing
	keys.setKeyHashes(&mapKeySetState{version: backing.version, hashes: keys.Coll.getHashes()})
}

func (vm *VM) updateMapKeySetBacking(value Value) {
	if value.Kind != ValueMap {
		return
	}
	backing := vm.mapKeySetBackings[value.Ref].Value()
	if backing == nil {
		return
	}
	backing.value = value
	backing.version++
	// A map write can also resize a key set held by another heap root.
	vm.invalidateHeapCheckLocals()
	if backing.entries != len(value.Coll.GetMap()) {
		backing.entries = len(value.Coll.GetMap())
		vm.heapBoundInvalidate("keyset-view")
	}
	if isGlobalDescribeMap(value) {
		backing.describeOrdinals = vm.globalDescribeDeploymentOrdinals()
	}
}

func globalDescribeKeySetMembers(value Value, ordinals map[string]int) []Value {
	rawKeys := orderedValueMapKeys(value)
	orderGlobalDescribeKeys(value, rawKeys, ordinals)
	members := make([]Value, 0, len(rawKeys))
	seen := make(map[string]bool, len(rawKeys))
	for _, raw := range rawKeys {
		key := strings.ToLower(mapStoredKey(value, raw).Text)
		if !seen[key] {
			members = append(members, String(key))
			seen[key] = true
		}
	}
	return members
}

// Normalize at collection read boundaries, including previously evaluated
// arguments and nested serialization values. This does not invoke Apex code.
func (keys Value) currentMapKeySet() Value {
	backing := keys.mapKeySetSource
	if backing == nil {
		return keys
	}
	if keys.Kind == ValueMap {
		return keys.currentFieldMapHolder()
	}
	if keys.Kind != ValueSet {
		return keys
	}
	if backing.membersVersion != backing.version {
		if isGlobalDescribeMap(backing.value) {
			backing.members = globalDescribeKeySetMembers(backing.value, backing.describeOrdinals)
		} else {
			backing.members = nil
			for _, raw := range orderedValueMapKeys(backing.value) {
				backing.members = append(backing.members, mapStoredKey(backing.value, raw))
			}
		}
		backing.describeOrdinals = nil
		backing.membersVersion = backing.version
	}
	keys.SetSet(backing.members)
	if cache := keys.Coll.getKeyHashes(); cache != nil && cache.version == backing.version {
		keys.setHashes(cache.hashes)
	}
	return keys
}

func (vm *VM) refreshMapKeySet(keys Value) (Value, error) {
	keys = keys.currentMapKeySet()
	backing, cache := keys.mapKeySetSource, keys.Coll.getKeyHashes()
	if backing == nil || cache == nil || cache.version == backing.version {
		return keys, nil
	}
	version := backing.version
	hashes := make([]setInsertionHash, 0, len(keys.Coll.GetSet()))
	for _, key := range keys.Coll.GetSet() {
		hash, err := vm.captureSetInsertionHash(key)
		if err != nil {
			return Null, err
		}
		hashes = append(hashes, hash)
	}
	cache.hashes, cache.version = hashes, version
	keys.setHashes(hashes)
	return keys, nil
}

func (vm *VM) writeMapKeySetRemovals(keys Value) error {
	if keys.Kind != ValueSet || keys.mapKeySetSource == nil {
		return nil
	}
	source := keys.mapKeySetSource.value
	previous := snapshotAlias(source)
	// A key-set removal is a write to its source map. Apply the same
	// ownership barrier as direct Map members before touching either map.
	vm.prepareSharedMapMutation(&source)
	changed := false
	global := isGlobalDescribeMap(source)
	orderedKeys := orderedValueMapKeys(source)
	initialVersion := keys.mapKeySetSource.version
	var listRemovals []string
	var listBuckets map[string]int
	var removalErr error
	for _, raw := range orderedKeys {
		stored := mapStoredKey(source, raw)
		if global {
			stored = String(strings.ToLower(stored.Text))
		}
		keep, err := vm.setContainsValue(keys, stored, &Result{})
		if err != nil {
			removalErr = err
			break
		}
		if !keep {
			if base := customListMapBucket(raw); base != "" {
				if listBuckets == nil {
					listBuckets = make(map[string]int)
				}
				listBuckets[base] = 0
				// Leave collision slots intact while membership tests can
				// call Apex and re-enter the source map.
				listRemovals = append(listRemovals, raw)
				continue
			}
			vm.deleteHeapMapEntry(source, raw)
			delete(source.Coll.GetMapKeys(), raw)
			changed = true
		}
	}
	if len(listRemovals) != 0 {
		if keys.mapKeySetSource.version != initialVersion {
			orderedKeys = orderedValueMapKeys(source)
		}
		for _, raw := range listRemovals {
			vm.deleteHeapMapEntry(source, raw)
			delete(source.Coll.GetMapKeys(), raw)
		}
		vm.compactCustomListMapBuckets(&source, orderedKeys, listBuckets)
		changed = true
	}
	if removalErr != nil {
		return removalErr
	}
	if changed {
		vm.storeGlobalDescribeCacheEntry(source)
		vm.propagateCollectionMutationFromSnapshot(previous, source)
	}
	return nil
}
