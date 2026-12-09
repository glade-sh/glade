package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func TestPicklistSourcePolicyPreservesCachedQueries(t *testing.T) {
	for _, tc := range []struct {
		source, transport string
		legacy            bool
		restricted        bool
	}{
		{"62.0", "67.0", true, true},
		{"64.0", "67.0", true, true},
		{"65.0", "67.0", true, true},
		{"63.0", "67.0", true, true},
		{"66.0", "67.0", false, false},
		{"67.0", "62.0", false, false},
		// A missing source retains the local zero-value policy.
		{"", "62.0", false, false},
		{"49.0", "67.0", false, false},
		{"50.0", "67.0", false, true},
		// Restricted source-61 rows in restricted_picklist_null_order/source_policy/org.tsv.
		{"61.0", "67.0", false, true},
	} {
		t.Run(tc.source+"/"+tc.transport, func(t *testing.T) {
			machine := New(nil)
			org := storage.NewOrgState()
			org.APIVersion = tc.transport
			machine.SetOrg(&org)
			machine.currentMethod.APIVersion = tc.source
			query := soql.Query{Order: []soql.OrderSpec{{Nulls: "LAST"}}, ChildQueries: []soql.ChildQuery{{
				Relationship: "Entries__r", Query: soql.Query{ChildQueries: []soql.ChildQuery{{Relationship: "Nested__r"}}},
			}}}
			got := machine.applyPicklistSourcePolicy(query)
			if got.LegacyPicklistNullOrder != tc.legacy || got.ChildQueries[0].Query.LegacyPicklistNullOrder != tc.legacy || got.ChildQueries[0].Query.ChildQueries[0].Query.LegacyPicklistNullOrder != tc.legacy {
				t.Fatal("query policy did not follow the declaring source")
			}
			if got.LegacyRestrictedPicklistNullOrder != tc.restricted || got.ChildQueries[0].Query.ChildQueries[0].Query.LegacyRestrictedPicklistNullOrder != tc.restricted {
				t.Fatal("restricted policy did not follow the captured source")
			}
			if query.LegacyPicklistNullOrder || query.ChildQueries[0].Query.LegacyPicklistNullOrder || query.ChildQueries[0].Query.ChildQueries[0].Query.LegacyPicklistNullOrder || query.Order[0].Nulls != "LAST" {
				t.Fatal("source policy mutated cached query syntax")
			}
			if tc.legacy || tc.restricted {
				got.ChildQueries[0].Relationship = "Changed__r"
				got.ChildQueries[0].Query.ChildQueries[0].Relationship = "ChangedNested__r"
				if query.ChildQueries[0].Relationship != "Entries__r" || query.ChildQueries[0].Query.ChildQueries[0].Relationship != "Nested__r" {
					t.Fatal("child query execution state shares cached slices")
				}
			}
		})
	}
}
