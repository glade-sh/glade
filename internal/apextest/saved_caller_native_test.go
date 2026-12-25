package apextest

import "testing"

// An error that a trigger adds to a record of the caller's list stays on that
// record and refuses nothing. gaps.tsv lists when the record gets its Id: here
// after its chunk, in Salesforce when the whole statement has ended.
func TestSaveLeavesErrorsOnTheCallersRecords(t *testing.T) {
	compareSaveAnswers(t, "errors_on_the_callers_records")
}

// A statement reads the property that holds its records once and never sets it.
func TestSaveReadsAPropertyOnce(t *testing.T) {
	compareSaveAnswers(t, "property_as_the_saved_variable")
}
