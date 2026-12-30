package dml

import (
	"errors"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

type flowCustomErrorFailure struct {
	cause           error
	capturedFormula bool
	// wholeSave refuses all records of the save, not only its own.
	wholeSave bool
	// source is the triggering record of an after-save interview.
	source storage.ID
}

func (failure *flowCustomErrorFailure) Error() string { return failure.cause.Error() }
func (failure *flowCustomErrorFailure) Unwrap() error { return failure.cause }

// FlowCustomErrorFailureResult identifies explicit Custom Error nodes without
// converting unsupported or unrelated interview failures into row errors.
func FlowCustomErrorFailureResult(err error) (Result, bool) {
	var failure *flowCustomErrorFailure
	if !errors.As(err, &failure) {
		return Result{}, false
	}
	return resultFromError("", failure.cause), true
}

// FlowCapturedFormulaErrorResult identifies the record-triggered String-formula
// Custom Error shape observed on the singleton partial-insert route.
func FlowCapturedFormulaErrorResult(err error) (Result, bool) {
	var failure *flowCustomErrorFailure
	if !errors.As(err, &failure) || !failure.capturedFormula {
		return Result{}, false
	}
	return resultFromError("", failure.cause), true
}

// flowSelfUpdateRefusal is the row error of a record whose flow updates it in a
// way that a validation rule refuses.
//
// NATIVE parent_flow_failure/org.tsv markRefused, @IsTest at 62.0 and 67.0. The
// text of a flow of API 67 and later is the one of flow_batch_refire.
func flowSelfUpdateRefusal(rule storage.FlowRule, id storage.ID, err error) error {
	result := resultFromError("", err)
	var reportedID storage.ID
	detail := processUpdateDetail(result)
	if api, ok := apexversion.Major(rule.APIVersion); ok && api >= 67 {
		if api == 67 && result.StatusCode == "STRING_TOO_LONG" && len(result.Fields) == 1 {
			reportedID = id
		}
		detail = "The flow tried to update these records: " + storage.ID18(string(id)) + ". This error occurred: " + result.StatusCode + ": " + result.Error + ". You can look up ExceptionCode values in the <a href='https://developer.salesforce.com/docs/atlas.en-us.api.meta/api/sforce_api_calls_concepts_core_data_objects.htm#'>SOAP API Developer Guide</a>."
	}
	return &ProcessFailure{
		Result:     failedResult("", processFailureMessage(rule, "CANNOT_EXECUTE_FLOW_TRIGGER: "+detail), result.StatusCode, nil),
		Failed:     map[storage.ID]bool{id: true},
		cause:      err,
		reportedID: reportedID,
	}
}

// FlowSourceRefusal is the row error of a save that an after-save flow could not
// write, such as a required field that its update clears. Errors without a DML
// status stay errors.
func FlowSourceRefusal(err error) (Result, bool) {
	var typed dmlError
	if !errors.As(err, &typed) || typed.code == "" {
		return Result{}, false
	}
	return resultFromError("", err), true
}

// ReportsLongTextID identifies the record whose ID a Flow 67 refusal exposes.
// NATIVE save_ends_texts/org.tsv:6-9,14-17 istest 62.0.
func (f *ProcessFailure) ReportsLongTextID(id storage.ID, definition storage.ObjectDefinition) bool {
	if f.reportedID == "" || !storage.IDsEqual(f.reportedID, id) {
		return false
	}
	var cause dmlError
	return errors.As(f.cause, &cause) && len(cause.fields) == 1 && definition.Fields[cause.fields[0]].LongTextArea
}
