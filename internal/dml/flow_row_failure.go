package dml

import (
	"errors"

	"github.com/glade-sh/glade/internal/storage"
)

// withFlowRowSource names the triggering record whose after-save Flow
// interview produced err, when err is a Flow row failure that has no source
// yet. The innermost interview keeps its attribution: a nested save's failure
// that escapes unconverted stays with the nested record, which the outer save
// did not write.
func withFlowRowSource(err error, source storage.ID) error {
	var failure *flowCoreRecordCreateFailure
	if source != "" && errors.As(err, &failure) && failure.source == "" {
		failure.source = source
	}
	var custom *flowCustomErrorFailure
	if source != "" && errors.As(err, &custom) && custom.source == "" {
		custom.source = source
	}
	return err
}

// FlowRowFailure maps a Flow- or process-originated failure to the native DML
// outcome of the save that ran it: the failing triggering records and their
// row error. NATIVE internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:2-17
// anonymous 50.0 62.0 67.0 68.0: a partial insert or update fails only the
// row whose interview failed and saves its siblings (ins_false, upd_false,
// upd_15); an update statement throws a catchable DmlException naming that
// row (upd_true). A trigger exception on a Flow-created record fails the
// whole save instead (rows 18-21) and is not mapped here.
func FlowRowFailure(err error) (*ProcessFailure, bool) {
	var refusals *flowRowRefusals
	if errors.As(err, &refusals) {
		return refusals.rows, true
	}
	var process *ProcessFailure
	if errors.As(err, &process) {
		return process, true
	}
	// A Custom Error refuses the triggering record, as addError does (NATIVE
	// flow_fault_side_effects/org.tsv customall, custompart istest 50.0 62.0
	// 67.0 68.0).
	var custom *flowCustomErrorFailure
	if errors.As(err, &custom) && custom.source != "" {
		return &ProcessFailure{Result: resultFromError("", custom.cause), Failed: map[storage.ID]bool{custom.source: true}}, true
	}
	var failure *flowCoreRecordCreateFailure
	if !errors.As(err, &failure) || failure.source == "" || failure.triggerException {
		return nil, false
	}
	return &ProcessFailure{Result: resultFromError("", failure.cause), Failed: map[storage.ID]bool{failure.source: true}}, true
}

// CollectFlowCustomError keeps each interview's own refusal for one save
// attempt. A nested save's error still belongs to the nested record.
// NATIVE flow_batch_faults/org.tsv:6-9 istest 50.0 62.0 67.0 68.0.
func (f *ProcessFailure) CollectFlowCustomError(id storage.ID, err error) bool {
	var custom *flowCustomErrorFailure
	if !errors.As(err, &custom) || custom.source == "" || !storage.IDsEqual(id, custom.source) {
		return false
	}
	row := resultFromError("", custom.cause)
	if f.Failed == nil {
		f.Result = row
		f.Failed = make(map[storage.ID]bool)
		f.RowResults = make(map[storage.ID]Result)
	}
	f.Failed[id] = true
	f.RowResults[id] = row
	return true
}
