package apextest

import "testing"

// Filters of flows as captured in an org, flows and Apex at 62.0, istest.

// The condition of an update of $Record against a fixed value, a variable and a field of
// $Record; currency and percent fields in Get and Delete Records. NATIVE
// flow_filter_record_and_numbers/org.tsv.
func TestFlowFilterRecordAndNumbersNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_filter_record_and_numbers", "62.0")
}

// Every type of field against an empty value, in Get and Delete Records. NATIVE
// flow_filter_empty_values/org.tsv.
func TestFlowFilterEmptyValuesNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_filter_empty_values", "62.0")
}

// In and Not In with collections, never filled ones too; Contains, Starts With and Is Null on
// $Record; percent formulas. NATIVE flow_filter_collections_and_percent/org.tsv.
func TestFlowFilterCollectionsAndPercentNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_filter_collections_and_percent", "62.0")
}

// Forty conditions of an update of $Record, before and after a create and an update. NATIVE
// flow_filter_record_conditions/org.tsv.
func TestFlowFilterRecordConditionsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_filter_record_conditions", "62.0")
}

// In and Not In for every type of field in Get, Update and Delete Records and in the
// condition of an update of $Record, a number against a text, and percent formulas. The
// internal error stands without its number. names.tsv gives the row of the capture for each
// method; combinations that Salesforce refuses at deployment are left out. NATIVE
// flow_in_not_in/org.tsv, two orgs with the same answers.
func TestFlowInNotInNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_in_not_in", "62.0")
}

// ClosedDate of a case beside IsClosed, closed and opened by DML, a workflow, a flow before
// and a flow after the save, in all pairs. NATIVE case_closed_date/org.tsv, two orgs with the
// same answers.
func TestCaseClosedDateNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "case_closed_date", "62.0")
}
