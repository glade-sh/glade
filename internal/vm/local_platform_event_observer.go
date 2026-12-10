package vm

import (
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
			vm.localAfterCommitEvents = append(vm.localAfterCommitEvents, localPlatformEvent{
				record: record.Clone(), sequence: vm.flowAsyncSeq,
			})
		} else {
			vm.localEventObserver(record)
		}
	}
}

// Deferred receipts share the savepoint watermark with event-triggered Flow jobs.
func (vm *VM) rollbackLocalPlatformEventsAfter(mark uint64) {
	events := vm.localAfterCommitEvents
	for len(events) > 0 && events[len(events)-1].sequence > mark {
		events = events[:len(events)-1]
	}
	clear(vm.localAfterCommitEvents[len(events):])
	vm.localAfterCommitEvents = events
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
