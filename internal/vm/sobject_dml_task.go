package vm

import "github.com/glade-sh/glade/internal/storage"

var taskDMLPolicy = objectDMLPolicy{
	storedDMLDerivedFields:    applyTaskStatusFlagFields,
	transientDMLDerivedFields: []string{"IsClosed"},
}

// Task IsClosed changes after before-trigger execution, without populating callers.
func applyTaskStatusFlagFields(vm *VM, record *storage.Record) {
	if vm == nil || vm.Org == nil || record == nil {
		return
	}
	status := storageRecordStringField(*record, "Status")
	if status == "" {
		return
	}
	closed, known := storage.TaskStatusClosed(*vm.Org, status)
	if !known {
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	record.Fields["IsClosed"] = storage.BooleanValue(closed)
}
