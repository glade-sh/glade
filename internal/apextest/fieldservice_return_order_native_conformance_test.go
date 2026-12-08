package apextest

import "testing"

func TestFieldServiceReturnOrderNativeConformance(t *testing.T) {
	runFieldServiceNativeConformance(t, "return_order", "FieldServiceReturnOrderProbe")
}
