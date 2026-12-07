package apextest

import "testing"

func TestOrgLimitsMixedFutureNativeConformance(t *testing.T) {
	// Pair each direct @IsTest worker with the same saved worker in the
	// captured Execute Anonymous transaction at the same worker API.
	deferredOutcomes := make(map[string]string)
	for _, row := range readOrgLimitsFutureRows(t, "testdata/conformance/orglimits-versioned-keys/deferred-future") {
		deferredOutcomes[row[1]] = row[5]
	}
	checkOrgLimitsFutureRows(t, "mixed-future", deferredOutcomes)
}
