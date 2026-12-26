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

// dmlInputCopy is the content of the records when their save began. The chunks
// after the first and a retry read it. Apex never holds the copy; callers has the
// caller's own record for each row.
type dmlInputCopy struct {
	value   Value
	callers []Value
}

// copyDMLInput copies the rows of a save. The targets of a nested pass are rows
// of an earlier copy, whose callers pass knows.
func copyDMLInput(value Value, targets []*Value, pass dmlTriggerPass) dmlInputCopy {
	if value.Kind != ValueList {
		return dmlInputCopy{value: cloneValuePreserveRefs(value)}
	}
	input := dmlInputCopy{value: value, callers: make([]Value, 0, len(targets))}
	rows := make([]Value, 0, len(targets))
	for _, target := range targets {
		if target == nil {
			continue
		}
		caller, nested := pass.callers[target]
		if !nested {
			caller = *target
		}
		rows = append(rows, cloneValuePreserveRefs(*target))
		input.callers = append(input.callers, caller)
	}
	// It is not the caller's list.
	input.value.Ref, input.value.Coll = 0, NewColl(Coll{List: rows})
	return input
}

// queriedFields remembers the fields that a save manages and that the caller's
// records had before it, CreatedDate for one, of the rows that are saved once
// more. A parent that refuses other rows takes the results of all rows back, and
// these fields with them. The function it returns gives them back.
func (input dmlInputCopy) queriedFields(results []dml.Result) func() {
	had := make([]map[string]Value, len(input.callers))
	for i, caller := range input.callers {
		if i >= len(results) || !results[i].Success || caller.Kind != ValueObject {
			continue
		}
		had[i] = dmlResultFields(input.value.Coll.GetList()[i])
		for name := range had[i] {
			if _, still := caller.Fields[name]; !still {
				delete(had[i], name) // A trigger has taken it out.
			}
		}
	}
	return func() {
		for i, fields := range had {
			for name, field := range fields {
				if _, still := input.callers[i].Fields[name]; !still {
					input.callers[i].Fields[name] = field
				}
			}
		}
	}
}

// callersByRow finds the caller's record by the place of its row in rows.
func callersByRow(rows, callers []Value) map[*Value]Value {
	found := make(map[*Value]Value, len(callers))
	for i := range callers {
		found[&rows[i]] = callers[i]
	}
	return found
}

// writeSavedRows adds the results of a save to its rows and, when the rows are a
// copy, to the caller's records. It returns the records it wrote to in place of
// the rows of a copy, by row.
//
// All holders of a record share its field map, so none has to be searched for.
// The exception is a record that is known to have a second map.
func (vm *VM) writeSavedRows(targets []*Value, results []dml.Result, op string, pass dmlTriggerPass) map[*Value]*Value {
	var written map[*Value]*Value
	var unsearched []Value
	for i := range results {
		if !results[i].Success || i >= len(targets) || targets[i] == nil {
			continue
		}
		record := targets[i]
		previous := snapshotAlias(*record)
		vm.populateDMLResultFields(record, results[i:i+1], op)
		if caller, copied := pass.callers[record]; copied {
			if written == nil {
				written = make(map[*Value]*Value, len(targets))
			}
			written[record], record = &caller, &caller
			vm.populateDMLResultFields(record, results[i:i+1], op)
		}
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
	return written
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

// savedCallers has the caller's record of each row that the save has written to,
// and nil for the others.
func savedCallers(targets []*Value, written map[*Value]*Value) []*Value {
	callers := make([]*Value, len(targets))
	for i, target := range targets {
		callers[i] = written[target]
	}
	return callers
}

// savedRows takes the records of a list out of it, so that the save goes on with
// them whatever Apex does to the list.
func savedRows(value Value) []Value { return slices.Clone(value.Coll.GetList()) }

// statementRows has the records that a statement saves, whatever becomes of the
// list meanwhile.
func statementRows(value Value) []Value {
	if value.Kind == ValueList {
		return savedRows(value)
	}
	return []Value{value}
}
