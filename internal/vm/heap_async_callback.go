package vm

import (
	"math"
	"math/big"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

// Heap of batch and scheduled callbacks that a saved test delivers, and of the
// platform classes its transaction loads. Every size here is a native reading
// from internal/apextest/testdata/conformance/async_callback_heap/org.tsv, equal
// at API 50.0 through 68.0.
const (
	// The job, its BatchableContext and the scope's element type.
	savedBatchContextSize  = 70
	savedBatchStatefulSize = 18
	// A QueryLocator's execute keeps one slot for the cursor.
	savedBatchCursorSize         = 4
	savedSchedulableContextSize  = 21
	heapSharingFrameMinAPI       = 50
	heapDecimalScopeSize         = 36
	heapDatetimeScopeSize        = 104
	heapIDScopeSize              = 22
	heapScalarScopeSize          = 8
	heapDecimalScopeWordBits     = 32
	heapDecimalScopeWordSize     = 4
	heapSObjectScopeTypeBaseSize = 13
	// An Integer, Boolean, Date or Datetime record field, and a Decimal one
	// before its words.
	heapRecordScalarSize  = 4
	heapRecordDecimalSize = 32
	// What the first instance call holds, a call from anonymous Apex into a class,
	// and each constructor frame from API 67.0.
	heapInstanceCallSize     = 6
	heapAnonymousCallSize    = 5
	heapConstructorFrameSize = 9
)

// heapLibrarySizes is what the first use of a platform class leaves on the heap
// of its transaction, callbacks delivered by Test.stopTest included.
var heapLibrarySizes = map[string]int{
	"accesslevel":       54,
	"assert":            51,
	"crypto":            87,
	"encodingutil":      15,
	"featuremanagement": 21,
	"json":              24,
	"network":           34,
	"request":           1021,
	"site":              162,
	"timezone":          21,
	"type":              39,
	"url":               73,
	"userinfo":          105,
	"uuid":              21,
}

// loadHeapLibrary records the first use of a platform class.
func (vm *VM) loadHeapLibrary(name string) {
	entry := vm.testExecutionEntry
	if entry == nil || entry.heapClass == "" || entry.heapLibraries[name] {
		return
	}
	if entry.heapLibraries == nil {
		entry.heapLibraries = make(map[string]bool)
	}
	entry.heapLibraries[name] = true
	entry.heapBase += heapLibrarySizes[name]
}

// loadHeapLibraryCall records the platform classes a static call uses. The
// callee has already failed to name a project class.
func (vm *VM) loadHeapLibraryCall(callee string) {
	entry := vm.testExecutionEntry
	if entry == nil || entry.heapClass == "" {
		return
	}
	callee = strings.TrimPrefix(callee, "System.")
	className, method, ok := strings.Cut(callee, ".")
	if !ok || strings.Contains(method, ".") {
		return
	}
	name := strings.ToLower(className)
	method = strings.ToLower(method)
	switch name {
	case "json":
		switch method {
		case "serialize", "serializepretty", "deserializeuntyped":
		case "deserialize", "deserializestrict":
			vm.loadHeapLibrary("type")
		default:
			return
		}
	case "test":
		if method == "calculatepermissionsetgroup" {
			vm.loadTestHeap()
		}
		return
	case "type":
		if method != "forname" {
			return
		}
	case "userinfo":
		if method == "gettimezone" {
			vm.loadHeapLibrary("timezone")
		}
	default:
		if heapLibrarySizes[name] == 0 {
			return
		}
	}
	vm.loadHeapLibrary(name)
}

func (vm *VM) loadHeapDMLMode(mode ir.DMLMode) {
	if mode != ir.DMLModeDefault {
		vm.loadHeapLibrary("accesslevel")
	}
}

// savedBatchHeap is what the platform holds for a batch callback besides the
// receiver. scope is the list handed to execute, as the platform built it.
type savedBatchHeap struct {
	context int
	scope   Value
}

func (vm *VM) savedBatchContext(job AsyncJob, stateful bool) savedBatchHeap {
	if entry := vm.testExecutionEntry; entry == nil || entry.heapClass == "" {
		return savedBatchHeap{}
	}
	size := savedBatchContextSize + batchScopeTypeSize(vm.databaseBatchableItemType(job.Object))
	if stateful {
		size += savedBatchStatefulSize
	}
	return savedBatchHeap{context: size}
}

// inSavedCallback reports any frame of a callback a saved test delivered.
func (vm *VM) inSavedCallback() bool {
	entry := vm.testExecutionEntry
	return entry != nil && entry.heapClass != "" && entry.asyncHeap != nil
}

// callbackRecordFields prices a record's fields as a callback holds them: those
// Apex assigned, the Id an insert returned, or the non-null fields a query
// selected. Glade's own markers and defaults are not on the native heap.
func callbackRecordFields(record Value, seen *heapVisitSet) int {
	_, queried := record.Fields[sobjectQueriedFieldsField]
	inserted := dmlAccessibleSObject(record)
	total, first := 0, len(seen.queue)
	for key, item := range record.Fields {
		switch {
		case isInternalSObjectField(key) || isDefaultedSObjectField(record, key):
			continue
		case inserted:
			if !strings.EqualFold(key, "Id") && !isExplicitSObjectField(record, key) {
				continue
			}
		case queried:
			if item.Kind == ValueNull || !heapContainerField(item) && !strings.EqualFold(key, "Id") && !isExplicitSObjectField(record, key) &&
				!queriedSObjectFieldsMapIncludes(record.Fields[sobjectQueriedFieldsField], key) {
				continue
			}
		}
		if text, ok := idValueText(item); ok && (heapIDHandle(item) || strings.EqualFold(key, "Id") || isReferenceFieldName(key) && storage.ValidateID(storage.ID(text)) == nil) {
			// Every record holds its own copy of an Id, unless a counted String
			// was made from it.
			total += heapSlotSize + len(key) + heapRecordIDSize
			if seen.countedString(text) {
				total -= len(text)
			}
			continue
		}
		total += heapSlotSize + len(key) + recordFieldSize(heapFieldValue(record, item), seen)
		seen.nameQueued(key)
	}
	seen.sortQueued(first)
	return total
}

func isReferenceFieldName(key string) bool {
	return hasSuffixFold(key, "Id") || hasSuffixFold(key, "__c")
}

func heapContainerField(v Value) bool {
	return heapContainerKind(v.Kind) && !platformScalarObject(v.Type)
}

func recordFieldSize(v Value, seen *heapVisitSet) int {
	switch {
	case v.Kind == ValueBool, v.Kind == ValueInt && v.Type != "Long":
		return heapRecordScalarSize
	case v.Kind == ValueDecimal && !isFloatBackedDecimal(v):
		return heapRecordDecimalSize + heapDecimalScopeWordSize*decimalWords(v)
	case v.Kind == ValueObject && !v.classInstance && (strings.EqualFold(v.Type, "Date") || strings.EqualFold(v.Type, "Datetime")):
		return heapRecordScalarSize
	case v.Kind == ValueString && !heapIDHandle(v) && seen.nativeValues:
		// A text something else counted is free, but the record does not make
		// its own text free for the values that follow.
		if seen.countedString(v.Text) {
			return 0
		}
		return len(v.Text)
	}
	return approxValueSizeSeen(v, seen)
}

// retainFinishedTestHeap keeps a saved test's transaction heap for callbacks
// delivered after its method returned. No frame of theirs is the test's own.
func (vm *VM) retainFinishedTestHeap() func() {
	finished := vm.finishedTestEntry
	if finished == nil || finished.heapClass == "" || vm.testExecutionEntry != nil {
		return func() {}
	}
	entry := *finished
	entry.depth, entry.asyncHeap = math.MaxInt32, nil
	vm.testExecutionEntry = &entry
	return func() { vm.testExecutionEntry = nil }
}

// batchScopeTypeSize is the scope's element type as the batch retains it.
func batchScopeTypeSize(itemType string) int {
	itemType = canonicalRuntimePlatformType(itemType)
	switch strings.ToLower(itemType) {
	case "string", "double", "object":
		return 3
	case "integer", "boolean":
		return 4
	case "long", "datetime":
		return 5
	case "decimal", "id":
		return 7
	case "date":
		return 22
	}
	return heapSObjectScopeTypeBaseSize + len(itemType)
}

// batchScopeHeap prices the scope before the roots are walked. The platform's
// own list stores its scalars apart from the Apex heap's strings and slots. The
// first change makes it an ordinary Apex list.
func (vm *VM) batchScopeHeap(seen *heapVisitSet) int {
	entry := vm.testExecutionEntry
	scope := vm.savedBatch.scope
	if entry == nil || entry.asyncHeap == nil || scope.Ref == 0 {
		return 0
	}
	current := scope
	for _, frame := range [...]map[string]Value{vm.Globals, entry.asyncHeap.frame} {
		if v, ok := heapListWithRef(frame, scope.Ref); ok {
			current = v
			break
		}
	}
	if !sameScopeElements(scope.Coll.GetList(), current.Coll.GetList()) {
		return approxValueSizeSeen(current, seen)
	}
	if seen.visited(current, heapListBit) {
		return 0
	}
	total := heapHandleSize
	for _, item := range current.Coll.GetList() {
		total += batchScopeElementSize(item, seen)
	}
	return total
}

func heapListWithRef(frame map[string]Value, ref uint64) (Value, bool) {
	for _, v := range frame {
		if v.Kind == ValueList && v.Ref == ref {
			return v, true
		}
	}
	return Value{}, false
}

func sameScopeElements(a, b []Value) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Kind != b[i].Kind || a[i].Type != b[i].Type {
			return false
		}
		if a[i].Ref != 0 || b[i].Ref != 0 {
			if a[i].Ref != b[i].Ref {
				return false
			}
		} else if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

func batchScopeElementSize(item Value, seen *heapVisitSet) int {
	switch item.Kind {
	case ValueNull:
		return 0
	case ValueInt, ValueBool:
		return heapScalarScopeSize
	case ValueString:
		if heapIDHandle(item) {
			seen.visitID(item)
			return heapIDScopeSize
		}
		if item.Text != "" {
			seen.visitString(item.Text)
		}
		return heapHandleSize + len(item.Text)
	case ValueDecimal:
		if isFloatBackedDecimal(item) {
			return heapScalarScopeSize
		}
		return heapDecimalScopeSize + heapDecimalScopeWordSize*decimalWords(item)
	case ValueObject:
		if item.classInstance {
			break
		}
		size := 0
		switch strings.ToLower(item.Type) {
		case "date":
			size = heapScalarScopeSize
		case "datetime":
			size = heapDatetimeScopeSize
		case "id":
			size = heapIDScopeSize
		}
		if size != 0 {
			if item.Ref != 0 {
				seen.visitRef(item.Ref, heapObjectBit)
			}
			return size
		}
	}
	return heapSlotSize + approxValueSizeSeen(item, seen)
}

// decimalWords counts the 32-bit words of a Decimal's unscaled value.
func decimalWords(v Value) int {
	digits := strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, v.String())
	unscaled, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return 1
	}
	return (unscaled.BitLen() + heapDecimalScopeWordBits - 1) / heapDecimalScopeWordBits
}

// declaresSharing reports a class whose own declaration names a sharing mode.
func declaresSharing(class *Class) bool {
	return methodHasModifier(class.Modifiers, "with sharing") ||
		methodHasModifier(class.Modifiers, "without sharing") ||
		methodHasModifier(class.Modifiers, "inherited sharing")
}

// methodHeapFrameCost is one call frame. From API 67.0 every frame holds its
// sharing mode; before that only frames of a class that declares one do.
func methodHeapFrameCost(method *Method) int {
	if method.declaredSharing && (apexversion.Range{Since: heapSharingFrameMinAPI, Until: heapFrameMinAPI}).Allows(method.APIVersion) {
		return heapFrameSize
	}
	return heapFrameCost(method.APIVersion)
}

// heapInstanceFrameOf counts one call as an instance frame, and as a constructor
// frame that holds its own footprint.
func heapInstanceFrameOf(method *Method, receiver Value) (instance, constructor int) {
	if method.IsStatic || receiver.Kind != ValueObject {
		return 0, 0
	}
	if method.IsConstructor && methodHeapFrameCost(method) != 0 && explicitConstructorChain(*method) != "this" {
		return 1, 1
	}
	return 1, 0
}

// heapIDHandle reports an Id value, a four-byte handle on the Apex heap.
func heapIDHandle(v Value) bool {
	return v.Type == "Id" && !v.classInstance && (v.Kind == ValueObject || v.Kind == ValueString && v.Text != "")
}

// heapIDKeyOf identifies an Id made from text apart from the text itself.
func heapIDKeyOf(text string) heapStringKey {
	return heapStringKey{ptr: heapStringKeyOf(text).ptr, n: -1}
}

// visitID reports whether a sample already counted this Id value.
func (s *heapVisitSet) visitID(v Value) bool {
	if v.Kind == ValueObject && v.Ref == 0 {
		return false
	}
	if s.account != nil && s.account.nodes[heapPartOf(v)] != nil {
		return true
	}
	if v.Kind == ValueString {
		return s.visitStringKey(heapIDKeyOf(v.Text))
	}
	return s.visitRef(v.Ref, heapObjectBit)
}

// heapFieldValue is a record field as the heap holds it. A record keeps an Id as
// text; reading it into an Id variable makes the four-byte value.
func heapFieldValue(owner, v Value) Value {
	if owner.classInstance || !heapIDHandle(v) {
		return v
	}
	if v.Kind == ValueString {
		return String(v.Text)
	}
	if text, ok := v.Fields["value"]; ok && text.Kind == ValueString {
		return text
	}
	return v
}
