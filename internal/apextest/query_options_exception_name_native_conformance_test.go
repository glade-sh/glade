package apextest

import "testing"

func TestQueryOptionsExceptionNameNativeConformance(t *testing.T) {
	replaySavedSOQLOracle(t, "query-options-exception-name", "org.tsv",
		map[string]string{"gate-query-options": "OracleQueryOptions.cls"}, nativeAPIs50Through68(), nil)
}
