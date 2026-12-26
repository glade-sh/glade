package vm

import (
	"maps"
	"os"
	"reflect"
	"unsafe"

	"github.com/glade-sh/glade/internal/storage"
)

var recordPathMode = os.Getenv("GLADE_RECORD_PATH")

var (
	recordPathOff    = recordPathMode == "off"
	recordPathVerify = recordPathMode == "verify"
)

// SetRecordPathVerification makes every shortcut on the way between records
// and values also take the long way and panic when the results differ. The
// package tests turn it on.
func SetRecordPathVerification(on bool) (restore func()) {
	previous := recordPathVerify
	recordPathVerify = on
	names, tokens := storage.SetNameVerification(on), storage.SetRecordsTokenVerification(on)
	return func() { recordPathVerify = previous; names(); tokens() }
}

// recordCopyWalk looks through the variables in scope for a copy of a record
// that keeps its fields in a map of its own. Before a save, such copies give
// the record the fields it lacks. Nearly always every copy of a record shares
// one map, and then there is nothing to give.
//
// Each container is read once, however many ways lead to it. The merge reads
// it once for every way, because the order in which copies disagree counts.
type recordCopyWalk struct {
	fields map[uint64]unsafe.Pointer // the field map of each record, by reference
	inside bool                      // look inside the records themselves
	seen   map[containerStorage]struct{}
}

type containerStorage struct {
	data   unsafe.Pointer
	length int
}

const maxKeptContainers = 4096

func fieldMapPointer(fields map[string]Value) unsafe.Pointer {
	return reflect.ValueOf(fields).UnsafePointer()
}

// recordsShareFields reports whether every copy in scope of the records among
// values has the same field map as the record. A record without a field map
// is never reported.
func (vm *VM) recordsShareFields(values []Value) bool {
	if recordPathOff || !vm.recordsShareFieldsOnce(values) {
		return false
	}
	if recordPathVerify {
		vm.verifyRecordsShareFields(values)
	}
	return true
}

func (vm *VM) recordsShareFieldsOnce(values []Value) bool {
	walk := &vm.recordCopies
	defer walk.reset()
	for i := range values {
		value := &values[i]
		if value.Kind != ValueObject || value.Ref == 0 || !vm.isSObjectLikeType(value.Type) {
			continue
		}
		if value.Fields == nil {
			return false
		}
		if walk.fields == nil {
			walk.fields = make(map[uint64]unsafe.Pointer)
		}
		fields := fieldMapPointer(value.Fields)
		if other, twice := walk.fields[value.Ref]; twice && other != fields {
			return false
		}
		walk.fields[value.Ref] = fields
	}
	if len(walk.fields) == 0 {
		return true
	}
	// The merge of a single record does not look inside its copies.
	walk.inside = len(values) > 1
	if walk.foundInMap(vm.Globals) {
		return false
	}
	for _, scope := range vm.suspendedScopes() {
		if walk.foundInMap(scope) {
			return false
		}
	}
	return true
}

func (w *recordCopyWalk) reset() {
	if len(w.seen) > maxKeptContainers {
		w.seen = nil
	}
	if len(w.fields) > maxKeptContainers {
		w.fields = nil
	}
	clear(w.fields)
	clear(w.seen)
}

func (w *recordCopyWalk) first(data unsafe.Pointer, length int) bool {
	key := containerStorage{data, length}
	if _, known := w.seen[key]; known {
		return false
	}
	if w.seen == nil {
		w.seen = make(map[containerStorage]struct{})
	}
	w.seen[key] = struct{}{}
	return true
}

func (w *recordCopyWalk) foundInMap(values map[string]Value) bool {
	if len(values) == 0 {
		return false
	}
	if len(values) == 1 {
		// The usual form of an Id or a Date: nothing to look into.
		if text, ok := values["value"]; ok && text.Kind == ValueString {
			return false
		}
	}
	if !w.first(fieldMapPointer(values), len(values)) {
		return false
	}
	for _, value := range values {
		switch value.Kind {
		case ValueObject, ValueList, ValueSet, ValueMap:
			if w.found(&value) {
				return true
			}
		}
	}
	return false
}

func (w *recordCopyWalk) foundInList(values []Value) bool {
	if len(values) == 0 || !w.first(unsafe.Pointer(unsafe.SliceData(values)), len(values)) {
		return false
	}
	for i := range values {
		if w.found(&values[i]) {
			return true
		}
	}
	return false
}

func (w *recordCopyWalk) found(value *Value) bool {
	switch value.Kind {
	case ValueObject:
		if fields, wanted := w.fields[value.Ref]; wanted {
			if fieldMapPointer(value.Fields) != fields {
				return true
			}
			if !w.inside {
				return false
			}
		}
		return w.foundInMap(value.Fields)
	case ValueList:
		return w.foundInList(value.Coll.GetList())
	case ValueSet:
		return w.foundInList(value.Coll.GetSet())
	case ValueMap:
		return w.foundInMap(value.Coll.GetMap()) || w.foundInMap(value.Coll.GetMapKeys())
	}
	return false
}

// verifyRecordsShareFields runs the merge that recordsShareFields made
// needless and panics when it changes a record.
func (vm *VM) verifyRecordsShareFields(values []Value) {
	var index map[uint64]Value
	if len(values) > 1 {
		index = vm.sObjectAliasMergeIndexForRefs(vm.sObjectAliasRefsForDMLList(values))
	}
	for _, value := range values {
		if value.Kind != ValueObject || value.Ref == 0 || !vm.isSObjectLikeType(value.Type) {
			continue
		}
		before := maps.Clone(value.Fields)
		if copied, ok := index[value.Ref]; ok {
			mergeSObjectFieldsInto(&value, copied)
		} else {
			value = vm.mergeSObjectAliasFieldsByPath(value)
		}
		if len(value.Fields) != len(before) {
			panic("a copy of a record holds a field that the record lacks")
		}
		for name, field := range value.Fields {
			if old, ok := before[name]; !ok || old.Kind != field.Kind {
				panic("a copy of a record changes one of its fields")
			}
		}
	}
}
