package apextest

import "testing"

// Which outcome of a decision a record takes: the operators for text, numbers, dates,
// picklists and checkboxes with a field, a variable, a constant, a formula, a label and a
// literal on the right, empty values on either side, condition logic, and outcomes without
// a connector. After save, before save and in an interview started from Apex.
// NATIVE flow_decisions/org.tsv istest 62.0.
func TestFlowDecisionsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_decisions")
}

// A formula of a flow that calculates with an empty number or date has no value. It is
// written, tested in a decision.
// NATIVE flow_empty_numbers/org.tsv istest 62.0.
func TestFlowFormulasOfEmptyNumbersNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_empty_numbers")
}

// A Collection Filter keeps the records that a decision with its conditions would take.
// NATIVE flow_collection_filter/org.tsv istest 62.0.
func TestFlowCollectionFilterNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_collection_filter")
}

// An empty checkbox value is neither true nor false in a decision.
// NATIVE flow_empty_checkbox/org.tsv istest 62.0.
func TestFlowDecisionsWithAnEmptyCheckboxNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_empty_checkbox")
}

// What Apex sees of a fault in an interview that it started: System.FlowException, also for
// an action that throws an exception of its own. NATIVE flow_interview_faults/org.tsv
// istest 62.0.
func TestFlowInterviewFaultsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_interview_faults")
}

// What a variable of a flow holds after Assign, Add and Subtract, with and without a
// value before, and what arrives in a field of the same or of another type.
// NATIVE flow_variable_values/org.tsv istest 62.0.
func TestFlowVariableValuesNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_variable_values")
}

// Collection Sort orders the collection itself; Delete Records of $Record and Update
// Records of related records work on all records of the save at once.
// NATIVE flow_sort_related/org.tsv istest 62.0.
func TestFlowSortAndRelatedRecordsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_sort_related")
}

// A percent field is the number that it shows in every formula of a flow.
// NATIVE flow_percent/org.tsv istest 62.0.
func TestFlowPercentNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_percent")
}

// A Wait whose events all have conditions takes its default path at once when none holds.
// NATIVE flow_waits/org.tsv istest 62.0.
func TestFlowConditionalWaitsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_waits")
}

// A flow without a start element follows its connectors from startElementReference.
// NATIVE flow_old_start/org.tsv istest 62.0.
func TestFlowOldStartNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_old_start")
}

// Decisions on fields of the parent and of its parent. One that is missing has empty
// fields, and an empty checkbox. NATIVE flow_parent_decisions/org.tsv istest 62.0.
func TestFlowParentDecisionsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_parent_decisions")
}
