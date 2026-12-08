package soql

import (
	"strings"
	"testing"
)

func TestChildCurrencyRateValidatedBeforeScan(t *testing.T) {
	want := strings.TrimPrefix(fo2NativeOutcomes(t)["subGbpUnknown"], "EXCEPTION:System.QueryException: ")
	for _, tc := range []struct {
		name   string
		query  string
		unload bool
	}{
		{"unknown root projection", "SELECT UnknownField FROM Account WHERE AnnualRevenue > GBP100", false},
		{"earlier unknown conjunct", "SELECT Id FROM Account WHERE UnknownField = 'x' AND AnnualRevenue > GBP100", false},
		{"loaded child before root projection", "SELECT UnknownField, (SELECT Amount FROM Opportunities WHERE Amount > GBP1000) FROM Account", false},
		{"unloaded opportunity", "SELECT (SELECT Amount FROM Opportunities WHERE Amount > GBP1000) FROM Account WHERE Name = 'fo2-sub-gbp'", true},
		{"nested with no matching parent", "SELECT Id, (SELECT Id, (SELECT Amount FROM Opportunities WHERE Amount > GBP1000) FROM ChildAccounts) FROM Account WHERE Name = 'no matching parent'", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := fo2OrgState(t)
			if tc.unload {
				delete(org.Objects, "Opportunity")
			}
			result, err := ParseAndExecute(org, tc.query)
			if err == nil {
				t.Fatalf("returned %d rows, want QueryError %q", result.Rows, want)
			}
			if e, ok := err.(*QueryError); !ok || e.Message != want {
				t.Fatalf("got %T %v, want QueryError %q", err, err, want)
			}
		})
	}
}
