package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

var caseDMLPolicy = objectDMLPolicy{
	storedDMLDerivedFields:    applyCaseStatusFlagFields,
	transientDMLDerivedFields: []string{"IsClosed"},
}

// Case IsClosed follows Status, at the same point as Task IsClosed. The closed
// values are those of the stored CaseStatus rows, else of the project's standard
// value set CaseStatus, else "Closed".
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
	record.Fields["IsClosed"] = storage.BooleanValue(vm.caseStatusClosed(status))
}

func (vm *VM) caseStatusClosed(status string) bool {
	for _, row := range vm.Org.Objects["CaseStatus"].Records {
		if strings.EqualFold(status, storageRecordStringField(row, "MasterLabel")) ||
			strings.EqualFold(status, storageRecordStringField(row, "ApiName")) {
			return storageRecordBoolField(row, "IsClosed")
		}
	}
	closed := vm.Org.Metadata.CaseClosedStatuses
	if len(closed) == 0 {
		closed = []string{"Closed"}
	}
	return slices.ContainsFunc(closed, func(value string) bool { return strings.EqualFold(value, status) })
}
