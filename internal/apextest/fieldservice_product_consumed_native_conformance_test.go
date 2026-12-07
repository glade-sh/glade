package apextest

import "testing"

func TestFieldServiceProductConsumedNativeConformance(t *testing.T) {
	runFieldServiceNativeConformance(t, "product_consumed", "FieldServiceProductConsumedProbe")
}
