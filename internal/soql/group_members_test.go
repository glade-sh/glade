package soql

import (
	"reflect"
	"runtime"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRollupMembersAllocationBudget(t *testing.T) {
	// Interleave two groups of different sizes in Id order. Check both groups
	// and the contiguous grand total against independent scalar queries.
	rollupOrg := aggregateTestOrg()
	accounts := rollupOrg.Objects["Account"]
	warm := accounts.Records["001000000000002"]
	for _, id := range []storage.ID{"001000000000004", "001000000000005"} {
		warm.ID = id
		accounts.Records[id] = warm
	}
	const aggregates = "COUNT(Id) n, MIN(Name) firstName, MAX(Name) lastName, SUM(AnnualRevenue) total"
	result, err := ParseAndExecute(rollupOrg, "SELECT Rating, "+aggregates+" FROM Account GROUP BY ROLLUP(Rating) ORDER BY Rating NULLS LAST")
	if err != nil {
		t.Fatal(err)
	}
	if result.Rows != 3 {
		t.Fatalf("got %d groups, want 3", result.Rows)
	}
	for i, rating := range []string{"Hot", "Warm", ""} {
		predicate := ""
		if rating != "" {
			predicate = " WHERE Rating = '" + rating + "'"
		}
		scalar, err := ParseAndExecute(rollupOrg, "SELECT "+aggregates+" FROM Account"+predicate)
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"n", "firstName", "lastName", "total"} {
			got, want := result.Records[i].Fields[field], scalar.Records[0].Fields[field]
			if !reflect.DeepEqual(got, want) {
				t.Errorf("rating %q, %s = %#v, want %#v", rating, field, got, want)
			}
		}
	}

	org := groupedTestOrg(2000)
	query, err := Parse("SELECT AccountId, Level__c, COUNT(Id) total FROM Contact GROUP BY ROLLUP(AccountId, Level__c)")
	if err != nil {
		t.Fatal(err)
	}
	cache := NewExecutionCache()
	execute := func() {
		t.Helper()
		result, err := ExecuteWithCache(org, query, cache)
		if err != nil || result.Rows != 17 {
			t.Fatalf("ROLLUP returned %d rows, want 17 (err: %v)", result.Rows, err)
		}
	}
	// Warm the cache before measuring the query with interleaved detail groups,
	// account subtotals, and a grand total.
	execute()
	const runs = 8
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range runs {
		execute()
	}
	runtime.ReadMemStats(&after)
	bytesPerQuery := (after.TotalAlloc - before.TotalAlloc) / runs
	// The position-based executor uses about 2.1 MiB per query here. The
	// executor that stored full records in each group used about 8.1 MiB.
	const budget = 4 << 20
	if bytesPerQuery > budget {
		t.Fatalf("ROLLUP allocated %d bytes/query, budget %d", bytesPerQuery, budget)
	}
	t.Logf("ROLLUP allocated %d bytes/query", bytesPerQuery)
}
