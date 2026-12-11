package apextest

import "testing"

func TestExternalIDUpsertLengthNativeConformance(t *testing.T) {
	runInnerTypeNativeConformanceWithComparison(t, "external_id_upsert_length", "JuniperUpsertProbeTest", compareObservedMap, conformanceAPIs50Through68()...)
}
