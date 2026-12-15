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
	var process *ProcessFailure
	if errors.As(err, &process) {
		return process, true
	}
	var failure *flowCoreRecordCreateFailure
	if !errors.As(err, &failure) || failure.source == "" || failure.triggerException {
		return nil, false
	}
	return &ProcessFailure{Result: resultFromError("", failure.cause), Failed: map[storage.ID]bool{failure.source: true}}, true
}
