package soql

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func currencyPredicateScanOrg(t testing.TB, rows int) storage.OrgState {
	t.Helper()
	org := fo2OrgState(t)
	delete(org.Objects, "Account")
	for i := range 600 {
		name := fmt.Sprintf("Unrelated%d__c", i)
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name}}
	}
	const campaignID = "701000000000001"
	storage.EnsureStandardObject(&org, "Campaign")
	org.Objects["Campaign"].Records[campaignID] = storage.Record{ID: campaignID, Object: "Campaign"}
	opportunities := org.Objects["Opportunity"]
	opportunities.Records = make(map[storage.ID]storage.Record, rows)
	for i := range rows {
		id := storage.ID(fmt.Sprintf("006%012d", i))
		opportunities.Records[id] = storage.Record{ID: id, Object: "Opportunity", Fields: map[string]storage.Value{
			"CampaignId": storage.IDValue(campaignID),
		}}
	}
	org.Objects["Opportunity"] = opportunities
	return org
}

type currencyScanCase struct {
	name, query string
	wantRows    int
}

var currencyPredicateScans = []currencyScanCase{
	{"root", "SELECT Id FROM Opportunity WHERE Account.AnnualRevenue = USD1000", 0},
	{"child", "SELECT Id, (SELECT Id FROM Opportunities WHERE Account.AnnualRevenue = USD1000) FROM Campaign", 1},
	{"root ID-length", "SELECT Id FROM Opportunity WHERE Account.AnnualRevenue = USD100000000000", 0},
	{"child ID-length", "SELECT Id, (SELECT Id FROM Opportunities WHERE Account.AnnualRevenue = USD100000000000) FROM Campaign", 1},
}

func (tc currencyScanCase) check(t testing.TB, org storage.OrgState, query Query) {
	t.Helper()
	got, err := Execute(org, query)
	if err != nil || got.Rows != tc.wantRows {
		t.Fatalf("got %d root rows, want %d, err=%v", got.Rows, tc.wantRows, err)
	}
	if tc.wantRows == 1 {
		children, ok := got.Records[0].Children["Opportunities"]
		if !ok || len(children) != 0 {
			t.Fatalf("expected an empty Opportunities projection, got %v", got.Records[0].Children)
		}
	}
}

func TestCurrencyPredicateUnloadedParentAllocations(t *testing.T) {
	for _, tc := range currencyPredicateScans {
		t.Run(tc.name, func(t *testing.T) {
			query, err := Parse(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			allocs := func(rows int) float64 {
				org := currencyPredicateScanOrg(t, rows)
				return testing.AllocsPerRun(2, func() { tc.check(t, org, query) })
			}
			// Both sizes exercise the same scan plan. Visiting more rows can
			// allocate values, but must not reload the Account schema per row.
			const extraRows = 32
			small, large := allocs(64), allocs(64+extraRows)
			perRow := (large - small) / extraRows
			t.Logf("%.1f allocations per additional opportunity", perRow)
			if perRow > 128 {
				t.Fatalf("each additional opportunity cost %.0f allocations", perRow)
			}
		})
	}
}

func BenchmarkCurrencyPredicateUnloadedParent(b *testing.B) {
	for _, tc := range currencyPredicateScans {
		b.Run(tc.name, func(b *testing.B) {
			org := currencyPredicateScanOrg(b, 1000)
			query, err := Parse(tc.query)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				tc.check(b, org, query)
			}
		})
	}
}
