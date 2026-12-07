package apextest

import "testing"

func TestFieldServiceContractOutcomeNativeConformance(t *testing.T) {
	runFieldServiceNativeConformance(t, "contract_outcome", "FieldServiceContractOutcomeProbe")
}
