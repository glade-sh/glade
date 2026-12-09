package soql

import (
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestFieldsProjectionNativeErrors(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	// ../apextest/testdata/conformance/soql_selection.json, R204, R206 and R214.
	for _, tc := range []struct{ projection, message string }{
		{"Id,FIELDS(STANDARD)", "duplicate field selected: Id"},
		{"FIELDS(STANDARD),Name", "duplicate field selected: Name"},
		{"FIELDS(BOGUS)", "The SOQL FIELDS function only supports arguments of (all), (custom), (standard); (BOGUS) is not supported."},
	} {
		t.Run(tc.projection, func(t *testing.T) {
			_, err := ParseAndExecute(org, "SELECT "+tc.projection+" FROM Account WHERE Id='001000000000001' LIMIT 1")
			var queryErr *QueryError
			if !errors.As(err, &queryErr) || queryErr.Message != tc.message {
				t.Fatalf("got %v, want QueryException %q", err, tc.message)
			}
		})
	}
}

func TestStandardFieldReferencesAcrossClauses(t *testing.T) {
	// In the SOQL and SOSL Reference, FIELDS(STANDARD) includes the object's
	// standard fields and FIELDS(CUSTOM) selects only custom fields. TYPEOF
	// selects the fields listed for the matching WHEN or ELSE branch.
	// In child_semijoin_matrix/sib0.apex the Role predicate in the semi-join
	// selects the one matching Opportunity below its Account.
	// The unselected aggregate in the last query orders the rows in
	// testdata/unselected_aggregate_order.json without projecting its operand.
	for _, tc := range []struct {
		query string
		field string
		want  bool
	}{
		{"SELECT FIELDS(STANDARD) FROM Account", "AnnualRevenue", true},
		{"SELECT FIELDS(CUSTOM) FROM Account LIMIT 1", "AnnualRevenue", false},
		{"SELECT TYPEOF What WHEN Account THEN Phone ELSE Name END FROM Event", "Phone", true},
		{"SELECT TYPEOF What WHEN Account THEN Phone ELSE Name END FROM Event", "Name", true},
		{"SELECT TYPEOF What WHEN Account THEN Phone ELSE Name END FROM Event", "AnnualRevenue", false},
		{"SELECT Id, (SELECT Id FROM Opportunities WHERE Id IN (SELECT OpportunityId FROM OpportunityContactRole WHERE Role = 'Decision Maker')) FROM Account", "Role", true},
		{"SELECT Name FROM Account GROUP BY Name ORDER BY MIN(AnnualRevenue) DESC NULLS LAST", "AnnualRevenue", true},
	} {
		t.Run(tc.query+"/"+tc.field, func(t *testing.T) {
			query, err := Parse(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			got := query.ReferencesStandardField(func(field string) bool {
				return strings.EqualFold(field, tc.field)
			})
			if got != tc.want {
				t.Fatalf("references %s = %t, want %t", tc.field, got, tc.want)
			}
		})
	}
}
