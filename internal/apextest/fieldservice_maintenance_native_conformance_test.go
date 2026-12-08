package apextest

import "testing"

func TestMaintenanceWorkRuleNativeConformance(t *testing.T) {
	runFieldServiceNativeConformance(t, "maintenance", "FieldServiceMaintenanceProbe")
}
