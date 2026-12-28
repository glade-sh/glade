package soql

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Reusing a query plan must not reuse a reader's set of matching Ids.
func TestSemiJoinVisibilityPerExecution(t *testing.T) {
	org, all := scaleJoinOrg(4, "distinct")
	cache := NewExecutionCache()
	for _, anti := range []bool{false, true} {
		query, err := Parse(scaleJoinQuery(anti))
		if err != nil {
			t.Fatal(err)
		}
		for _, visible := range []storage.ID{scaleJoinAccountID(0), scaleJoinAccountID(2), ""} {
			context := ExecutionContext{}
			want := all
			if visible != "" {
				want = map[storage.ID]bool{visible: true}
				context.SemiJoinFilter = func(inner Query) func(storage.Record) bool {
					if inner.Object != "Contact" {
						t.Fatalf("filter for %s", inner.Object)
					}
					return func(record storage.Record) bool {
						id, _ := record.GetField("AccountId")
						return id.ID == visible
					}
				}
			}
			result, err := ExecuteWithCacheAndContext(org, query, cache, context)
			if err != nil {
				t.Fatal(err)
			}
			checkScaleJoin(t, result, 4, want, anti)
		}
	}
}
