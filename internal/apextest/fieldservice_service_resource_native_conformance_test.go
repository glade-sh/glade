package apextest

import "testing"

func TestFieldServiceServiceResourceNativeConformance(t *testing.T) {
	runFieldServiceNativeConformance(t, "service_resource", "FieldServiceServiceResourceProbe")
}
