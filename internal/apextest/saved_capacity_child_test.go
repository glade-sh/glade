package apextest

import (
	"testing"
)

func TestSavedCapacityChildNative(t *testing.T) {
	testHistoricalLookupTraces(t, "capacity-child/org.tsv", []string{"WorkCapacityUsage_ServiceTerritoryId"}, 68)
}
