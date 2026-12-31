package vm

import (
	"slices"

	"github.com/glade-sh/glade/internal/dml"
)

// A save takes the list and its records as they are when it begins. Apex that
// runs in between, a trigger above all, can change both: that changes what the
// caller holds and nothing in the save. The save in turn adds its results to the
// caller's records, and leaves everything else there alone.
//
// NATIVE trigger_writes_to_saved_list/org.tsv

// Chunks and retries read a private snapshot. The caller keeps the originals.
func copyDMLInput(value Value, targets []*Value) Value {
	if value.Kind != ValueList {
		return cloneValuePreserveRefs(value)
	}
	rows := make([]Value, 0, len(targets))
	for _, target := range targets {
		if target != nil {
			rows = append(rows, cloneValuePreserveRefs(*target))
		}
	}
	value.Ref, value.Coll = 0, NewColl(Coll{List: rows})
	return value
}

// listOfDMLInput does so for rows that belong to the save. It copies none of them.
func listOfDMLInput(value Value, targets []*Value) Value {
	if value.Kind != ValueList {
		return value
	}
	rows := make([]Value, 0, len(targets))
	for _, target := range targets {
		if target != nil {
			rows = append(rows, *target)
		}
	}
	value.Ref, value.Coll = 0, NewColl(Coll{List: rows})
	return value
}

// All holders of a record share its field map unless it has a second backing.
func (vm *VM) writeSavedRows(targets []*Value, results []dml.Result, op string) {
	var unsearched []Value
	for i := range results {
		if !results[i].Success || i >= len(targets) || targets[i] == nil {
			continue
		}
		record := targets[i]
		previous := snapshotAlias(*record)
		vm.populateDMLResultFields(record, results[i:i+1], op)
		vm.noteHeapStaticWrite(*record)
		if vm.splitBacking(record.Ref) {
			vm.propagateScopeAlias(vm.Globals, previous, *record, nil, nil)
		} else if recordPathVerify {
			unsearched = append(unsearched, *record)
		}
		vm.propagateAliasSnapshotToStatics(previous, *record)
	}
	if !vm.shadowCheckOccurrences(unsearched...) {
		panic("vm: a holder of a saved record has another field map")
	}
	vm.forgetRecordViews()
}

// forgetRecordViews drops what is kept about records and the lists that hold
// them. A write into the fields of a record, as a save makes it, tells nobody.
func (vm *VM) forgetRecordViews() {
	vm.clearFlatObjectAliasIndexes()
	vm.clearNestedReceiverCache()
	if vm.heapAccount != nil {
		vm.heapUntrack()
	}
}

// savedRows takes the records of a list out of it, so that the save goes on with
// them whatever Apex does to the list.
func savedRows(value Value) []Value { return slices.Clone(value.Coll.GetList()) }
