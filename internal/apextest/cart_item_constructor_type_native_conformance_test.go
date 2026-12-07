package apextest

import "testing"

func TestCartItemConstructorTypeNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "cart_item_constructor_type", "CartItemTypeProbe", []string{"62.0", "67.0", "68.0"}, 3)
}
