package apextest

import "testing"

// What is checked before a record is stored, for each writer: an Apex statement, a
// workflow field update, a flow before the save and a flow after it. Too long text, an
// inactive and an unknown value of a restricted picklist and a number with too many digits,
// for insert and update, all or none and partial. A new writer belongs into this capture.
// NATIVE save_ends/org.tsv istest 50.0 62.0.
func TestStoredValueChecksNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "save_ends", "62.0")
}

// The other fields and forms: decimals, currency, percent, text areas, addresses,
// multi-select picklists, blanks and line breaks, the batch of 200 records, two refusals
// in one save, allowFieldTruncation, the fault path of a flow and the wording by the
// version of the flow. NATIVE save_ends_values/org.tsv istest 62.0.
func TestStoredValueFormsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "save_ends_values", "62.0")
}

// Percent fields as the source and the target of a formula, halves that a workflow rounds,
// and the triggers that run again after a field update: none where the value stays the same.
// NATIVE save_ends_formulas/org.tsv istest 62.0.
func TestFieldUpdateFormulasNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "save_ends_formulas", "62.0")
}

// The letter case of an email address and a picklist value, for each writer.
// NATIVE save_ends_forms/org.tsv istest 62.0.
func TestStoredValueLetterCaseNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "save_ends_forms", "62.0")
}

// How often the update triggers run after a workflow field update of 1 to 450 records,
// alone and beside flows that create a record or write their own, what that costs, and who
// keeps a unique value that a workflow and a flow write.
// NATIVE workflow_many/org.tsv istest 50.0 62.0 67.0 68.0.
func TestWorkflowOfManyRecordsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "workflow_many", "62.0")
}

// An inactive picklist value is refused after the before triggers, whoever wrote it, so a
// trigger can replace it. NATIVE trigger_repairs/org.tsv istest 62.0.
func TestTriggerReplacesInactiveValueNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "trigger_repairs", "62.0")
}

// The error text of a flow when it is longer than 1,000 characters.
// NATIVE save_ends_texts/org.tsv istest 62.0.
func TestLongFlowErrorNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "save_ends_texts", "62.0")
}

// A workflow, a flow and Apex empty the Name and a required field. The Name becomes the Id
// of the record; only a workflow formula without a text refuses it. The required field
// refuses its own record of the save. NATIVE emptied_required_fields/org.tsv istest 50.0 62.0.
func TestEmptiedRequiredFieldsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "emptied_required_fields", "62.0")
}
