package vm

import "github.com/glade-sh/glade/internal/storage"

var caseDMLPolicy = objectDMLPolicy{
	storedDMLDerivedFields:    applyCaseStatusFlagFields,
	transientDMLDerivedFields: []string{"IsClosed"},
}

// Case IsClosed follows Status, at the same point as Task IsClosed, so that a
// query finds it (storage.CaseStatusClosed).
func applyCaseStatusFlagFields(vm *VM, record *storage.Record) {
	if vm == nil || vm.Org == nil || record == nil {
		return
	}
	status := storageRecordStringField(*record, "Status")
	if status == "" {
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	closed, _ := storage.CaseStatusClosed(*vm.Org, status)
	record.Fields["IsClosed"] = storage.BooleanValue(closed)
}
