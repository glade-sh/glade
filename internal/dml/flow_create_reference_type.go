package dml

import (
	"errors"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowCreateReferenceTypeError marks a Create Records assignment whose Id value
// does not belong to the lookup's target object (FIELD_INTEGRITY_EXCEPTION) or
// is not an Id at all (MALFORMED_ID). Native rows: flow_relpath_decisions CR1,
// CR2, CR3 at API 62.0 and 67.0.
type flowCreateReferenceTypeError struct {
	code  string
	field string
	label string
	value string
}

func (e *flowCreateReferenceTypeError) Error() string {
	return "dml: flow record create: id value of incorrect type: " + e.value
}

// flowCreateReferenceTypeCheck validates the Id-shaped lookup values a Create
// Records element assigns. It returns nil for values it cannot classify. With
// several bad lookups it reports the first by field name, so one input always
// gives one result: OperatingHoursId precedes TravelModeId.
// After-save Create Records reports Account ID before ReportsToId in either
// assignment order.
// NATIVE territory-type-lookup-pair internal/apextest/testdata/conformance/saved_territory_member_type_precedence/org.tsv:5-7 istest 62,67,68.
// NATIVE flow-create-lookup-order internal/apextest/testdata/conformance/flow_create_lookup_order/org.tsv:2-4 istest 62,67,68.
func (e *Engine) flowCreateReferenceTypeCheck(target storage.ObjectDefinition, record storage.Record) error {
	names := make([]string, 0, len(target.Fields))
	for name := range target.Fields {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		field := target.Fields[name]
		if field.Type != storage.FieldReference || len(field.ReferenceTo) == 0 {
			continue
		}
		value, ok := record.Fields[name]
		if !ok || value.Kind == storage.ValueNull {
			continue
		}
		text := workflowValueString(value)
		if value.Kind == storage.ValueID {
			text = string(value.ID)
		}
		if text == "" {
			continue
		}
		label := field.Label
		if label == "" {
			label = name
		}
		if storage.ValidateID(storage.ID(text)) != nil {
			if value.Kind != storage.ValueString && value.Kind != storage.ValueID {
				continue
			}
			return &flowCreateReferenceTypeError{code: "MALFORMED_ID", field: name, label: label, value: text}
		}
		if !e.flowCreateReferencePrefixKnown(field) || e.validTaskWhatReferenceType(field, storage.ID(text)) {
			continue
		}
		return &flowCreateReferenceTypeError{code: "FIELD_INTEGRITY_EXCEPTION", field: name, label: label, value: text}
	}
	return nil
}

// flowCreateReferencePrefixKnown is true when every target of the lookup has a
// key prefix Glade can compare, so an unmatched prefix is a real type mismatch.
func (e *Engine) flowCreateReferencePrefixKnown(field storage.Field) bool {
	for _, target := range field.ReferenceTo {
		prefix := storage.StandardKeyPrefix(target)
		if canonical, ok := storage.ResolveObjectName(*e.Org, target); ok {
			prefix = e.Org.Objects[canonical].Definition.KeyPrefix
		}
		if prefix == "" {
			return false
		}
	}
	return true
}

// flowCoreRecordCreateFailure is an unhandled element failure of a
// record-triggered flow. saved marks the failures whose singleton save has a
// native row error (duplicate-rule rejections and Apex action failures); the
// others keep the error path they had.
type flowCoreRecordCreateFailure struct {
	cause error
	saved bool
	// triggerException marks a Create Records element whose record's
	// trigger threw.
	triggerException bool
	// source is the triggering record whose interview failed
	// (withFlowRowSource).
	source storage.ID
}

func (e *flowCoreRecordCreateFailure) Error() string { return e.cause.Error() }
func (e *flowCoreRecordCreateFailure) Unwrap() error { return e.cause }

// flowCoreRecordCreateTriggerError wraps an after-save Create Records type
// error in the process-failure message observed natively. The Error ID is not
// reproducible, so Glade writes a fixed placeholder.
func flowCoreRecordCreateTriggerError(rule storage.FlowRule, typed *flowCreateReferenceTypeError) error {
	message := "We can't save this record because the “" + rule.Name + "” process failed. Give your Salesforce admin these details. CANNOT_EXECUTE_FLOW_TRIGGER: This error occurred when the flow tried to create records: " + typed.code + ": " + typed.label + ": id value of incorrect type: " + typed.value + ". You can look up ExceptionCode values in the SOAP API Developer Guide. Error ID: 0-0 (0)"
	return &flowCoreRecordCreateFailure{cause: dmlErrorf(typed.code, nil, "%s", message)}
}

// flowUniqueUpdateFailure wraps the duplicate value a flow gave its own
// triggering record in the process failure of that flow.
//
// NATIVE internal/apextest/testdata/conformance/recordset_filter_criteria/org.tsv L2Bf.flow
// and, for a custom field in a test, workflow_many/org.tsv item_take_claim and
// item_claim_take istest 50.0 62.0 67.0 68.0.
func (e *Engine) flowUniqueUpdateFailure(rule storage.FlowRule, err error) error {
	row := resultFromError("", err)
	if row.StatusCode != "DUPLICATE_VALUE" {
		return err
	}
	if field, _, _ := strings.Cut(strings.TrimPrefix(row.Error, "duplicate value found: "), " "); hasSuffixFold(field, "__c") && e.flowFaultInTest() {
		row.Error = "duplicate value found: <unknown> duplicates value on record with id: <unknown>"
	}
	message := processFailureMessage(rule, "CANNOT_EXECUTE_FLOW_TRIGGER: "+processUpdateDetail(row))
	return &flowCoreRecordCreateFailure{cause: dmlErrorf(row.StatusCode, nil, "%s", message), saved: true}
}

// FlowRecordCreateFailureResult exposes the captured Create Records type
// failure as the row error of a statement insert.
func FlowRecordCreateFailureResult(err error) (Result, bool) {
	var failure *flowCoreRecordCreateFailure
	if !errors.As(err, &failure) {
		return Result{}, false
	}
	return resultFromError("", failure.cause), true
}

// FlowTriggerExceptionFailureResult is the row error of an after-save Flow
// whose Create Records record's trigger threw. NATIVE all rows fail, nothing
// commits internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:18-21
// anonymous 50.0 62.0 67.0 68.0: every row of the owning save gets it.
func FlowTriggerExceptionFailureResult(err error) (Result, bool) {
	var failure *flowCoreRecordCreateFailure
	if !errors.As(err, &failure) || !failure.triggerException {
		return Result{}, false
	}
	return resultFromError("", failure.cause), true
}

// FlowSavedRecordFailureResult is FlowRecordCreateFailureResult limited to the
// failures that native rows show as the row error of a singleton save.
func FlowSavedRecordFailureResult(err error) (Result, bool) {
	var failure *flowCoreRecordCreateFailure
	if !errors.As(err, &failure) || !failure.saved {
		return Result{}, false
	}
	return resultFromError("", failure.cause), true
}
