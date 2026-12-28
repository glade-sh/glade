package vm

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

func callListStdlibMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	// clear is handled by the VM dispatcher so collection aliases are updated.
	switch method {
	case "isEmpty":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("List.isEmpty expects 0 arguments")
		}
		return Bool(len(receiver.Coll.GetList()) == 0), receiver, false, true, nil
	case "iterator":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("List.iterator expects 0 arguments")
		}
		return collectionIterator(receiver), receiver, false, true, nil
	case "getSObjectType":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("List.getSObjectType expects 0 arguments")
		}
		if allocatedGenericSObjectList(receiver) || mixedGenericSObjectList(receiver) {
			return Null, receiver, false, true, nil
		}
		if objectName := listSObjectTypeName(receiver); objectName != "" {
			return sObjectTypeToken(objectName), receiver, false, true, nil
		}
		if element, ok := collectionElementType(receiver.Type); ok && strings.EqualFold(element, "SObject") && len(receiver.Coll.GetList()) == 0 {
			return Null, receiver, false, true, nil
		}
		return Null, receiver, false, true, unsupportedCallError("List.getSObjectType for non-SObject list")
	default:
		return Null, receiver, false, false, nil
	}
}

// Only the mixed generic-list fallback changes pending MT01-MT09 captures.
// A concrete runtime list retains its token, including through an upcast.
func mixedGenericSObjectList(receiver Value) bool {
	element, ok := collectionElementType(receiver.Type)
	if !ok || !strings.EqualFold(element, "SObject") {
		return false
	}
	for _, view := range []string{receiver.Runtime, receiver.Static} {
		if element, ok := collectionElementType(view); ok && listSObjectElementTypeName(element) != "" {
			return false
		}
	}
	first := ""
	mixed := false
	for _, item := range receiver.Coll.GetList() {
		if item.Kind != ValueObject {
			continue
		}
		if item.classInstance || item.projectClass {
			return false
		}
		typeName := listSObjectElementTypeName(runtimeObjectType(item))
		if typeName == "" {
			continue
		}
		if first != "" && !strings.EqualFold(first, typeName) {
			mixed = true
		}
		first = typeName
	}
	return mixed
}
func callSetStdlibMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	// clear is handled by the VM dispatcher so collection aliases are updated.
	switch method {
	case "isEmpty":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Set.isEmpty expects 0 arguments")
		}
		return Bool(len(receiver.Coll.GetSet()) == 0), receiver, false, true, nil
	case "iterator":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Set.iterator expects 0 arguments")
		}
		return collectionIterator(receiver), receiver, false, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}
func (vm *VM) callMapStdlibMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	// Read-only removals use the VM dispatcher with the other guarded mutations.
	if method == "remove" {
		if flag := receiver.Fields["__collection_readonly"]; flag.Kind == ValueBool && flag.Bool {
			return Null, receiver, false, false, nil
		}
	}
	// authorization and request context headers_null rejects a null header value. Ordinary Apex maps
	// continue to accept null values through their existing dispatcher.
	if method == "put" && len(args) == 2 {
		if err := visualforceHeaderValueError(receiver, args[0], args[1]); err != nil {
			return Null, receiver, false, true, err
		}
	}
	if isSObjectFieldMapValue(receiver) {
		switch method {
		case "clear":
			if flag := receiver.Fields["__sobject_field_getmap"]; flag.Kind == ValueBool && flag.Bool {
				return Null, receiver, false, false, nil
			}
			return Null, receiver, false, true, fmt.Errorf("System.FinalException: Collection is read-only")
		case "remove", "put", "putAll":
			// R076: this platform map raises an uncatchable FinalException.
			return Null, receiver, false, true, fmt.Errorf("System.FinalException: Collection is read-only")
		}
	}
	switch method {
	case "isEmpty":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Map.isEmpty expects 0 arguments")
		}
		return Bool(len(receiver.Coll.GetMap()) == 0), receiver, false, true, nil
	case "clear":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Map.clear expects 0 arguments")
		}
		vm.heapClear(receiver)
		clear(receiver.Coll.GetMap())
		clear(receiver.Coll.GetMapKeys())
		receiver.SetMapOrder(nil)
		return Null, receiver, true, true, nil
	case "remove":
		if len(args) != 1 {
			return Null, receiver, false, true, fmt.Errorf("Map.remove expects 1 argument")
		}
		// Ordinary maps use the same key conversion as get and containsKey.
		if !caseInsensitiveStringMap(receiver) || args[0].Kind == ValueObject {
			return Null, receiver, false, false, nil
		}
		key := mapKey(args[0])
		if foldedKey, ok := caseInsensitiveStringMapStoredKey(receiver, args[0]); ok {
			key = foldedKey
		}
		value, ok := receiver.Coll.GetMap()[key]
		if ok {
			vm.heapMapKeyChange(receiver, key, Null)
			removedKey := removeMapEntry(&receiver, key)
			vm.heapChange(receiver, -heapMapEntrySize-heapMapKeySize(removedKey), value, Value{})
			return vm.collectionReadValue(receiver, value), receiver, true, true, nil
		}
		return Null, receiver, false, true, nil
	case "get":
		if !caseInsensitiveStringMap(receiver) {
			return Null, receiver, false, false, nil
		}
		if len(args) != 1 {
			return Null, receiver, false, true, fmt.Errorf("Map.get expects 1 argument")
		}
		key := mapKey(args[0])
		value, ok := receiver.Coll.GetMap()[key]
		if !ok {
			if foldedKey, found := caseInsensitiveStringMapStoredKey(receiver, args[0]); found {
				value, ok = receiver.Coll.GetMap()[foldedKey]
			}
		}
		if !ok || value.Kind == ValueNull && value.Type == "" {
			return missingMapValue(receiver), receiver, false, true, nil
		}
		return vm.collectionReadValue(receiver, value), receiver, false, true, nil
	case "containsKey":
		if !caseInsensitiveStringMap(receiver) {
			return Null, receiver, false, false, nil
		}
		if len(args) != 1 {
			return Null, receiver, false, true, fmt.Errorf("Map.containsKey expects 1 argument")
		}
		key := mapKey(args[0])
		_, ok := receiver.Coll.GetMap()[key]
		if !ok {
			if foldedKey, found := caseInsensitiveStringMapStoredKey(receiver, args[0]); found {
				_, ok = receiver.Coll.GetMap()[foldedKey]
			}
		}
		return Bool(ok), receiver, false, true, nil
	case "containsValue":
		if len(args) != 1 {
			return Null, receiver, false, true, fmt.Errorf("Map.containsValue expects 1 argument")
		}
		for _, value := range receiver.Coll.GetMap() {
			if value.Equal(args[0]) {
				return Bool(true), receiver, false, true, nil
			}
		}
		return Bool(false), receiver, false, true, nil
	case "getSObjectType":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Map.getSObjectType expects 0 arguments")
		}
		if objectName := mapSObjectTypeName(receiver); objectName != "" {
			return sObjectTypeToken(objectName), receiver, false, true, nil
		}
		if _, valueType, ok := mapTypeArgs(receiver.Type); ok && strings.EqualFold(valueType, "SObject") {
			// NATIVE internal/apextest/testdata/conformance/widened_collection_copies/org.tsv WccPrintTest.objectType istest 50.0, 62.0, 67.0, 68.0
			return Null, receiver, false, true, newExceptionError("System.TypeException", "Operation only applies to concrete SObject value map types: SObject")
		}
		return Null, receiver, false, true, newExceptionError("System.TypeException", "Map.getSObjectType requires a concrete SObject value type")
	default:
		return Null, receiver, false, false, nil
	}
}

func (vm *VM) addHeapCollectionSlots(owner Value, items []Value) {
	vm.noteHeapStaticWrite(owner)
	if len(items) != 0 {
		vm.heapChanged = vm.heapWindow
	}
	if vm.heapAccount == nil || !vm.heapAccount.tracks(owner) {
		if vm.hb.valid {
			for _, item := range items {
				vm.heapBoundGrow(owner, heapSlotSize, Value{}, item)
			}
		}
		return
	}
	for _, item := range items {
		vm.heapChange(owner, heapSlotSize, Value{}, item)
	}
}

// A membership callback can throw while evaluating removeAll or retainAll.
// Charge removals only after the whole replacement has succeeded.
func (vm *VM) removeHeapSetSlots(owner Value, removed []int) {
	vm.noteHeapStaticWrite(owner)
	if vm.heapAccount == nil || !vm.heapAccount.tracks(owner) {
		return
	}
	for _, i := range removed {
		vm.heapChange(owner, -heapSlotSize, owner.Coll.GetSet()[i], Value{})
	}
}

func heapObjectKey(key Value) bool {
	return key.Kind == ValueObject || heapIDHandle(key)
}

// The entry charges the lookup text. While an object holds the slot,
// count its reference instead. An Id can share a lookup key with text.
func (vm *VM) heapMapKeyChange(owner Value, raw string, next Value) {
	if vm.heapAccount == nil && !vm.hb.valid {
		return
	}
	old := owner.Coll.GetMapKeys()[raw]
	if !heapObjectKey(old) && !heapObjectKey(next) {
		return
	}
	adjust := 0
	if !heapObjectKey(old) {
		adjust -= heapMapKeySize(raw)
		old = Null
	}
	if !heapObjectKey(next) {
		adjust += heapMapKeySize(raw)
		next = Null
	}
	vm.heapChange(owner, adjust, old, next)
}

func (vm *VM) setHeapMapPair(owner Value, raw string, key, item Value) (Value, bool) {
	vm.heapMapKeyChange(owner, raw, key)
	// A reading counts a text once, also when it is a key and a variable.
	// Writing the same key again brings no other text.
	if a := vm.heapAccount; a != nil && !a.records && key.Kind == ValueString && !heapObjectKey(key) {
		old := owner.Coll.GetMapKeys()[raw]
		if key.optionalChecked == &literalMarker {
			a.records = true
		} else if old.Kind != ValueString || unsafe.StringData(old.Text) != unsafe.StringData(key.Text) {
			a.noteKeyText(key.Text)
		}
	}
	return vm.setHeapMapEntry(owner, raw, item)
}

func (vm *VM) setHeapMapEntry(owner Value, key string, item Value) (Value, bool) {
	vm.noteHeapStaticWrite(owner)
	previous, exists := owner.Coll.GetMap()[key]
	if vm.heapMaySample {
		delete(owner.Coll.heapKeys(), key)
		item = vm.mapInteger(item)
	}
	owner.Coll.GetMap()[key] = item
	if vm.heapAccount != nil && strings.HasPrefix(key, "object:Id:") {
		vm.heapAccount.records = true
	}
	if vm.heapAccount == nil {
		if vm.hb.valid {
			structural := 0
			if !exists {
				structural = heapMapEntrySize + heapMapKeySize(key)
			}
			vm.heapBoundGrow(owner, structural, previous, item)
		}
		vm.heapChanged = vm.heapWindow
		return previous, exists
	}
	structural := 0
	if !exists {
		structural = heapMapEntrySize + heapMapKeySize(key)
	}
	vm.heapChange(owner, structural, previous, item)
	return previous, exists
}

func (vm *VM) deleteHeapMapEntry(owner Value, key string) {
	if previous, exists := owner.Coll.GetMap()[key]; exists {
		vm.heapMapKeyChange(owner, key, Null)
		delete(owner.Coll.heapKeys(), key)
		delete(owner.Coll.GetMap(), key)
		vm.heapChange(owner, -heapMapEntrySize-heapMapKeySize(key), previous, Value{})
	}
}

// removeMapEntry preserves dense composite-key collision buckets even when
// the entry was selected through a string alias. It returns the physical key
// that disappears after compaction.
func removeMapEntry(receiver *Value, key string) string {
	removedKey := key
	delete(receiver.Coll.heapKeys(), key)
	delete(receiver.Coll.GetMap(), key)
	delete(receiver.Coll.GetMapKeys(), key)
	// Only later entries in this collision bucket can move. Other buckets
	// retain both their storage slots and their positions in MapOrder.
	var moved map[string]string
	if base := customListMapBucket(key); base != "" {
		slot := 0
		if key != base {
			slot, _ = strconv.Atoi(key[len(base)+len(mapHashCollisionSuffix):])
		}
		gap := key
		for slot++; ; slot++ {
			next := base + mapHashCollisionSuffix + strconv.Itoa(slot)
			item, exists := receiver.Coll.GetMap()[next]
			if !exists {
				break
			}
			receiver.Coll.GetMap()[gap] = item
			if stored, ok := receiver.Coll.GetMapKeys()[next]; ok {
				receiver.Coll.GetMapKeys()[gap] = stored
			}
			delete(receiver.Coll.GetMap(), next)
			delete(receiver.Coll.GetMapKeys(), next)
			if moved == nil {
				moved = make(map[string]string)
			}
			moved[next] = gap
			gap = next
			removedKey = next
		}
	}
	if len(receiver.Coll.GetMapOrder()) != 0 {
		order := make([]string, 0, len(receiver.Coll.GetMapOrder())-1)
		// Copy surviving runs into a fresh slice so aliases keep their order.
		remaining := receiver.Coll.GetMapOrder()
		for {
			at := slices.Index(remaining, key)
			if at < 0 {
				break
			}
			order = append(order, remaining[:at]...)
			remaining = remaining[at+1:]
		}
		order = append(order, remaining...)
		if len(moved) != 0 {
			for i, raw := range order {
				if replacement, ok := moved[raw]; ok {
					order[i] = replacement
				}
			}
		}
		receiver.SetMapOrder(order)
	}
	return removedKey
}
