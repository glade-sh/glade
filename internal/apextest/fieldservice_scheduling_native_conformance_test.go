package apextest

import "testing"

func TestFieldServiceSchedulingNativeConformance(t *testing.T) {
	runFieldServiceNativeConformance(t, "scheduling", "FieldServiceSchedulingProbe")
}
