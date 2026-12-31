package dml

import (
	"errors"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// row marks a filter whose failure belongs to its interview's record (NATIVE
// flow_id_in_text/no_match.tsv istest 62.0).
type flowCoreDeleteCriteriaError struct{ row bool }

func (*flowCoreDeleteCriteriaError) Error() string {
	return "No records in Salesforce match your delete criteria."
}

// FlowDeleteFoundNothing reports a Delete Records element that no record matched.
func FlowDeleteFoundNothing(err error) bool {
	_, nothing := errors.AsType[*flowCoreDeleteCriteriaError](err)
	return nothing
}

// The observed no-match boundary is a conjunctive three-String Equals filter.
// Collection deletes and other criteria keep the existing behavior.
func flowCoreDeleteCriteriaShape(del storage.FlowRecordDelete, definition storage.ObjectDefinition, namespace string) bool {
	if del.InputReference != "" || del.CriteriaLogic != "" || len(del.Criteria) != 3 {
		return false
	}
	for _, item := range del.Criteria {
		field, ok := storage.ResolveFieldName(definition, namespace, item.Field)
		if !ok || definition.Fields[field].Type != storage.FieldString {
			return false
		}
		switch strings.ToLower(strings.TrimSpace(item.Operation)) {
		case "equals":
		default:
			return false
		}
	}
	return true
}

// flowMergeFaultError turns a merge field's unhandled fault into the native
// record-trigger failure (flow_record_merge, API 62.0). Other errors pass through.
func flowMergeFaultError(rule storage.FlowRule, err error) (error, bool) {
	var mergeFault flowMergeUnhandledFault
	if !errors.As(err, &mergeFault) {
		return err, false
	}
	return dmlErrorf("CANNOT_EXECUTE_FLOW_TRIGGER", nil, "We can't save this record because the “%s” process failed. Give your Salesforce admin these details. <b>An unhandled fault has occurred in this flow</b><br>An unhandled fault has occurred while processing the flow.  Please contact your system administrator for more information.", processFlowLabel(rule)), true
}

func flowCoreRecordTriggerError(rule storage.FlowRule, err error) error {
	if flowStagedCreateFailed(err) {
		// Already the staging flow's own fault.
		return err
	}
	if fault, ok := flowMergeFaultError(rule, err); ok {
		return &flowCoreSubflowOutputFailure{cause: fault}
	}
	var noMatch *flowCoreDeleteCriteriaError
	if !strings.EqualFold(rule.TriggerType, "RecordAfterSave") {
		return err
	}
	var refused *ProcessFailure
	if errors.As(err, &refused) && refused.refused != "" {
		refused.Result = flowRefusedRow(rule, refused.refused, refused.Result)
		refused.refused = ""
		return err
	}
	var createType *flowCreateReferenceTypeError
	if errors.As(err, &createType) {
		return flowCoreRecordCreateTriggerError(rule, createType)
	}
	var elementFault *flowElementFault
	if errors.As(err, &elementFault) {
		// NATIVE collection-parent-and-flow-text/org.tsv flow.single.fault and
		// flow.insert.fault rest and bulk2 50.0 62.0 67.0 68.0.
		if cause, ok := elementFault.validationText(rule); ok && elementFault.refusedVerb == "update" && !elementFault.triggerAddError {
			return &flowCoreRecordCreateFailure{cause: cause, saved: true}
		}
		if failure, ok := flowUnhandledTriggerError(rule, elementFault); ok {
			return failure
		}
	}
	var relationshipFilter *flowRelationshipLookupFilterError
	if errors.As(err, &relationshipFilter) {
		return &flowRelationshipLookupFailure{cause: dmlErrorf("CANNOT_EXECUTE_FLOW_TRIGGER", nil, "We can't save this record because the “%s” process failed. Give your Salesforce admin these details. <b>An unhandled fault has occurred in this flow</b><br>An unhandled fault has occurred while processing the flow.  Please contact your system administrator for more information.", rule.Name)}
	}
	var unknownOutput *flowCoreUnknownSubflowOutputError
	var unstoredInput *flowUnstoredSubflowInputFieldError
	if missingInput := errors.As(err, &unstoredInput); missingInput || errors.As(err, &unknownOutput) {
		label := rule.Name
		if missingInput {
			label = processFlowLabel(rule)
		}
		return &flowCoreSubflowOutputFailure{cause: dmlErrorf("CANNOT_EXECUTE_FLOW_TRIGGER", nil, "We can't save this record because the “%s” process failed. Give your Salesforce admin these details. <b>An unhandled fault has occurred in this flow</b><br>An unhandled fault has occurred while processing the flow.  Please contact your system administrator for more information.", label)}
	}
	if !errors.As(err, &noMatch) {
		return err
	}
	if noMatch.row {
		return &flowCoreRecordCreateFailure{saved: true, cause: dmlErrorf("CANNOT_EXECUTE_FLOW_TRIGGER", nil, "%s", processFailureMessage(rule, noMatch.Error()))}
	}
	return &flowCoreRecordDeleteFailure{cause: dmlErrorf("CANNOT_EXECUTE_FLOW_TRIGGER", nil, "We can't save this record because the “%s” process failed. Give your Salesforce admin these details. %s", rule.Name, noMatch.Error())}
}

// flowRefusedRow is a trigger's addError on a record the flow wrote, as the
// caller of the triggering save reads it (NATIVE
// flow_fault_side_effects/org.tsv onetouchbad, manytouchbad istest 50.0 62.0
// 67.0 68.0).
func flowRefusedRow(rule storage.FlowRule, verb string, row Result) Result {
	detail := "CANNOT_EXECUTE_FLOW_TRIGGER: This error occurred when the flow tried to " + verb + " records: " + row.StatusCode + ": " + row.Error +
		". You can look up ExceptionCode values in the SOAP API Developer Guide."
	return resultFromError("", dmlError{code: row.StatusCode, fields: row.Fields, message: processFailureMessage(rule, detail)})
}

type flowRelationshipLookupFailure struct{ cause error }

func (e *flowRelationshipLookupFailure) Error() string { return e.cause.Error() }
func (e *flowRelationshipLookupFailure) Unwrap() error { return e.cause }

// FlowRelationshipLookupFailureResult exposes the captured singleton row fault.
func FlowRelationshipLookupFailureResult(err error) (Result, bool) {
	var failure *flowRelationshipLookupFailure
	if !errors.As(err, &failure) {
		return Result{}, false
	}
	return resultFromError("", failure.cause), true
}

type flowCoreRecordDeleteFailure struct{ cause error }

func (e *flowCoreRecordDeleteFailure) Error() string { return e.cause.Error() }
func (e *flowCoreRecordDeleteFailure) Unwrap() error { return e.cause }

// FlowRecordDeleteFailureResult identifies a deferred no-match failure while
// preserving the row error used by direct engine execution.
func FlowRecordDeleteFailureResult(err error) (Result, bool) {
	var failure *flowCoreRecordDeleteFailure
	if !errors.As(err, &failure) {
		return Result{}, false
	}
	return resultFromError("", failure.cause), true
}
