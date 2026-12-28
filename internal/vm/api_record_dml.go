package vm

import (
	"slices"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// SetEventSubscriber gives the user that runs event triggers when the org has
// no record of it.
func (vm *VM) SetEventSubscriber(user storage.Record) { vm.eventSubscriber = user }

// ApplyTriggeredDML uses the same save and partial retry path as Apex. The
// caller owns the transaction and handles requests without matching triggers.
func (vm *VM) ApplyTriggeredDML(op string, rows []storage.Record, externalID string, options dml.Options) ([]dml.Result, bool) {
	if !vm.hasTriggersForDML(op, rows) && !(op == "upsert" && vm.hasTriggersForDML("insert", rows)) && !vm.hasMasterTriggers(op, rows) {
		return nil, false
	}
	var result Result
	saved, err := vm.applyDML(op, recordDMLList(rows), false, externalID, options, &result)
	if err == nil && vm.HasPendingAsyncWork() {
		err = vm.DrainAsyncBeforeCommit(&result, nil, "")
	}
	if err != nil {
		failed := make([]dml.Result, len(rows))
		for i, row := range rows {
			failed[i] = dmlFailure(row.ID, err.Error(), "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil)
		}
		return failed, true
	}
	return saved, true
}

// hasMasterTriggers reports whether the save can change a roll-up of a record
// whose update runs a trigger.
func (vm *VM) hasMasterTriggers(op string, rows []storage.Record) bool {
	if len(vm.Triggers) == 0 || len(vm.summarySideEffectObjectIndex()) == 0 || op != "delete" && !vm.hasSummarySideEffectsForDML(rows) {
		return false
	}
	engine := &dml.Engine{Org: vm.Org, SummaryByChild: vm.dmlSummaryByChild}
	seen := map[string]bool{}
	var reaches func(string) bool
	reaches = func(object string) bool {
		if name, ok := vm.resolveObjectName(object); ok {
			object = name
		}
		if seen[object] {
			return false
		}
		seen[object] = true
		for _, master := range engine.SummaryParents(object) {
			if len(vm.triggersForOperation(master, triggerTimingBefore, "update")) > 0 ||
				len(vm.triggersForOperation(master, triggerTimingAfter, "update")) > 0 || reaches(master) {
				return true
			}
		}
		return false
	}
	objects := vm.dmlObjectNames(rows)
	if op == "delete" {
		// The details that go with a record can have another master.
		objects = engine.CascadeObjects(objects)
	}
	return slices.ContainsFunc(objects, reaches)
}
