package vm

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func missingMapValue(receiver Value) Value {
	_, valueType, ok := mapTypeArgs(receiver.Type)
	if !ok || strings.TrimSpace(valueType) == "" {
		return Null
	}
	return Value{Kind: ValueNull, Type: valueType}
}
func (vm *VM) mapFromSObjectList(mapType string, list Value) (Value, error) {
	return vm.copySObjectListToMap(mapType, list, false)
}

func (vm *VM) copySObjectListToMap(mapType string, list Value, validateRecords bool) (Value, error) {
	keyType, valueType, ok := mapTypeArgs(mapType)
	if !ok {
		return Null, unsupportedCallError("Map constructor from SObject list")
	}
	out := Map()
	out.Type = mapType
	trustDeclaredValueType := sObjectListDeclaresMapValueType(list, valueType)
	metadataAliasValueType := false
	if !validateRecords && !trustDeclaredValueType && strings.EqualFold(keyType, "Id") {
		// Helper returns canonicalize provider-local record names. Preserve
		// constructor list-view trust when both names identify that same
		// installed object, without widening generic lists or putAll.
		resolved := vm.resolveTypeNameInCurrentExecutionContext(valueType)
		if _, class := vm.lookupClass(resolved); !class {
			if objectName, known := vm.resolveObjectName(resolved); known {
				metadataAliasValueType = sObjectListDeclaresMapValueType(list, objectName)
			}
		}
	}
	for i, item := range list.Coll.GetList() {
		if item.Kind == ValueNull {
			return Null, newExceptionError("System.TypeException", fmt.Sprintf("Map constructor from SObject list requires non-null SObject at index %d", i))
		}
		if item.Kind != ValueObject {
			return Null, newExceptionError("System.TypeException", fmt.Sprintf("Map constructor from SObject list requires SObject values at index %d", i))
		}
		// putAll validates each actual record; construction can retain an
		// unchecked declared list view. Keep null, kind and Id checks in
		// their original element order.
		if validateRecords && (strings.EqualFold(keyType, "Id") || strings.EqualFold(keyType, "String")) {
			if _, mismatch := vm.mapRecordValueTypeMismatch(valueType, item); mismatch {
				sourceType := list.Type
				if collectionBase(list.Runtime) == "List" {
					sourceType = list.Runtime
				}
				return Null, newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception putting all %s into %s", vm.typeExceptionSourceName(sourceType), vm.typeExceptionDisplayName(mapType)))
			}
		}
		coerced := item
		trustItemType := trustDeclaredValueType
		if metadataAliasValueType {
			// A class or an unknown record-like spelling cannot supply the
			// installed-record provenance required by the restored path.
			matched, handled := vm.schemaRecordValueMatches(item, "SObject")
			trustItemType = handled && matched && vm.isSObjectType(runtimeObjectType(item))
		}
		if trustItemType {
			if coerced.Runtime == "" && coerced.Type != "" && !strings.EqualFold(coerced.Type, valueType) {
				coerced.Runtime = coerced.Type
			}
			if !strings.EqualFold(valueType, "SObject") {
				coerced.Static = valueType
			}
		} else {
			var err error
			coerced, err = writeTo(out).prepare(vm, item, initialWrite, nil)
			if err != nil {
				return Null, newExceptionError("System.TypeException", fmt.Sprintf("Map constructor from SObject list: value at index %d: %v", i, err))
			}
		}
		keyValue, ok := mapConstructorKeyValue(keyType, coerced)
		if !ok || keyValue.Kind == ValueNull {
			if validateRecords && strings.EqualFold(keyType, "Id") {
				keyValue = Value{Kind: ValueNull, Type: "Id", sobjectListNullMapKey: true}
			} else if validateRecords && strings.EqualFold(keyType, "String") {
				keyValue = Null
			} else {
				return Null, newExceptionError("System.TypeException", fmt.Sprintf("Map constructor from SObject list requires non-null %s at index %d", keyType, i))
			}
		}
		key, err := vm.coerceAssignable(keyType, keyValue)
		if err != nil {
			return Null, newExceptionError("System.TypeException", fmt.Sprintf("Map constructor from SObject list: key at index %d: %v", i, err))
		}
		encodedKey := mapKey(key)
		if _, exists := out.Coll.GetMap()[encodedKey]; !exists {
			out.AddMapOrder(encodedKey)
		}
		out.Coll.GetMap()[encodedKey] = coerced
		out.Coll.GetMapKeys()[encodedKey] = key
	}
	return out, nil
}
func sObjectListDeclaresMapValueType(list Value, valueType string) bool {
	for _, sourceType := range []string{list.Type, list.Static} {
		elementType, ok := collectionElementType(sourceType)
		if !ok {
			continue
		}
		if strings.EqualFold(elementType, valueType) {
			return true
		}
		if strings.EqualFold(valueType, "SObject") && isCommonSObjectTypeName(elementType) {
			return true
		}
	}
	return false
}
func mapConstructorKeyValue(keyType string, record Value) (Value, bool) {
	if strings.EqualFold(keyType, "Id") || strings.EqualFold(keyType, "String") {
		value, ok := record.Fields["Id"]
		return value, ok
	}
	for _, preferred := range []string{"Name", "DeveloperName", "MasterLabel"} {
		if value, ok := record.Fields[preferred]; ok {
			return value, true
		}
	}
	for _, value := range record.Fields {
		return value, true
	}
	return Null, false
}
func typedNullCollectionBase(value Value) string {
	if value.Kind != ValueNull || value.Type == "" {
		return ""
	}
	return collectionBase(value.Type)
}
func valueShape(value Value) string {
	shape := string(value.Kind)
	if value.Type != "" {
		shape += ":" + value.Type
	}
	if value.Static != "" {
		shape += ":static=" + value.Static
	}
	if value.Runtime != "" {
		shape += ":runtime=" + value.Runtime
	}
	return shape
}
func (vm *VM) mapLookupKey(receiver Value, key Value) string {
	keyType, _, ok := mapTypeArgs(receiver.Type)
	if !ok || strings.TrimSpace(keyType) == "" {
		return vm.mapKey(key)
	}
	coerced, err := vm.coerceAssignable(keyType, key)
	if err != nil {
		return vm.mapKey(key)
	}
	return vm.mapKey(mapHashValue(madeCollectionType(receiver), coerced))
}

// An Object key shares a slot with the full spelling of an Id. Keep the
// original key for keySet and leave ordinary String keys case sensitive.
// The type the map was made with decides, so another view of the same map
// finds the same slots.
// NATIVE collection_edits/org.tsv:42-61,70-77
func mapHashValue(madeType string, key Value) Value {
	if text, id := typedIDValueText(key); id {
		if k, _, ok := mapTypeArgs(madeType); ok && strings.EqualFold(k, "Object") {
			return String(displayIDText(text))
		}
	}
	return key
}

// mapEntryKey resolves hash collisions by Apex equality. The encoded hash is a
// bucket identity; distinct keys in that bucket need distinct storage slots.
func (vm *VM) mapEntryKey(receiver Value, key Value) (string, error) {
	// Native request control header_case_replace replaces a differently cased
	// header key. Ordinary Apex maps retain their existing key rules.
	if receiver.Runtime == "pagereference-headers" || isFieldSetMapValue(receiver) {
		if stored, ok := caseInsensitiveStringMapStoredKey(receiver, key); ok {
			return stored, nil
		}
	}
	base, handled, err := vm.apexObjectHashMapKeyChecked(key)
	if err != nil {
		return "", err
	}
	if !handled {
		if key.Kind == ValueList {
			base, _, err = vm.listMapKey(key, make(map[uint64]bool))
			if err != nil {
				return "", err
			}
		} else {
			base = mapKey(mapHashValue(madeCollectionType(receiver), key))
		}
	}
	return vm.mapEntryKeyWithHash(receiver, key, digestedMapKey(receiver, base))
}

const customListHashPrefix = "list:hash:"

func (vm *VM) listMapKey(list Value, active map[uint64]bool) (string, bool, error) {
	if list.Ref != 0 {
		if active[list.Ref] {
			return "list:cycle", false, nil
		}
		active[list.Ref] = true
		defer delete(active, list.Ref)
	}
	var encoded strings.Builder
	custom := false
	for _, item := range list.Coll.GetList() {
		var key string
		var itemCustom bool
		var err error
		if item.Kind == ValueList {
			key, itemCustom, err = vm.listMapKey(item, active)
		} else if _, _, ok := vm.systemDirectSourceHashMethod(item); ok {
			key, _, err = vm.apexObjectHashMapKeyChecked(item)
			itemCustom = customObjectHashKey(item, key)
		}
		if err != nil {
			return "", false, err
		}
		if key == "" {
			key = mapKeyWithin(item, mapKeyPath{inList: true})
		}
		custom = custom || itemCustom
		encoded.WriteString(strconv.Itoa(len(key)))
		encoded.WriteByte(':')
		encoded.WriteString(key)
	}
	if custom {
		return customListHashPrefix + encoded.String(), true, nil
	}
	return string(ValueList) + ":" + encoded.String(), false, nil
}

func customObjectHashKey(key Value, encoded string) bool {
	return key.Kind == ValueObject && strings.HasPrefix(encoded, string(ValueObject)+":"+key.Type+":hash:")
}

func (vm *VM) mapEntryKeyWithHash(receiver Value, key Value, base string) (string, error) {
	if key.Kind == ValueList && strings.HasPrefix(base, customListHashPrefix) {
		return vm.listMapEntryKeyWithHash(receiver, key, base)
	}
	if !customObjectHashKey(key, base) {
		return base, nil
	}
	prefix := base + mapHashCollisionSuffix
	for _, raw := range orderedValueMapKeys(receiver) {
		if raw != base && !strings.HasPrefix(raw, prefix) {
			continue
		}
		equal, err := vm.mapKeysEqual(mapStoredKey(receiver, raw), key)
		if err != nil {
			return base, err
		}
		if equal {
			return raw, nil
		}
	}
	return vacantMapEntryKey(receiver, base), nil
}

func (vm *VM) listMapEntryKeyWithHash(receiver Value, key Value, base string) (string, error) {
	if _, exists := receiver.Coll.GetMap()[base]; !exists {
		return base, nil
	}
	// A reentrant removal can move a surviving list to an earlier slot.
	// Keep its identity as well as its original position across Apex calls.
	type candidate struct {
		raw string
		ref uint64
	}
	var bucket []candidate
	for slot, raw := 0, base; ; {
		if _, exists := receiver.Coll.GetMap()[raw]; !exists {
			break
		}
		bucket = append(bucket, candidate{raw, receiver.Coll.GetMapKeys()[raw].Ref})
		slot++
		raw = base + mapHashCollisionSuffix + strconv.Itoa(slot)
	}
	locate := func(entry candidate) string {
		if stored, ok := receiver.Coll.GetMapKeys()[entry.raw]; ok && stored.Ref == entry.ref {
			return entry.raw
		}
		for _, slot := range bucket {
			if stored, ok := receiver.Coll.GetMapKeys()[slot.raw]; ok && stored.Ref == entry.ref {
				return slot.raw
			}
		}
		return ""
	}
	for _, entry := range bucket {
		raw := locate(entry)
		if raw == "" {
			continue
		}
		equal, err := vm.apexCollectionElementEquals(receiver.Coll.GetMapKeys()[raw], key, &Result{})
		if err != nil {
			return base, err
		}
		if equal {
			if live := locate(entry); live != "" {
				return live, nil
			}
		}
	}
	return vacantMapEntryKey(receiver, base), nil
}

const mapHashCollisionSuffix = "\x00collision:"

// customListMapBucket reads the length-prefixed hash, whose elements can
// themselves contain the collision separator.
func customListMapBucket(raw string) string {
	if !strings.HasPrefix(raw, customListHashPrefix) {
		return ""
	}
	rest := raw[len(customListHashPrefix):]
	for rest != "" && !strings.HasPrefix(rest, mapHashCollisionSuffix) {
		sizeText, tail, ok := strings.Cut(rest, ":")
		size, err := strconv.Atoi(sizeText)
		if !ok || err != nil || size < 0 || size > len(tail) {
			return ""
		}
		rest = tail[size:]
	}
	return raw[:len(raw)-len(rest)]
}

// compactCustomListMapBuckets closes gaps after removals. The original key
// order determines which remaining keys get the earliest collision slots.
func (vm *VM) compactCustomListMapBuckets(receiver *Value, orderedKeys []string, slots map[string]int) {
	if len(slots) == 0 {
		return
	}
	type movedEntry struct {
		slot   string
		key    Value
		item   Value
		hasKey bool
	}
	var moved []movedEntry
	order := make([]string, 0, len(receiver.Coll.GetMap()))
	for _, raw := range orderedKeys {
		item, exists := receiver.Coll.GetMap()[raw]
		if !exists {
			continue
		}
		base := customListMapBucket(raw)
		slot, compact := slots[base]
		if compact {
			next := base
			if slot != 0 {
				next += mapHashCollisionSuffix + strconv.Itoa(slot)
			}
			slots[base]++
			if next != raw {
				vm.heapChange(*receiver, heapMapKeySize(next)-heapMapKeySize(raw), Value{}, Value{})
				key, hasKey := receiver.Coll.GetMapKeys()[raw]
				moved = append(moved, movedEntry{slot: next, key: key, item: item, hasKey: hasKey})
				delete(receiver.Coll.GetMap(), raw)
				delete(receiver.Coll.GetMapKeys(), raw)
				raw = next
			}
		}
		order = append(order, raw)
	}
	for _, entry := range moved {
		receiver.Coll.GetMap()[entry.slot] = entry.item
		if entry.hasKey {
			receiver.Coll.GetMapKeys()[entry.slot] = entry.key
		}
	}
	receiver.SetMapOrder(order)
}

const unhashedMapEntryPrefix = "\x00unhashed:"

// NATIVE identifier_key_conversion/org.tsv:2-9. Map methods convert a
// String argument to Id before looking for the entry, even on an empty map.
// Map equality compares stored keys without this argument conversion.
func (vm *VM) mapMethodLookupKey(receiver, key Value) (string, error) {
	if mapNeedsIDConversion(receiver, key) {
		converted, err := vm.coerceStringToID(key)
		if err == nil {
			key = converted
		} else if vm.newRefusals() {
			return "", err
		}
	}
	return vm.resolvedMapLookupKey(receiver, key)
}

func mapNeedsIDConversion(receiver, key Value) bool {
	if key.Kind != ValueString {
		return false
	}
	typ, _, ok := mapTypeArgs(receiver.Type)
	return ok && (strings.EqualFold(typ, "Id") || strings.EqualFold(typ, "System.Id"))
}

func vacantMapEntryKey(receiver Value, base string) string {
	if _, exists := receiver.Coll.GetMap()[base]; !exists {
		return base
	}
	prefix := base + mapHashCollisionSuffix
	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s%d", prefix, i)
		if _, exists := receiver.Coll.GetMap()[candidate]; !exists {
			return candidate
		}
	}
}

func (vm *VM) resolvedMapLookupKey(receiver Value, key Value) (string, error) {
	if keyType, _, ok := mapTypeArgs(receiver.Type); ok && strings.TrimSpace(keyType) != "" {
		if coerced, err := vm.coerceAssignable(keyType, key); err == nil {
			key = coerced
		}
	}
	encoded, err := vm.mapEntryKey(receiver, key)
	if err != nil {
		return encoded, err
	}
	if _, exists := receiver.Coll.GetMap()[encoded]; exists && vm.schemaDefaultMapPresenceCollision(mapStoredKey(receiver, encoded), key) {
		// The physical payload can match while explicit default presence makes
		// these records unequal. Preserve insertion and the ordinary fallback.
		return vacantMapEntryKey(receiver, encoded), nil
	}
	return encoded, nil
}

// enumMapMutationKey finds an existing project enum key when equivalent enum
// values have different encodings, such as a literal and a values() element.
func (vm *VM) enumMapMutationKey(receiver, key Value, encoded string) string {
	if key.Kind != ValueObject || key.Text == "" || len(receiver.Coll.GetMapKeys()) == 0 {
		return encoded
	}
	if _, exists := receiver.Coll.GetMap()[encoded]; exists {
		return encoded
	}
	keyType, _, typed := mapTypeArgs(receiver.Type)
	if !typed {
		return encoded
	}
	declared, ok := vm.resolveEnumClass(keyType)
	if !ok || declared.PlatformType {
		return encoded
	}
	enumName := runtimeClassName(declared)
	if class, ok := vm.resolveEnumClass(key.Type); !ok || !strings.EqualFold(runtimeClassName(class), enumName) {
		return encoded
	}
	for _, rawKey := range orderedValueMapKeys(receiver) {
		stored := receiver.Coll.GetMapKeys()[rawKey]
		if stored.Kind != ValueObject || stored.Text != key.Text {
			continue
		}
		if class, ok := vm.resolveEnumClass(stored.Type); ok && strings.EqualFold(runtimeClassName(class), enumName) {
			return rawKey
		}
	}
	return encoded
}

func caseInsensitiveStringMapStoredKey(receiver Value, key Value) (string, bool) {
	if receiver.Kind != ValueMap || key.Kind != ValueString {
		return "", false
	}
	_, valueType, typed := mapTypeArgs(receiver.Type)
	if !caseInsensitiveStringMap(receiver) && (!typed || !strings.EqualFold(valueType, "String")) {
		return "", false
	}
	fold := caseInsensitiveStringMap(receiver)
	for rawKey, storedKey := range receiver.Coll.GetMapKeys() {
		if storedKey.Kind == ValueString && (storedKey.Text == key.Text || fold && strings.EqualFold(storedKey.Text, key.Text)) {
			return rawKey, true
		}
		if storedKey.String() == key.Text || fold && strings.EqualFold(storedKey.String(), key.Text) {
			return rawKey, true
		}
	}
	for rawKey := range receiver.Coll.GetMap() {
		storedKey := mapStoredKey(receiver, rawKey)
		if storedKey.Kind == ValueString && (storedKey.Text == key.Text || fold && strings.EqualFold(storedKey.Text, key.Text)) {
			return rawKey, true
		}
		if storedKey.String() == key.Text || fold && strings.EqualFold(storedKey.String(), key.Text) {
			return rawKey, true
		}
	}
	return "", false
}
func caseInsensitiveStringMap(receiver Value) bool {
	if receiver.Runtime == "pagereference-parameters" || receiver.Runtime == "pagereference-headers" {
		return true
	}
	if receiver.Coll.GetMapKeys() != nil {
		if flag, ok := receiver.Coll.GetMapKeys()["__glade_case_insensitive_string_keys"]; ok && flag.Kind == ValueBool && flag.Bool {
			return true
		}
	}
	if receiver.Fields == nil {
		return false
	}
	flag, ok := receiver.Fields["__caseInsensitiveStringKeys"]
	return ok && flag.Kind == ValueBool && flag.Bool
}
func (vm *VM) putAllSObjectList(receiver Value, list Value) (Value, error) {
	value, err := vm.copySObjectListToMap(madeCollectionType(receiver), list, true)
	if err != nil {
		return receiver, err
	}
	for key, item := range value.Coll.GetMap() {
		if keyValue, ok := value.Coll.GetMapKeys()[key]; ok {
			vm.markCollectionRefsEscaped(keyValue, item)
		} else {
			vm.markCollectionRefsEscaped(item)
		}
		vm.setHeapMapPair(receiver, key, value.Coll.GetMapKeys()[key], item)
	}
	if receiver.Coll.GetMapKeys() == nil {
		receiver.SetMapKeys(make(map[string]Value))
	}
	for key, item := range value.Coll.GetMapKeys() {
		receiver.Coll.GetMapKeys()[key] = item
	}
	return receiver, nil
}
func collectionMembers(value Value) []Value {
	value = value.currentMapKeySet()
	switch value.Kind {
	case ValueList:
		return value.Coll.GetList()
	case ValueSet:
		return value.Coll.GetSet()
	default:
		return nil
	}
}

func hasIDListMembers(collection Value) bool {
	if collection.Kind != ValueList {
		return false
	}
	member, _ := collectionElementType(madeCollectionType(collection))
	return strings.EqualFold(canonicalRuntimePlatformType(member), "Id")
}

// Keep the typed membership of a copied Id without changing the text
// visible through an Object view. Invalid boxed text stays text.
func (vm *VM) membershipID(item Value) Value {
	if item.Kind == ValueString {
		if id, err := vm.coerceStringToID(item); err == nil {
			return id
		}
	}
	return item
}

// A Set operation also reads a list shown as List<Id> as Ids. The list's own
// contains and indexOf compare what it holds.
// NATIVE collection_id_views/org.tsv cast15read, cast15set
func hasIDViewMembers(collection Value) bool {
	if hasIDListMembers(collection) {
		return true
	}
	member, _ := collectionElementType(collection.Type)
	return collection.Kind == ValueList && strings.EqualFold(canonicalRuntimePlatformType(member), "Id")
}

// Bulk set operations may index the values before comparing them.
func (vm *VM) setMembershipValues(source Value) []Value {
	values := collectionMembers(source)
	if !hasIDViewMembers(source) {
		return values
	}
	var converted []Value
	for i := range values {
		if values[i].Kind != ValueString || strings.EqualFold(values[i].Type, "Id") {
			continue
		}
		if converted == nil {
			converted = slices.Clone(values)
		}
		converted[i] = vm.membershipID(values[i])
	}
	if converted != nil {
		return converted
	}
	return values
}

// scalarMembership answers collectionContainsValue for a needle with a scalar
// key (setEqualityKeyer.scalarKey, the keyer built from the values and the
// needles) when every value is a scalar without a ref. It relies on
// apexCollectionElementEquals reducing to Value.Equal for those pairs: no
// operand is a string-like object, an enum, an Id object or a user class, and
// no scale rule applies. Text-backed Decimals are therefore never decided here:
// collection equality may compare their scale (native DecEq rows on the
// parallel-rows branch: 2.5 is not 2.50), which no value key can follow, so a
// Decimal needle is left undecided and a Decimal value is compared as before.
// Doubles carry no scale (decimalScalesDiffer skips float-backed values) and
// keep their keys.
// A keyed value equals a keyed needle exactly when the keys match, and no Apex
// code runs, so the order and number of comparisons are not observable. It is
// unusable below setEqualityIndexMin values or needles, or when any value is not
// a scalar.
type scalarMembership struct {
	keyer   setEqualityKeyer
	keys    map[string]struct{}
	unkeyed []Value
}

func newScalarMembership(values, needles []Value) scalarMembership {
	// Building the key set costs about one scan of values, so it pays only
	// when there are enough needles to scan for.
	if len(values) < setEqualityIndexMin || len(needles) < setEqualityIndexMin {
		return scalarMembership{}
	}
	keyer := newSetEqualityKeyer(values, needles)
	index := scalarMembership{keyer: keyer, keys: make(map[string]struct{}, len(values))}
	for _, value := range values {
		if value.Ref != 0 || value.mapKeySetSource != nil || !equalScalarKind(value.Kind) {
			return scalarMembership{}
		}
		if key, ok := keyer.scalarKey(value); ok && !textDecimal(value) {
			index.keys[key] = struct{}{}
		} else {
			index.unkeyed = append(index.unkeyed, value)
		}
	}
	return index
}

// contains reports membership when the index can decide it.
func (index scalarMembership) contains(vm *VM, needle Value, result *Result) (bool, bool, error) {
	if index.keys == nil || textDecimal(needle) {
		return false, false, nil
	}
	key, ok := index.keyer.scalarKey(needle)
	if !ok {
		return false, false, nil
	}
	if _, found := index.keys[key]; found {
		return true, true, nil
	}
	found, err := vm.collectionContainsValue(index.unkeyed, needle, result)
	return found, true, err
}

// textDecimal reports a Decimal held as text (not a Double): the values whose
// collection equality can depend on scale.
func textDecimal(value Value) bool {
	return value.Kind == ValueDecimal && !isFloatBackedDecimal(value)
}

func (vm *VM) collectionContainsValue(values []Value, needle Value, result *Result) (bool, error) {
	index, err := vm.collectionIndexOfValue(values, needle, result)
	return index >= 0, err
}
func (vm *VM) collectionIndexOfValue(values []Value, needle Value, result *Result) (int, error) {
	for i, value := range values {
		equal, err := vm.apexCollectionElementEquals(value, needle, result)
		if err != nil {
			return -1, err
		}
		if equal {
			return i, nil
		}
	}
	return -1, nil
}
func (vm *VM) apexCollectionElementEquals(left, right Value, result *Result) (bool, error) {
	if valueScaleDiffers(left, right) {
		return false, nil
	}
	if collectionStringLike(left) || collectionStringLike(right) {
		return collectionMemberEqual(left, right, nil), nil
	}
	return vm.apexEquals(left, right, result)
}
func collectionStringLike(value Value) bool {
	return value.Kind == ValueString || (value.Kind == ValueObject && strings.EqualFold(value.Type, "String"))
}
func (vm *VM) iterableCollectionMembers(value Value, result *Result, context string) ([]Value, error) {
	if value.Kind == ValueNull {
		message := "Argument 1 cannot be null"
		if strings.HasPrefix(context, "List.") {
			message = "Attempt to de-reference a null object"
		}
		return nil, newExceptionError("System.NullPointerException", message)
	}
	switch value.Kind {
	case ValueList, ValueSet:
		return collectionMembers(value), nil
	case ValueObject:
		iterator := value
		if !isIteratorValue(iterator) {
			var err error
			iterator, err = vm.iteratorForObject(value, result)
			if err != nil {
				return nil, fmt.Errorf("%s expects List, Set, or Iterable: %w", context, err)
			}
		}
		const iteratorName = addAllIteratorName
		previousIterator, hadIterator := vm.Globals[iteratorName]
		previousIteratorType, hadIteratorType := vm.VarTypes[iteratorName]
		defer func() {
			if hadIterator {
				vm.Globals[iteratorName] = previousIterator
			} else {
				delete(vm.Globals, iteratorName)
			}
			if hadIteratorType {
				vm.VarTypes[iteratorName] = previousIteratorType
			} else {
				delete(vm.VarTypes, iteratorName)
			}
		}()
		vm.Globals[iteratorName] = iterator
		vm.VarTypes[iteratorName] = iterator.Type
		values := make([]Value, 0)
		for iteration := 0; ; iteration++ {
			if iteration >= maxLoopIterations {
				return nil, fmt.Errorf("%s iterable exceeded %d iterations", context, maxLoopIterations)
			}
			hasNext, handled, err := vm.callValueMember(iteratorName, vm.Globals[iteratorName], "hasNext", nil, result)
			if err != nil {
				return nil, err
			}
			if !handled || hasNext.Kind != ValueBool {
				return nil, fmt.Errorf("%s iterable requires Boolean hasNext", context)
			}
			if !hasNext.Bool {
				return values, nil
			}
			next, handled, err := vm.callValueMember(iteratorName, vm.Globals[iteratorName], "next", nil, result)
			if err != nil {
				return nil, err
			}
			if !handled {
				return nil, fmt.Errorf("%s iterable requires next", context)
			}
			values = append(values, next)
		}
	default:
		return nil, fmt.Errorf("%s expects List, Set, or Iterable", context)
	}
}
func collectionIterator(value Value) Value {
	value = value.currentMapKeySet()
	snapshot := List(append([]Value(nil), collectionMembers(value)...)...)
	iterator := Object(collectionIteratorType(collectionViewType(value)))
	iterator.Fields["__values"] = snapshot
	iterator.Fields["__index"] = Int(0)
	return iterator
}

func (vm *VM) newCollectionIterator(value Value) Value {
	iterator := collectionIterator(value)
	if len(collectionMembers(value)) > 0 && value.Ref != 0 {
		vm.beginCollectionTraversal(value)
		if value.Kind == ValueList {
			if vm.explicitListIterators == nil {
				vm.explicitListIterators = make(map[uint64]int)
			}
			vm.explicitListIterators[value.Ref]++
		}
		iterator.Fields["__collection"] = value
		iterator.Fields["__mutationEpoch"] = Int(int64(vm.collectionTraversalMutationEpochs[value.Ref]))
	}
	return iterator
}

func (vm *VM) releaseCollectionIterator(iterator Value) {
	collection, locked := iterator.Fields["__collection"]
	if !locked {
		return
	}
	key := collectionTraversalKey{kind: collection.Kind, ref: collection.Ref}
	if collection.Kind == ValueList {
		if vm.explicitListIterators[collection.Ref] <= 1 {
			delete(vm.explicitListIterators, collection.Ref)
		} else {
			vm.explicitListIterators[collection.Ref]--
		}
	}
	if vm.activeCollectionTraversals[key] <= 1 {
		delete(vm.activeCollectionTraversals, key)
		delete(vm.collectionTraversalMutationEpochs, key.ref)
	} else {
		vm.activeCollectionTraversals[key]--
	}
	delete(iterator.Fields, "__collection")
}
func collectionIteratorType(collectionType string) string {
	if elementType, ok := collectionElementType(collectionType); ok {
		return "Iterator<" + elementType + ">"
	}
	return "Iterator"
}

// iteratorStringElementError reports the native failure when an Iterator<String>
// view yields a non-String scalar. Native API 62.0 and 67.0: an Iterator of
// Integer (H1SI1, H1SI1-A), Long, Double, Decimal or Boolean (H1XS1-A..
// H1XS4-A) passed for an Iterator<String> parameter compiles, and next()
// throws "Invalid conversion from runtime type <T> to String". Other element
// types have no row and keep returning the element.
func iteratorStringElementError(iteratorType string, element Value) error {
	if element.Kind != ValueInt && element.Kind != ValueDecimal && element.Kind != ValueBool {
		return nil
	}
	elementType, ok := collectionElementType(iteratorType)
	if !ok || !strings.EqualFold(canonicalRuntimePlatformType(elementType), "String") {
		return nil
	}
	runtime := runtimeValueTypeName(element)
	if element.Kind == ValueDecimal && strings.EqualFold(element.Runtime, "Double") {
		runtime = "Double"
	}
	switch canonicalApexScalarType(runtime) {
	case "Integer", "Long", "Double", "Decimal", "Boolean":
		return newExceptionError("System.TypeException", "Invalid conversion from runtime type "+runtime+" to String")
	}
	return nil
}

// iteratorViewNextResult applies an Iterator<X> view to what a user class's
// next() returned. Native API 62.0 and 67.0 check the element only at this use
// site: a scalar read through Iterator<String> throws as the platform iterator
// does (H1TB6 and -A, like H1TB8 and H1XS1-A..H1XS4-A), and an Account read
// through Iterator<Contact> is assigned to a Contact without an exception and
// stays an Account (H1TB7 and -A: "next|true|false"). Other element types have
// no row and return the value unchanged.
func (vm *VM) iteratorViewNextResult(view string, value Value) (Value, error) {
	if collectionBase(view) != "Iterator" {
		return value, nil
	}
	if err := iteratorStringElementError(view, value); err != nil {
		return Null, err
	}
	element, ok := collectionElementType(view)
	if !ok || value.Kind != ValueObject || value.classInstance || !vm.isSObjectLikeType(value.Type) {
		return value, nil
	}
	element = strings.TrimPrefix(canonicalRuntimePlatformType(element), "Schema.")
	if strings.EqualFold(element, "SObject") || strings.EqualFold(element, value.Type) || !vm.isSObjectLikeType(element) {
		return value, nil
	}
	if value.Runtime == "" {
		value.Runtime = value.Type
	}
	value.Static = element
	return value, nil
}

func isIteratorValue(value Value) bool {
	return value.Kind == ValueObject && (strings.EqualFold(value.Type, "Iterator") ||
		hasPrefixFold(value.Type, "iterator<") ||
		hasPrefixFold(value.Type, "system.iterator<") ||
		strings.EqualFold(value.Type, "Database.QueryLocatorIterator") ||
		strings.EqualFold(value.Type, "Database.QueryLocatorChunkIterator"))
}
func (vm *VM) callIteratorMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	values, ok := receiver.Fields["__values"]
	if !ok || values.Kind != ValueList {
		return Null, receiver, false, true, fmt.Errorf("Iterator missing snapshot")
	}
	indexValue, ok := receiver.Fields["__index"]
	if !ok || indexValue.Kind != ValueInt {
		return Null, receiver, false, true, fmt.Errorf("Iterator missing index")
	}
	index := int(indexValue.Int)
	switch method {
	case "hasNext":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Iterator.hasNext expects 0 arguments")
		}
		return Bool(index < len(values.Coll.GetList())), receiver, false, true, nil
	case "next":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Iterator.next expects 0 arguments")
		}
		if index >= len(values.Coll.GetList()) {
			return Null, receiver, false, true, newExceptionError("NoSuchElementException", "Iterator has no more elements")
		}
		if err := iteratorStringElementError(receiver.Type, values.Coll.GetList()[index]); err != nil {
			return Null, receiver, false, true, err
		}
		receiver.Fields["__index"] = Int(int64(index + 1))
		member, _ := collectionElementType(collectionViewType(receiver))
		value, err := vm.readSequenceMember(member, values.Coll.GetList()[index])
		return value, receiver, true, true, err
	case "remove":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Iterator.remove expects 0 arguments")
		}
		return Null, receiver, false, true, unsupportedCallError("Iterator.remove")
	default:
		return Null, receiver, false, false, nil
	}
}
func (vm *VM) sortComparableValues(values []Value, result *Result) error {
	return vm.sortListValues(&Coll{List: append([]Value(nil), values...)}, values, result)
}

func (vm *VM) sortListValues(list *Coll, values []Value, result *Result) error {
	for _, value := range values {
		switch value.Kind {
		case ValueNull, ValueInt, ValueDecimal, ValueString, ValueBool:
		case ValueObject:
		default:
			return unsupportedCallError("List.sort for non-primitive comparable values")
		}
	}
	if listSortHasObjects(values) {
		return vm.sortApexComparableValues(list, values, result)
	}
	sort.SliceStable(values, func(i, j int) bool {
		return primitiveSortLess(values[i], values[j])
	})
	return nil
}

func primitiveSortLess(left, right Value) bool {
	if compare, ok := compareNullSortValues(left, right); ok {
		return compare < 0
	}
	if collectionNumericKind(left.Kind) && collectionNumericKind(right.Kind) {
		return collectionNumericLess(left, right)
	}
	if left.Kind != right.Kind {
		return collectionSortKindRank(left.Kind) < collectionSortKindRank(right.Kind)
	}
	switch left.Kind {
	case ValueInt:
		return left.Int < right.Int
	case ValueDecimal:
		return left.Decimal < right.Decimal
	case ValueString:
		return apexStringLess(left.Text, right.Text)
	case ValueBool:
		return !left.Bool && right.Bool
	default:
		return false
	}
}

// apexStringLess orders strings by UTF-16 code unit like String.compareTo. Go's
// byte order is code point order, which differs once supplementary characters
// meet U+E000..U+FFFF.
func apexStringLess(left, right string) bool {
	for i := 0; i < len(left) && i < len(right); i++ {
		if left[i] != right[i] {
			if left[i] < 0x80 && right[i] < 0x80 {
				return left[i] < right[i]
			}
			return compareApexStrings(left, right) < 0
		}
	}
	return len(left) < len(right)
}
func (vm *VM) sortValuesWithComparator(list *Coll, listType string, values []Value, comparator Value, result *Result) error {
	if comparator.Kind != ValueObject {
		return fmt.Errorf("List.sort comparator must be an object")
	}
	comparatorType := runtimeObjectType(comparator)
	if comparatorType == "" {
		return fmt.Errorf("List.sort comparator type is required")
	}
	if !vm.comparatorTypeImplementsInterface(comparatorType) {
		return unsupportedCallError("List.sort comparator without Comparator interface")
	}
	useCollator := stringCollator(listType, comparator, comparatorType)
	member, _ := collectionElementType(listType)
	var compare listCompare = func(left, right Value) (int64, error) {
		if useCollator && left.Kind == ValueString && right.Kind == ValueString {
			return collatorCompare(left.Text, right.Text), nil
		}
		return vm.compareValuesWithComparator(comparator, comparatorType, readMember(member, left, bindingRead), readMember(member, right, bindingRead), result)
	}
	return compare.sort(list, &Coll{List: values}, 0, len(values))
}

// A platform Collator supplies the comparison for a List of strings.
// NATIVE internal/apextest/testdata/conformance/collator_uuid_versions/org.tsv:2-3 istest 58.0, 59.0
func stringCollator(listType string, comparator Value, comparatorType string) bool {
	if comparator.classInstance || !strings.EqualFold(comparatorType, "Collator") {
		return false
	}
	element, ok := collectionElementType(listType)
	return ok && collectionBase(listType) == "List" && strings.EqualFold(element, "String")
}

func (vm *VM) typeImplementsComparable(typeName string) (bool, bool) {
	class, ok := vm.lookupClass(typeName)
	if !ok {
		return true, false
	}
	if strings.TrimSpace(class.SuperClass) == "" && len(class.Interfaces) == 1 {
		direct := vm.resolvedInterfaceName(class, class.Interfaces[0])
		base := strings.TrimSpace(direct)
		if unqualified, ok := stripLeadingSystemNamespace(base); ok {
			base = unqualified
		}
		if strings.EqualFold(base, "Comparable") {
			return true, false
		}
		if vm.comparableOnlyViaDirectChildInterface(class) {
			return true, true
		}
	}
	for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
		base, generic := genericBaseName(iface)
		if !generic {
			base = strings.TrimSpace(iface)
			if unqualified, ok := stripLeadingSystemNamespace(base); ok {
				base = unqualified
			}
		}
		if strings.EqualFold(base, "Comparable") {
			return true, false
		}
	}
	return false, false
}
func (vm *VM) comparableOnlyViaDirectChildInterface(class Class) bool {
	if class.PlatformType || strings.TrimSpace(class.SuperClass) != "" || len(class.Interfaces) != 1 {
		return false
	}
	direct := vm.resolvedInterfaceName(class, class.Interfaces[0])
	iface, ok := vm.lookupClass(direct)
	if !ok || !iface.IsInterface || len(iface.Interfaces) != 1 {
		return false
	}
	parent := vm.resolvedInterfaceName(iface, iface.Interfaces[0])
	if unqualified, ok := stripLeadingSystemNamespace(parent); ok {
		parent = unqualified
	}
	return strings.EqualFold(strings.TrimSpace(parent), "Comparable")
}

func sameComparableObjectTypes(values []Value, typeName string) bool {
	for _, value := range values {
		if value.Kind != ValueObject || !value.classInstance || !strings.EqualFold(runtimeObjectType(value), typeName) {
			return false
		}
	}
	return true
}

func (vm *VM) comparatorTypeImplementsInterface(typeName string) bool {
	class, ok := vm.lookupClass(typeName)
	if !ok {
		// Collator.getInstance returns a platform object, without a registered
		// VM class. Collator is a documented built-in Comparator.
		if unqualified, ok := stripLeadingSystemNamespace(typeName); ok {
			typeName = unqualified
		}
		return strings.EqualFold(typeName, "Collator")
	}
	for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
		base, generic := genericBaseName(iface)
		if !generic {
			base = strings.TrimSpace(iface)
			if unqualified, ok := stripLeadingSystemNamespace(base); ok {
				base = unqualified
			}
		}
		if strings.EqualFold(base, "Comparator") {
			return true
		}
	}
	return false
}
func (vm *VM) compareValuesWithComparator(comparator Value, comparatorType string, left, right Value, result *Result) (int64, error) {
	args := []Value{left, right}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(comparatorType, "compare", args)
	if ambiguous {
		return 0, vm.ambiguousOverloadError(comparatorType+".compare", args)
	}
	if !ok {
		return 0, unsupportedCallError("List.sort comparator without compare method")
	}
	value, err := vm.callMethodWithReceiver(target, comparator, args, result)
	if err != nil {
		return 0, err
	}
	switch value.Kind {
	case ValueInt:
		return value.Int, nil
	case ValueDecimal:
		return int64(value.Decimal), nil
	default:
		return 0, fmt.Errorf("%s returned %s, want Integer", target.Name, valueTypeName(value))
	}
}
func listSortHasObjects(values []Value) bool {
	for _, value := range values {
		if value.Kind == ValueObject {
			return true
		}
	}
	return false
}
func (vm *VM) sortApexComparableValues(list *Coll, values []Value, result *Result) error {
	const notComparable = "One or more of the items in this list is not Comparable."

	hasSObject := false
	hasComparable := false
	hasPlatformComparable := false
	blobCount := 0
	nonNullCount := 0
	// Once the list is heterogeneous it cannot become homogeneous later in this pass.
	preserveIndirectComparable := false
	for _, value := range values {
		if value.Kind == ValueNull {
			continue
		}
		nonNullCount++
		if value.Kind != ValueObject {
			// Ids can be represented as typed strings or platform scalar objects.
			// Keep the original values and compare their shared Id text.
			if _, id := typedIDValueText(value); id && sortIDValues(values) {
				return nil
			}
			// NATIVE List<Object> holding an Id and a String sorts without error
			// g2p_vmcore/org.tsv:71 anonymous 62.0.
			if _, id := typedIDValueText(value); id && sortIDAndStringValues(values) {
				return nil
			}
			return unsupportedCallError("List.sort for mixed primitive and Comparable values")
		}
		runtimeType := runtimeObjectType(value)
		if vm.isSortableSObjectValue(value) {
			hasSObject = true
			continue
		}
		if !value.classInstance && strings.EqualFold(runtimeType, "Blob") {
			blobCount++
		}
		if isSortablePlatformValue(value) {
			hasPlatformComparable = true
			continue
		}
		if _, ok, ambiguous := vm.resolveInstanceMethodForArgs(runtimeType, "compareTo", []Value{value}); ambiguous {
			return vm.ambiguousOverloadError(runtimeType+".compareTo", []Value{value})
		} else if !ok {
			if len(values) > 1 {
				if _, enum := vm.resolveEnumClass(runtimeType); enum {
					return newExceptionError("System.ListException", notComparable)
				}
				class, known := vm.lookupClass(runtimeType)
				if known && !class.PlatformType && len(class.Interfaces) == 0 &&
					strings.TrimSpace(class.SuperClass) == "" && sameComparableObjectTypes(values, runtimeType) {
					return newExceptionError("System.ListException", notComparable)
				}
			}
			return unsupportedCallError("List.sort for non-primitive comparable values")
		}
		if len(values) > 1 {
			comparable, indirect := vm.typeImplementsComparable(runtimeType)
			if !comparable {
				// A compareTo method alone does not make a class Comparable.
				return newExceptionError("System.ListException", notComparable)
			}
			if indirect && !preserveIndirectComparable {
				if sameComparableObjectTypes(values, runtimeType) {
					return newExceptionError("System.ListException", notComparable)
				}
				preserveIndirectComparable = true
			}
		}
		hasComparable = true
	}
	// Two or more Blobs have no natural order. Null ordering alone needs no
	// comparison, and a single Blob among other types keeps type-name ordering.
	if blobCount > 1 && blobCount == nonNullCount {
		return newExceptionError("System.ListException", notComparable)
	}
	kinds := 0
	if hasSObject {
		kinds++
	}
	if hasComparable {
		kinds++
	}
	if hasPlatformComparable {
		kinds++
	}
	if kinds > 1 {
		return unsupportedCallError("List.sort for mixed object comparable values")
	}
	if hasComparable {
		var compare listCompare = func(left, right Value) (int64, error) {
			if order, ok := compareNullSortValues(left, right); ok {
				return int64(order), nil
			}
			return vm.compareApexComparableValues(left, right, result)
		}
		return compare.sort(list, &Coll{List: values}, 0, len(values))
	}
	sort.SliceStable(values, func(i, j int) bool {
		if compare, ok := compareNullSortValues(values[i], values[j]); ok {
			return compare < 0
		}
		if hasSObject {
			return compareSObjectSortValues(values[i], values[j]) < 0
		}
		return comparePlatformSortValues(values[i], values[j]) < 0
	})
	return nil
}
func sortIDValues(values []Value) bool {
	for _, value := range values {
		if value.Kind != ValueNull {
			if _, ok := typedIDValueText(value); !ok {
				return false
			}
		}
	}
	sort.SliceStable(values, func(i, j int) bool {
		left, right := values[i], values[j]
		if compare, ok := compareNullSortValues(left, right); ok {
			return compare < 0
		}
		leftID, _ := typedIDValueText(left)
		rightID, _ := typedIDValueText(right)
		return leftID < rightID
	})
	return true
}

func compareNullSortValues(left, right Value) (int, bool) {
	if left.Kind == ValueNull && right.Kind == ValueNull {
		return 0, true
	}
	if left.Kind == ValueNull {
		return -1, true
	}
	if right.Kind == ValueNull {
		return 1, true
	}
	return 0, false
}
func isSortablePlatformValue(value Value) bool {
	if value.Kind != ValueObject {
		return false
	}
	runtimeType := runtimeObjectType(value)
	return strings.EqualFold(runtimeType, "SelectOption") || platformScalarObject(runtimeType)
}
func comparePlatformSortValues(left, right Value) int {
	if cmp := strings.Compare(strings.ToLower(runtimeObjectType(left)), strings.ToLower(runtimeObjectType(right))); cmp != 0 {
		return cmp
	}
	if strings.EqualFold(runtimeObjectType(left), "SelectOption") && strings.EqualFold(runtimeObjectType(right), "SelectOption") {
		if cmp := strings.Compare(selectOptionSortText(left, "label"), selectOptionSortText(right, "label")); cmp != 0 {
			return cmp
		}
		return strings.Compare(selectOptionSortText(left, "value"), selectOptionSortText(right, "value"))
	}
	if leftText, ok := platformScalarObjectText(left); ok {
		if rightText, ok := platformScalarObjectText(right); ok {
			return strings.Compare(leftText, rightText)
		}
	}
	return strings.Compare(sObjectStableSortKey(left), sObjectStableSortKey(right))
}
func selectOptionSortText(value Value, field string) string {
	_, fieldValue, ok := objectFieldValue(value, field)
	if !ok {
		return ""
	}
	return strings.ToLower(fieldValue.String())
}
func (vm *VM) isSortableSObjectValue(value Value) bool {
	if value.Kind != ValueObject {
		return false
	}
	runtimeType := runtimeObjectType(value)
	// A source package may legally contain a namespaced class whose short name
	// matches a standard object (for example Schema.Profile). Query values still
	// carry the unqualified object name, so resolve the concrete object before
	// applying the user-class shadowing guard.
	if !strings.Contains(runtimeType, ".") && vm.isSObjectType(runtimeType) {
		return true
	}
	if vm.userClassShadowsSObjectType(runtimeType) {
		return false
	}
	return vm.isSObjectLikeType(runtimeType)
}
func compareSObjectSortValues(left, right Value) int {
	if cmp := strings.Compare(strings.ToLower(runtimeObjectType(left)), strings.ToLower(runtimeObjectType(right))); cmp != 0 {
		return cmp
	}
	if leftName, rightName, ok := sObjectSortFieldPair(left, right, "Name"); ok {
		return strings.Compare(leftName, rightName)
	}
	if leftLabel, rightLabel, ok := sObjectSortFieldPair(left, right, "MasterLabel"); ok {
		return strings.Compare(leftLabel, rightLabel)
	}
	if leftDeveloperName, rightDeveloperName, ok := sObjectSortFieldPair(left, right, "DeveloperName"); ok {
		return strings.Compare(leftDeveloperName, rightDeveloperName)
	}
	if leftID, rightID, ok := sObjectSortFieldPair(left, right, "Id"); ok {
		return strings.Compare(leftID, rightID)
	}
	return strings.Compare(sObjectStableSortKey(left), sObjectStableSortKey(right))
}
func sObjectSortFieldPair(left, right Value, field string) (string, string, bool) {
	_, leftValue, leftOK := objectFieldValue(left, field)
	_, rightValue, rightOK := objectFieldValue(right, field)
	if !leftOK || !rightOK || leftValue.Kind == ValueNull || rightValue.Kind == ValueNull {
		return "", "", false
	}
	return leftValue.String(), rightValue.String(), true
}
func sObjectStableSortKey(value Value) string {
	fields := make([]string, 0, len(value.Fields))
	for field := range value.Fields {
		if isInternalSObjectField(field) {
			continue
		}
		fields = append(fields, field)
	}
	sort.Strings(fields)
	var out strings.Builder
	for _, field := range fields {
		out.WriteString(strings.ToLower(field))
		out.WriteByte('=')
		out.WriteString(value.Fields[field].String())
		out.WriteByte(';')
	}
	return out.String()
}
func (vm *VM) compareApexComparableValues(left, right Value, result *Result) (int64, error) {
	if left.Kind != ValueObject {
		return 0, unsupportedCallError("List.sort for mixed primitive and Comparable values")
	}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(runtimeObjectType(left), "compareTo", []Value{right})
	if ambiguous {
		return 0, vm.ambiguousOverloadError(runtimeObjectType(left)+".compareTo", []Value{right})
	}
	if !ok {
		return 0, unsupportedCallError("List.sort for non-primitive comparable values")
	}
	value, err := vm.callMethodWithReceiver(target, left, []Value{right}, result)
	if err != nil {
		return 0, err
	}
	switch value.Kind {
	case ValueInt:
		return value.Int, nil
	case ValueDecimal:
		return int64(value.Decimal), nil
	default:
		return 0, fmt.Errorf("%s returned %s, want Integer", target.Name, valueTypeName(value))
	}
}
func collectionNumericKind(kind ValueKind) bool {
	return kind == ValueInt || kind == ValueDecimal
}
func collectionNumericValue(value Value) float64 {
	if value.Kind == ValueInt {
		return float64(value.Int)
	}
	return value.Decimal
}
func collectionNumericLess(left, right Value) bool {
	if _, handled := signedDoubleZeroEqual(left, right); handled {
		// Native List.sort orders Double -0.0 before 0.0.
		return math.Signbit(left.Decimal) && !math.Signbit(right.Decimal)
	}
	leftRat, leftOK := valueDecimalRat(left)
	rightRat, rightOK := valueDecimalRat(right)
	if leftOK && rightOK {
		return leftRat.Cmp(rightRat) < 0
	}
	return collectionNumericValue(left) < collectionNumericValue(right)
}
func collectionSortKindRank(kind ValueKind) int {
	switch kind {
	case ValueBool:
		return 0
	case ValueInt, ValueDecimal:
		return 1
	case ValueString:
		return 2
	default:
		return 3
	}
}
func valueFromMapKey(key string) Value {
	if strings.HasPrefix(key, string(ValueObject)+":") {
		rest := strings.TrimPrefix(key, string(ValueObject)+":")
		typeName, text, ok := strings.Cut(rest, ":")
		if ok && strings.EqualFold(typeName, "Schema.SObjectType") {
			return sObjectTypeToken(text)
		}
		if ok && strings.EqualFold(typeName, "Schema.SObjectField") {
			objectName, fieldName, hasField := strings.Cut(text, ".")
			if hasField {
				return sObjectFieldToken(objectName, fieldName)
			}
		}
		if ok && strings.EqualFold(typeName, "Schema.ChildRelationship") {
			relationshipName, rest, hasRelationship := strings.Cut(text, "|")
			childName, fieldName, hasField := strings.Cut(rest, "|")
			if hasRelationship && hasField {
				value := Object("Schema.ChildRelationship")
				value.Fields["relationshipName"] = String(relationshipName)
				value.Fields["childSObject"] = sObjectTypeToken(childName)
				value.Fields["field"] = sObjectFieldToken(childName, fieldName)
				value.Fields["cascadeDelete"] = Bool(false)
				value.Fields["restrictedDelete"] = Bool(false)
				return value
			}
		}
		if ok && strings.EqualFold(typeName, "Type") {
			return Value{Kind: ValueObject, Type: "Type", Text: text}
		}
		if ok && platformScalarObject(typeName) {
			if strings.EqualFold(typeName, "Date") {
				if day, suffix, found := strings.Cut(text, ":"); found {
					if seconds, err := strconv.ParseInt(suffix, 10, 64); err == nil {
						date := platformScalar("Date", day)
						date.Fields[dateSecondOfDayField] = Int(seconds)
						return date
					}
				}
			}
			return platformScalar(typeName, text)
		}
		if ok && typeName != "" {
			value := Value{Kind: ValueObject, Type: typeName, Text: text, Fields: make(map[string]Value)}
			if looksLikeID(text) {
				value.Fields["Id"] = String(text)
			}
			return value
		}
	}
	kind, text, ok := strings.Cut(key, ":")
	if !ok {
		return String(key)
	}
	switch ValueKind(kind) {
	case ValueNull:
		return Null
	case ValueInt:
		var parsed int64
		if _, err := fmt.Sscan(text, &parsed); err == nil {
			return Int(parsed)
		}
	case ValueDecimal:
		var parsed float64
		if _, err := fmt.Sscan(text, &parsed); err == nil {
			return Decimal(parsed)
		}
	case ValueBool:
		return Bool(strings.EqualFold(text, "true"))
	case ValueString:
		return String(text)
	}
	return String(text)
}

// sortIDAndStringValues orders a list of nulls, Ids and Strings by text, nulls first.
func sortIDAndStringValues(values []Value) bool {
	text := func(value Value) (string, bool) {
		if id, ok := typedIDValueText(value); ok {
			return id, true
		}
		if value.Kind == ValueString {
			return value.Text, true
		}
		return "", false
	}
	for _, value := range values {
		if value.Kind != ValueNull {
			if _, ok := text(value); !ok {
				return false
			}
		}
	}
	sort.SliceStable(values, func(i, j int) bool {
		left, right := values[i], values[j]
		if compare, ok := compareNullSortValues(left, right); ok {
			return compare < 0
		}
		leftText, _ := text(left)
		rightText, _ := text(right)
		return leftText < rightText
	})
	return true
}
