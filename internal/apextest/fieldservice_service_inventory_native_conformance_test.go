package apextest

import "testing"

func TestFieldServiceServiceInventoryNativeConformance(t *testing.T) {
	runFieldServiceNativeConformance(t, "service_inventory", "FieldServiceServiceInventoryProbe")
}
