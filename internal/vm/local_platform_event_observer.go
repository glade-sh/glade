package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

type localPlatformEvent struct {
	record   storage.Record
	sequence uint64
}

// ObserveLocalPlatformEvents enables browser receipts for this action VM.
// Immediate publications reach the observer as they occur. The host delivers
// the remaining receipts after it has stored the action's committed state.
func (vm *VM) ObserveLocalPlatformEvents(observer func(storage.Record)) {
	vm.localEventObserver = observer
}

func (vm *VM) observeLocalPlatformEvents(records []storage.Record) {
	if vm.localEventObserver == nil || vm.Org == nil {
		return
	}
	for _, record := range records {
		name, ok := storage.ResolveObjectName(*vm.Org, record.Object)
		if !ok || !hasSuffixFold(name, "__e") {
			continue
		}
		record.Object = name
		if strings.EqualFold(vm.Org.Objects[name].Definition.Metadata["publishBehavior"], "PublishAfterCommit") {
			vm.flowAsyncSeq++
			seq := vm.flowAsyncSeq
			vm.localAfterCommitEvents = append(vm.localAfterCommitEvents, localPlatformEvent{
				record: record.Clone(), sequence: seq,
			})
			// Use the publication's ledger entry. A subscriber can commit
			// later receipts independently, or delivery can drain this one.
			vm.appendAsyncLedger(asyncLedgerEntry{undo: func(vm *VM) {
				for i := len(vm.localAfterCommitEvents) - 1; i >= 0; i-- {
					if vm.localAfterCommitEvents[i].sequence == seq {
						vm.localAfterCommitEvents = slices.Delete(vm.localAfterCommitEvents, i, i+1)
						return
					}
				}
			}})
		} else {
			vm.localEventObserver(record)
		}
	}
}

// A rejected host save drops the receipts published since mark.
func (vm *VM) rollbackLocalPlatformEventsAfter(mark uint64) {
	vm.localAfterCommitEvents = slices.DeleteFunc(vm.localAfterCommitEvents, func(event localPlatformEvent) bool {
		return event.sequence > mark
	})
}

// DeliverCommittedLocalPlatformEvents delivers the receipts that survived
// savepoints and action execution, once the host has committed the action.
func (vm *VM) DeliverCommittedLocalPlatformEvents() {
	events := vm.localAfterCommitEvents
	vm.localAfterCommitEvents = nil
	for _, event := range events {
		vm.localEventObserver(event.record)
	}
}

// LocalPlatformEventReadAccess applies the browser principal's existing object
// and field read permissions to the event channel and its declared fields.
func LocalPlatformEventReadAccess(org *storage.OrgState, user storage.Record, name string) (map[string]bool, bool) {
	machine := New(nil)
	machine.Org = org
	machine.SetCurrentUser(user)
	if !machine.currentUserObjectPermission(name, "isAccessible") {
		return nil, false
	}
	definition := org.Objects[name].Definition
	fields := make(map[string]bool, len(definition.Fields))
	for field, properties := range definition.Fields {
		if storage.FieldFlagValue(properties.Accessible, true) && machine.currentUserFieldPermission(name, field, "isAccessible") {
			fields[field] = true
		}
	}
	return fields, true
}
