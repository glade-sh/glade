package vm

import (
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

type recordCreationCheckpoint struct {
	records *dml.RecordCreations
	mark    int
	vm      *VM
	async   asyncMark
	// holds gives the held roll-ups of the enclosing statements their values back.
	holds func()
}

func (vm *VM) recordCreationState() *dml.RecordCreations {
	if vm.recordCreations == nil {
		vm.recordCreations = &dml.RecordCreations{}
	}
	return vm.recordCreations
}

func (vm *VM) lookupHistoryState() *storage.LookupHistoryScope {
	if vm.lookupHistoryScope == nil {
		vm.lookupHistoryScope = storage.NewLookupHistoryScope()
	}
	return vm.lookupHistoryScope
}

func (vm *VM) creationCheckpoint() recordCreationCheckpoint {
	records := vm.recordCreationState()
	checkpoint := recordCreationCheckpoint{records: records, mark: records.Mark(), vm: vm, async: vm.asyncMark()}
	if vm.Org != nil && len(vm.Org.SummaryHolds) > 0 {
		checkpoint.holds = vm.Org.SaveSummaryHolds()
	}
	return checkpoint
}

// restore follows an org restore. Async runtime state rolls back at the same
// boundary as the transaction's created-record tracking.
func (checkpoint recordCreationCheckpoint) restore() {
	checkpoint.restoreAfterOrgRollback(false)
}

func (checkpoint recordCreationCheckpoint) restoreAfterOrgRollback(journalRollback bool) {
	checkpoint.records.Rollback(checkpoint.mark)
	if checkpoint.vm != nil {
		checkpoint.vm.rollbackAsyncTo(checkpoint.async, journalRollback)
	}
	if checkpoint.holds != nil {
		checkpoint.holds()
	}
}

func (vm *VM) beginRecordCreationTransaction() func() {
	previousPublisher := vm.platformEventPublisher
	vm.platformEventPublisher = 0
	previousCallouts := vm.calloutPendingWork
	vm.calloutPendingWork = calloutPendingWork{}
	previous := vm.recordCreations
	previousLookupScope := vm.lookupHistoryScope
	vm.recordCreations = &dml.RecordCreations{}
	vm.lookupHistoryScope = storage.NewLookupHistoryScope()
	return func() {
		vm.platformEventPublisher = previousPublisher
		vm.calloutPendingWork = previousCallouts
		vm.recordCreations = previous
		vm.lookupHistoryScope = previousLookupScope
	}
}
