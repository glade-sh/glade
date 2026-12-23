package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// The binds of a dynamic query are not Apex expressions. Each row has a call and
// the outcome that Glade gave it before inline queries took whole expressions
// (632fd08d71).
//
// NATIVE a_dynlock a_dynlockb a_dyngl a_dyncnt internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous 50.0, 62.0, 67.0, 68.0
func TestDynamicQueryBindsKeepTheirOutcome(t *testing.T) {
	index := loadTestIndex(t, emptyProjectAtAPI(t, "68.0"))
	const locals = "Integer i = 1; Boolean b = true; String s = 'xy'; Account acc = new Account(NumberOfEmployees = 1); List<Integer> xs = new List<Integer>{ 1 };\n"
	for _, row := range strings.Split(strings.TrimSpace(readTestFile(t, filepath.Join("testdata", "dynamic_query_binds.tsv"))), "\n") {
		code, want, _ := strings.Cut(row, "\t")
		got := bindAnonymousOutcome(t, index, locals+code, "68.0")
		if got = strings.NewReplacer("\n", " ", "\t", " ").Replace(got); got != want {
			t.Errorf("%s\ngot  %s\nwant %s", code, got, want)
		}
	}
}
