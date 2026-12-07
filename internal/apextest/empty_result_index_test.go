package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestEmptyResultIndexPrecondition(t *testing.T) {
	const source = `@IsTest private class ResultIndexTest {
		private static List<String> results() {
			return new List<String>();
		}

		@IsTest static void emptyResult() {
			List<String> result = results();
			System.assertEquals(0, result.size());
			System.debug(result[0]);
		}

		@IsTest static void populatedResult() {
			List<String> result = results();
			System.assertEquals(0, result.size());
			result.add('sample');
			System.debug(result[0]);
			System.assertEquals('sample', result[0]);
		}
	}`
	// Salesforce captured empty List<String> subscript reads in
	// testdata/conformance/native_behavior_matrix/org.tsv (list_index_bounds).
	index := nativeBoundaryIndex(t, "67.0", map[string]string{"ResultIndexTest": source}, nil)
	empty := runReportedExceptionMethod(t, index, "ResultIndexTest.emptyResult")
	if empty.Status != testreport.StatusFail || empty.Problem == nil ||
		empty.Problem.Type != "System.ListException" || empty.Problem.Message != "List index out of bounds: 0" {
		t.Errorf("empty result: status %s, problem %+v", empty.Status, empty.Problem)
	}
	populated := runReportedExceptionMethod(t, index, "ResultIndexTest.populatedResult")
	if populated.Status != testreport.StatusPass {
		t.Errorf("populated result: status %s, problem %+v", populated.Status, populated.Problem)
	}
}
