package apextest

import (
	"testing"
)

func TestSavedQueueChildNative(t *testing.T) {
	testHistoricalLookupTraces(t, "queue-child/org.tsv", []string{"ApexTestQueueItem_ApexClassId"}, 68)
}
