package apextest

import "testing"

func TestEmailServicesFunctionInsertNativeConformance(t *testing.T) {
	runTier2DMLNativeConformance(t, "nulls_order_remaining_lookup", "emailservicesfunction-dml-restriction",
		"force-app/main/default/classes", 4, "ApexClassId")
}
