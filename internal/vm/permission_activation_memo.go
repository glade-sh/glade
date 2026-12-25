package vm

import "github.com/glade-sh/glade/internal/storage"

// activationAbsentLimit bounds the kept answers of one VM.
const activationAbsentLimit = 1024

// verifyActivationAbsent reads every kept row again. The tests of this package
// turn it on.
var verifyActivationAbsent bool

// activationAbsentKey names a permission set or group row in which no spelling
// of storage.ActivationRequiredField was found. A row holds hundreds of fields
// and usually lacks the flag, and finding that out reads all their names.
//
// The key covers that answer:
//   - rows is the write token of the table. It moves with every write through
//     PutRecord, DeleteRecord, SetRecords and TouchRecords, and no two record
//     maps share one;
//   - id names the row in that table;
//   - fields is how many fields the row holds. A token does not see a write
//     into a row's map in place; such a write that adds the flag under any
//     spelling changes this count.
//
// The flag under its exact spelling is read from the row on every call, so a
// write of it in place is seen whatever the count. The values of other fields
// do not matter to the answer.
type activationAbsentKey struct {
	rows   storage.RecordsToken
	id     storage.ID
	fields int
}

// permissionAssignmentRequiresActivation is
// storage.PermissionAssignmentRequiresActivation, keeping which rows lack the flag.
func (vm *VM) permissionAssignmentRequiresActivation(assignment storage.Record) bool {
	object, id, row, ok := storage.PermissionAssignmentActivationRow(vm.Org, assignment)
	if !ok {
		return false
	}
	if required, ok := row.Fields[storage.ActivationRequiredField]; ok {
		return storage.ActivationRequired(required)
	}
	rows, versioned := vm.Org.Objects[object].RecordsToken()
	key := activationAbsentKey{rows: rows, id: id, fields: len(row.Fields)}
	if versioned && vm.activationAbsent[key] {
		if verifyActivationAbsent && storage.PermissionAssignmentRequiresActivation(vm.Org, assignment) {
			panic("vm: a permission row kept as lacking the activation flag holds it")
		}
		return false
	}
	required, ok := row.GetField(storage.ActivationRequiredField)
	if !ok && versioned {
		if vm.activationAbsent == nil || len(vm.activationAbsent) >= activationAbsentLimit {
			vm.activationAbsent = make(map[activationAbsentKey]bool)
		}
		vm.activationAbsent[key] = true
	}
	return ok && storage.ActivationRequired(required)
}
