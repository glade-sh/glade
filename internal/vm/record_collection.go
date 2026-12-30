package vm

import (
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// SaveRecordCollection runs a server collection through the same phases as
// a save made by a flow. The server owns the transaction and response.
func (vm *VM) SaveRecordCollection(op string, rows []storage.Record, all bool, field string, options dml.Options) []dml.Result {
	list := typedList("List<SObject>")
	items := make([]Value, len(rows))
	for i, row := range vm.requestForms(rows) {
		items[i] = flowRecordDMLValue(row)
		// The server decodes a supplied Id separately from Fields. Keep
		// it explicit so DML validates it even if the prefix is wrong.
		if row.ID != "" {
			markExplicitSObjectField(&items[i], "Id")
		}
	}
	list.SetList(items)
	result := &Result{}
	saved, err := vm.applyDML(op, list, all, field, options, result)
	if err == nil && !(all && hasDMLFailures(saved)) && vm.HasPendingAsyncWork() {
		err = vm.DrainAsyncBeforeCommit(result, nil, vm.Org.APIVersion)
	}
	if err != nil {
		fault, ok := dml.FlowSavedRecordFailureResult(err)
		if !ok {
			fault = dmlFailure("", err.Error(), "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil)
		}
		saved = make([]dml.Result, len(rows))
		for i := range saved {
			saved[i] = fault
		}
	}
	// An atomic save can stop at the first failing chunk. The response still
	// needs a position for each rolled-back row.
	for len(saved) < len(rows) {
		saved = append(saved, dml.Result{Success: true})
	}
	return saved
}
