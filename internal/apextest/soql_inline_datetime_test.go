package apextest

import (
	"strings"
	"testing"
)

// The colons of a datetime literal are no binds, in an inline query too.
//
// NATIVE SoF14 internal/apextest/testdata/conformance/soql_query_problem/deploy.tsv deploy 50.0, 62.0, 68.0
func TestInlineSOQLBindBesideDatetimeLiteral(t *testing.T) {
	const code = "Integer i = 3;\ninsert new Account(Name = 'x', NumberOfEmployees = 6);\n" +
		"Integer after = [SELECT COUNT() FROM Account WHERE CreatedDate > 2020-01-01T00:00:00.000+01:00 AND NumberOfEmployees = :i * 2];\n" +
		"Integer before = [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :i * 2 AND CreatedDate < 2020-01-01T00:00:00+01:00];\n" +
		"System.assert(false, 'OUT:' + after + before);"
	if got := bindAnonymousOutcome(t, loadTestIndex(t, emptyProjectAtAPI(t, "68.0")), code, "68.0"); !strings.Contains(got, "OUT:10") {
		t.Error(got)
	}
}
