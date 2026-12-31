package vm

import (
	"slices"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// SetEventSubscriber gives the user that runs event triggers when the org has
// no record of it.
func (vm *VM) SetEventSubscriber(user storage.Record) { vm.eventSubscriber = user }

// ReachesTriggers reports whether a save of these rows can start a trigger: one
// of their object, one of a roll-up's parent, or any that a flow's writes start.
// It also reports a parent with a validation rule and the flow of several rows, which
// have their turn only here.
func (vm *VM) ReachesTriggers(op string, rows []storage.Record) bool {
	return vm.hasTriggersForDML(op, rows) || op == "upsert" && vm.hasTriggersForDML("insert", rows) ||
		vm.workflowStartsTriggers(op, rows) || vm.hasFlowBeforeTriggers(op, rows) || vm.hasMasterTriggers(op, rows) ||
		(&dml.Engine{Org: vm.Org, SummaryByChild: vm.dmlSummaryByChild}).ParentRuleMayRefuse(op, vm.dmlObjectNames(rows))
}

// hasFlowBeforeTriggers reports a record flow, whose writes can start a trigger. The
// interviews of several rows need one save of all of them, also without a trigger.
func (vm *VM) hasFlowBeforeTriggers(op string, rows []storage.Record) bool {
	return (len(vm.Triggers) != 0 || len(rows) > 1) && op != "undelete" && slices.ContainsFunc(vm.dmlObjectNames(rows), func(name string) bool {
		return dml.HasRecordFlow(vm.Org.Objects[name].Definition, op)
	})
}

// ApplyTriggeredDML uses the same save and partial retry path as Apex. The
// caller owns the transaction and handles requests that reach no trigger.
func (vm *VM) ApplyTriggeredDML(op string, rows []storage.Record, externalID string, options dml.Options) ([]dml.Result, bool) {
	if !vm.ReachesTriggers(op, rows) {
		return nil, false
	}
	var result Result
	saved, err := vm.applyDMLWithAccessPolicy(op, recordDMLList(vm.requestForms(rows)), false, externalID, options, &result, false, false, "", 0, dmlTriggerPass{ownRows: true, unread: true})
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

// workflowStartsTriggers reports whether a workflow field update of an insert can
// run the update triggers of its record.
func (vm *VM) workflowStartsTriggers(op string, rows []storage.Record) bool {
	return op == "insert" && len(vm.Triggers) != 0 && slices.ContainsFunc(vm.dmlObjectNames(rows), func(object string) bool {
		return vm.hasWorkflowFieldUpdates(object) &&
			(len(vm.triggersForOperation(object, triggerTimingBefore, "update")) > 0 || len(vm.triggersForOperation(object, triggerTimingAfter, "update")) > 0)
	})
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
