package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

// NATIVE heap_job_integer jobLocalX/jobNamedX versus jobConstX/jobAddedX,
// async_callback_heap b2lt/q2lt/s2lt/x2lt. Give a shared Integer an
// identity only when a field is copied directly. A Ref would make alias replacement treat
// a number as an object. Assignment of a computed value replaces the marker.
func (vm *VM) sampleScalarCopy(expr ir.Expr, typ string, v Value) Value {
	if expr.Kind != ir.ExprVariable || vm.heapLoops.trigger != nil || !vm.limitCaps.nativeDefaults || (!vm.samplesSavedObjects() && !vm.inSavedCallback()) {
		return v
	}
	root, field, dotted := strings.Cut(expr.Name, ".")
	actual, local := vm.lookupGlobalName(root)
	if !dotted && local {
		// One local copied to another costs a second Integer.
		// NATIVE async_callback_heap/org.tsv:759-760 int2t
		return v
	}
	owner := vm.Globals["this"]
	if dotted {
		if !local && !strings.EqualFold(root, "this") {
			return v
		}
		if local {
			owner = vm.Globals[actual]
		}
	} else {
		field = root
	}
	if owner.Kind != ValueObject || owner.fieldsShared {
		return v
	}
	key, item, ok := objectFieldValue(owner, field)
	if !ok {
		return v
	}
	if v.Kind == ValueInt && owner.classInstance && item.Kind == ValueInt && !isLongIntValue(item) && !isLongIntValue(v) && item.Int == v.Int && strings.EqualFold(typ, "Integer") {
		if item.optionalChecked == nil {
			item.optionalChecked = new(bool)
			owner.Fields[key] = item
		}
		v.optionalChecked = item.optionalChecked
		vm.testExecutionEntry.heapSharedScalars = true
	}
	// NATIVE heap_saved_ids allReadsX. Only a direct saved Id read makes
	// a new handle. Its String view belongs to the stored Id.
	if dotted && strings.EqualFold(key, "Id") && !owner.classInstance && dmlAccessibleSObject(owner) && vm.samplesSavedObjects() {
		switch {
		case strings.EqualFold(typ, "Id") && heapIDHandle(v):
			v.optionalChecked = new(bool)
			vm.testExecutionEntry.heapSharedScalars = true
		case strings.EqualFold(typ, "String") && v.Kind == ValueString && owner.Ref != 0:
			e := vm.testExecutionEntry
			if e.heapSavedIDs == nil {
				e.heapSavedIDs = make(map[uint64]string)
			}
			if display, exists := e.heapSavedIDs[owner.Ref]; exists && display == v.Text {
				v.Text = display
			}
			e.heapSavedIDs[owner.Ref] = v.Text
			e.heapSharedScalars = true
		}
	}
	return v
}

// NATIVE heap_map_copies integerClonec, objectCopycXX. Shallow copies
// preserve the marker, a subsequent put installs a different one.
func (vm *VM) mapInteger(v Value) Value {
	if v.Kind == ValueInt && !isLongIntValue(v) && v.optionalChecked == nil && vm.samplesSavedObjects() {
		v.optionalChecked = new(bool)
		vm.testExecutionEntry.heapSharedScalars = true
	}
	return v
}

func (s *heapVisitSet) sharedScalar(v Value) bool {
	if !s.nativeValues || s.enforcing || s.trigger != nil || v.optionalChecked == nil || v.optionalChecked == &literalMarker {
		return false
	}
	if s.scalarIDs == nil {
		s.scalarIDs = map[*bool]bool{}
	}
	counted := s.scalarIDs[v.optionalChecked]
	s.scalarIDs[v.optionalChecked] = true
	return counted
}

// NATIVE heap_map_copies keys1len3XXXX through keys2len30XXX. The
// materialized key list owns the key texts. The map no longer holds a
// separate Integer payload per entry, even after the list is cleared.
func (vm *VM) sampleMapKeys(source, list Value) {
	if source.mapKeySetSource == nil || source.Kind != ValueSet || list.Kind != ValueList || !vm.samplesSavedObjects() {
		return
	}
	m := source.mapKeySetSource.value
	if m.Ref == 0 || m.Kind != ValueMap || nativeDescribeMap(m) {
		return
	}
	for raw, item := range m.Coll.GetMap() {
		k := m.Coll.GetMapKeys()[raw]
		if k.Kind != ValueString || heapIDHandle(k) || item.Kind != ValueInt || isLongIntValue(item) {
			return
		}
	}
	if len(list.Coll.GetList()) == 0 || len(list.Coll.GetList()) != len(m.Coll.GetMap()) ||
		m.mapEntriesShared || m.mapBackingShared || m.Coll.root().cached {
		return
	}
	// Keep the two snapshots independent. A map write retires an entry
	// without changing the list, and clearing the list leaves the map alone.
	m.Coll.markHeapKeys()
	list.Coll.markHeapKeys()
	vm.testExecutionEntry.heapSharedScalars = true
}
